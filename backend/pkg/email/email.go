package email

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"
)

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type InviteData struct {
	WorkspaceName string
	InviterName   string
	Role          string
	AcceptURL     string
}

func NewClient(cfg Config) *Client {
	return &Client{cfg: cfg}
}

type Client struct {
	cfg Config
}

func (c *Client) SendWorkspaceInvite(to string, data InviteData) error {
	if c.cfg.Host == "" {
		return nil
	}

	subject := fmt.Sprintf("You've been invited to join %s on Agrowater", data.WorkspaceName)

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
<style>
body { font-family: Arial, sans-serif; margin: 40px; color: #333; }
.container { max-width: 600px; margin: 0 auto; }
.button { display: inline-block; background: #10b981; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; margin: 20px 0; }
.footer { margin-top: 40px; color: #666; font-size: 12px; }
</style>
</head>
<body>
<div class="container">
<h2>Workspace Invitation</h2>
<p>Hello,</p>
<p><strong>%s</strong> has invited you to join <strong>%s</strong> as a <strong>%s</strong> on Agrowater.</p>
<p>Agrowater is an irrigation design platform for agricultural professionals.</p>
<p><a href="%s" class="button">Accept Invitation</a></p>
<p>Or copy this link: %s</p>
<div class="footer">
<p>This invitation expires in 7 days.</p>
<p>Agrowater — Irrigation Design Platform</p>
</div>
</div>
</body>
</html>
`, data.InviterName, data.WorkspaceName, data.Role, data.AcceptURL, data.AcceptURL)

	return c.send(to, subject, body)
}

func (c *Client) send(to, subject, htmlBody string) error {
	from := c.cfg.From
	if from == "" {
		from = "noreply@agrowater.app"
	}

	tmpl, err := template.New("email").Parse(htmlBody)
	if err != nil {
		return err
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, nil); err != nil {
		return err
	}

	headers := fmt.Sprintf("From: %s\r\n", from) +
		fmt.Sprintf("To: %s\r\n", to) +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\"\r\n" +
		fmt.Sprintf("Subject: %s\r\n", subject)

	msg := headers + "\r\n" + body.String()

	addr := fmt.Sprintf("%s:%d", c.cfg.Host, c.cfg.Port)

	var auth smtp.Auth
	if c.cfg.Username != "" && c.cfg.Password != "" {
		auth = smtp.PlainAuth("", c.cfg.Username, c.cfg.Password, c.cfg.Host)
	}

	if strings.HasSuffix(c.cfg.Host, ":465") {
		return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
	}

	err = smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
	return err
}
