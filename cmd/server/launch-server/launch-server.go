package main

import (
	"fmt"
	"time"

	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/agt"
	"gitlab.utc.fr/ebelloum/ia04-vote/pkg/comsoc"
)

func main() {

	rsa := agt.NewRestServerAgent(":8080")
	go rsa.Start()

	a := agt.NewAgent("1", nil, "http://localhost:8080")
	i := make([]*agt.Agent, 3)
	i[1] = agt.NewAgent("5", []comsoc.Alternative{2, 1}, "http://localhost:8080")
	i[0] = agt.NewAgent("4", []comsoc.Alternative{1, 2}, "http://localhost:8080")
	i[2] = agt.NewAgent("6", []comsoc.Alternative{2, 1}, "http://localhost:8080")

	// création des channels pour communiquer avec les agents
	chanA := make(chan error)
	chanB := make(chan string)
	defer close(chanA)
	defer close(chanB)

	go a.DoRequestNewBallot("copeland", time.Now().Add(2*time.Second), []agt.AgentID{"2", "3", "4", "5", "6"}, 2, []comsoc.Alternative{1, 2}, chanA, chanB) // lanchement d'une goroutine pour créer un ballot

	err := <-chanA
	idBallot := ""
	if err == nil { // si aucune erreur n'a été détecté, lit la valeur de l'id ballot (forcément renvoyée)
		idBallot = <-chanB
		fmt.Println("Le ballot", idBallot, "a bien été crée")
	} else {
		fmt.Println(err) // non-interruption du programme car les autres requetes vont simplement recevoir des erreurs
	}

	for _, agenti := range i { // pour chaque agent votant

		channel := make(chan error) // creation d'un nouveau channel
		go agenti.DoRequestVote(idBallot, nil, channel)
		err := <-channel // lecture de l'erreur
		if err == nil {
			fmt.Println("L'agent", agenti.ID, "a bien voté") // si pas d'erreur, confirmation
		} else {
			fmt.Println(err)
		}

	}

	channelWin := make(chan string, 2) // buffer de taille 2 pour que le channel puisse envoyer toutes les informations d'un coup
	defer close(channelWin)
	time.Sleep(3 * time.Second)

	go a.DoResultRequest(idBallot, chanA, channelWin) // recuperation du resultat (ou de l'erreur)

	err = <-chanA

	if err == nil {
		winner := <-channelWin
		ranking := <-channelWin
		fmt.Println(winner, "a gagné.", "Le classement est", ranking)
	} else {
		fmt.Println(err)
	}

	fmt.Scanln()
}
