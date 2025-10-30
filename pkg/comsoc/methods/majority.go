package methods

import (
	"errors"
	"fmt"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

func MajoritySWF(p comsoc.Profile, _ ...int) (count comsoc.Count, err error) { // ordonancement des alternatives
	allAlts, profileErr := comsoc.CheckProfileIntegrity(p)
	count = make(map[comsoc.Alternative]int)
	if profileErr == nil {
		for _, alt := range allAlts {
			for _, agent := range p {
				if alt == agent[0] {
					count[alt]++
				} else {
					count[alt] += 0
				}
			}
		}
	} else {
		fmt.Println(profileErr)
		err = errors.New("majority swf computing was unsuccessful")
	}
	return count, err

}
func MajoritySCF(p comsoc.Profile, _ ...int) (bestAlts []comsoc.Alternative, err error) { // le ou les vainqueur
	count, swfErr := MajoritySWF(p)
	if swfErr != nil {
		fmt.Println(swfErr)
		err = errors.New("majority scf computing was unsuccessful")
	} else {
		bestAlts = comsoc.MaxCount(count)
	}
	return bestAlts, err
}
