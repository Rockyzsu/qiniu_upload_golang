// Package audit records requests and authentication decisions, including submitted passwords.
package audit

import (
	"encoding/json"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const recorderKey = "qiniu.audit.recorder"

type Recorder struct {
	mu        sync.Mutex
	out       io.Writer
	failures  map[string][5]time.Time
	nextSweep time.Time
}

func New(out io.Writer) *Recorder {
	return &Recorder{out: out, failures: make(map[string][5]time.Time)}
}

func peer(c *gin.Context) string {
	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}
	return ip
}

func (r *Recorder) write(c *gin.Context, kind string, extra map[string]interface{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	e := map[string]interface{}{"time": now.UTC(), "event": kind, "peer_ip": peer(c), "method": c.Request.Method, "route": c.FullPath()}
	for k, v := range extra {
		e[k] = v
	}
	if kind == "authentication" && extra["success"] == false {
		cutoff := now.Add(-5 * time.Minute)
		if !now.Before(r.nextSweep) {
			for ip, times := range r.failures {
				if !times[0].After(cutoff) {
					delete(r.failures, ip)
				}
			}
			r.nextSweep = now.Add(time.Minute)
		}
		ip := peer(c)
		times, exists := r.failures[ip]
		if exists || len(r.failures) < 16384 {
			copy(times[1:], times[:4])
			times[0] = now
			r.failures[ip] = times
			if times[4].After(cutoff) {
				e["alert"] = "suspected_brute_force"
			}
		} else {
			e["alert"] = "tracker_capacity"
		}
	}
	if err := json.NewEncoder(r.out).Encode(e); err != nil {
		log.Printf("audit write failed: %v", err)
	}
}

// Auth must wrap every password decision; each call emits its own event.
func Auth(c *gin.Context, password string, success bool) bool {
	if value, ok := c.Get(recorderKey); ok {
		value.(*Recorder).write(c, "authentication", map[string]interface{}{"success": success, "password": password})
	}
	return success
}

// Install before Recovery so recovered panics also produce a request event.
func (r *Recorder) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Set(recorderKey, r)
		defer func() {
			r.write(c, "request", map[string]interface{}{"status": c.Writer.Status(), "duration_ms": time.Since(start).Milliseconds()})
		}()
		c.Next()
	}
}
