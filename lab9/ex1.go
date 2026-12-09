package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	NOOP = 0
	INS  = 1
	DEL  = 2
)

type Op struct {
	kind   int
	pos    int
	ch     rune
	client int
}

func transform(a, b Op) Op {
	if a.kind == NOOP || b.kind == NOOP {
		return a
	}

	if a.kind == INS && b.kind == INS {
		if b.pos < a.pos || (b.pos == a.pos && b.client < a.client) {
			a.pos++
		}
	} else if a.kind == INS && b.kind == DEL {
		if b.pos < a.pos {
			a.pos--
		}
	} else if a.kind == DEL && b.kind == INS {
		if b.pos <= a.pos {
			a.pos++
		}
	} else if a.kind == DEL && b.kind == DEL {
		if b.pos < a.pos {
			a.pos--
		} else if b.pos == a.pos {
			return Op{kind: NOOP, client: a.client}
		}
	}
	return a
}

func apply(doc []rune, op Op) []rune {
	if op.kind == INS {
		doc = append(doc, 0)
		copy(doc[op.pos+1:], doc[op.pos:])
		doc[op.pos] = op.ch
	} else if op.kind == DEL {
		doc = append(doc[:op.pos], doc[op.pos+1:]...)
	}
	return doc
}

const (
	LOCAL  = 0
	REMOTE = 1
	SYNC   = 2
	READ   = 3
	SUBMIT = 4
)

type Msg struct {
	kind  int
	op    Op
	from  int
	reply chan string
}

func send(ch chan Msg, m Msg) string {
	m.reply = make(chan string)
	ch <- m
	return <-m.reply
}

type Client struct {
	id     int
	doc    []rune
	buffer []Op
	inbox  chan Msg
	server chan Msg
}

func (c *Client) receive(op Op) {
	newBuf := []Op{}
	for _, local := range c.buffer {
		newBuf = append(newBuf, transform(local, op))
		op = transform(op, local)
	}
	c.buffer = newBuf
	c.doc = apply(c.doc, op)
}

func (c *Client) run() {
	for m := range c.inbox {
		switch m.kind {
		case LOCAL:
			c.doc = apply(c.doc, m.op)
			c.buffer = append(c.buffer, m.op)
		case REMOTE:
			c.receive(m.op)
		case READ:
			m.reply <- string(c.doc)
			continue
		case SYNC:
			for _, op := range c.buffer {
				send(c.server, Msg{kind: SUBMIT, op: op, from: c.id})
			}
			c.buffer = nil
		}
		m.reply <- ""
	}
}

func server(inbox chan Msg, clients []chan Msg) {
	doc := []rune{}
	for m := range inbox {
		doc = apply(doc, m.op)
		for i := 0; i < len(clients); i++ {
			if i != m.from {
				send(clients[i], Msg{kind: REMOTE, op: m.op})
			}
		}
		m.reply <- ""
	}
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, m int
	fmt.Fscan(in, &n, &m)

	serverCh := make(chan Msg)
	clients := make([]chan Msg, n)
	for i := 0; i < n; i++ {
		clients[i] = make(chan Msg)
		c := &Client{id: i, inbox: clients[i], server: serverCh}
		go c.run()
	}
	go server(serverCh, clients)

	for k := 0; k < m; k++ {
		var cmd string
		if _, err := fmt.Fscan(in, &cmd); err != nil {
			break
		}

		var id, pos int
		switch cmd {
		case "INS":
			var s string
			fmt.Fscan(in, &id, &pos, &s)
			op := Op{kind: INS, pos: pos, ch: []rune(s)[0], client: id}
			send(clients[id], Msg{kind: LOCAL, op: op})
		case "DEL":
			fmt.Fscan(in, &id, &pos)
			op := Op{kind: DEL, pos: pos, client: id}
			send(clients[id], Msg{kind: LOCAL, op: op})
		case "READ":
			fmt.Fscan(in, &id)
			doc := send(clients[id], Msg{kind: READ})
			fmt.Fprintf(out, "\"%s\"\n", doc)
		case "SYNC":
			for i := 0; i < n; i++ {
				send(clients[i], Msg{kind: SYNC})
			}
		}
	}
}
