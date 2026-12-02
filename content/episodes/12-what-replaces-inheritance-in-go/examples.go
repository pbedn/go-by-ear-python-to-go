package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
)

type Report struct{}

func (Report) Title() string    { return "plain" }
func (r Report) Render() string { return "Report: " + r.Title() }

type SalesReport struct{ Report }

func (SalesReport) Title() string { return "sales" }

type Counter struct{ N int }

func (c *Counter) Increment() { c.N++ }
func (c Counter) Count() int  { return c.N }

type ValueCounter struct{ Counter }
type PointerCounter struct{ *Counter }
type Incrementer interface{ Increment() }

var _ Incrementer = (*ValueCounter)(nil)
var _ Incrementer = PointerCounter{}

type Sender interface{ Send(string) error }
type MemorySender struct{ Messages []string }

func (s *MemorySender) Send(msg string) error { s.Messages = append(s.Messages, msg); return nil }

type Notifier struct{ sender Sender }

func (n Notifier) Notify(msg string) error { return n.sender.Send("notice: " + msg) }

type A struct{}

func (A) Reset() string { return "A" }

type B struct{}

func (B) Reset() string { return "B" }

type Both struct {
	A
	B
}

func check(ok bool) {
	if !ok {
		panic("unexpected result")
	}
}
func main() {
	s := SalesReport{}
	check(s.Title() == "sales" && s.Render() == "Report: plain")
	fmt.Println(s.Title(), s.Render())
	v := ValueCounter{}
	v.Increment()
	_, implements := any(v).(Incrementer)
	check(v.Count() == 1 && !implements)
	p := PointerCounter{&Counter{}}
	var i Incrementer = p
	i.Increment()
	check(p.Count() == 1)
	fmt.Println("value implements Incrementer:", implements, "; pointer embedding count:", p.Count())
	b := Both{}
	check(b.A.Reset() == "A" && b.B.Reset() == "B")
	fmt.Println(b.A.Reset(), b.B.Reset())
	sender := &MemorySender{}
	n := Notifier{sender: sender}
	if err := n.Notify("ready"); err != nil {
		panic(err)
	}
	check(len(sender.Messages) == 1 && sender.Messages[0] == "notice: ready")
	fmt.Println(sender.Messages[0])
	var out bytes.Buffer
	rw := bufio.NewReadWriter(bufio.NewReader(strings.NewReader("hello")), bufio.NewWriter(&out))
	var _ io.ReadWriter = rw
	data, err := io.ReadAll(rw)
	if err != nil {
		panic(err)
	}
	if _, err := rw.Write(data); err != nil {
		panic(err)
	}
	if err := rw.Flush(); err != nil {
		panic(err)
	}
	check(out.String() == "hello")
	fmt.Println(out.String())
}
