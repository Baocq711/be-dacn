package mailer

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"

	"gopkg.in/gomail.v2"
)

//go:embed templates/*.html
var templateFS embed.FS

var (
	ErrSmtpHostRequired = errors.New("smtp host is required")
	ErrSmtpFromRequired = errors.New("smtp from is required")
	ErrInvalidSmtpPort  = errors.New("smtp port must be between 1 and 65535")
)

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type Mailer struct {
	dialer    *gomail.Dialer
	from      string
	templates map[string]*template.Template
}

func New(cfg Config) (*Mailer, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	dialer := gomail.NewDialer(cfg.Host, cfg.Port, cfg.Username, cfg.Password)

	templates := make(map[string]*template.Template)
	templateFiles := []string{"otp", "welcome", "generic"}

	for _, name := range templateFiles {
		tmpl, err := template.ParseFS(templateFS, "templates/"+name+".html")
		if err != nil {
			return nil, fmt.Errorf("load template %s: %w", name, err)
		}
		templates[name] = tmpl
	}

	return &Mailer{
		dialer:    dialer,
		from:      cfg.From,
		templates: templates,
	}, nil
}

func (cfg Config) validate() error {
	var errs []error

	if cfg.Host == "" {
		errs = append(errs, ErrSmtpHostRequired)
	}
	if cfg.From == "" {
		errs = append(errs, ErrSmtpFromRequired)
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		errs = append(errs, ErrInvalidSmtpPort)
	}

	return errors.Join(errs...)
}

type SendOptions struct {
	To           string
	Subject      string
	TemplateName string
	Data         any
	IsHtml       bool
	PlainBody    string
}

func (m *Mailer) Send(opts SendOptions) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.from)
	msg.SetHeader("To", opts.To)
	msg.SetHeader("Subject", opts.Subject)

	var body string

	if opts.TemplateName != "" {
		tmpl, exists := m.templates[opts.TemplateName]
		if !exists {
			body = opts.PlainBody
		} else {
			var buf bytes.Buffer
			if err := tmpl.Execute(&buf, opts.Data); err != nil {
				return fmt.Errorf("execute template %s: %w", opts.TemplateName, err)
			}
			body = buf.String()
		}
		msg.SetBody("text/html", body)
	} else if opts.IsHtml {
		msg.SetBody("text/html", opts.PlainBody)
	} else {
		msg.SetBody("text/plain", opts.PlainBody)
	}

	return m.dialer.DialAndSend(msg)
}

func (m *Mailer) SendWithTemplate(to, subject, templateName string, data any) error {
	return m.Send(SendOptions{
		To:           to,
		Subject:      subject,
		TemplateName: templateName,
		Data:         data,
	})
}

func (m *Mailer) SendPlain(to, subject, body string) error {
	return m.Send(SendOptions{
		To:        to,
		Subject:   subject,
		PlainBody: body,
		IsHtml:    false,
	})
}

func (m *Mailer) SendHtml(to, subject, body string) error {
	return m.Send(SendOptions{
		To:        to,
		Subject:   subject,
		PlainBody: body,
		IsHtml:    true,
	})
}
