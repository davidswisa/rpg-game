package npc

import (
	"os"
	"path/filepath"
	"testing"

	"go-game/internal/assets"
	"go-game/internal/core"
)

func TestNPCDialogueCycling(t *testing.T) {
	fsys := os.DirFS(filepath.Join("..", ".."))
	boyImg, err := assets.DecodePNG(fsys, assets.NPCBoySpritePath)
	if err != nil {
		t.Fatalf("failed decoding npc boy sprite sheet: %v", err)
	}
	if boyImg.Bounds().Dx()/core.HeroCellSize != 3 || boyImg.Bounds().Dy()/core.HeroCellSize != 4 {
		t.Fatalf("expected 3x4 npc boy sheet, got bounds %v", boyImg.Bounds())
	}

	npcs := SpawnOverworldNPCs()
	if len(npcs) < 3 {
		t.Fatalf("expected at least 3 overworld NPCs including village boy, got %d", len(npcs))
	}
	foundBoy := false
	for i := range npcs {
		if npcs[i].Sheet == SheetNPCBoy {
			foundBoy = true
			if npcs[i].NextDialogue() == "" {
				t.Fatalf("expected non-empty dialogue for %s", npcs[i].Name)
			}
		}
	}
	if !foundBoy {
		t.Fatalf("expected overworld NPCs to include village boy with SheetNPCBoy")
	}

	elder := &npcs[0]
	first := elder.NextDialogue()
	if first == "" {
		t.Fatalf("expected non-empty dialogue for %s", elder.Name)
	}
	for i := 1; i < len(elder.Dialogues); i++ {
		_ = elder.NextDialogue()
	}
	if wrapped := elder.NextDialogue(); wrapped != first {
		t.Fatalf("expected dialogue cursor to wrap back to %q, got %q", first, wrapped)
	}
}
