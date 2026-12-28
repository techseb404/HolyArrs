package alerts

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
	"github.com/HolyArrs/holyarrs/app/backend/internal/mediafiles"
)

// putFile gives a Slot a file of a named picture height; read is what its
// header says, "" when it was not read.
func putFile(t *testing.T, s *database.Store, slotID int64, named int, read string) {
	t.Helper()
	err := s.Write(context.Background(), func(tx *sql.Tx) error {
		var vid int64
		if err := tx.QueryRow("SELECT version_id FROM slots WHERE id = ?", slotID).Scan(&vid); err != nil {
			return err
		}
		info := map[string]any{}
		if read != "" {
			info["resolution"] = read
		}
		f := &mediafiles.File{SlotIDs: []int64{slotID}, VersionID: vid, RelativePath: strings.Repeat("x", int(slotID)) + ".mkv", Quality: mediafiles.Quality{Resolution: named},
			Languages: []string{}, MediaInfo: info, Origin: "imported", PlacedBy: "hardlink", Role: "main", State: "present"}
		id, err := database.Insert(tx, "files", f, domain.System)
		if err != nil {
			return err
		}
		_, err = tx.Exec("UPDATE slots SET file_id = ? WHERE id = ?", id, slotID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func secondCopy(t *testing.T, s *database.Store, titleID int64, label string) {
	t.Helper()
	err := s.Write(context.Background(), func(tx *sql.Tx) error {
		vs, err := database.Select[mediafiles.Version](context.Background(), tx, "versions", "title_id = ?", titleID)
		if err != nil {
			return err
		}
		v := mediafiles.Version{TitleID: titleID, Label: label, PickRulesID: vs[0].PickRulesID, LibraryFolderID: vs[0].LibraryFolderID, FolderName: "Other", KeepUpToDate: true}
		_, err = database.Insert(tx, "versions", &v, domain.System)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func imported(titleID int64, slots ...int64) domain.Event {
	return domain.Event{Kind: "import_done", TitleID: &titleID, SlotID: &slots[0], Summary: "Import done: 1 placed", Data: map[string]any{"placed_slot_ids": slots}}
}

func TestImportNamesQuality(t *testing.T) {
	s, v := open(t)
	ctx := context.Background()
	snd := &Sender{Store: s, Vault: v}
	tid, slots := showWorld(t, s)
	putFile(t, s, slots[0], 2160, "")
	putFile(t, s, slots[1], 2160, "1080p")

	for _, c := range []struct {
		slots []int64
		want  string
	}{
		{slots[:1], "In the Library: Copper Valley S01E01 · 4K"},
		{slots[1:2], "In the Library: Copper Valley S01E02 · 1080p"},
		{slots[2:3], "In the Library: Copper Valley S01E03"},
		{slots[:2], "In the Library: Copper Valley S01E01 to S01E02 (2 episodes) · 4K, 1080p"},
	} {
		if m, _ := snd.MessageFor(ctx, imported(tid, c.slots...)); m.Subject != c.want || strings.Contains(m.Text, "version:") {
			t.Errorf("%q, %q, want %q", m.Subject, m.Text, c.want)
		}
	}

	grab := imported(tid, slots[0])
	grab.Kind = "download_sent"
	if m, _ := snd.MessageFor(ctx, grab); m.Subject != "Sent to download: Copper Valley S01E01" {
		t.Errorf("another moment: %q", m.Subject)
	}
}

func TestImportNamesCopy(t *testing.T) {
	s, v := open(t)
	ctx := context.Background()
	snd := &Sender{Store: s, Vault: v}
	tid, slots := showWorld(t, s)
	secondCopy(t, s, tid, "4K")
	putFile(t, s, slots[0], 1080, "")
	putFile(t, s, slots[1], 720, "")
	putFile(t, s, slots[2], 1080, "")

	m, _ := snd.MessageFor(ctx, imported(tid, slots[0]))
	if !strings.HasSuffix(m.Text, "\nversion: Main") {
		t.Errorf("text %q", m.Text)
	}
	if err := SaveSettings(ctx, s, Settings{PackAlerts: PackEach, EachLimit: 1}, domain.System); err != nil {
		t.Fatal(err)
	}
	ms := snd.MessagesFor(ctx, imported(tid, slots...))
	if len(ms) != 2 || ms[0].Subject != "In the Library: Copper Valley S01E01 · 1080p" || !strings.HasSuffix(ms[0].Text, "\nversion: Main") ||
		ms[1].Subject != "In the Library: Copper Valley S01E02 to S01E03 (2 episodes) · 1080p, 720p" || !strings.HasSuffix(ms[1].Text, "\nversion: Main") {
		t.Errorf("each %+v", ms)
	}

	snd.Lang = func(context.Context) string { return "fr-CA" }
	m, _ = snd.MessageFor(ctx, imported(tid, slots[0]))
	m = snd.inLanguage(ctx, m)
	if m.Subject != "Dans la bibliothèque : Copper Valley S01E01 · 1080p" || !strings.HasSuffix(m.Text, "\nVersion : Main") {
		t.Errorf("in French: %q, %q", m.Subject, m.Text)
	}
}
