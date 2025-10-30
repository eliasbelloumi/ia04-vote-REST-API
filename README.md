# [IA04] TD3 - Prise de décision collective et vote

Projet réalisé dans le cadre d'un TD d'IA04, cours sur les systèmes multi-agents, enseigné en Go à l'UTC, par  Elias Belloumi et Jules Taverne, étudiants en génie informatique.

### Sujet

Le but de ce TD est d'implémenter du bureau de vote. Les méthodes de vote implémentées sont disponibles dans le dossier comsoc. Sujet disponible [ici](https://github.com/adrsimon/voting-system-ia04/blob/main/sujet.md).

### Structure
- comsoc : contient les utilitaires à la construction des méthodes de vote
    - methods : contient les méthodes de votes
    - tests : contient des tests sur les méthodes de votes
- agt : contient l'agent serveur et les agents votants (qui peuvent soit voter, soit créer un vote)
- cmd : contient une implémentation du système avec une mise en pratique

### Installation

Méthode 2 :
- Créer un nouveau projet go : `mkdir projet && cd projet && go mod init projet`
- Récupérer le package dans le projet : `gitlab.utc.fr/ebelloum/ia04-vote@latest`
- Utilisez le package comme n'importe quel autre package go.

### Méthodes de vote implémentées
Vote par majorité, vote de Borda, vote par approbation, vote simple transférable, vote de Copeland.

### Description de l'API

| **Endpoint**   | **Description**                                                                                                                  | **Méthode** | **Entrée**                                                                             | **Sortie**                       |
|----------------|----------------------------------------------------------------------------------------------------------------------------------|-------------|----------------------------------------------------------------------------------------|----------------------------------|
**new_ballot** | Permet la création d'une nouvelle session de vote basée sur la règle "rule". "rule" doit être une valeur parmi {"majority","borda","approval", stv,copeland | POST        | {"rule": string,"deadline":string,"voter-ids":[]string,"#alts":int,"tie-break":[]int,} | {"ballot-id": string,}           |
| **vote**       | Permet à l'agent "agent-id" de voter avec les préférences "prefs" sur le vote "ballot-id". Il peut aussi ajouter des options utiles pour le vote par approbation| POST        | {"agent-id": string,"ballot-id":string,"prefs":[]int,"options":[]int,}                 | /                                |
| **result**     | Permet de récupérer le résultat du vote "ballot-id".                                                                             | POST        | {"ballot-id": string,}                                                                 | {"winner":int,"ranking":[]int} |

### Details d'implémentation


- new_ballot génère automatiquement les alternatives disponibles à partir du nombre d'alternatives envoyées. L'index commence à 1 et va jusqu'a la valeur de `alts`.
- Si l'alternative 0 est retournée, c'est que le vote ne présente pas de gagnant. Ce cas peut-être obtenu seulement par la méthode de Condorcet.
- Les ID des ballots sont gérés par le serveur, garantissant d'obtenir des identifiants uniques.
- Les personnes qui créent les votes, et votent, sont tous des voteragent. C'est l'utilisation de la méthode d'initialisation qui limite l'initalisation des attributs.

## Principaux types
Les principaux types utilisés dans ce projet pour définir les agents sont les suivants :
### Rest Server Agent

```go
type RestServerAgent struct {
	mu     sync.Mutex
	id     string
	addr   string
	ballot map[string]*BallotAgent
	count  int
}
```

Ce type représente le serveur de vote. Il contient la liste des votes crées sur le serveur, ainsi qu'un compteur pour gérer les ID des votes. Il contient aussi son adresse.
  
### Ballot Agent

```go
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
```

Représente une session de vote. Il contient la liste des votants qui ont votés, leurs préférences, la liste des candidats, la règle de vote, le tiebreak, et la deadline.

### Les agents votants

Les agents votants peuvent: créer un vote, en demander le résultats ou voter pour un vote (même si ils n'en sont pas les créateurs).

Ils ont un identifiant qui est utilisé pour vérifier si ils ont le droit de voter/ ont déjà voté. Cependant, il n'y a pas de contrainte d'unicité. On peut donc avoir deux agents avec le même id mais pas les mêmes préférences. L'adresse mémoire garantit l'unicité.

```go
type Agent struct {
	ID    AgentID
	Prefs []cs.Alternative // liste des préférences, utile pour les agents votants
	url   string           // url et port du serveur
}
```
.


## Test du module

Un fichier launch-server.go dans le dossier cmd permet de tester le fonctionnement en faisant intéragir des agents votants et l'agent serveur
