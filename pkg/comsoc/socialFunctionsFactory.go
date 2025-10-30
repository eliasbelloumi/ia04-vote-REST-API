package comsoc

import (
	"errors"
	"fmt"
)

func SWFFactory(swf func(p Profile, t ...int) (Count, error), tb func([]Alternative) (Alternative, error)) func(Profile, ...int) ([]Alternative, error) {
	if swf != nil && tb != nil {
		customSWF := func(profile Profile, threshold ...int) (alts []Alternative, err error) {
			var orderedAlts []Alternative
			var swfFactoryErr error = nil
			count, swfErr := swf(profile, threshold...)
			if swfErr == nil {
				for len(orderedAlts) < len(count) { // while there are still alternatives to order
					bestAlts := MaxCount(count)
					if len(bestAlts) > 1 { // if there is a tie
						winner, tbErr := tb(bestAlts)
						if tbErr == nil {
							orderedAlts = append(orderedAlts, winner)
							count[winner] = -1 << 31 // remove winner from the count
						} else {
							fmt.Println(tbErr)
							swfFactoryErr = errors.New("error in tiebreak function")
							return nil, swfFactoryErr
						}
					} else if len(bestAlts) == 1 { // if there is no tie
						winner := bestAlts[0]
						orderedAlts = append(orderedAlts, winner)
						count[winner] = -1 << 31 // remove winner from the count
					}
				}
			} else {
				fmt.Println(swfErr)
				swfFactoryErr = errors.New("error in SWF function")
			}
			return orderedAlts, swfFactoryErr
		}
		return customSWF
	} else {
		return nil
	}
}

func SCFFactory(scf func(p Profile, t ...int) ([]Alternative, error), tb func([]Alternative) (Alternative, error)) func(Profile, ...int) (Alternative, error) {
	if scf != nil && tb != nil {
		customSCF := func(profile Profile, threshold ...int) (Alternative, error) {
			bestAlts, scfErr := scf(profile, threshold...)
			if scfErr == nil {
				return bestAlts[0], nil
			} else {
				fmt.Println(scfErr)
				scfFactoryErr := errors.New("error in SCF function")
				return Alternative(-1), scfFactoryErr
			}
		}
		return customSCF
	} else {
		return nil
	}
}
