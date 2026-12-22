package enemy

func SpawnOverworldMonsters() []Monster {
	return []Monster{
		NewMonster(1, Slime, 11, 8),
		NewMonster(2, Slime, 12, 14),
		NewMonster(3, Bat, 18, 9),
		NewMonster(4, Slime, 20, 12),
		NewMonster(5, Skeleton, 22, 8),
		NewMonster(6, Bat, 21, 15),
		NewMonster(7, Skeleton, 23, 14),
	}
}

func SpawnDungeonMonsters() []Monster {
	return []Monster{
		NewMonster(101, Bat, 10, 6),
		NewMonster(102, Skeleton, 12, 9),
		NewMonster(103, Ghost, 14, 13),
		NewMonster(104, Skeleton, 14, 6),
		NewMonster(105, Ghost, 19, 7),
		NewMonster(106, Necromancer, 21, 10),
	}
}

func SpawnCaveMonsters() []Monster {
	return []Monster{
		NewMonster(201, Bat, 8, 6),
		NewMonster(202, Slime, 12, 10),
		NewMonster(203, Ghost, 17, 9),
	}
}
