package main

import (
	"fmt"
	"log"
	"net"
	"strings"
)

type server struct {
	rooms map[string]*room
	commands chan command
}

func newServer() *server {
	return &server{
		rooms: make(map[string]*room),
		commands: make(chan command),
	}
}

// run handles all incoming commands
func (s* server) run() {
	for cmd := range s.commands {
		switch(cmd.id) {
		case CMD_NICK:
			s.nick(cmd.client, cmd.args)
		case CMD_JOIN:
			s.join(cmd.client, cmd.args)
		case CMD_ROOMS:
			s.listRooms(cmd.client, cmd.args)
		case CMD_MSG:
			s.msg(cmd.client, cmd.args)
		case CMD_QUIT:
			s.quit(cmd.client, cmd.args)
		}
	}
}

func (s* server) newClient(conn net.Conn) {
	log.Printf("new client connected: %s", conn.LocalAddr().String())

	c := &client{
		conn: conn,
		nick: "anonymous",
		commands: s.commands,
	}

	c.readInput()
}

func (s* server) nick(c *client, args []string) {
	if(len(args) < 2) {
		c.msg("[server] Missing nickname")
		return
	}
	c.nick = args[1]
	c.msg(fmt.Sprintf("all right, I will call you %s", c.nick))
}

func (s* server) join(c *client, args []string) {
	if(len(args) < 2) {
		c.msg("[server] Missing name for room")
		return
	}
	name := args[1]
	r, ok := s.rooms[name]

	if(!ok) {
		r = &room{
			name: name,
			members: make(map[net.Addr]*client),
		}
		s.rooms[name] = r
	}

	c.joinRoom(r)
}

func (s* server) listRooms(c *client, args []string) {
	slc := make([]string, 0)
	for r := range s.rooms {
		slc = append(slc, r)
	}
	c.msg("Rooms: "+strings.Join(slc, ", "))
}



func (s* server) msg(c *client, args []string) {
	if len(args) < 2 {
		c.msg("[server] Empty message is not accepted")
	}
	if c.room == nil {
		c.msg(args[1])
		c.msg("[server] You should join a room")
		return
	}
	broadcast(c, args[1])
}

func (s* server) quit(c *client, args []string) {
	c.leaveRoom(c.room)
	c.msg("Leaving chat")
	addr := c.conn.LocalAddr()
	err := c.conn.Close()
	if err != nil {
		fmt.Println("error closing client ", addr, ":", c.nick, " connection")
		// Should we expose it to the client?
	}
	broadcast(c, "Chat left") // Print chat left anyway, connection loop is terminated (see client.go)
}


func broadcast(c *client, msg string) {
	for _, m := range c.room.members {
		if m == c {
			continue
		}
		m.msg(fmt.Sprintf("[room %s] (%s) %s", c.room.name, c.nick, msg))
	}
	c.msg(fmt.Sprintf("[room %s] (%s) %s", c.room.name, "You", msg))
}
