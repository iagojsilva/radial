package server

import (
	"fmt"
)

func Serve(port int) error {
	fmt.Printf("Serving the application on port %d\n", port)
	return nil
}
