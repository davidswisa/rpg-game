package main

import (
	"testing"
)

func TestEmbeddedRPGAssetsDecode(t *testing.T) {
	paths := []string{
		"images/rpg/basictiles.png",
		"images/rpg/characters.png",
		"images/rpg/things.png",
		"images/rpg/dead.png",
	}
	for _, p := range paths {
		img, err := decodeEmbeddedPNG(p)
		if err != nil {
			t.Fatalf("failed decoding %s: %v", p, err)
		}
		if img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
			t.Fatalf("unexpected zero bounds for %s", p)
		}
	}
}

func TestWorldMapsAndCollision(t *testing.T) {
	over := buildOverworldMap()
	dung := buildDungeonMap()

	if over.tileAt(over.spawnTX, over.spawnTY).isSolid() {
		t.Fatalf("expected overworld hero spawn tile (%d,%d) to be walkable", over.spawnTX, over.spawnTY)
	}
	if dung.tileAt(dung.spawnTX, dung.spawnTY) != tileStairsUp {
		t.Fatalf("expected dungeon spawn tile to be tileStairsUp")
	}
	if !over.tileAt(0, 0).isSolid() {
		t.Fatalf("expected perimeter tree tile (0,0) to be solid")
	}

	h := newHero(over.spawnTX, over.spawnTY)
	startX := h.pos.x
	h.moveWithSlide(1, 0, over)
	if h.pos.x <= startX {
		t.Fatalf("expected hero to move east on open village turf")
	}

	// Place hero directly against perimeter wall and verify collision blocks movement
	h.pos = vector{x: tilePixels + heroHitboxSize/2.0, y: float64(over.spawnTY*tilePixels) + tilePixels/2.0}
	beforeX := h.pos.x
	h.moveWithSlide(-1, 0, over)
	if h.pos.x < beforeX-0.01 {
		t.Fatalf("expected solid tree border to block westward movement, before=%v after=%v", beforeX, h.pos.x)
	}
}

func TestSwordCombatXPAndLevelUp(t *testing.T) {
	g := newRPGGame()
	slime := newMonster(999, monsterSlime, g.overworldMap.spawnTX+1, g.overworldMap.spawnTY)
	g.overworldMonsters = []monster{slime}
	g.activeMonsters = &g.overworldMonsters

	g.player.facing = dirRight
	if !g.player.startSlash() {
		t.Fatalf("expected hero slash to start")
	}
	swordBox, ok := g.player.swordHitbox()
	if !ok {
		t.Fatalf("expected active sword hitbox")
	}
	if !swordBox.overlaps(slime.hitboxAt(slime.pos)) {
		t.Fatalf("expected sword hitbox to overlap adjacent monster")
	}

	// Deal lethal damage & grant enough XP to level up
	killed := g.overworldMonsters[0].takeDamage(100, g.player.pos)
	if !killed || !g.overworldMonsters[0].dead {
		t.Fatalf("expected slime to die from 100 damage")
	}

	leveled := g.player.gainXP(60)
	if !leveled || g.player.level != 2 {
		t.Fatalf("expected hero to reach level 2, got level=%d", g.player.level)
	}
}

func TestMagicBoltAndPotions(t *testing.T) {
	h := newHero(5, 5)
	var bolts []magicBolt

	startMana := h.mana
	if !h.castFireBolt(&bolts) {
		t.Fatalf("expected firebolt cast to succeed")
	}
	if len(bolts) != 1 || h.mana != startMana-magicManaCost {
		t.Fatalf("unexpected bolts=%d mana=%d", len(bolts), h.mana)
	}

	h.hp = 35
	startPotions := h.potions
	if _, ok := h.usePotion(); !ok {
		t.Fatalf("expected potion use to succeed when injured")
	}
	if h.hp <= 35 || h.potions != startPotions-1 {
		t.Fatalf("expected HP to increase and potions to decrement, hp=%d potions=%d", h.hp, h.potions)
	}
}

func TestBossDefeatTriggersVictory(t *testing.T) {
	g := newRPGGame()
	g.switchZone(zoneDungeon, 3, 10)
	if g.activeMap.zone != zoneDungeon {
		t.Fatalf("expected active zone to be dungeon")
	}

	boss := newMonster(500, monsterNecromancer, 5, 10)
	boss.dead = true
	g.onMonsterKilled(&boss)
	if !gameWon {
		t.Fatalf("expected slaying Necromancer to set gameWon=true")
	}
}

func TestAudioSynthAndZoneMusic(t *testing.T) {
	buildSoundBank()
	for _, sfx := range []soundEffect{
		sfxSwordSwing, sfxMagicCast, sfxMonsterHit, sfxMonsterDie,
		sfxPlayerHurt, sfxChestOpen, sfxLevelUp, sfxVictory,
	} {
		if len(sfxBank[sfx]) == 0 {
			t.Fatalf("expected synthesized samples for %s", sfx)
		}
	}

	setMusicZone(zoneDungeon)
	if len(musicLoop) == 0 {
		t.Fatalf("expected dungeon music loop to be populated")
	}
	setMusicZone(zoneOverworld)

	audioMuted = false
	gamePaused = false
	gameOver = false
	playSFX(sfxSwordSwing)

	buf := make([]byte, 512)
	mixNextChunk(buf)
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
