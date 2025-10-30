package methods

import (
	"errors"
	"fmt"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

func CopelandSWF(p comsoc.Profile, _ ...int) (count comsoc.Count, err error) {
	allAlts, profileErr := comsoc.CheckProfileIntegrity(p)
	count = make(map[comsoc.Alternative]int)
	if profileErr == nil {
		for _, alt1 := range allAlts {
			for _, alt2 := range allAlts {
				if alt1 != alt2 {
					dualResult := comsoc.IsPrefInProfile(alt1, alt2, p)
					if dualResult == 1 {
						count[alt1]++
					} else if dualResult == -1 {
						count[alt1]--
					} else if dualResult == 0 {
						count[alt1] += 0
					}
				}
			}
		}
	} else {
		fmt.Println(profileErr)
		err = errors.New("copeland swf computing was unsuccessful")
	}
	return count, err
}
func CopelandSCF(p comsoc.Profile, _ ...int) (bestAlts []comsoc.Alternative, err error) {
	count, swfErr := CopelandSWF(p)
	if swfErr != nil {
		fmt.Println(swfErr)
		err = errors.New("copeland scf computing was unsuccessful")
	} else {
		bestAlts = comsoc.MaxCount(count)
	}
	return bestAlts, err
}
