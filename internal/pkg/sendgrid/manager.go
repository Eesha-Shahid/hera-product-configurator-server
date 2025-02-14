package sendgrid

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"text/template"

	"github.com/Southclaws/fault"
)

type Manager interface {
	SendSavedConfiguration(ctx context.Context, param *SendParam) error
	SendContactDetails(ctx context.Context, param *SendParam) error
}

type manager struct {
	accessor Accessor
}

func (m *manager) SendSavedConfiguration(ctx context.Context, param *SendParam) error {
	filePath := getTemplateFilePath("configuration-saved.html")
	tmpl, err := template.ParseFiles(filePath)
	if err != nil {
		return fault.Wrap(err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, param.Data); err != nil {
		return fault.Wrap(err)
	}

	param.htmlContent = buf.String()

	return m.accessor.SendEmail(ctx, param)
}

func (m *manager) SendContactDetails(ctx context.Context, param *SendParam) error {
	filePath := getTemplateFilePath("contact.html")
	tmpl, err := template.ParseFiles(filePath)
	if err != nil {
		return fault.Wrap(err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, param.Data); err != nil {
		return fault.Wrap(err)
	}

	param.htmlContent = buf.String()

	return m.accessor.SendEmail(ctx, param)
}

func getTemplateFilePath(fileName string) string {
	cwd, _ := os.Getwd()
	return filepath.Join(
		cwd,
		"internal",
		"pkg",
		"sendgrid",
		"templates",
		fileName,
	)
}

func NewManager(accessor Accessor) *manager {
	return &manager{
		accessor: accessor,
	}
}
