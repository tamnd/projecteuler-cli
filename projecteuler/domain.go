package projecteuler

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the Project Euler driver. It carries no state; the per-run client
// is built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme and identity for the standalone binary and multi-domain host.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "projecteuler",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "euler",
			Short:  "Browse Project Euler problems from the terminal.",
			Long: `euler browses mathematical programming problems from projecteuler.net.
Fetch problem statements, list recent problems, and search by keyword.
No account or API key required.

Quick start:
  euler list
  euler problem 1
  euler search "prime"
  euler list --page 1 -n 50`,
			Site: Host,
			Repo: "https://github.com/tamnd/projecteuler-cli",
		},
	}
}

// Register installs the client factory and operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "list",
		Group:   "problems",
		Summary: "List problems (recent or by page)",
		Args:    []kit.Arg{},
	}, listOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "problem",
		Group:   "problems",
		Single:  true,
		Summary: "Fetch a problem statement by ID",
		Args:    []kit.Arg{{Name: "id", Help: "problem number"}},
	}, problemOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "problems",
		Summary: "Search problem titles by keyword",
		Args:    []kit.Arg{{Name: "query", Help: "search terms"}},
	}, searchOp)
}

// newClient builds a Client from the kit Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type listInput struct {
	Limit    int     `kit:"flag,inherit" help:"max problems" default:"20"`
	Page     int     `kit:"flag"         help:"archives page number (1=problems 1-100)" default:"0"`
	Client   *Client `kit:"inject"`
}

type problemInput struct {
	ID     string  `kit:"arg"  help:"problem number"`
	Client *Client `kit:"inject"`
}

type searchInput struct {
	Query    string  `kit:"arg"          help:"search query"`
	Limit    int     `kit:"flag,inherit" help:"max results" default:"20"`
	MaxPages int     `kit:"flag,name=max-pages" help:"max archive pages to search" default:"10"`
	Client   *Client `kit:"inject"`
}

// --- handlers ---

func listOp(ctx context.Context, in listInput, emit func(*Problem) error) error {
	var probs []Problem
	var err error
	if in.Page > 0 {
		probs, err = in.Client.ListPage(ctx, in.Page)
	} else {
		probs, err = in.Client.ListRecent(ctx)
	}
	if err != nil {
		return mapErr(err)
	}
	for i := range probs {
		if in.Limit > 0 && i >= in.Limit {
			break
		}
		if err := emit(&probs[i]); err != nil {
			return err
		}
	}
	return nil
}

func problemOp(ctx context.Context, in problemInput, emit func(*ProblemDetail) error) error {
	id, err := parseID(in.ID)
	if err != nil {
		return errs.Usage("euler problem: %v", err)
	}
	detail, err := in.Client.GetProblem(ctx, id)
	if err != nil {
		return mapErr(err)
	}
	return emit(detail)
}

func searchOp(ctx context.Context, in searchInput, emit func(*Problem) error) error {
	if strings.TrimSpace(in.Query) == "" {
		return errs.Usage("euler search: query is required")
	}
	maxPages := in.MaxPages
	if maxPages <= 0 {
		maxPages = 10
	}
	probs, err := in.Client.Search(ctx, in.Query, in.Limit, maxPages)
	if err != nil {
		return mapErr(err)
	}
	for i := range probs {
		if err := emit(&probs[i]); err != nil {
			return err
		}
	}
	return nil
}

// parseID converts a string problem ID to an int.
func parseID(s string) (int, error) {
	s = strings.TrimSpace(s)
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, errs.Usage("problem id must be a positive integer, got %q", s)
	}
	return n, nil
}

// mapErr converts library errors to kit error kinds with the right exit code.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrNotFound) {
		return errs.NotFound("%s", err.Error())
	}
	if errors.Is(err, ErrBlocked) {
		return errs.RateLimited("%s", err.Error())
	}
	return err
}
