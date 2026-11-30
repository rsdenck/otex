package zabbix

import (
	"fmt"
	"io/ioutil"
	"os/exec"
	"path/filepath"

	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
)

type Sender struct {
	Server string
	Host   string
}

func NewSender(server string, host string) *Sender {
	return &Sender{Server: server, Host: host}
}

// Send writes a temporary file in Zabbix Sender format and calls zabbix_sender
func (s *Sender) Send(batch goglobal.MetricsBatch) error {
	// Build lines: host key value
	tmp, err := ioutil.TempFile("", "otex-gglobal-*.txt")
	if err != nil {
		return err
	}
	defer tmp.Close()

	for _, m := range batch.Metrics {
		line := fmt.Sprintf("%s %s %s\n", batch.Host, m.Key, m.Value)
		if _, err := tmp.Write([]byte(line)); err != nil {
			return err
		}
	}
	// Ensure content is flushed
	tmp.Sync()

	// Call zabbix_sender. If not available, report gracefully.
	cmd := exec.Command("zabbix_sender", "-z", s.Server, "-i", tmp.Name())
	out, err := cmd.CombinedOutput()
	if err != nil {
		// tolerate missing binary but surface the message
		return fmt.Errorf("zabbix_sender failed: %v; output: %s", err, string(out))
	}
	// Clean up file after sending
	// ignore cleanup errors
	_, _ = filepath.Abs(tmp.Name())
	return nil
}
