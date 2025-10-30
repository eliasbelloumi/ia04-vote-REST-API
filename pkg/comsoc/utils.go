package comsoc

import (
	"errors"
	"fmt"
)

type Alternative int
type Profile [][]Alternative
type Count map[Alternative]int

func ContainAlt(arr []Alternative, value Alternative) bool {
	for _, v := range arr {
		if v == value {
			return true
		}
	}
	return false
}

// renvoie l'indice ou se trouve alt dans prefs
func rank(alt Alternative, prefs []Alternative) int {
	for i, p := range prefs {
		if p == alt {
			return i
		}
	}
	return -1
}

// renvoie vrai ssi alt1 est préférée à alt2
func IsPref(alt1, alt2 Alternative, prefs []Alternative) bool {
	alt1_rank := rank(alt1, prefs)
	alt2_rank := rank(alt2, prefs)
	return alt1_rank < alt2_rank
}

func IsPrefInProfile(alt1, alt2 Alternative, p Profile) int {
	var alt1Score, alt2Score int
	for _, subProfile := range p {
		if IsPref(alt1, alt2, subProfile) {
			alt1Score++
		} else {
			alt2Score++
		}
	}
	if alt1Score > alt2Score {
		return 1
	}
	if alt1Score < alt2Score {
		return -1
	} else {
		return 0
	}
}

// renvoie les meilleures alternatives pour un décomtpe donné
func MaxCount(count Count) (bestAlts []Alternative) {
	maxVotes := -1 << 31
	for alt, nVotes := range count {
		if nVotes > maxVotes {
			bestAlts = []Alternative{alt}
			maxVotes = nVotes
		}
		if nVotes == maxVotes && !ContainAlt(bestAlts, alt) {
			bestAlts = append(bestAlts, alt)
		}
	}
	return bestAlts
}

func MinCount(count Count) (worstAlts []Alternative) {
	minimum := 2 << 31
	for i, v := range count {
		if v < minimum {
			worstAlts = make([]Alternative, 0)
			worstAlts = append(worstAlts, i)
			minimum = v
		} else if v == minimum {
			worstAlts = append(worstAlts, i)
		}
	}
	return
}

func DeleteAlternative(p Profile, i int) Profile {
	for j, v := range p {
		rk := rank(Alternative(i), v)
		p[j] = append(v[:rk], v[rk+1:]...)
	}
	return p
}

// vérifie les préférences d'un agent, par ex. qu'ils sont tous complets et que chaque alternative n'apparaît qu'une seule fois
func CheckSubProfileAlternative(prefs []Alternative, alts []Alternative) error {
	if len(prefs) != len(alts) {
		return errors.New("Improper preferences")
	}
	for _, alt := range alts {
		alt_is_in_profil := ContainAlt(prefs, alt)
		if !alt_is_in_profil {
			return errors.New("redundant preferences")
		}
	}
	return nil
}

// vérifie le profil donné, par ex. qu'ils sont tous complets et que chaque alternative de alts apparaît exactement une fois par préférences
func checkProfileAlternative(prefs Profile, alts []Alternative) error {
	for i, pref := range prefs {
		errProfile := CheckSubProfileAlternative(pref, alts)
		if errProfile != nil {
			fmt.Println(errProfile)
			errorPref := fmt.Sprintf("error in profile at index %d", i)
			return errors.New(errorPref)
		}
	}
	return nil
}

func getProfileAlts(p Profile) (allAlts []Alternative) {
	for _, alts := range p {
		for _, alt := range alts {
			if !ContainAlt(allAlts, alt) {
				allAlts = append(allAlts, alt)
			}
		}
	}
	return allAlts
}

func CheckProfileIntegrity(p Profile) (allAlts []Alternative, err error) {
	allAlts = getProfileAlts(p)
	profileErr := checkProfileAlternative(p, allAlts)
	if profileErr != nil {
		fmt.Println(profileErr)
		err = errors.New("incorrect profile")
	}
	return allAlts, err
}

func getIndex(array []Alternative, value Alternative) (idx int) {
	if len(array) != 0 {
		for i, currVal := range array {
			if currVal == value {
				return i
			}
		}
	}
	return -1
}

func GenerateSequence(min int, max int) []Alternative {
	a := make([]Alternative, max-min+1)
	for i := range a {
		a[i] = Alternative(min + i)
	}
	return a
}
