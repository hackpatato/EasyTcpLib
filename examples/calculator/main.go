// Each connection carries one expression and one server-computed reply.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/hackpatato/EaysTcpLib"
	"github.com/hackpatato/EaysTcpLib/examples/internal/demo"
)

var config = eaystcp.MessageConfig{MaxBytes: 128, Timeout: 10 * time.Second}

func main() {
	server := flag.Bool("server", false, "serve one request per connection until Ctrl+C")
	addr := flag.String("addr", "127.0.0.1:8445", "TCP address")
	flag.Parse()
	if *server {
		if err := serve(*addr); err != nil {
			log.Fatal(err)
		}
		return
	}
	if flag.NArg() != 3 {
		log.Fatal("usage: calculator [flags] -- 6 '*' 7")
	}
	reply, err := request(*addr, strings.Join(flag.Args(), " "))
	if err != nil {
		log.Fatal(err)
	}
	quoted := strconv.Quote(reply)
	fmt.Println(quoted[1 : len(quoted)-1])
}

func request(addr, expr string) (string, error) {
	c, err := demo.Dial(addr, config)
	if err != nil {
		return "", err
	}
	defer c.Close()
	if err := c.Send([]byte(expr)); err != nil {
		return "", err
	}
	reply, err := c.Receive()
	return string(reply), err
}

func serve(addr string) error {
	l, err := eaystcp.Listen(addr, "cert.pem", "key.pem")
	if err != nil {
		return err
	}
	defer l.Close()
	fmt.Println("Listening / Dinleniyor", l.Addr())
	for {
		c, err := l.AcceptMessages(config)
		if err != nil {
			return err
		}
		// Sequential by design. A failed client only ends its own request.
		if err := handle(c); err != nil {
			log.Print(err)
		}
	}
}

func handle(c *eaystcp.MessageConn) error {
	defer c.Close()
	msg, err := c.Receive()
	if err != nil {
		return err
	}
	return c.Send([]byte(calculate(string(msg))))
}

func calculate(expr string) string {
	fields := strings.Fields(expr)
	if len(fields) != 3 {
		return "ERR syntax"
	}
	a, errA := strconv.ParseFloat(fields[0], 64)
	b, errB := strconv.ParseFloat(fields[2], 64)
	if errA != nil || errB != nil || !finite(a) || !finite(b) {
		return "ERR number"
	}
	var result float64
	switch fields[1] {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			return "ERR division by zero"
		}
		result = a / b
	default:
		return "ERR operator"
	}
	if !finite(result) {
		return "ERR overflow"
	}
	return "OK " + strconv.FormatFloat(result, 'g', -1, 64)
}

func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }
