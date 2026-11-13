// Package split implements the "split PDF" tool: by custom ranges or
// one file per page.
package split

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"pdfutils/internal/apperr"
	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the split tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "split" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("split: need exactly one PDF")
	}
	if err := ctx.Err(); err != nil {
		return tools.Result{}, apperr.FromContext(err)
	}
	in := req.Inputs[0]

	pageCount, err := pdf.PageCount(in)
	if err != nil {
		return tools.Result{}, err
	}

	mode := req.String("mode", "ranges")
	var groups []string
	switch mode {
	case "each":
		for i := 1; i <= pageCount; i++ {
			groups = append(groups, strconv.Itoa(i))
		}
	case "ranges":
		groups, err = ParseRanges(req.String("ranges", ""), pageCount)
		if err != nil {
			return tools.Result{}, err
		}
	default:
		return tools.Result{}, fmt.Errorf("split: unknown mode %q", mode)
	}

	res := tools.Result{Outputs: []string{}}
	var reserved []string
	for i, group := range groups {
		if err := ctx.Err(); err != nil {
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, apperr.FromContext(err)
		}
		f, err := tools.ReserveNamed(req, strconv.Itoa(i+1))
		if err != nil {
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, err
		}
		out := f.Name()
		_ = f.Close()
		reserved = append(reserved, out)

		if err := pdf.Collect(ctx, in, out, group); err != nil {
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, err
		}
		res.Outputs = append(res.Outputs, out)
	}
	return res, nil
}

// ParseRanges validates a ranges expression ("1-3,5,8-") against a
// page count and returns one selection string per output file.
func ParseRanges(ranges string, pageCount int) ([]string, error) {
	ranges = strings.TrimSpace(ranges)
	if ranges == "" {
		return nil, apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("split: no ranges given"))
	}
	var groups []string
	for _, g := range strings.Split(ranges, ",") {
		g = strings.TrimSpace(g)
		from, to := g, g
		if i := strings.IndexByte(g, '-'); i >= 0 {
			from, to = strings.TrimSpace(g[:i]), strings.TrimSpace(g[i+1:])
			if from == "" {
				return nil, apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("split: range %q must start at a page", g))
			}
			if to == "" {
				to = strconv.Itoa(pageCount)
			}
		}
		start, err := strconv.Atoi(from)
		if err != nil {
			return nil, apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("split: range %q: %v", g, err))
		}
		end, err := strconv.Atoi(to)
		if err != nil {
			return nil, apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("split: range %q: %v", g, err))
		}
		if start < 1 || end < start || end > pageCount {
			return nil, apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("split: range %q outside 1-%d", g, pageCount))
		}
		groups = append(groups, fmt.Sprintf("%d-%d", start, end))
	}
	return groups, nil
}
