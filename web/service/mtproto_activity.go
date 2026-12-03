package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/mhsanaei/3x-ui/v2/database"
)

func mtprotoActivityPort(inboundID int) int { return 16300 + inboundID }

func mtprotoActivityToken(inboundID int) string {
	if database.GetDB() == nil {
		return ""
	}
	secret, err := (&SettingService{}).getString("secret")
	if err != nil || secret == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "vpn-ui/mtproto-activity/%d", inboundID)
	return "Bearer " + hex.EncodeToString(mac.Sum(nil))
}

var mtprotoActivityHTTP = http.Client{
	Timeout:       2 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func mtprotoActiveIPs(inboundID int, optedIn map[string]bool) map[string][]string {
	port := mtprotoActivityPort(inboundID)
	token := mtprotoActivityToken(inboundID)
	if port > 65535 || token == "" {
		return nil
	}
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/v1/stats/users/active-ips", port), nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Authorization", token)
	response, err := mtprotoActivityHTTP.Do(req)
	if err != nil {
		return nil
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil
	}
	var snapshot struct {
		Data []struct {
			Username string   `json:"username"`
			IPs      []string `json:"active_ips"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&snapshot); err != nil {
		return nil
	}
	result := make(map[string][]string)
	for _, user := range snapshot.Data {
		if optedIn[user.Username] {
			result[user.Username] = user.IPs
		}
	}
	return result
}

// Telemt reports cumulative bytes per user and a set of active IPs. Its
// public statistics cannot distinguish two simultaneous connections from one IP.
func observeMtprotoActivity(inboundID int, emails map[string]string, up, down map[string]int64, live map[string]bool) {
	sink := activeNativeActivity.Load()
	if sink == nil {
		return
	}
	optedIn := make(map[string]bool)
	for user, email := range emails {
		if live[user] && sink.epoch(accountKey(email)) != 0 {
			optedIn[user] = true
		}
	}
	var activeIPs map[string][]string
	if len(optedIn) != 0 {
		activeIPs = mtprotoActiveIPs(inboundID, optedIn)
	}
	var samples []nativeActivitySample
	for user := range optedIn {
		ips := activeIPs[user]
		base := nativeActivitySample{email: emails[user], protocol: "mtproto", inbound: inboundID}
		account := base
		account.key = user
		account.up, account.down, account.counters = up[user], down[user], true
		if len(ips) == 1 {
			account.ip = ips[0]
		}
		samples = append(samples, account)
		if len(ips) > 1 {
			for _, ip := range ips {
				peer := base
				peer.key, peer.ip = user+"|"+ip, ip
				samples = append(samples, peer)
			}
		}
	}
	observeNativeActivitySamples("mtproto:"+strconv.Itoa(inboundID), samples)
}
