package main

import (
	"fmt"
	"math/rand"
)

type Message struct {
	From int
}

type NodeStatus struct {
	ID       int
	Infected bool
}

func node(
	id int,
	neighbors []int,
	infected bool,
	inboxes []chan Message,
	pushCh <-chan struct{},
	pushDone chan<- int,
	updateCh <-chan struct{},
	statusCh chan<- NodeStatus,
) {
	for range pushCh {
		sent := 0
		if infected && len(neighbors) > 0 {
			target := neighbors[rand.Intn(len(neighbors))]
			inboxes[target] <- Message{From: id}
			sent = 1
		}
		pushDone <- sent

		<-updateCh
		for len(inboxes[id]) > 0 {
			<-inboxes[id]
			infected = true
		}
		statusCh <- NodeStatus{ID: id, Infected: infected}
	}
}

func main() {
	var n, m, s int
	if _, err := fmt.Scan(&n, &m, &s); err != nil {
		return
	}

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	if n <= 1 {
		fmt.Println(0)
		fmt.Println(0)
		return
	}

	inboxes := make([]chan Message, n)
	for i := 0; i < n; i++ {
		inboxes[i] = make(chan Message, n)
	}

	pushCh := make(chan struct{})
	pushDone := make(chan int, n)
	updateCh := make(chan struct{})
	statusCh := make(chan NodeStatus, n)

	for i := 0; i < n; i++ {
		go node(i, adj[i], i == s, inboxes, pushCh, pushDone, updateCh, statusCh)
	}

	rounds, totalMessages, infectedCount := 0, 0, 1

	for infectedCount < n {
		rounds++

		for i := 0; i < n; i++ {
			pushCh <- struct{}{}
		}
		for i := 0; i < n; i++ {
			totalMessages += <-pushDone
		}

		for i := 0; i < n; i++ {
			updateCh <- struct{}{}
		}
		infectedCount = 0
		for i := 0; i < n; i++ {
			if (<-statusCh).Infected {
				infectedCount++
			}
		}
	}

	close(pushCh)
	close(updateCh)

	fmt.Println(rounds)
	fmt.Println(totalMessages)
}