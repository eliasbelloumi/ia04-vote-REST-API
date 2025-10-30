package agt

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

type BallotAgent struct {
	sync.Mutex
	BallotID     string
	RuleName     string
	SWFRule      func(comsoc.Profile, ...int) ([]comsoc.Alternative, error)
	SCFRule      func(comsoc.Profile, ...int) (comsoc.Alternative, error)
	Deadline     time.Time
	voterID      []AgentID
	HaveVoted    []AgentID
	Profile      comsoc.Profile
	Alternatives []comsoc.Alternative
	Thresholds   []int
}

func NewBallotAgent(ballotID string, RuleName string, swf func(comsoc.Profile, ...int) ([]comsoc.Alternative, error), scf func(comsoc.Profile, ...int) (comsoc.Alternative, error), deadline time.Time, voterID []AgentID, haveVoted []AgentID, profile comsoc.Profile, alternatives []comsoc.Alternative, thresholds []int) *BallotAgent {
	return &BallotAgent{BallotID: ballotID, RuleName: RuleName, SWFRule: swf, SCFRule: scf, Deadline: deadline, voterID: voterID, HaveVoted: haveVoted, Profile: profile, Alternatives: alternatives, Thresholds: thresholds}
}

func (ba *BallotAgent) vote(req VoteRequest, c chan int, m chan []byte) {
	ba.Lock()
	defer ba.Unlock()
	// on vérifie si le voteur est dans la liste des votants
	if !ba.ContainVoter(req.AgentID) {
		c <- http.StatusNotImplemented
		m <- []byte("Voter isn't in the list")
		return
	}
	// on vérifie si le voteur n'a pas déjà voté
	if ba.HasVoted(req.AgentID) {
		c <- http.StatusForbidden
		m <- []byte("Voter has already voted")
		return
	}
	// on vérifie si la deadline n'est pas dépassée
	if time.Now().After(ba.Deadline) {
		c <- http.StatusServiceUnavailable
		m <- []byte("Deadline is passed")
		return
	}
	//on vérifie les préférences
	prefsErr := comsoc.CheckSubProfileAlternative(req.Prefs, ba.Alternatives)
	if prefsErr != nil {
		c <- http.StatusBadRequest
		m <- []byte(prefsErr.Error())
		return
	}

	//vérification qu'un threshold a été fournit si la méthode est "approval"
	if ba.RuleName == "approval" {
		// on vérifie qu'une seule valeur a bien été passée
		if len(req.Options) != 1 {
			c <- http.StatusBadRequest
			m <- []byte("Threshold must be a single value")
			return
			// on vérifie que la valeur est bien positive et inférieure au nombre d'alternatives
		} else if len(req.Options) != 0 && (req.Options[0] < 0 || req.Options[0] >= len(ba.Alternatives)) {
			c <- http.StatusBadRequest
			m <- []byte("Incorrect value was passed as 'threshold'")
			return
		}
		ba.Thresholds = append(ba.Thresholds, req.Options[0])
	}
	// ajout des préférences au profil
	ba.Profile = append(ba.Profile, req.Prefs)
	ba.HaveVoted = append(ba.HaveVoted, req.AgentID)
	c <- http.StatusOK
	m <- []byte(fmt.Sprintf("Le votant %s a voté pour le ballot %s", req.AgentID, req.BallotID))
}

func (ba *BallotAgent) ContainVoter(voterID AgentID) bool {
	for _, id := range ba.voterID {
		if id == voterID {
			return true
		}
	}
	return false
}

func (ba *BallotAgent) HasVoted(voterID AgentID) bool {
	for _, id := range ba.HaveVoted {
		if id == voterID {
			return true
		}
	}
	return false
}
