package comsoc

import (
	"errors"
)

// tie break fait selon l'ordre croissant (le nombre le plus petit l'emporte
func AscendingOrderTieBreak(alts []Alternative) (Alternative, error) {
	if len(alts) != 0 {
		minAlt := alts[0]
		for _, alt := range alts {
			if alt < minAlt {
				minAlt = alt
			}
		}
		return minAlt, nil

	} else {
		tieBreakErr := errors.New("incorrect input")
		return Alternative(-1), tieBreakErr
	}
}

func TieBreakFactory(orderedAlts []Alternative) func([]Alternative) (Alternative, error) {
	if len(orderedAlts) != 0 {
		customTieBreak := func(alts []Alternative) (Alternative, error) {
			if len(alts) != 0 {
				winnerIdx := len(orderedAlts) + 1
				for _, alt := range alts {
					currAltIdx := getIndex(orderedAlts, alt)
					if currAltIdx < winnerIdx {
						winnerIdx = currAltIdx
					}
				}
				if winnerIdx != len(orderedAlts)+1 {
					return orderedAlts[winnerIdx], nil
				}
			}
			tieBreakErr := errors.New("incorrect input")
			return Alternative(-1), tieBreakErr
		}
		return customTieBreak
	}
	return nil
}
