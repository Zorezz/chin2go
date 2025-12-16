package main

import (
	"flag"
	"fmt"
)

func main() {
	chinPtr := flag.String("chin", "black", "choose which type of chin for calculations")
	lvlfromPtr := flag.Int("from", 65, "Level from which to calculate")
	lvltoPtr := flag.Int("to", 99, "Level of goal level")

	flag.Parse()

	// this is a bit spaghetti but should probably be faster than just calculating the XP each time.
	xp_table := [127]int{0, 83, 174, 276, 388, 512, 650, 801, 969, 1154, 1358, 1584, 1833, 2107, 2411, 2746, 3115, 3523, 3973, 4470, 5018, 5624, 6291, 7028, 7842, 8740, 9730, 10824, 12031, 13363, 14833, 16456, 18247, 20224, 22406, 24815, 27473, 30408, 33648, 37224, 41171, 45529, 50339, 55649, 61512, 67983, 75127, 83014, 91721, 101333, 111945, 123660, 136594, 150872, 166636, 184040, 203254, 2244466, 247886, 273742, 302288, 333804, 368599, 407015, 449428, 496254, 547953, 605032, 668051, 737627, 814445, 899257, 992895, 1096278, 1210421, 1336443, 1475581, 1629200, 1798808, 1986068, 2192818, 2421087, 2673114, 2951373, 3258594, 3597792, 3972294, 4385776, 4842295, 5346332, 5902831, 6517253, 7195629, 7944614, 8771558, 9684577, 10692629, 11805606, 13034431, 14391160, 15889109, 17542976, 19368992, 21385073, 23611006, 26068632, 28782069, 31777943, 35085654, 38737661, 42769801, 47221641, 52136869, 57563718, 63555443, 70170840, 77474828, 85539082, 94442737, 104273167, 115126838, 127110260, 140341028, 154948977, 171077457, 188884740, 200000000}

	fmt.Println(CalculateAvgChinNeeded(*lvlfromPtr, *lvltoPtr, *chinPtr, xp_table))
}

func TransformLevelToBaseRate(level int, chin string) float32 {
	switch chin {
	case "grey":
		if level < 55 {
			return 144.2
		} else if level < 65 {
			return 182.3
		} else if level < 75 {
			return 202.0
		} else if level < 85 {
			return 239.9
		} else if level < 95 {
			return 259.5
		} else if level < 99 {
			return 297.7
		} else if level >= 99 {
			return 297.9
		}
	case "red":
		if level < 65 {
			return 220.6
		} else if level < 75 {
			return 258.9
		} else if level < 85 {
			return 297.2
		} else if level < 95 {
			return 316.9
		} else if level < 99 {
			return 355.3
		} else if level >= 99 {
			return 374.3
		}

	case "black":
		if level < 75 {
			return 296.6
		} else if level < 85 {
			return 335.0
		} else if level < 95 {
			return 392.2
		} else if level < 99 {
			return 430.8
		} else if level >= 99 {
			return 449.8
		}
	default:
		fmt.Println("Failed to parse chin")
		return 0.0
	}
	return 0.0
}

func FindNearestMax(level int) int {
	if level < 55 {
		return 55
	} else if level < 65 {
		return 65
	} else if level < 75 {
		return 75
	} else if level < 85 {
		return 85
	} else if level < 95 {
		return 95
	} else if level < 99 {
		return 99
	}

	return 99
}

// I am lazy so we are just using a lookup table
func FindXPByLevel(level int, xp_table [127]int) int {
	return xp_table[level-1]
}

func CalculateAvgChinNeeded(from int, to int, chin string, xp_table [127]int) float32 {
	var chins_needed float32 = 0.0 // initialize a value we will alter

	for from != to { // while from != to
		next_max := FindNearestMax(from)
		if to < next_max {
			next_max = to // set next_max = to because it is less than the nearest max.
		}
		rate := TransformLevelToBaseRate(from, chin)
		xp_needed := FindXPByLevel(next_max, xp_table) - FindXPByLevel(from, xp_table)

		chins_needed = chins_needed + (float32(xp_needed) / rate)

		from = next_max
	}

	return chins_needed
}
