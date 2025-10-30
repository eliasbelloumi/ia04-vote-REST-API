package methods

import (
	"errors"
	"fmt"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

func ApprovalSWF(p comsoc.Profile, thresholds ...int) (count comsoc.Count, err error) {
	allAlts, profileErr := comsoc.CheckProfileIntegrity(p)
	count = make(map[comsoc.Alternative]int)
	if profileErr == nil {
		for i, agent := range p {
			for j := 0; j < len(allAlts); j++ {
				currAlt := agent[j]
				if j <= thresholds[i] {
					count[currAlt]++
				} else {
					count[currAlt]--
				}
			}
		}
	} else {
		fmt.Println(profileErr)
		err = errors.New("majority swf computing was unsuccessful")
	}
	return count, err
}
func ApprovalSCF(p comsoc.Profile, thresholds ...int) (bestAlts []comsoc.Alternative, err error) {
	count, swfErr := ApprovalSWF(p, thresholds...)
	if swfErr != nil {
		fmt.Println(swfErr)
		err = errors.New("majority scf computing was unsuccessful")
	} else {
		bestAlts = comsoc.MaxCount(count)
	}
	return bestAlts, err
}
