package sysManagement

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"td27/api/gateway/internal/svc"
)

func TestLdapLoginRejectsInvalidCaptchaBeforeRPC(t *testing.T) {
	handler := NewLdapLoginHandler(&svc.ServiceContext{})
	body := `{"username":"alice","password":"secret","captcha_id":"missing","captcha":"000000"}`
	req := httptest.NewRequest("POST", "/ldap-login", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.LdapLogin(rec, req)

	if rec.Code != 400 {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	var resp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Code != 4 || resp.Msg != "invalid or expired captcha" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}
