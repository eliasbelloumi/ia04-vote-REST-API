package agt

import (
	"fmt"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

type NewBallotRequest struct {
	Rule     string               `json:"rule"`
	Deadline string               `json:"deadline"`
	VoterID  []AgentID            `json:"voter-ids"`
	Alts     int                  `json:"#alts"`
	Tiebreak []comsoc.Alternative `json:"tie-break"`
}

type VoteRequest struct {
	AgentID  AgentID              `json:"agent-id"`
	BallotID string               `json:"ballot-id"`
	Prefs    []comsoc.Alternative `json:"prefs"`
	Options  []int                `json:"options"`
}

type ResultRequest struct {
	BallotID string `json:"ballot-id"`
}

type RequeteInfos interface {
	// création d'une interface qui extrait l'attribut "pertinent " (celui que l'on souhaite afficher dans le message côté client)
	attributPertinent() []string
}

func (ballot NewBallotResponse) attributPertinent() []string {
	return []string{ballot.BallotID}
}

func (ballot ResultResponse) attributPertinent() []string {
	return []string{fmt.Sprint(ballot.Winner), fmt.Sprint(ballot.Ranking)}
}
