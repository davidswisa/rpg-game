package npc

import "go-game/internal/core"

func SpawnOverworldNPCs() []NPC {
	return []NPC{
		{
			TX: 8, TY: 8,
			SpriteCol: 3, SpriteRow: 0, Facing: core.DirDown,
			Name: "ELDER MIRA",
			Dialogues: []string{
				"WELCOME HERO! SHADOWS STIR EAST BEYOND THE BRIDGE.",
				"SLAY THE DREAD NECROMANCER IN THE CRYPT BELOW!",
				"TOUCH THE BLUE SHRINE NORTH OF ME TO HEAL ANYTIME.",
			},
		},
		{
			TX: 13, TY: 12,
			SpriteCol: 6, SpriteRow: 0, Facing: core.DirUp,
			Name: "GUARD ROWAN",
			Dialogues: []string{
				"SPACE OR J SWINGS YOUR BLADE. K CASTS FIRE MAGIC!",
				"SMASH POTS & CHESTS WITH E OR SPACE FOR POTIONS.",
				"PRESS H ANYTIME TO DRINK A HEALING POTION.",
			},
		},
		{
			TX: 5, TY: 9,
			Sheet: SheetNPCBoy, Facing: core.DirDown,
			Name: "VILLAGE BOY",
			Dialogues: []string{
				"WHOA, COOL SWORD! ARE YOU GOING BEYOND THE RIVER?",
				"I SAW CREEPY STONE RUINS IN THE NORTH-EAST WOODS!",
				"CHECK BEHIND THE TREES EAST FOR HIDDEN TREASURE CHESTS!",
			},
		},
	}
}
