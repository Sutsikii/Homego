package cli

import (
	"errors"
	"fmt"
	"strings"

	"homego/internal/config"
)

func runChannel(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: homego channel <add|list|remove> [url]")
	}

	path := config.Path()
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}

	switch args[0] {
	case "list":
		return listChannels(cfg)
	case "add":
		return addChannel(path, cfg, args[1:])
	case "remove":
		return removeChannel(path, cfg, args[1:])
	default:
		return fmt.Errorf("sous-commande inconnue %q (add|list|remove)", args[0])
	}
}

func listChannels(cfg config.Config) error {
	if len(cfg.DiscordWebhooks) == 0 {
		fmt.Println("aucun salon configure")
		return nil
	}
	for i, w := range cfg.DiscordWebhooks {
		fmt.Printf("%d. %s\n", i+1, w)
	}
	return nil
}

func addChannel(path string, cfg config.Config, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: homego channel add <url>")
	}
	url := args[0]
	if !strings.HasPrefix(url, "https://") {
		return fmt.Errorf("URL de webhook invalide: %q", url)
	}
	if !cfg.AddWebhook(url) {
		return errors.New("ce salon est deja configure")
	}
	if err := config.Save(path, cfg); err != nil {
		return err
	}
	fmt.Printf("salon ajoute (%d au total)\n", len(cfg.DiscordWebhooks))
	return nil
}

func removeChannel(path string, cfg config.Config, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: homego channel remove <url>")
	}
	if !cfg.RemoveWebhook(args[0]) {
		return errors.New("salon introuvable")
	}
	if err := config.Save(path, cfg); err != nil {
		return err
	}
	fmt.Printf("salon retire (%d restant)\n", len(cfg.DiscordWebhooks))
	return nil
}
