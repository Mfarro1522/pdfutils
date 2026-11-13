// Package pdf adapts pdfcpu. It is the only package allowed to import
// it, so the rest of the code stays independent of the PDF engine.
//
// Every call passes an explicit stateless configuration: pdfcpu's
// default configuration reads and writes a config file in the user's
// config directory and panics when it cannot (read-only dir, corrupt
// file), and the app must keep working in that situation.
package pdf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"

	"pdfutils/internal/apperr"
)

// newConfig returns an isolated, stateless configuration: no user
// config on disk, no user fonts, no network access.
func newConfig() *model.Configuration {
	conf, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	if err != nil {
		// Unreachable for the stateless mode; fall back defensively.
		conf = model.NewStatelessConfiguration()
	}
	conf.Offline = true
	return conf
}

// recoverPanic converts an engine panic into an error: a corrupt PDF
// or an unexpected pdfcpu failure must never crash the app.
func recoverPanic(op string, errp *error) {
	if r := recover(); r != nil {
		*errp = fmt.Errorf("pdf: %s: engine panic: %v", op, r)
	}
}

func classifyErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return apperr.Wrap(apperr.Timeout, err)
	case errors.Is(err, context.Canceled):
		return apperr.Wrap(apperr.Cancelled, err)
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, fs.ErrPermission):
		return apperr.Wrap(apperr.NotFound, err)
	case errors.Is(err, pdfcpu.ErrEncrypted),
		errors.Is(err, pdfcpu.ErrWrongPassword),
		errors.Is(err, pdfcpu.ErrOwnerPasswordRequired):
		return apperr.Wrap(apperr.Encrypted, err)
	default:
		return apperr.Wrap(apperr.InvalidPDF, err)
	}
}

func classifyDecryptErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return apperr.Wrap(apperr.Timeout, err)
	case errors.Is(err, context.Canceled):
		return apperr.Wrap(apperr.Cancelled, err)
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, fs.ErrPermission):
		return apperr.Wrap(apperr.NotFound, err)
	case errors.Is(err, pdfcpu.ErrWrongPassword), errors.Is(err, pdfcpu.ErrOwnerPasswordRequired):
		return apperr.Wrap(apperr.WrongPassword, err)
	case errors.Is(err, pdfcpu.ErrNotEncrypted):
		return apperr.Wrap(apperr.NotEncrypted, err)
	case errors.Is(err, pdfcpu.ErrEncrypted):
		return apperr.Wrap(apperr.Encrypted, err)
	default:
		return apperr.Wrap(apperr.InvalidPDF, err)
	}
}

// PageCount returns the number of pages of the PDF at path. It passes
// an explicit configuration: PageCountFile would load pdfcpu's global
// config and can fail on an unusable XDG_CONFIG_HOME.
func PageCount(path string) (count int, err error) {
	defer recoverPanic("page count", &err)

	f, err := os.Open(path)
	if err != nil {
		return 0, classifyErr(fmt.Errorf("pdf: open %s: %w", path, err))
	}
	defer func() { _ = f.Close() }()

	n, err := api.PageCount(context.Background(), f, newConfig())
	if err != nil {
		return 0, classifyErr(fmt.Errorf("pdf: page count %s: %w", path, err))
	}
	return n, nil
}

// Validate reports whether path holds a well-formed PDF.
func Validate(path string) (err error) {
	defer recoverPanic("validate", &err)

	if err := api.ValidateFile(context.Background(), path, newConfig(), nil); err != nil {
		return classifyErr(fmt.Errorf("pdf: validate %s: %w", path, err))
	}
	return nil
}

// ValidSelection reports whether sel is a page selection (e.g.
// "1-3,5,even,l") within a document of pageCount pages. pdfcpu clamps
// out-of-range selections silently, so bounds are enforced here.
func ValidSelection(pageCount int, sel string) error {
	bad := func(tok string) error {
		return apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("pdf: selection %q: %q outside 1-%d", sel, tok, pageCount))
	}
	for _, tok := range strings.Split(sel, ",") {
		tok = strings.TrimSpace(tok)
		switch strings.ToLower(tok) {
		case "":
			return apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("pdf: selection %q: empty entry", sel))
		case "even", "odd", "l":
			continue
		}
		lo, hi, ok := strings.Cut(tok, "-")
		parse := func(s string) (int, bool) {
			if strings.EqualFold(s, "l") {
				return pageCount, true
			}
			n, err := strconv.Atoi(s)
			return n, err == nil
		}
		if !ok {
			n, valid := parse(tok)
			if !valid || n < 1 || n > pageCount {
				return bad(tok)
			}
			continue
		}
		from, to := lo, hi
		if lo == "" {
			from = "1"
		}
		if hi == "" {
			to = strconv.Itoa(pageCount)
		}
		n1, ok1 := parse(from)
		n2, ok2 := parse(to)
		if !ok1 || !ok2 || n1 < 1 || n2 < n1 || n2 > pageCount {
			return bad(tok)
		}
	}
	return nil
}

// selection splits a comma selection string into pdfcpu entries.
func selection(pages string) []string {
	if strings.TrimSpace(pages) == "" {
		return nil
	}
	parts := strings.Split(pages, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

// Merge concatenates the input PDFs into out.
func Merge(ctx context.Context, inputs []string, out string) (err error) {
	defer recoverPanic("merge", &err)
	if err := api.MergeCreateFile(ctx, inputs, out, false, newConfig()); err != nil {
		return classifyErr(fmt.Errorf("pdf: merge: %w", err))
	}
	return nil
}

// Collect builds a new PDF at out with the pages of in given by sel
// (a comma selection, honoring order and duplicates).
func Collect(ctx context.Context, in, out, sel string) (err error) {
	defer recoverPanic("collect", &err)
	if err := api.CollectFile(ctx, in, out, selection(sel), newConfig()); err != nil {
		return classifyErr(fmt.Errorf("pdf: collect: %w", err))
	}
	return nil
}

// Optimize rewrites in into out with pdfcpu's optimizer.
func Optimize(ctx context.Context, in, out string) (err error) {
	defer recoverPanic("optimize", &err)
	if err := api.OptimizeFile(ctx, in, out, newConfig(), nil); err != nil {
		return classifyErr(fmt.Errorf("pdf: optimize: %w", err))
	}
	return nil
}

// Rotate turns the selected pages (all when empty) by degrees.
func Rotate(ctx context.Context, in, out string, degrees int, pages string) (err error) {
	defer recoverPanic("rotate", &err)
	if err := api.RotateFile(ctx, in, out, degrees, selection(pages), newConfig()); err != nil {
		return classifyErr(fmt.Errorf("pdf: rotate: %w", err))
	}
	return nil
}

// ImportImages builds a PDF at out with one image per page (A4 pages,
// image fit to the page). It writes with its own handle because
// ImportImagesFile treats an existing outFile as a base PDF to append
// into, which collides with our empty reservation.
func ImportImages(ctx context.Context, images []string, w io.Writer) (err error) {
	defer recoverPanic("import images", &err)

	var files []*os.File
	defer func() {
		for _, f := range files {
			_ = f.Close()
		}
	}()
	readers := make([]io.Reader, 0, len(images))
	for _, p := range images {
		f, err := os.Open(p)
		if err != nil {
			return classifyErr(fmt.Errorf("pdf: open %s: %w", p, err))
		}
		files = append(files, f)
		readers = append(readers, f)
	}

	if err := api.ImportImages(ctx, nil, w, readers, pdfcpu.DefaultImportConfig(), newConfig()); err != nil {
		if ctx.Err() != nil {
			return apperr.FromContext(fmt.Errorf("pdf: import images: %w", ctx.Err()))
		}
		return apperr.Wrap(apperr.UnsupportedFile, fmt.Errorf("pdf: import images: %w", err))
	}
	return nil
}

// Encrypt writes an AES-encrypted copy of in at out.
func Encrypt(ctx context.Context, in, out, userPw, ownerPw string) (err error) {
	defer recoverPanic("encrypt", &err)
	conf := newConfig()
	conf.UserPW = userPw
	conf.OwnerPW = ownerPw
	conf.EncryptUsingAES = true
	conf.EncryptKeyLength = 256
	if err := api.EncryptFile(ctx, in, out, conf); err != nil {
		return classifyErr(fmt.Errorf("pdf: encrypt: %w", err))
	}
	return nil
}

// Decrypt writes a decrypted copy of in at out; pw must open it.
func Decrypt(ctx context.Context, in, out, pw string) (err error) {
	defer recoverPanic("decrypt", &err)
	conf := newConfig()
	conf.UserPW = pw
	if err := api.DecryptFile(ctx, in, out, conf); err != nil {
		return classifyDecryptErr(fmt.Errorf("pdf: decrypt: %w", err))
	}
	return nil
}

// AddTextStamp stamps text over the selected pages (all when empty)
// using a pdfcpu descriptor (e.g. "position:bc, points:12").
func AddTextStamp(ctx context.Context, in, out, text, desc, pages string) (err error) {
	defer recoverPanic("stamp", &err)
	conf := newConfig()
	wm, err := api.TextWatermark(ctx, text, desc, true, false, 0, conf)
	if err != nil {
		return classifyErr(fmt.Errorf("pdf: stamp: %w", err))
	}
	if err := api.AddWatermarksFile(ctx, in, out, selection(pages), wm, conf); err != nil {
		return classifyErr(fmt.Errorf("pdf: stamp: %w", err))
	}
	return nil
}

// standardProperties maps the UI keys to the standard Info dictionary
// field names; pdfcpu's properties API stores whatever key it gets, so
// lowercase keys would create non-standard /title fields.
var standardProperties = map[string]string{
	"title":    "Title",
	"author":   "Author",
	"subject":  "Subject",
	"keywords": "Keywords",
}

// InfoDict returns the document information dictionary of the PDF at
// path, decoded: standard names (Title, Author…) plus custom entries.
// api.Properties cannot be used here: its map is only filled when
// pdfcpu itself writes properties, so existing documents read empty.
func InfoDict(ctx context.Context, path string) (props map[string]string, err error) {
	defer recoverPanic("info dict", &err)

	pdfCtx, err := readValidated(ctx, path)
	if err != nil {
		return nil, err
	}
	props = map[string]string{}
	if pdfCtx.Info == nil {
		return props, nil
	}
	d, err := pdfCtx.DereferenceDict(*pdfCtx.Info)
	if err != nil {
		return nil, classifyErr(fmt.Errorf("pdf: info dict %s: %w", path, err))
	}
	for k, v := range d {
		if s := decodeInfoValue(v); s != "" {
			props[k] = s
		}
	}
	return props, nil
}

// SetProperties writes a copy of in at out with the given fields
// added to (or overwritten in) the information dictionary.
func SetProperties(ctx context.Context, in, out string, props map[string]string) (err error) {
	defer recoverPanic("set properties", &err)
	normalized := make(map[string]string, len(props))
	for k, v := range props {
		if std, ok := standardProperties[k]; ok {
			k = std
		}
		normalized[k] = v
	}
	if err := api.AddPropertiesFile(ctx, in, out, normalized, newConfig()); err != nil {
		return classifyErr(fmt.Errorf("pdf: set properties: %w", err))
	}
	return nil
}

// ClearProperties removes every information dictionary entry and the
// catalog XMP metadata of in, writing the scrubbed copy at out.
func ClearProperties(ctx context.Context, in, out string) (err error) {
	defer recoverPanic("clear properties", &err)

	pdfCtx, err := readValidated(ctx, in)
	if err != nil {
		return err
	}
	removed := false
	if pdfCtx.Info != nil {
		d, err := pdfCtx.DereferenceDict(*pdfCtx.Info)
		if err != nil {
			return classifyErr(fmt.Errorf("pdf: clear properties: %w", err))
		}
		for k := range d {
			delete(d, k)
			removed = true
		}
	}
	if root, err := pdfCtx.Catalog(); err == nil {
		if _, ok := root["Metadata"]; ok {
			delete(root, "Metadata")
			removed = true
		}
	}
	if !removed {
		return fmt.Errorf("pdf: clear properties: nothing to clear")
	}
	if err := api.WriteContextFile(ctx, pdfCtx, out); err != nil {
		return classifyErr(fmt.Errorf("pdf: clear properties: %w", err))
	}
	return nil
}

func readValidated(ctx context.Context, path string) (*model.Context, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, classifyErr(fmt.Errorf("pdf: open %s: %w", path, err))
	}
	defer func() { _ = f.Close() }()

	pdfCtx, err := api.ReadAndValidate(ctx, f, newConfig())
	if err != nil {
		return nil, classifyErr(fmt.Errorf("pdf: read %s: %w", path, err))
	}
	return pdfCtx, nil
}

// decodeInfoValue best-effort decodes an Info dict value into text.
func decodeInfoValue(v any) string {
	switch value := v.(type) {
	case types.StringLiteral:
		b, err := types.Unescape(string(value))
		if err != nil {
			return ""
		}
		return decodeTextBytes(b)
	case types.HexLiteral:
		b, err := value.Bytes()
		if err != nil {
			return ""
		}
		return decodeTextBytes(b)
	default:
		return ""
	}
}

// ISO 32000-1:2008 Table D.2, PDFDocEncoding entries outside straight Latin-1.
var pdfDocEncoding = map[byte]rune{
	0x18: 0x02d8,
	0x19: 0x02c7,
	0x1a: 0x02c6,
	0x1b: 0x02d9,
	0x1c: 0x02dd,
	0x1d: 0x02db,
	0x1e: 0x02da,
	0x1f: 0x02dc,
	0x80: 0x2022,
	0x81: 0x2020,
	0x82: 0x2021,
	0x83: 0x2026,
	0x84: 0x2014,
	0x85: 0x2013,
	0x86: 0x0192,
	0x87: 0x2044,
	0x88: 0x2039,
	0x89: 0x203a,
	0x8a: 0x2212,
	0x8b: 0x2030,
	0x8c: 0x201e,
	0x8d: 0x201c,
	0x8e: 0x201d,
	0x8f: 0x2018,
	0x90: 0x2019,
	0x91: 0x201a,
	0x92: 0x2122,
	0x93: 0xfb01,
	0x94: 0xfb02,
	0x95: 0x0141,
	0x96: 0x0152,
	0x97: 0x0160,
	0x98: 0x0178,
	0x99: 0x017d,
	0x9a: 0x0131,
	0x9b: 0x0142,
	0x9c: 0x0153,
	0x9d: 0x0161,
	0x9e: 0x017e,
	0xa0: 0x20ac,
}

func pdfDocEncodingRune(b byte) rune {
	if r, ok := pdfDocEncoding[b]; ok {
		return r
	}
	if b == 0x09 || b == 0x0a || b == 0x0d || (b >= 0x20 && b <= 0x7e) || (b >= 0xa1 && b != 0xad) {
		return rune(b)
	}
	return unicode.ReplacementChar
}

func decodeTextBytes(b []byte) string {
	// UTF-16BE with BOM, handling surrogate pairs via unicode/utf16.
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		u16 := make([]uint16, 0, (len(b)-2)/2)
		for i := 2; i+1 < len(b); i += 2 {
			u16 = append(u16, uint16(b[i])<<8|uint16(b[i+1]))
		}
		s := string(utf16.Decode(u16))
		if (len(b)-2)%2 != 0 {
			s += string(unicode.ReplacementChar)
		}
		return s
	}
	// UTF-8 with BOM (PDF 2.0).
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return strings.ToValidUTF8(string(b[3:]), string(unicode.ReplacementChar))
	}
	// PDFDocEncoding (ISO 32000-1 Table D.2).
	runes := make([]rune, len(b))
	for i, c := range b {
		runes[i] = pdfDocEncodingRune(c)
	}
	return string(runes)
}
