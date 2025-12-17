package ranges

import (
	"fmt"

	"github.com/KrystofJan/advent-of-code/2025/day5/set"
)

type Ranges []Range

type Range struct {
	Min, Max int
}

func (ranges Ranges) Print() {
	for _, rng := range ranges {
		fmt.Printf("%d - %d\n", rng.Min, rng.Max)
	}
}

func (rngs Ranges) Contains(rng Range) bool {
	for _, ran := range rngs {
		if ran == rng {
			return true
		}
	}
	return false
}

func (rngs1 Ranges) Eq(rngs2 Ranges) bool {
	same := true
	for _, rng1 := range rngs1 {
		if !rngs2.Contains(rng1) {
			same = false
		}
	}
	return len(rngs1) == len(rngs2) && same
}

func (ranges Ranges) FindCollisions() Ranges {
	set := set.NewSet[Range]()
	for _, rng := range ranges {
		set.Add(rng)
	}
	for i, rng1 := range ranges {
		for j, rng2 := range ranges {
			if i == j {
				continue
			}
			if rng2.Min <= rng1.Max && rng2.Max >= rng1.Max {
				lower := min(rng2.Min, rng1.Min)
				upper := max(rng2.Max, rng1.Max)
				set.Remove(rng2)
				set.Remove(rng1)
				set.Add(Range{
					Min: lower,
					Max: upper,
				})

				fmt.Printf("FOund a collision between: <%d, %d> and <%d, %d>\n\tFound Collision: <%d, %d>\n", rng1.Min, rng1.Max, rng2.Min, rng2.Max, lower, upper)
			}
		}
	}
	return set.List()
}

func (rngs Ranges) CountFreshPossibilities() int {
	count := 0
	for _, rng := range rngs {
		count += rng.Max - rng.Min + 1
	}

	return count
}
