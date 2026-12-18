package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

type Edge struct {
	U, V int
}

type PullRequest struct {
	SenderVal float64
	Reply     chan float64
}

type NodeCommand struct {
	InitiateWith int  
	GetValue     bool 
}

func gossipNode(
	id int,
	initVal float64,
	inboxes []chan PullRequest,
	cmdChan <-chan NodeCommand,
	stepDone chan<- struct{},
	finalVal chan<- float64,
) {
	val := initVal
	myInbox := inboxes[id]

	for {
		select {
		case req := <-myInbox:
			avg := (val + req.SenderVal) / 2.0
			val = avg
			req.Reply <- avg

		case cmd, ok := <-cmdChan:
			if !ok {
				return
			}
			if cmd.GetValue {
				finalVal <- val
				return
			}
			replyCh := make(chan float64, 1)
			inboxes[cmd.InitiateWith] <- PullRequest{
				SenderVal: val,
				Reply:     replyCh,
			}
			val = <-replyCh
			stepDone <- struct{}{}
		}
	}
}

func main() {
	var n, m, k int
	if _, err := fmt.Scan(&n, &m, &k); err != nil {
		return
	}

	initialValues := make([]float64, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&initialValues[i])
	}

	edges := make([]Edge, m)
	for i := 0; i < m; i++ {
		fmt.Scan(&edges[i].U, &edges[i].V)
	}

	inboxes := make([]chan PullRequest, n)
	cmdChans := make([]chan NodeCommand, n)
	finalChans := make([]chan float64, n)

	for i := 0; i < n; i++ {
		inboxes[i] = make(chan PullRequest, 1)
		cmdChans[i] = make(chan NodeCommand)
		finalChans[i] = make(chan float64, 1)
	}

	stepDone := make(chan struct{})

	for i := 0; i < n; i++ {
		go gossipNode(i, initialValues[i], inboxes, cmdChans[i], stepDone, finalChans[i])
	}

	if m > 0 {
		for step := 0; step < k; step++ {
			e := edges[rand.Intn(m)]
			cmdChans[e.U] <- NodeCommand{InitiateWith: e.V}
			<-stepDone
		}
	}

	results := make([]float64, n)
	for i := 0; i < n; i++ {
		cmdChans[i] <- NodeCommand{GetValue: true}
		results[i] = <-finalChans[i]
	}

	const eps = 1e-4
	converged := true
	for i := 1; i < n; i++ {
		if math.Abs(results[i]-results[0]) > eps {
			converged = false
			break
		}
	}

	if converged {
		fmt.Printf("Consens: %.4f\n", results[0])
	} else {
		out := make([]string, n)
		for i, v := range results {
			out[i] = fmt.Sprintf("%.4f", v)
		}
		fmt.Println(strings.Join(out, " "))
	}
}