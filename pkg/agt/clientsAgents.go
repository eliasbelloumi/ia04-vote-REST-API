package agt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	cs "gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

type AgentID string

type Agent struct {
	ID    AgentID
	Prefs []cs.Alternative // liste des préférences, utile pour les agents votants
	url   string           // url du serveur
}

type AgentI interface {
	Equal(ag AgentI) bool
	DeepEqual(ag AgentI) bool
	Clone() AgentI
	String() string
	Prefers(a cs.Alternative, b cs.Alternative) bool
	Start()
}

func (ag Agent) Prefers(a cs.Alternative, b cs.Alternative) bool {
	return cs.IsPref(a, b, ag.Prefs)
}

func (ag Agent) Clone() Agent {
	item := new(Agent)
	item.ID = ag.ID
	copy(item.Prefs, ag.Prefs)
	item.url = ag.url
	return *item
}

func (a Agent) Equal(ag Agent) bool {
	return &ag == &a
}

func (a Agent) DeepEqual(ag Agent) bool {
	pref := slices.Equal(a.Prefs, ag.Prefs)
	id := a.ID == ag.ID
	url := a.url == ag.url

	return pref && id && url
}

func (a Agent) String() string {
	prefstr := []string{}
	for _, val := range a.Prefs {
		text := strconv.Itoa(int(val))
		prefstr = append(prefstr, text)
	}
	return string("ID:" + string(a.ID) + "\n" + "Prefs:" + strings.Join(prefstr, ",") + "\n")
}

func NewAgent(ID AgentID, Prefs []cs.Alternative, url string) *Agent {
	return &Agent{ID, Prefs, url}
}

func (rca *Agent) DoRequestNewBallot(rule string, deadline time.Time, voter_ids []AgentID, alts int, tie_break []cs.Alternative, c chan error, cForID chan string) {
	// convertir la date au bon format

	requete := NewBallotRequest{
		Rule:     rule,                          // vérifier que la règle existe
		Deadline: deadline.Format(time.RFC3339), // formate la date (en RFC3339)
		VoterID:  voter_ids,                     // ajoute les noms des votants qui ont le droit de voter pour ce suffrage
		Alts:     alts,                          // liste les alternatives
		Tiebreak: tie_break,                     // ajout du tie break
	}

	url := rca.url + "/new_ballot"
	data, _ := json.Marshal(requete)

	// envoi de la requête au serveur
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))

	if err != nil {
		c <- err // retourne la string vide et l'erreur
		return
	}
	if resp.StatusCode != http.StatusCreated {
		// si il le code renvoyé n'est pas StatusCreated, la fonction renverra la string vide avec la description de l'erreur envoyée par le serveur
		err = fmt.Errorf("[%d] %s", resp.StatusCode, rca.getError(resp))
		c <- err
		return
	}
	//si il n'y a pas d'erreurs, traite la réponse
	r := new(NewBallotResponse)
	iden := rca.treatResponse(resp, r) // obtention de la slice de string contenant les informations sur notre ballot
	if iden == nil {
		c <- fmt.Errorf("erreur")
		return
	}
	c <- err // retourne l'identifiant du ballot et envoie nil (puis qu'il n'y a pas eu d'erreur, dans le channel)
	cForID <- iden[0]
}

func (rca *Agent) treatResponse(r *http.Response, res RequeteInfos) []string {
	// Traite la réponse
	defer r.Body.Close()

	buf := new(bytes.Buffer)       // Création d'un buffer
	_, err := buf.ReadFrom(r.Body) // Lit depuis la http response
	if err != nil {
		return nil // retourne nil si il y a une erreur
	}

	err = json.Unmarshal(buf.Bytes(), &res) // Met dans res le JSON équivalent au body de r
	if err != nil {
		return nil //si il y a une erreur
	}

	return res.attributPertinent()
}

func (rca *Agent) getError(r *http.Response) string {
	//traite la réponse
	defer r.Body.Close()
	buf := new(bytes.Buffer)       //creation d'un buffer
	_, err := buf.ReadFrom(r.Body) //lit depuis la http response
	if err != nil {
		return "Error occured"
	}
	return buf.String()
}

func (rca *Agent) DoRequestVote(BallotID string, Options []int, c chan error) {
	// convertir la date au bon format
	if rca == nil {
		c <- fmt.Errorf("l'agent n'est pas initialisé")
		return
	}
	requete := VoteRequest{
		AgentID:  rca.ID, // l'agent ajoute sont identifiant
		BallotID: BallotID,
		Prefs:    rca.Prefs, // l'agent emet ses preferences
		Options:  Options,
	}

	// sérialisation de la requête
	url := rca.url + "/vote"
	data, _ := json.Marshal(requete)

	// envoi de la requête
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))

	// traitement de la réponse
	if err != nil {
		c <- err
		return
	}
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("[%d] %s", resp.StatusCode, rca.getError(resp))
		c <- err // retourne la string vide et la description de l'erreur
		return
	}

	c <- nil // retourne la confirmation d'ajout (pas d'erreur)

}

func (rca *Agent) DoResultRequest(idBallot string, c chan error, cForWin chan string) {
	var requete ResultRequest
	if idBallot != "" {
		requete = ResultRequest{BallotID: idBallot}
	} else {
		c <- fmt.Errorf("Erreur")
		return
	}
	// sérialisation de la requête
	url := rca.url + "/result"
	data, _ := json.Marshal(requete)

	// envoi de la requête
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))

	// traitement de la réponse
	if err != nil {
		c <- err
		return
	}
	if resp.StatusCode != http.StatusOK {
		// gestion et retour des erreurs
		err = fmt.Errorf("[%d] %s", resp.StatusCode, rca.getError(resp))
		c <- err
		return
	}

	r := new(ResultResponse)
	iden := rca.treatResponse(resp, r)
	if iden == nil {
		c <- fmt.Errorf("erreur inconnue")
		return
	}

	cForWin <- iden[0]
	cForWin <- iden[1]
	c <- nil // retourne le gagnant, le classement
}
