package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
	"golang.org/x/sync/singleflight"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

const clientActivityOnlineGeoKey = "clientActivityOnlineGeo"

func ClientActivityOnlineGeoEnabled() bool {
	enabled, _ := (&SettingService{}).getBool(clientActivityOnlineGeoKey)
	return enabled
}

func SetClientActivityOnlineGeo(enabled bool) error {
	return database.SnapshotTransaction(database.GetDB(), func(tx *gorm.DB) error {
		return saveSetting(tx, clientActivityOnlineGeoKey, strconv.FormatBool(enabled))
	})
}

type clientIPLocation struct {
	operator, region, city string
}

type cachedClientIPLocation struct {
	location clientIPLocation
	expires  time.Time
}

type clientIPLocationLookup struct {
	client   *http.Client
	endpoint string
	mu       sync.Mutex
	cache    map[netip.Addr]cachedClientIPLocation
	lookups  singleflight.Group
	limit    *rate.Limiter
}

var onlineActivityLocation = &clientIPLocationLookup{
	client: &http.Client{Timeout: 1200 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}},
	endpoint: "https://ipwho.is/",
	cache:    make(map[netip.Addr]cachedClientIPLocation),
	limit:    rate.NewLimiter(rate.Every(2*time.Second), 25),
}

var nonPublicActivityIPRanges = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("3fff::/20"),
}

var globalActivityIPv6 = netip.MustParsePrefix("2000::/3")

func validPublicActivityIP(ip netip.Addr) bool {
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" || (ip.Is6() && !globalActivityIPv6.Contains(ip)) {
		return false
	}
	for _, reserved := range nonPublicActivityIPRanges {
		if reserved.Contains(ip) {
			return false
		}
	}
	return true
}

func (l *clientIPLocationLookup) cached(ip netip.Addr) (clientIPLocation, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, found := l.cache[ip]
	return entry.location, found && time.Now().Before(entry.expires)
}

func (l *clientIPLocationLookup) lookup(ctx context.Context, address string) clientIPLocation {
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return clientIPLocation{}
	}
	ip = ip.Unmap()
	if !validPublicActivityIP(ip) {
		return clientIPLocation{}
	}
	if location, found := l.cached(ip); found {
		return location
	}

	result := l.lookups.DoChan(ip.String(), func() (any, error) {
		if location, found := l.cached(ip); found {
			return location, nil
		}
		if ctx.Err() != nil || !l.limit.Allow() {
			return clientIPLocation{}, nil
		}
		location, ttl := l.fetch(ctx, ip)
		if ctx.Err() == nil {
			l.mu.Lock()
			if len(l.cache) >= 2048 {
				for key := range l.cache {
					delete(l.cache, key)
					break
				}
			}
			l.cache[ip] = cachedClientIPLocation{location, time.Now().Add(ttl)}
			l.mu.Unlock()
		}
		return location, nil
	})
	select {
	case value := <-result:
		return value.Val.(clientIPLocation)
	case <-ctx.Done():
		return clientIPLocation{}
	}
}

func (l *clientIPLocationLookup) fetch(ctx context.Context, ip netip.Addr) (clientIPLocation, time.Duration) {
	const failureTTL = time.Minute
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.endpoint+ip.String()+"?fields=ip,success,region,city,connection.isp,connection.org", nil)
	if err != nil {
		return clientIPLocation{}, failureTTL
	}
	resp, err := l.client.Do(req)
	if err != nil {
		return clientIPLocation{}, failureTTL
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return clientIPLocation{}, failureTTL
	}
	var reply struct {
		IP         string
		Success    bool
		Region     string
		City       string
		Connection struct {
			ISP string
			Org string
		}
	}
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 8192))
	if err := decoder.Decode(&reply); err != nil || !reply.Success {
		return clientIPLocation{}, failureTTL
	}
	if returnedIP, err := netip.ParseAddr(reply.IP); err != nil || returnedIP.Unmap() != ip {
		return clientIPLocation{}, failureTTL
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return clientIPLocation{}, failureTTL
	}
	operator := strings.TrimSpace(reply.Connection.ISP)
	if operator == "" {
		operator = strings.TrimSpace(reply.Connection.Org)
	}
	info := clientIPLocation{operator, strings.TrimSpace(reply.Region), strings.TrimSpace(reply.City)}
	if info == (clientIPLocation{}) {
		return info, failureTTL
	}
	return info, 24 * time.Hour
}

func fillOnlineActivityLocations(ctx context.Context, rows []clientActivityIP, lookup *clientIPLocationLookup) {
	ctx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()
	var pending sync.WaitGroup
	for i := range rows {
		row := &rows[i]
		if row.City != "" && row.Region != "" && row.Operator != "" {
			continue
		}
		pending.Go(func() {
			info := lookup.lookup(ctx, row.IP)
			if row.Operator == "" {
				row.Operator = info.operator
			}
			if row.Region == "" {
				row.Region = info.region
			}
			if row.City == "" {
				row.City = info.city
			}
		})
	}
	pending.Wait()
}
