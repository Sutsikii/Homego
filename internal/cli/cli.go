package cli

import (
	"fmt"
)

const usage = `homego, surveillance des ressources systeme avec alertes Discord

Usage :
  homego                       Collecte les metriques et alerte si un seuil est depasse
  homego channel add <url>     Ajoute un salon Discord (webhook)
  homego channel list          Liste les salons configures
  homego channel remove <url>  Retire un salon
  homego help                  Affiche cette aide
`

func Execute(args []string) error {
	if len(args) == 0 {
		return runMonitor()
	}

	switch args[0] {
	case "channel":
		return runChannel(args[1:])
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("commande inconnue %q (voir 'homego help')", args[0])
	}
}
