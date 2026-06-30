package alert

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const discordHTTPTimeout = 10 * time.Second

type DiscordNotifier struct {
	webhooks []string
	client   *http.Client
}

func NewDiscordNotifier(webhooks []string) *DiscordNotifier {
	return &DiscordNotifier{
		webhooks: webhooks,
		client:   &http.Client{Timeout: discordHTTPTimeout},
	}
}

type discordPayload struct {
	Content string `json:"content"`
}

func (n *DiscordNotifier) Notify(ctx context.Context, breaches []Breach) error {
	if len(breaches) == 0 {
		return nil
	}

	var sb strings.Builder
	sb.WriteString("🚨 **Alerte ressources**, seuil(s) depasse(s) :\n")
	for _, b := range breaches {
		sb.WriteString("• " + b.String() + "\n")
	}

	body, err := json.Marshal(discordPayload{Content: sb.String()})
	if err != nil {
		return fmt.Errorf("encodage payload Discord: %w", err)
	}

	var errs []error
	for _, url := range n.webhooks {
		if err := n.post(ctx, url, body); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (n *DiscordNotifier) post(ctx context.Context, url string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creation requete Discord: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("envoi message Discord: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook Discord a renvoye le statut %d", resp.StatusCode)
	}
	return nil
}
