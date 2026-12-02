package main

type commandID int

const (
	_ commandID = iota // reserve 0 for invalid values
	CMD_NICK
	CMD_JOIN
	CMD_ROOMS
	CMD_MSG
	CMD_QUIT
)

type command struct {
	id commandID
	client* client
	args []string
}
