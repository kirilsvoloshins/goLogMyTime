package utils

import "goLogMyTime/types"

func IsTaskValid(ticket types.Ticket, title string) bool {
	return len(ticket) != 0 && len(title) != 0
}
