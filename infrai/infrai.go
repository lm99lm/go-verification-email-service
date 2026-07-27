// Package infrai is a tiny REST helper. No SDK to install; one Bearer key for everything.
package infrai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

const base = "https://api.infrai.cc"

// Get a key at https://infrai.cc, then: export INFRAI_API_KEY=...
var key = os.Getenv("INFRAI_API_KEY")

type envelope struct {
	OK    bool           "json:\"ok\""
	Data  map[string]any "json:\"data\""
	Error *struct {
		Code string "json:\"code\""
		Hint string "json:\"hint\""
	} "json:\"error\""
	Metadata map[string]any "json:\"metadata\""
}

func call(path string, payload any) (map[string]any, error) {
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", base+path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var env envelope
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return nil, err
	}
	if !env.OK {
		if env.Error != nil {
			return nil, fmt.Errorf("%s: %s", env.Error.Code, env.Error.Hint)
		}
		return nil, errors.New("infrai request failed")
	}
	return env.Data, nil // env.Metadata carries cost + which vendor sent it
}

// Namespaced so call sites read infrai.Email.Send(...) and infrai.Email.Suppression.Add(...).
type suppressionNS struct{}

func (suppressionNS) Add(p map[string]any) (map[string]any, error) {
	return call("/v1/email/suppression/add", p)
}

type emailNS struct{ Suppression suppressionNS }

func (emailNS) Send(p map[string]any) (map[string]any, error) {
	return call("/v1/email/send", p)
}

// Email is the entry point: infrai.Email.Send / infrai.Email.Suppression.Add.
var Email = emailNS{}
