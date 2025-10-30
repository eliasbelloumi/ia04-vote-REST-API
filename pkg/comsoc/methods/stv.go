package methods

import (
	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

func STVSWF(p comsoc.Profile, tiebreak ...int) (count comsoc.Count, err error) {
	count = make(comsoc.Count)
	nbVote := len(p[0])
	for i := 1; i <= nbVote; i++ {
		countTmp, err := MajoritySWF(p)
		if err != nil {
			return nil, err
		}

		worstAlt := comsoc.MinCount(countTmp)
		if len(countTmp) == 1 {
			count[worstAlt[0]] = i
		} else {
			if len(worstAlt) > 1 {
				k := 0
				for j, v := range tiebreak {
					for _, v2 := range worstAlt {
						if comsoc.Alternative(v) == v2 {
							if j > k {
								k = j
							}
						}
					}
				}
				p = comsoc.DeleteAlternative(p, tiebreak[k])
				count[comsoc.Alternative(tiebreak[k])] = i
			} else {
				p = comsoc.DeleteAlternative(p, int(worstAlt[0]))
				count[worstAlt[0]] = i
			}
		}
	}
	return count, nil
}

func STV_SCF(p comsoc.Profile, tiebreak ...int) ([]comsoc.Alternative, error) {
	count, err := STVSWF(p, tiebreak...)
	return comsoc.MaxCount(count), err
}
