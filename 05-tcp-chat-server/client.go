package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

type client struct {
	conn net.Conn
	nick string
	room* room
	commands chan<- command
}


func (c *client) readInput() {
	for {
		msg, err := bufio.NewReader(c.conn).ReadString('\n')
		if err != nil {
			log.Printf("data from client %v - %v did not finish with a delimiter", c.nick, c.conn.LocalAddr().String()) // The delimiter refers to the line break ('\n')
			return // Should we continue instead?
		}

		msg = strings.Trim(msg, "\r\n")

		args := strings.Split(msg, " ")
		cmd := strings.TrimSpace(args[0])

		switch(cmd) {
		case "/nick":
			c.commands <- command{
				id: CMD_NICK,
				client: c,
				args: args,
			}
		case "/join":
			c.commands <- command{
				id: CMD_JOIN,
				client: c,
				args: args,
			}
		case "/room":
			c.commands <- command{
				id: CMD_ROOMS,
				client: c,
				args: args,
			}
		case "/msg":
			c.commands <- command{
				id: CMD_MSG,
				client: c,
				args: args,
			}
		case "/quit":
			c.commands <- command{
				id: CMD_QUIT,
				client: c,
				args: args,
			}
			return
		default:
			c.err(fmt.Errorf("unknown command: %s", cmd))
		}
	}
}

func (c *client) err(err error) {
	c.conn.Write([]byte("ERR: " + err.Error() + "\n"))
}

func (c *client) msg(msg string) {
	c.conn.Write([]byte("> " + msg + "\n"))
}

func (c *client) leaveRoom(r *room) {
	if r == nil {
		return
	}
	addr := c.conn.RemoteAddr()
	_, ok := r.members[addr]
	if !ok {
		c.room = nil
		c.msg(fmt.Sprintf("You left room %s", r.name))
		return
	}
	c.msg(fmt.Sprintf("You left room %s", r.name))
	delete(r.members, addr)
	c.room = nil
}

func (c *client) joinRoom(r *room) {
	c.leaveRoom(c.room)
	c.room = r
	r.members[c.conn.RemoteAddr()] = c
	c.msg(fmt.Sprintf("You are now in room %s", r.name))
}
