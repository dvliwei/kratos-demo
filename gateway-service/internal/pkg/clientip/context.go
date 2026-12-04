/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  context
 * @Version: 1.0.0
 * @Date: 2026/12/04 16:14
 * @Update liwei 2026/12/4 16:14
 */

package clientip

import (
	"context"
	"net"
	"net/http"
	"net/netip"
)

type contextKey struct{}

func NewContext(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, contextKey{}, ip)
}

func FromContext(ctx context.Context) string {
	ip, _ := ctx.Value(contextKey{}).(string)
	return ip
}

func GetClientIP(r *http.Request) string {
	// No trusted reverse proxy is configured; forwarded headers are untrusted.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	address, err := netip.ParseAddr(host)
	if err != nil {
		return ""
	}
	return address.Unmap().String()
}
