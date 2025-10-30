package agt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc/methods"
)

var SWFMap = map[string]func(comsoc.Profile, ...int) (comsoc.Count, error){
	"majority": methods.MajoritySWF,
	"borda":    methods.BordaSWF,
	"approval": methods.ApprovalSWF,
	"stv":      methods.STVSWF,
	"copeland": methods.CopelandSWF,
}

type RestServerAgent struct {
	mu     sync.Mutex
	id     string
	addr   string
	ballot map[string]*BallotAgent
	count  int
}

type NewBallotResponse struct {
	BallotID string `json:"ballot-id"`
}
type ResultResponse struct {
	Winner  comsoc.Alternative   `json:"winner"`
	Ranking []comsoc.Alternative `json:"ranking"`
}

func NewRestServerAgent(addr string) *RestServerAgent {
	return &RestServerAgent{id: addr, addr: addr, ballot: make(map[string]*BallotAgent), count: 0}
}

// Test de la méthode
func (rsa *RestServerAgent) checkMethod(method string, w http.ResponseWriter, r *http.Request) bool {
	if r.Method != method {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "method %q not allowed", r.Method)
		return false
	}
	return true
}

func (rsa *RestServerAgent) decodeNewBallotRequest(r *http.Request) (req NewBallotRequest, err error) {
	buf := new(bytes.Buffer)
	buf.ReadFrom(r.Body)
	err = json.Unmarshal(buf.Bytes(), &req)
	return
}

func (rsa *RestServerAgent) decodeNewVoteRequest(r *http.Request) (req VoteRequest, err error) {
	buf := new(bytes.Buffer)
	buf.ReadFrom(r.Body)
	err = json.Unmarshal(buf.Bytes(), &req)
	return
}

func (rsa *RestServerAgent) decodeResultRequest(r *http.Request) (req ResultRequest, err error) {
	buf := new(bytes.Buffer)
	buf.ReadFrom(r.Body)
	err = json.Unmarshal(buf.Bytes(), &req)
	return
}

func (rsa *RestServerAgent) newBallot(w http.ResponseWriter, r *http.Request) {
	if !rsa.checkMethod("POST", w, r) {
		return
	}
	// décodage de la requête
	req, err := rsa.decodeNewBallotRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, err.Error())
		return
	}
	// on verification que alt > 0
	if req.Alts <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Alts must be positive"))
		return
	}
	// on vérifie qu'il y a au moins 1 votant
	if len(req.VoterID) <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Ballot must contain at least 1 voter"))
		return
	}
	// on vérifie sur tiebreak contient bien tt les alts
	if len(req.Tiebreak) != req.Alts {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Tiebreak length must be equal to 'alt'"))
	}
	// on vérifie sur deadline est bien au format RFC3339
	decodedDeadline, deadlineErr := time.Parse(time.RFC3339, req.Deadline)
	if deadlineErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Deadline isn't RFC339 format"))
		return
	}
	// on vérifie si deadline n'est pas antérieur à la data actuelle
	if time.Now().After(decodedDeadline) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Deadline is anterior to current date"))
		return
	}
	// on vérifie si la méthode de vote existe
	if SWFMap[req.Rule] == nil {
		w.WriteHeader(http.StatusNotImplemented)
		w.Write([]byte("Voting rule isn't implemented"))
		return
	}

	rsa.mu.Lock()
	defer rsa.mu.Unlock()
	// création du nouveau ballot
	rsa.count++
	TB := comsoc.TieBreakFactory(req.Tiebreak)
	SWF := comsoc.SWFFactory(SWFMap[req.Rule], TB)
	SCF := comsoc.SCFFactory(SWF, TB)

	altsList := comsoc.GenerateSequence(1, req.Alts)

	newBallot := NewBallotAgent(fmt.Sprintf("ballot-%d", rsa.count), req.Rule, SWF, SCF, decodedDeadline, req.VoterID, []AgentID{}, comsoc.Profile{}, altsList, []int{})

	rsa.ballot[newBallot.BallotID] = newBallot

	// creation de l'objet JSON renvoyé
	ballotResponse := NewBallotResponse{BallotID: newBallot.BallotID}
	serial, _ := json.Marshal(ballotResponse)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(serial)

}

func (rsa *RestServerAgent) vote(w http.ResponseWriter, r *http.Request) {
	if !rsa.checkMethod("POST", w, r) {
		return
	}
	// décodage de la requête
	req, err := rsa.decodeNewVoteRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, err.Error())
		return
	}
	// on vérifie si le ballot existe
	if rsa.ballot[req.BallotID] == nil {
		w.WriteHeader(http.StatusNotImplemented)
		w.Write([]byte("Ballot doesn't exist"))
		return
	}

	currentBallot := rsa.ballot[req.BallotID]
	c := make(chan int)
	msg := make(chan []byte)
	go currentBallot.vote(req, c, msg)
	val := <-c
	msgVal := <-msg

	w.WriteHeader(val)
	w.Write(msgVal)
}

func (rsa *RestServerAgent) result(w http.ResponseWriter, r *http.Request) {
	if !rsa.checkMethod("POST", w, r) {
		return
	}
	// décodage de la requête
	req, err := rsa.decodeResultRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	// on vérifie si le ballot existe
	if rsa.ballot[req.BallotID] == nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("Ballot doesn't exist"))
		return
	}
	current_ballot := rsa.ballot[req.BallotID]

	// on vérifie si la deadline n'est pas dépassée
	if time.Now().Before(current_ballot.Deadline) {
		w.WriteHeader(http.StatusTooEarly)
		w.Write([]byte("Deadline hasn't passed yet"))
		return
	}
	// on vérifie si au moins 1 vote a été fait
	if len(current_ballot.Profile) == 0 {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("No vote has been made yet"))
		return
	}
	ranking, swfErr := current_ballot.SWFRule(current_ballot.Profile, current_ballot.Thresholds...)
	if swfErr != nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, swfErr.Error())
	}

	winner, scfErr := current_ballot.SCFRule(current_ballot.Profile, current_ballot.Thresholds...)
	if scfErr != nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, scfErr.Error())
		return
	}
	res := ResultResponse{Winner: winner, Ranking: ranking}
	serial, _ := json.Marshal(&res)
	w.WriteHeader(http.StatusOK)
	w.Write(serial)

}

func (rsa *RestServerAgent) Start() {
	// création du multiplexer
	mux := http.NewServeMux()
	mux.HandleFunc("/new_ballot", rsa.newBallot)
	mux.HandleFunc("/vote", rsa.vote)
	mux.HandleFunc("/result", rsa.result)

	// création du serveur http
	s := &http.Server{
		Addr:           rsa.addr,
		Handler:        mux,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20}

	// lancement du serveur
	log.Println("Listening on", rsa.addr)
	go log.Fatal(s.ListenAndServe())
}
