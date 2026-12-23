// Command deal-scout searches offers and keeps them waiting for approval.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jiarguello/deal-scout/internal/curation"
	"github.com/jiarguello/deal-scout/internal/deal"
	"github.com/jiarguello/deal-scout/internal/demo"
	"github.com/jiarguello/deal-scout/internal/postgres"
)

const usage = `Uso: deal-scout <comando>

  migrar                        cria ou atualiza as tabelas
  historico-demo                carrega preços inventados dos dias anteriores
  buscar                        busca ofertas uma vez e guarda os preços
  pendentes                     lista as ofertas que esperam sua decisão
  aprovar -link <url> <número>  aprova e mostra o texto para colar no canal
  recusar <número>              recusa
  publicada <número>            registra que você colou no canal

O endereço do banco vem da variável DATABASE_URL.`

var errUsage = errors.New(usage)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Getenv("DATABASE_URL"), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, databaseURL string, out io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	command, args := args[0], args[1:]

	// Read the arguments before touching the database.
	var id int64
	var link string
	switch command {
	case "migrar", "historico-demo", "buscar", "pendentes":
		if len(args) != 0 {
			return errUsage
		}
	case "aprovar", "recusar", "publicada":
		flags := flag.NewFlagSet(command, flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		if command == "aprovar" {
			flags.StringVar(&link, "link", "", "")
		}
		if flags.Parse(args) != nil || flags.NArg() != 1 {
			return errUsage
		}
		var err error
		if id, err = strconv.ParseInt(flags.Arg(0), 10, 64); err != nil || id <= 0 {
			return errUsage
		}
	default:
		return errUsage
	}
	if databaseURL == "" {
		return errors.New("defina DATABASE_URL")
	}

	store, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer store.Close()
	service := &curation.Service{
		Source: demo.Source{}, Store: store, Rules: deal.DefaultRules(), TTL: 6 * time.Hour, Now: time.Now,
	}

	switch command {
	case "migrar":
		applied, err := store.Migrate(ctx)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%d migração(ões) aplicada(s)\n", len(applied))
	case "historico-demo":
		return loadPast(ctx, store, out)
	case "buscar":
		return search(ctx, service, out)
	case "pendentes":
		return pending(ctx, service, out)
	case "aprovar":
		message, err := service.Approve(ctx, id, link)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Aprovada. Cole no canal:\n\n%s\n", message)
	case "recusar":
		if err := service.Reject(ctx, id); err != nil {
			return err
		}
		fmt.Fprintln(out, "Recusada.")
	case "publicada":
		if err := service.MarkPublished(ctx, id); err != nil {
			return err
		}
		fmt.Fprintln(out, "Registrada como publicada.")
	}
	return nil
}

func loadPast(ctx context.Context, store *postgres.Store, out io.Writer) error {
	offers, err := demo.Source{}.Past(time.Now())
	if err != nil {
		return err
	}
	for _, o := range offers {
		if err := store.AddPrice(ctx, o); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "%d preços inventados carregados\n", len(offers))
	return nil
}

func search(ctx context.Context, service *curation.Service, out io.Writer) error {
	results, err := service.Run(ctx)
	if err != nil {
		return err
	}
	failed := 0
	for _, r := range results {
		mark, reason := "-", r.Assessment.Reason
		switch {
		case r.Err != nil:
			failed++
			mark, reason = "!", r.Err.Error()
		case r.Assessment.Suggest:
			mark = "+"
		}
		fmt.Fprintf(out, "%s %s, %s: %s\n", mark, r.Offer.Title, deal.FormatBRL(r.Offer.EffectiveCents()), reason)
	}
	if failed > 0 {
		return fmt.Errorf("%d de %d ofertas falharam", failed, len(results))
	}
	return nil
}

func pending(ctx context.Context, service *curation.Service, out io.Writer) error {
	deals, err := service.Pending(ctx)
	if err != nil {
		return err
	}
	if len(deals) == 0 {
		fmt.Fprintln(out, "Nenhuma oferta esperando decisão.")
	}
	for _, d := range deals {
		fmt.Fprintf(out, "%d. %s, %s\n   %s\n   %s\n   vence às %s\n", d.ID, d.Title,
			deal.FormatBRL(d.EffectiveCents), d.Reason, d.URL, d.ExpiresAt.Local().Format("15:04 de 02/01"))
	}
	return nil
}
