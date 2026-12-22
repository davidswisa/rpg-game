package enemy

import (
	"testing"

	"go-game/internal/core"
)

func TestMonsterSpriteConfigsAndSpawns(t *testing.T) {
	ghost := NewMonster(1, Ghost, 5, 5)
	if ghost.Scale != core.HeroSpriteScale || ghost.SpriteCol != 0 || ghost.SpriteRow != 0 || !ghost.PhasesWalls {
		t.Fatalf("unexpected ghost config: scale=%v col=%d row=%d phases=%v", ghost.Scale, ghost.SpriteCol, ghost.SpriteRow, ghost.PhasesWalls)
	}

	slime := NewMonster(2, Slime, 6, 5)
	if slime.Scale != core.HeroSpriteScale || slime.SpriteCol != 0 || slime.SpriteRow != 0 {
		t.Fatalf("unexpected slime config: scale=%v col=%d row=%d", slime.Scale, slime.SpriteCol, slime.SpriteRow)
	}

	killed := slime.TakeDamage(100, core.Vector{X: 0, Y: 0})
	if !killed || !slime.Dead || slime.HP != 0 {
		t.Fatalf("expected slime to die from lethal damage, killed=%v dead=%v hp=%d", killed, slime.Dead, slime.HP)
	}

	if len(SpawnOverworldMonsters()) == 0 {
		t.Fatalf("expected overworld monster spawns")
	}
	if len(SpawnDungeonMonsters()) == 0 {
		t.Fatalf("expected dungeon monster spawns")
	}
}
