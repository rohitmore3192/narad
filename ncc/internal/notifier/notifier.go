package notifier

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

type Notifier struct {
	configs map[string]ChannelConfig
	client  *http.Client
}

type ChannelConfig struct {
	Type    string
	Enabled bool
	Config  map[string]string
}

type AlertMessage struct {
	Title    string
	Message  string
	Severity string
	Source   string
}

func NewNotifier() *Notifier {
	return &Notifier{
		client: &http.Client{Timeout: 10 * time.Second},
		configs: map[string]ChannelConfig{
			"email": {
				Type:    "smtp",
				Enabled: true,
				Config: map[string]string{
					"smtp_host": getEnv("NARAD_SMTP_HOST", "smtp.algoiq.com"),
					"smtp_port": getEnv("NARAD_SMTP_PORT", "587"),
					"from":      getEnv("NARAD_SMTP_FROM", "narad@algoiq.com"),
					"to":        getEnv("NARAD_ALERT_EMAIL", "alerts@algoiq.com"),
					"username":  os.Getenv("NARAD_SMTP_USERNAME"),
					"password":  os.Getenv("NARAD_SMTP_PASSWORD"),
				},
			},
			"slack": {
				Type:    "webhook",
				Enabled: os.Getenv("NARAD_SLACK_WEBHOOK") != "",
				Config: map[string]string{
					"webhook_url": os.Getenv("NARAD_SLACK_WEBHOOK"),
				},
			},
			"teams": {
				Type:    "webhook",
				Enabled: os.Getenv("NARAD_TEAMS_WEBHOOK") != "",
				Config: map[string]string{
					"webhook_url": os.Getenv("NARAD_TEAMS_WEBHOOK"),
				},
			},
			"whatsapp": {
				Type:    "twilio",
				Enabled: os.Getenv("NARAD_TWILIO_ACCOUNT_SID") != "",
				Config: map[string]string{
					"account_sid": os.Getenv("NARAD_TWILIO_ACCOUNT_SID"),
					"auth_token":  os.Getenv("NARAD_TWILIO_AUTH_TOKEN"),
					"from":        os.Getenv("NARAD_TWILIO_PHONE"),
				},
			},
			"telegram": {
				Type:    "bot",
				Enabled: os.Getenv("NARAD_TELEGRAM_BOT_TOKEN") != "",
				Config: map[string]string{
					"bot_token": os.Getenv("NARAD_TELEGRAM_BOT_TOKEN"),
					"chat_id":   os.Getenv("NARAD_TELEGRAM_CHAT_ID"),
				},
			},
			"sms": {
				Type:    "twilio",
				Enabled: os.Getenv("NARAD_TWILIO_ACCOUNT_SID") != "",
				Config: map[string]string{
					"account_sid": os.Getenv("NARAD_TWILIO_ACCOUNT_SID"),
					"auth_token":  os.Getenv("NARAD_TWILIO_AUTH_TOKEN"),
					"from":        os.Getenv("NARAD_TWILIO_PHONE"),
				},
			},
			"webhook": {
				Type:    "http",
				Enabled: os.Getenv("NARAD_GENERIC_WEBHOOK_URL") != "",
				Config: map[string]string{
					"url":    os.Getenv("NARAD_GENERIC_WEBHOOK_URL"),
					"secret": os.Getenv("NARAD_WEBHOOK_SECRET"),
				},
			},
			"pagerduty": {
				Type:    "events_api",
				Enabled: os.Getenv("NARAD_PAGERDUTY_ROUTING_KEY") != "",
				Config: map[string]string{
					"routing_key": os.Getenv("NARAD_PAGERDUTY_ROUTING_KEY"),
				},
			},
		},
	}
}

func (n *Notifier) Send(channel string, msg AlertMessage) error {
	cfg, ok := n.configs[channel]
	if !ok {
		return fmt.Errorf("unknown channel: %s", channel)
	}
	if !cfg.Enabled {
		log.Debug().Str("channel", channel).Msg("channel disabled, skipping")
		return nil
	}

	var err error
	switch channel {
	case "email":
		err = n.sendEmail(cfg, msg)
	case "slack":
		err = n.sendSlack(cfg, msg)
	case "teams":
		err = n.sendTeams(cfg, msg)
	case "whatsapp":
		err = n.sendTwilioMessage(cfg, msg, true)
	case "telegram":
		err = n.sendTelegram(cfg, msg)
	case "sms":
		err = n.sendTwilioMessage(cfg, msg, false)
	case "webhook":
		err = n.sendWebhook(cfg, msg)
	case "pagerduty":
		err = n.sendPagerDuty(cfg, msg)
	}

	if err != nil {
		log.Error().Err(err).Str("channel", channel).Msg("notification failed")
		return err
	}
	log.Info().Str("channel", channel).Str("title", msg.Title).Msg("notification sent")
	return nil
}

// ─── Email ────────────────────────────────────────

func (n *Notifier) sendEmail(cfg ChannelConfig, msg AlertMessage) error {
	host := cfg.Config["smtp_host"]
	port := cfg.Config["smtp_port"]
	from := cfg.Config["from"]
	to := cfg.Config["to"]
	username := cfg.Config["username"]
	password := cfg.Config["password"]

	addr := host + ":" + port
	subject := fmt.Sprintf("[%s] %s", strings.ToUpper(msg.Severity), msg.Title)
	body := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n\r\n---\r\nSource: %s\r\nSeverity: %s\r\nSent by Narad Engine", from, to, subject, msg.Message, msg.Source, msg.Severity)

	var auth smtp.Auth
	if username != "" && password != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}

	if err := smtp.SendMail(addr, auth, from, []string{to}, []byte(body)); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return nil
}

// ─── Slack ────────────────────────────────────────

func (n *Notifier) sendSlack(cfg ChannelConfig, msg AlertMessage) error {
	webhookURL := cfg.Config["webhook_url"]
	if webhookURL == "" {
		return fmt.Errorf("slack webhook URL not configured")
	}

	color := "#36a64f"
	switch msg.Severity {
	case "critical":
		color = "#ff0000"
	case "warning":
		color = "#ffcc00"
	case "info":
		color = "#1E88E5"
	}

	payload := map[string]interface{}{
		"attachments": []map[string]interface{}{
			{
				"color":  color,
				"title":  msg.Title,
				"text":   msg.Message,
				"fields": []map[string]interface{}{{"title": "Severity", "value": strings.ToUpper(msg.Severity), "short": true}, {"title": "Source", "value": msg.Source, "short": true}},
				"footer": "Narad Engine",
				"ts":     time.Now().Unix(),
			},
		},
	}

	b, _ := json.Marshal(payload)
	resp, err := n.client.Post(webhookURL, "application/json", bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("slack post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("slack returned status %d", resp.StatusCode)
	}
	return nil
}

// ─── Microsoft Teams ───────────────────────────────

func (n *Notifier) sendTeams(cfg ChannelConfig, msg AlertMessage) error {
	webhookURL := cfg.Config["webhook_url"]
	if webhookURL == "" {
		return fmt.Errorf("teams webhook URL not configured")
	}

	color := "36a64f"
	switch msg.Severity {
	case "critical":
		color = "ff0000"
	case "warning":
		color = "ffcc00"
	}

	payload := map[string]interface{}{
		"@type":    "MessageCard",
		"@context": "https://schema.org/extensions",
		"summary":  msg.Title,
		"themeColor": color,
		"title":      msg.Title,
		"text":       msg.Message,
		"sections": []map[string]interface{}{{"facts": []map[string]string{{"name": "Severity", "value": strings.ToUpper(msg.Severity)}, {"name": "Source", "value": msg.Source}}}},
	}

	b, _ := json.Marshal(payload)
	resp, err := n.client.Post(webhookURL, "application/json", bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("teams post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("teams returned status %d", resp.StatusCode)
	}
	return nil
}

// ─── Telegram ──────────────────────────────────────

func (n *Notifier) sendTelegram(cfg ChannelConfig, msg AlertMessage) error {
	botToken := cfg.Config["bot_token"]
	chatID := cfg.Config["chat_id"]
	if botToken == "" || chatID == "" {
		return fmt.Errorf("telegram bot_token or chat_id not configured")
	}

	emoji := "\xe2\x9c\x85"
	switch msg.Severity {
	case "critical":
		emoji = "\xf0\x9f\x94\xb4"
	case "warning":
		emoji = "\xe2\x9a\xa0\xef\xb8\x8f"
	}

	text := fmt.Sprintf("%s *[%s]* %s\n\n%s\n\n_Source: %s | Sent by Narad Engine_",
		emoji, strings.ToUpper(msg.Severity), msg.Title, msg.Message, msg.Source)

	payload := map[string]string{"chat_id": chatID, "text": text, "parse_mode": "Markdown"}
	b, _ := json.Marshal(payload)
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	resp, err := n.client.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("telegram post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("telegram returned status %d", resp.StatusCode)
	}
	return nil
}

// ─── Twilio (WhatsApp + SMS) ───────────────────────

func (n *Notifier) sendTwilioMessage(cfg ChannelConfig, msg AlertMessage, isWhatsapp bool) error {
	accountSID := cfg.Config["account_sid"]
	authToken := cfg.Config["auth_token"]
	from := cfg.Config["from"]

	if accountSID == "" || authToken == "" {
		return fmt.Errorf("twilio credentials not configured")
	}

	to := os.Getenv("NARAD_ALERT_PHONE")
	if to == "" {
		return fmt.Errorf("no recipient phone configured (NARAD_ALERT_PHONE)")
	}

	prefix := ""
	if isWhatsapp {
		prefix = "whatsapp:"
	}

	body := fmt.Sprintf("[%s] %s\n\n%s\n\nSource: %s — Narad Engine",
		strings.ToUpper(msg.Severity), msg.Title, msg.Message, msg.Source)

	payloadStr := fmt.Sprintf("From=%s%s&To=%s%s&Body=%s", prefix, from, prefix, to, body)
	url := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", accountSID)

	req, _ := http.NewRequest("POST", url, strings.NewReader(payloadStr))
	req.SetBasicAuth(accountSID, authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("twilio post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("twilio returned status %d", resp.StatusCode)
	}
	return nil
}

// ─── Generic Webhook ──────────────────────────────

func (n *Notifier) sendWebhook(cfg ChannelConfig, msg AlertMessage) error {
	url := cfg.Config["url"]
	secret := cfg.Config["secret"]
	if url == "" {
		return fmt.Errorf("webhook URL not configured")
	}

	payload := map[string]interface{}{
		"title":    msg.Title,
		"message":  msg.Message,
		"severity": msg.Severity,
		"source":   msg.Source,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}

	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Narad-Event", "alert")

	if secret != "" {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(b)
		req.Header.Set("X-Narad-Signature", hex.EncodeToString(mac.Sum(nil)))
	}

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}
	return nil
}

// ─── PagerDuty ────────────────────────────────────

func (n *Notifier) sendPagerDuty(cfg ChannelConfig, msg AlertMessage) error {
	routingKey := cfg.Config["routing_key"]
	if routingKey == "" {
		return fmt.Errorf("pagerduty routing key not configured")
	}

	severity := "error"
	switch msg.Severity {
	case "critical":
		severity = "critical"
	case "warning":
		severity = "warning"
	case "info":
		severity = "info"
	}

	payload := map[string]interface{}{
		"routing_key":  routingKey,
		"event_action": "trigger",
		"payload": map[string]interface{}{
			"summary":  msg.Title,
			"source":   msg.Source,
			"severity": severity,
			"custom_details": map[string]string{
				"message":  msg.Message,
				"severity": msg.Severity,
				"source":   msg.Source,
			},
		},
	}

	b, _ := json.Marshal(payload)
	resp, err := n.client.Post("https://events.pagerduty.com/v2/enqueue", "application/json", bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("pagerduty post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("pagerduty returned status %d", resp.StatusCode)
	}
	return nil
}

// ─── Channel Management ───────────────────────────

func (n *Notifier) GetChannels() []map[string]interface{} {
	channels := []map[string]interface{}{}
	for id, cfg := range n.configs {
		channels = append(channels, map[string]interface{}{
			"id":              id,
			"type":            cfg.Type,
			"enabled":         cfg.Enabled,
			"configured":      n.isChannelConfigured(id, cfg),
		})
	}
	return channels
}

func (n *Notifier) isChannelConfigured(id string, cfg ChannelConfig) bool {
	switch id {
	case "email":
		return cfg.Config["smtp_host"] != ""
	case "slack", "teams":
		return cfg.Config["webhook_url"] != ""
	case "whatsapp", "sms":
		return cfg.Config["account_sid"] != "" && cfg.Config["auth_token"] != ""
	case "telegram":
		return cfg.Config["bot_token"] != "" && cfg.Config["chat_id"] != ""
	case "webhook":
		return cfg.Config["url"] != ""
	case "pagerduty":
		return cfg.Config["routing_key"] != ""
	}
	return false
}

func (n *Notifier) EnableChannel(channel string) error {
	cfg, ok := n.configs[channel]
	if !ok {
		return fmt.Errorf("unknown channel: %s", channel)
	}
	cfg.Enabled = true
	n.configs[channel] = cfg
	return nil
}

func (n *Notifier) DisableChannel(channel string) error {
	cfg, ok := n.configs[channel]
	if !ok {
		return fmt.Errorf("unknown channel: %s", channel)
	}
	cfg.Enabled = false
	n.configs[channel] = cfg
	return nil
}

// ─── Retry Wrapper ────────────────────────────────

func (n *Notifier) SendWithRetry(channel string, msg AlertMessage, maxRetries int) error {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			backoff := time.Duration(1<<uint(i)) * time.Second
			log.Debug().Int("attempt", i+1).Dur("backoff", backoff).Str("channel", channel).Msg("retrying notification")
			time.Sleep(backoff)
		}
		if err := n.Send(channel, msg); err != nil {
			lastErr = err
			continue
		}
		return nil
	}
	return fmt.Errorf("notification failed after %d attempts: %w", maxRetries, lastErr)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
