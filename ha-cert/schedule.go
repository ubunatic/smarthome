package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	supervisorServices = "http://supervisor/core/api/services/"
	notificationID     = "ha_cert"
)

// statusError is an unsuccessful answer to a service call.
type statusError struct {
	service string
	code    int
}

func (e statusError) Error() string {
	return fmt.Sprintf("%s: %d %s", e.service, e.code, http.StatusText(e.code))
}

// restarting reports whether a failed restart call means that Home Assistant
// went down before it could answer, which the Supervisor reports as a gateway
// error.
func restarting(err error) bool {
	var status statusError
	if errors.As(err, &status) {
		return status.code == http.StatusBadGateway || status.code == http.StatusGatewayTimeout
	}
	return errors.Is(err, context.DeadlineExceeded)
}

// homeAssistant calls Home Assistant services through the Supervisor. Without a
// token, as on the command line, it does nothing.
type homeAssistant struct{ url, token string }

func (h homeAssistant) call(ctx context.Context, service string, data map[string]string) error {
	if h.token == "" {
		return nil
	}
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url+service, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+h.token)
	res, err := client().Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return statusError{service, res.StatusCode}
	}
	return nil
}

func (h homeAssistant) notify(ctx context.Context, message string) {
	err := h.call(ctx, "persistent_notification/create", map[string]string{
		"notification_id": notificationID,
		"title":           "Let's Encrypt (IP-Projects)",
		"message":         message,
	})
	if err != nil {
		log.Printf("Notification failed: %v", err)
	}
}

// report tells Home Assistant about one run: it shows a failure, or clears an
// earlier one and restarts Home Assistant if the certificate at installed is not
// the one recorded at loaded. A failed restart is therefore tried again.
func (h homeAssistant) report(ctx context.Context, failure error, installed, loaded string) {
	if failure != nil {
		log.Printf("Error: %v", failure)
		h.notify(ctx, fmt.Sprintf("The certificate was not renewed: %v. Check the app log.", failure))
		return
	}
	if h.token == "" {
		return
	}
	cert, err := os.ReadFile(installed)
	if err == nil && !holds(loaded, cert) {
		log.Print("Restarting Home Assistant to load the certificate.")
		err := h.call(ctx, "homeassistant/restart", nil)
		if err != nil && !restarting(err) {
			log.Printf("Restart failed: %v", err)
			h.notify(ctx, "A new certificate is installed. Restart Home Assistant to load it.")
			return
		}
		if err := replace(loaded, cert); err != nil {
			log.Printf("Error: %v", err)
		}
		// Home Assistant is going down, which also drops its notifications.
		return
	}
	if err := h.call(ctx, "persistent_notification/dismiss", map[string]string{"notification_id": notificationID}); err != nil {
		log.Printf("Dismissing notification failed: %v", err)
	}
}

// next returns the first time after now with the clock time of at.
func next(now, at time.Time) time.Time {
	t := time.Date(now.Year(), now.Month(), now.Day(), at.Hour(), at.Minute(), 0, 0, now.Location())
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

// daily runs job now and then every day at the clock time of at, until ctx ends.
func daily(ctx context.Context, at time.Time, job func()) {
	for {
		job()
		t := next(time.Now(), at)
		log.Printf("Next check: %s.", t.Format("2006-01-02 15:04 MST"))
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(t)):
		}
	}
}
