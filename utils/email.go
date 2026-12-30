package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html"
	"mime"
	"net"
	"net/smtp"
	"os"
	"strings"
)

type Email struct {
	Host        string
	Port        string
	Username    string
	Password    string
	From        string
	BaseUrl     string
	FrontendUrl string
}

const verifyUrlTemplate string = "%s/verify?token=%s"

func GenerateVerificationToken() (rawToken string, tokenHash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("Generate random token: %w", err)
	}
	rawToken = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(rawToken))
	tokenHash = hex.EncodeToString(sum[:])

	return rawToken, tokenHash, nil
}

func HashVerificationToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

func NewMailerFromEnv() *Email {
	return &Email{
		Host:        os.Getenv("SMTP_HOST"),
		Port:        os.Getenv("SMTP_PORT"),
		Username:    os.Getenv("SMTP_USER"),
		Password:    os.Getenv("SMTP_PASS"),
		From:        os.Getenv("SMTP_FROM"),
		BaseUrl:     strings.TrimRight(os.Getenv("APP_BASE_URL"), "/"),
		FrontendUrl: strings.TrimRight(os.Getenv("FRONTEND_URL"), "/"),
	}
}

func (email *Email) Send(toEmail, subject, plainBody string) error {
	return email.SendMultipart(toEmail, subject, plainBody, "")
}

func (email *Email) SendMultipart(toEmail, subject, plainBody, htmlBody string) error {
	encodedSubject := mime.QEncoding.Encode("UTF-8", subject)

	var msg string
	if htmlBody == "" {
		msg = strings.Join([]string{
			"From: " + email.From,
			"To: " + toEmail,
			"Subject: " + encodedSubject,
			"MIME-Version: 1.0",
			`Content-Type: text/plain; charset="UTF-8"`,
			"",
			plainBody,
		}, "\r\n")
	} else {
		boundary := "houshold-boundary-2026"
		msg = strings.Join([]string{
			"From: " + email.From,
			"To: " + toEmail,
			"Subject: " + encodedSubject,
			"MIME-Version: 1.0",
			fmt.Sprintf(`Content-Type: multipart/alternative; boundary="%s"`, boundary),
			"",
			"--" + boundary,
			`Content-Type: text/plain; charset="UTF-8"`,
			"",
			plainBody,
			"",
			"--" + boundary,
			`Content-Type: text/html; charset="UTF-8"`,
			"",
			htmlBody,
			"",
			"--" + boundary + "--",
		}, "\r\n")
	}

	addr := net.JoinHostPort(email.Host, email.Port)

	var auth smtp.Auth
	if email.Username != "" {
		auth = smtp.PlainAuth("", email.Username, email.Password, email.Host)
	}

	if err := smtp.SendMail(addr, auth, email.From, []string{toEmail}, []byte(msg)); err != nil {
		return fmt.Errorf("send email to %s: %w", toEmail, err)
	}

	return nil
}

func (email *Email) SendVerificationEmail(toEmail, firstName, lastName, rawToken string) error {
	frontendBase := email.FrontendUrl
	if frontendBase == "" {
		frontendBase = email.BaseUrl
	}
	verifyURL := fmt.Sprintf(verifyUrlTemplate, frontendBase, rawToken)
	subject := "Fiók megerősítése"

	plainBody := fmt.Sprintf(
		"Szia %s %s!\r\n\r\n"+
			"Kérlek, erősítsd meg a regisztrációdat az alábbi linkre kattintva (24 óráig érvényes):\r\n%s\r\n\r\n"+
			"Ha nem te regisztráltál, nyugodtan hagyd figyelmen kívül ezt az emailt.\r\n",
		lastName,
		firstName,
		verifyURL,
	)

	safeName := html.EscapeString(strings.TrimSpace(lastName + " " + firstName))
	safeURL := html.EscapeString(verifyURL)

	content := fmt.Sprintf(`
		<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#1f2937;">Szia <strong>%s</strong>!</p>
		<p style="margin:0 0 24px;font-size:15px;line-height:1.6;color:#4b5563;">
			Köszi a regisztrációt! A fiókod aktiválásához kattints az alábbi gombra. A link <strong>24 óráig</strong> érvényes.
		</p>
		<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 24px;">
			<tr>
				<td align="center" bgcolor="#2563eb" style="border-radius:8px;">
					<a href="%s" style="display:inline-block;padding:12px 24px;font-size:15px;font-weight:600;color:#ffffff;text-decoration:none;border-radius:8px;">
						Fiók megerősítése
					</a>
				</td>
			</tr>
		</table>
		<p style="margin:0;font-size:13px;line-height:1.5;color:#6b7280;">
			Ha a gomb nem működik, másold be ezt a linket a böngésződbe:<br>
			<a href="%s" style="color:#2563eb;word-break:break-all;">%s</a>
		</p>
		<p style="margin:16px 0 0;font-size:13px;line-height:1.5;color:#9ca3af;">
			Ha nem te kérted ezt a regisztrációt, nyugodtan hagyd figyelmen kívül ezt az emailt.
		</p>`, safeName, safeURL, safeURL, safeURL)

	htmlBody := wrapEmailLayout("Fiók megerősítése", "Aktiváld a regisztrációdat", "#2563eb", content)

	if err := email.SendMultipart(toEmail, subject, plainBody, htmlBody); err != nil {
		return fmt.Errorf("Send verification email: %w", err)
	}

	return nil
}

func (email *Email) SendPickupReminderEmail(toEmail, firstName, lastName, dateStr string, trashLabels []string) error {
	subject := fmt.Sprintf("Hulladékszállítás emlékeztető – %s", dateStr)

	plainBody := fmt.Sprintf(
		"Szia %s %s!\r\n\r\n"+
			"Ne felejtsd el kihelyezni a kukát! Holnap (%s) az alábbi hulladékszállítás esedékes:\r\n- %s\r\n",
		lastName,
		firstName,
		dateStr,
		strings.Join(trashLabels, "\r\n- "),
	)

	safeName := html.EscapeString(strings.TrimSpace(lastName + " " + firstName))
	safeDate := html.EscapeString(dateStr)

	badges := make([]string, 0, len(trashLabels))
	for _, label := range trashLabels {
		bg, fg := trashBadgeColors(label)
		badges = append(badges, fmt.Sprintf(
			`<span style="display:inline-block;margin:0 8px 8px 0;padding:8px 14px;border-radius:999px;background-color:%s;color:%s;font-size:14px;font-weight:600;">%s</span>`,
			bg, fg, html.EscapeString(label),
		))
	}

	content := fmt.Sprintf(`
		<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#1f2937;">Szia <strong>%s</strong>!</p>
		<p style="margin:0 0 20px;font-size:15px;line-height:1.6;color:#4b5563;">
			Holnap (<strong>%s</strong>) az alábbi hulladékszállítás esedékes — ne felejtsd el időben kihelyezni a kukákat:
		</p>
		<div style="margin:0 0 24px;padding:16px;border-radius:10px;background-color:#f9fafb;border:1px solid #e5e7eb;">
			%s
		</div>
		<p style="margin:0;font-size:13px;line-height:1.5;color:#6b7280;">
			Ezt az emlékeztetőt a beállított feliratkozásaid alapján küldtük el.
		</p>`, safeName, safeDate, strings.Join(badges, ""))

	htmlBody := wrapEmailLayout("Hulladékszállítás emlékeztető", "Holnapi elszállítás: "+safeDate, "#059669", content)

	if err := email.SendMultipart(toEmail, subject, plainBody, htmlBody); err != nil {
		return fmt.Errorf("Send pickup reminder email: %w", err)
	}

	return nil
}

func trashBadgeColors(label string) (bg, fg string) {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "vegyes":
		return "#e5e7eb", "#1f2937"
	case "szelektív", "szelektiv":
		return "#dbeafe", "#1e40af"
	case "zöld", "zold":
		return "#d1fae5", "#065f46"
	default:
		return "#fef3c7", "#92400e"
	}
}

func wrapEmailLayout(title, subtitle, accentColor, content string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="hu">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>%s</title>
</head>
<body style="margin:0;padding:0;background-color:#f3f4f6;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;">
	<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="background-color:#f3f4f6;padding:32px 16px;">
		<tr>
			<td align="center">
				<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="max-width:560px;background-color:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 12px rgba(0,0,0,0.06);">
					<tr>
						<td style="background-color:%s;padding:24px 32px;">
							<h1 style="margin:0;font-size:20px;font-weight:700;color:#ffffff;">%s</h1>
							<p style="margin:6px 0 0;font-size:14px;color:rgba(255,255,255,0.9);">%s</p>
						</td>
					</tr>
					<tr>
						<td style="padding:28px 32px;">
							%s
						</td>
					</tr>
					<tr>
						<td style="padding:16px 32px;background-color:#f9fafb;border-top:1px solid #e5e7eb;text-align:center;">
							<p style="margin:0;font-size:12px;color:#9ca3af;">Automatikus értesítés – ne válaszolj erre az emailre.</p>
						</td>
					</tr>
				</table>
			</td>
		</tr>
	</table>
</body>
</html>`, html.EscapeString(title), accentColor, html.EscapeString(title), html.EscapeString(subtitle), content)
}
