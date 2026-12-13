package audit

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestEveryAttemptAndRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var out bytes.Buffer
	r := gin.New()
	r.Use(New(&out).Middleware(), gin.Recovery())
	r.POST("/auth", func(c *gin.Context) { Auth(c, false); Auth(c, true); c.Status(200) })
	for i := 0; i < 7; i++ {
		req := httptest.NewRequest("POST", "/auth?password=secret", strings.NewReader("password=secret"))
		req.RemoteAddr = "192.0.2.1:1234"
		req.Header.Set("X-Forwarded-For", "198.51.100.1")
		r.ServeHTTP(httptest.NewRecorder(), req)
	}
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/missing?secret=value", nil))
	if strings.Contains(out.String(), "secret") {
		t.Fatal("sensitive request data logged")
	}
	var requests, auth, alerts int
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var e map[string]interface{}
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatal(err)
		}
		if e["event"] == "request" {
			requests++
		} else {
			auth++
			if e["peer_ip"] != "192.0.2.1" {
				t.Fatal("trusted spoofed forwarding header")
			}
		}
		if e["alert"] == "suspected_brute_force" {
			alerts++
		}
	}
	if requests != 8 || auth != 14 || alerts != 3 {
		t.Fatalf("requests=%d auth=%d alerts=%d", requests, auth, alerts)
	}
}

func TestRecoveredPanicLogged(t *testing.T) {
	var out bytes.Buffer
	r := gin.New()
	r.Use(New(&out).Middleware(), gin.RecoveryWithWriter(&bytes.Buffer{}))
	r.GET("/panic", func(c *gin.Context) { panic("test") })
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/panic", nil))
	if !strings.Contains(out.String(), `"status":500`) {
		t.Fatal(out.String())
	}
}
