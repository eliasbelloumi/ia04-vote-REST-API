package methods

import (
	"errors"
	"fmt"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

func CondorcetWinner(p comsoc.Profile, _ ...int) (bestAlts []comsoc.Alternative, err error) {
	allPrefs, profileErr := comsoc.CheckProfileIntegrity(p)
	if profileErr == nil {

		for _, alt1 := range allPrefs {
			condorcetWinner := true
			for _, alt2 := range allPrefs {
				result := comsoc.IsPrefInProfile(alt1, alt2, p)
				if (result == -1 || result == 0) && alt1 != alt2 {
					condorcetWinner = false
				}

			}
			if condorcetWinner {
				bestAlts = append(bestAlts, alt1)
				return bestAlts, nil
			}
		}
		condorcetErr := errors.New("no condorcet winner could be determined")
		return []comsoc.Alternative{0}, condorcetErr
	} else {
		fmt.Println(profileErr)
		condorcetErr := errors.New("error in profile")
		return nil, condorcetErr
	}

}
