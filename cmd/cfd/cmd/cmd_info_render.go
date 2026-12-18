package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fernandezvara/certsfor/pkg/certinfo"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

const certInfoTimeFormat = "02/01/2006 15:04"

// showCertInfo prints the certificates information as a table
func showCertInfo(c certinfo.CertInfo, markdown, csv bool) {

	t := table.NewWriter()

	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.Style().Format.Header = text.FormatTitle
	t.AppendHeader(table.Row{"Common Name", "Distinguished Name", "Not Before", "Expires", "SANs", "CA?"})

	now := time.Now()
	for _, cert := range c.Summaries() {

		var expires string
		if cert.Expired(now) {
			expires = fmt.Sprintf("Expired (%s)", cert.NotAfter.Format(certInfoTimeFormat))
		} else {
			expires = fmt.Sprintf("%d days (%s)", cert.DaysLeft(now), cert.NotAfter.Format(certInfoTimeFormat))
		}

		t.AppendRow(table.Row{
			cert.CommonName,
			cert.Subject,
			cert.NotBefore.In(time.UTC).Format(certInfoTimeFormat),
			expires,
			strings.Join(append(append([]string{}, cert.DNSNames...), cert.IPAddresses...), "\n"),
			cert.IsCA,
		})
	}

	switch {
	case markdown:
		t.RenderMarkdown()
	case csv:
		t.RenderCSV()
	default:
		t.Render()
	}

	if err := c.VerifyError(); err != nil && !markdown && !csv {
		fmt.Fprintf(os.Stderr, "\nWARNING: certificate verification failed: %v\n", err)
	}
}
