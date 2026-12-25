// SPDX-License-Identifier: AGPL-3.0-or-later

// Package fixture loads corpus replays for tests: the v1.38.2 samples and
// the replays of later game versions.
package fixture

import (
	"bufio"
	"os"
	"testing"

	"github.com/an0nfunc/forts-replay/container"
	"github.com/an0nfunc/forts-replay/internal/corpus"
)

// version is the corpus folder that holds the sample replays.
const version = "v1.38.2"

// Names lists the sample replays: two games against the AI.
var Names = []string{"abyss-bot-278f.fwr", "abyss-bot-974f.fwr"}

// Probes lists the probe replays: short games that each isolate a
// few kinds of command (testdata/probes).
var Probes = []string{
	"probe-delete.fwr", "probe-node.fwr", "probe-doors.fwr", "probe-mine.fwr", "probe-ground.fwr",
	"probe-repair.fwr", "probe-dblclick.fwr", "probe-downgrade-overdrive.fwr", "probe-move-phantom.fwr",
}

// Later lists the header versions after 1383 whose replays repeat v1.38.2
// scenarios: 1390 (game v1.39.0) and 1400 (v1.40.0).
var Later = []uint32{1390, 1400}

// folders holds the corpus folder of each version in Later.
var folders = map[uint32]string{1390: "v1.39.0", 1400: "v1.40.0"}

// Repeats lists the replays every version in Later has, each repeating the
// scenario of the v1.38.2 replay of the same name.
var Repeats = []string{
	"damage-weapons.fwr", "devices.fwr", "economy-storage.fwr", "fire-mg-mortar.fwr", "probe-delete.fwr",
	"probe-node.fwr", "skirmish-idle.fwr", "skirmish-quit.fwr", "struts-materials-1-4.fwr",
	"swap-material.fwr", "tech.fwr", "upgrade-weapons.fwr", "weapons-1-3.fwr",
}

// Path returns the path of one sample replay, skipping the test without
// the corpus (corpus.Require). root is the repository root relative to the
// calling test's package directory.
func Path(tb testing.TB, root, name string) string {
	tb.Helper()
	return corpus.Path(tb, root, version+"/"+name)
}

// PathIn returns the path of one replay of Repeats in version v of Later, as
// Path does.
func PathIn(tb testing.TB, root string, v uint32, name string) string {
	tb.Helper()
	folder, ok := folders[v]
	if !ok {
		tb.Fatalf("no corpus folder for header version %d", v)
	}
	return corpus.Path(tb, root, folder+"/"+name)
}

// Read returns the header and the decompressed blocks of one sample
// replay.
func Read(tb testing.TB, root, name string) (container.Header, [][]byte) {
	tb.Helper()
	return ReadPath(tb, Path(tb, root, name))
}

// ReadIn returns the header and the decompressed blocks of the replay PathIn
// names.
func ReadIn(tb testing.TB, root string, v uint32, name string) (container.Header, [][]byte) {
	tb.Helper()
	return ReadPath(tb, PathIn(tb, root, v, name))
}

// ReadPath returns the header and the decompressed blocks of the replay at
// path.
func ReadPath(tb testing.TB, path string) (container.Header, [][]byte) {
	tb.Helper()
	f, err := os.Open(path)
	if err != nil {
		tb.Fatal(err)
	}
	defer f.Close()
	r, err := container.NewReader(bufio.NewReader(f), container.Limits{})
	if err != nil {
		tb.Fatal(err)
	}
	var blocks [][]byte
	for r.NextBlock() {
		blocks = append(blocks, r.Block().Data)
	}
	if err := r.Err(); err != nil {
		tb.Fatal(err)
	}
	return r.Header(), blocks
}

// Blocks returns the decompressed blocks of one sample replay.
func Blocks(tb testing.TB, root, name string) [][]byte {
	tb.Helper()
	_, blocks := Read(tb, root, name)
	return blocks
}

// AllBlocks returns the blocks of every sample replay, file by file.
func AllBlocks(tb testing.TB, root string) [][]byte {
	tb.Helper()
	var all [][]byte
	for _, name := range Names {
		all = append(all, Blocks(tb, root, name)...)
	}
	return all
}
