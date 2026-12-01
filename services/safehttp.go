package services

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const activityPictureMaxBytes = 20 << 20

func readActivityPicture(rawURL string) ([]byte, error) {
	if err := validateActivityPictureURL(rawURL); err != nil {
		return nil, err
	}

	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: publicHTTPSTransport(),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("activity picture URL redirected too many times")
			}
			return validateActivityPictureURL(req.URL.String())
		},
	}
	resp, err := client.Get(rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("activity picture URL returned %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, activityPictureMaxBytes))
}

func validateActivityPictureURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid activity picture URL")
	}
	if parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil {
		return fmt.Errorf("activity picture URL must be https without user info")
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	switch host {
	case "localhost", "metadata.google.internal", "metadata.goog":
		return fmt.Errorf("activity picture URL host is not public")
	}
	if ip := net.ParseIP(host); ip != nil && isDisallowedIP(ip) {
		return fmt.Errorf("activity picture URL host is not public")
	}
	return nil
}

func publicHTTPSTransport() *http.Transport {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, ip := range ips {
				if isDisallowedIP(ip.IP) {
					lastErr = fmt.Errorf("activity picture host %s resolves to a non-public address", host)
					continue
				}
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, fmt.Errorf("activity picture host %s has no address", host)
		},
	}
}

func isDisallowedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() || ip.IsInterfaceLocalMulticast() {
		return true
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	// 0.0.0.0/8 and carrier-grade NAT 100.64.0.0/10.
	if ip4[0] == 0 || (ip4[0] == 100 && ip4[1]&0xc0 == 64) {
		return true
	}
	return false
}
