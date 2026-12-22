package audio

import (
	"testing"

	"go-game/internal/core"
)

func TestAudioSynthAndZoneMusic(t *testing.T) {
	BuildSoundBank()
	for _, sfx := range []SoundEffect{
		SfxSwordSwing, SfxMagicCast, SfxMonsterHit, SfxMonsterDie,
		SfxPlayerHurt, SfxChestOpen, SfxLevelUp, SfxVictory,
	} {
		if len(SFXSamples(sfx)) == 0 {
			t.Fatalf("expected synthesized samples for %s", sfx)
		}
	}

	SetMusicZone(core.ZoneDungeon)
	if !HasMusicLoop() {
		t.Fatalf("expected dungeon music loop to be populated")
	}
	SetMusicZone(core.ZoneCave)
	if !HasMusicLoop() {
		t.Fatalf("expected cave music loop to be populated")
	}
	SetMusicZone(core.ZoneOverworld)

	SetMuted(false)
	SetPlaybackState(false, false)
	PlaySFX(SfxSwordSwing)

	buf := make([]byte, 512)
	MixNextChunk(buf)
	nonZero := false
	for _, b := range buf {
		if b != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatalf("expected non-zero mixed audio output")
	}
}
