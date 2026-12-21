/**
 * This programs echoes any arguments supplied.
 */
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println(strings.Join(os.Args[1:], ", "))
}
