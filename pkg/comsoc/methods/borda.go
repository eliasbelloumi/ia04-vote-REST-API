package methods

import (
	"errors"
	"fmt"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

func BordaSWF(p comsoc.Profile, _ ...int) (count comsoc.Count, err error) {
	allAlts, profileErr := comsoc.CheckProfileIntegrity(p)
	nAlts := len(allAlts)
	count = make(map[comsoc.Alternative]int)
	if profileErr == nil {
		for _, agent := range p {
			for i, pref := range agent {
				count[pref] += nAlts - i - 1
			}
		}
	} else {
		fmt.Println(profileErr)
		err = errors.New("majority swf computing was unsuccessful")
	}
	return count, err
}
func BordaSCF(p comsoc.Profile, _ ...int) (bestAlts []comsoc.Alternative, err error) {
	count, swfErr := BordaSWF(p)
	if swfErr != nil {
		fmt.Println(swfErr)
		err = errors.New("majority scf computing was unsuccessful")
	} else {
		bestAlts = comsoc.MaxCount(count)
	}
	return bestAlts, err
}
