package bake

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image/color"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/trogonengine/assets"
	"github.com/trogonengine/assets/pak"
	contract "github.com/trogonengine/core/contracts/assets"
)

// writePak bakes cfg's root into a pak and returns its bytes.
func writePak(t *testing.T, cfg Config) []byte {
	t.Helper()
	if cfg.Importers == nil {
		cfg.Importers = packImporters(nil)
	}
	cfg.Log = quiet
	b, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	var buf bytes.Buffer
	if err := b.WritePak(t.Context(), &buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// TestPakMatchesExport: the pak holds exactly the exported assets, a
// PakSource serves the bytes the dev bake serves, and two clean bakes in
// unrelated directories give the same pak hash (M6.11).
func TestPakMatchesExport(t *testing.T) {
	src := t.TempDir()
	writePackTree(t, src)
	var hashes [2]string
	var paks [2][]byte
	for i, root := range []string{filepath.Join(t.TempDir(), "one"), filepath.Join(t.TempDir(), "x", "two")} {
		copyTree(t, src, root)
		paks[i] = writePak(t, Config{Root: root, CacheDir: filepath.Join(t.TempDir(), "cache")})
		hashes[i] = sum(paks[i])
	}
	if hashes[0] != hashes[1] {
		t.Fatalf("two clean bakes give paks %s and %s", hashes[0], hashes[1])
	}
	dir := t.TempDir()
	export := exportPack(t, Config{Root: src}, dir)
	s, err := assets.OpenPakBytes(paks[0], contract.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	if s.Pak().Len() != len(export) {
		t.Errorf("pak has %d entries, export %d files", s.Pak().Len(), len(export))
	}
	for name, data := range export {
		g, err := contract.ParseGUID(strings.TrimSuffix(name, ".g3b"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.Open(t.Context(), g)
		if err != nil || !bytes.Equal(got, data) {
			t.Errorf("%s: pak entry differs from the export (%v)", name, err)
		}
	}
	// The same pak through a sidecar file.
	p := filepath.Join(t.TempDir(), "game.pak")
	if err := os.WriteFile(p, paks[0], 0o644); err != nil {
		t.Fatal(err)
	}
	fs, err := assets.OpenPakFile(p, contract.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	defer fs.Close()
	if err := fs.Pak().Verify(); err != nil {
		t.Error(err)
	}
}

// TestRacingWritersOneKey: eight bakers with their own state share one
// cache and bake the same source, so they race on one bake key: on its
// manifest and on its objects. Every one succeeds, and the cache they
// leave serves a pak identical to a clean bake.
func TestRacingWritersOneKey(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"t.png": string(pngBytes(t, 64, 64, func(x, y int) color.NRGBA { return color.NRGBA{uint8(x * 4), uint8(y * 4), 9, 255} })),
	})
	openBaker(t, root) // the .meta, once
	clean := writePak(t, Config{Root: root, CacheDir: t.TempDir(), Importers: DefaultImporters()})
	cache := t.TempDir()
	for round := range 5 {
		var wg sync.WaitGroup
		errs := make([]error, 8)
		for i := range errs {
			wg.Go(func() {
				b, err := Open(Config{Root: root, CacheDir: cache, Log: quiet})
				if err != nil {
					errs[i] = err
					return
				}
				defer b.Close()
				_, errs[i] = b.Bake(t.Context(), "t.png")
			})
		}
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Fatalf("round %d writer %d: %v", round, i, err)
			}
		}
		if got := writePak(t, Config{Root: root, CacheDir: cache, Importers: DefaultImporters()}); !bytes.Equal(got, clean) {
			t.Fatalf("round %d: the raced cache gives another pak", round)
		}
		// Clear the cache so the next round races on writes again.
		if err := os.RemoveAll(cache); err != nil {
			t.Fatal(err)
		}
	}
}

// bumped is an importer at another version, so each round of the killed
// writer misses the cache and writes every manifest and object again.
type bumped struct {
	Importer
	v int
}

func (b bumped) Version() int { return b.v }

// TestKilledWriterChild is the child of TestKilledWriter: it bakes the
// tree in BAKE_KILL_ROOT into the cache in BAKE_KILL_CACHE over and over,
// deleting the objects first, until it is killed.
func TestKilledWriterChild(t *testing.T) {
	root, cache := os.Getenv("BAKE_KILL_ROOT"), os.Getenv("BAKE_KILL_CACHE")
	if root == "" {
		t.Skip("child of TestKilledWriter")
	}
	for i := 1; ; i++ {
		objs, _ := filepath.Glob(filepath.Join(cache, "objects", "*", "*.g3b"))
		for _, o := range objs {
			_ = os.Remove(o)
		}
		imps := packImporters(func(imp Importer) Importer { return bumped{imp, 1000 + i} })
		b, err := Open(Config{Root: root, CacheDir: cache, Importers: imps, Log: quiet})
		if err != nil {
			t.Fatal(err)
		}
		if err := b.BakeAll(context.Background()); err != nil {
			t.Fatal(err)
		}
		_ = b.Close()
		fmt.Println("round", i)
	}
}

// TestKilledWriter: a writer process killed with SIGKILL at random points
// while it writes the cache leaves torn temporaries and missing objects;
// the next bake from that cache still writes the clean pak (M6.11).
func TestKilledWriter(t *testing.T) {
	if testing.Short() {
		t.Skip("starts child processes")
	}
	src := t.TempDir()
	writePackTree(t, src)
	clean := writePak(t, Config{Root: src, CacheDir: t.TempDir()})
	cache := t.TempDir()
	rng := rand.New(rand.NewPCG(1, 2))
	for kill := range 12 {
		cmd := exec.Command(os.Args[0], "-test.run=^TestKilledWriterChild$", "-test.v")
		cmd.Env = append(os.Environ(), "BAKE_KILL_ROOT="+src, "BAKE_KILL_CACHE="+cache)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Duration(20+rng.IntN(200)) * time.Millisecond)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if strings.Contains(out.String(), "FAIL") {
			t.Fatalf("child failed before the kill:\n%s", out.String())
		}
		got := writePak(t, Config{Root: src, CacheDir: cache})
		if !bytes.Equal(got, clean) {
			t.Fatalf("kill %d (%d rounds done): the pak differs from a clean bake", kill, strings.Count(out.String(), "round "))
		}
		t.Logf("kill %d after %d whole rounds", kill, strings.Count(out.String(), "round "))
	}
}

// TestCorruptPakEntry: a damaged entry in a written pak fails its own
// read with its GUID named; the other entries still load.
func TestCorruptPakEntry(t *testing.T) {
	src := t.TempDir()
	writePackTree(t, src)
	b := writePak(t, Config{Root: src})
	p, err := pak.OpenBytes(b, pak.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	gs := p.GUIDs()
	victim := gs[len(gs)/2]
	// Find the victim's offset by searching for its bytes.
	data, _ := p.Read(victim)
	at := bytes.Index(b, data)
	if at < 0 || len(data) == 0 {
		t.Fatal("victim not found")
	}
	b[at+len(data)/2] ^= 0x55
	p, err = pak.OpenBytes(b, pak.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Read(victim); err == nil || !strings.Contains(err.Error(), victim.String()) {
		t.Errorf("damaged entry: %v", err)
	}
	for _, g := range gs {
		if g == victim {
			continue
		}
		if _, err := p.Read(g); err != nil {
			t.Errorf("%s: %v", g, err)
		}
	}
}

// TestRebakeOneTexture: after one texture of a project of 96 changes,
// re-baking and re-writing the pak takes at most 10 s (M6.1 proposal),
// and imports only that texture.
func TestRebakeOneTexture(t *testing.T) {
	if testing.Short() {
		t.Skip("bakes 96 textures")
	}
	root := t.TempDir()
	files := map[string]string{}
	for i := range 96 {
		files[fmt.Sprintf("tex/t%02d.png", i)] = string(pngBytes(t, 256, 256, func(x, y int) color.NRGBA {
			return color.NRGBA{uint8(x + i), uint8(y * i), uint8(x ^ y), 255}
		}))
		files[fmt.Sprintf("mat/m%02d.material", i)] = fmt.Sprintf(`{"schema_version": 1, "roughness": 0.%02d}`, i)
	}
	writeFiles(t, root, files)
	rec := &recorder{}
	imps := packImporters(func(imp Importer) Importer { return recording{imp, rec} })
	b, err := Open(Config{Root: root, Importers: imps, Log: quiet})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	start := time.Now()
	var buf bytes.Buffer
	if err := b.WritePak(t.Context(), &buf); err != nil {
		t.Fatal(err)
	}
	full := time.Since(start)
	rec.take()
	writeFiles(t, root, map[string]string{"tex/t42.png": string(pngBytes(t, 256, 256, func(x, y int) color.NRGBA { return color.NRGBA{1, 2, 3, 255} }))})
	start = time.Now()
	if _, err := b.Changed(t.Context(), []string{"tex/t42.png"}); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := b.WritePak(t.Context(), &buf); err != nil {
		t.Fatal(err)
	}
	again := time.Since(start)
	if got := rec.take(); len(got) != 1 || got[0] != "tex/t42.png" {
		t.Errorf("re-bake imported %q", got)
	}
	t.Logf("full bake and pak %v; one texture changed, re-bake and pak %v (%d bytes)", full, again, buf.Len())
	if again > 10*time.Second {
		t.Errorf("re-bake took %v, over 10 s", again)
	}
}
