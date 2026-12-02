package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

type Sender interface{ Send(string) error }
type Recorder struct{ Messages []string }

func (r *Recorder) Send(s string) error { r.Messages = append(r.Messages, s); return nil }
func (r *Recorder) Reset()              { r.Messages = nil }

var _ Sender = (*Recorder)(nil)

func notify(s Sender) error { return s.Send("report ready") }

type DeliveryError struct{}

func (*DeliveryError) Error() string { return "delivery failed" }
func badResult() error               { var e *DeliveryError; return e }
func goodResult() error              { return nil }

type Label struct{ Text string }

func (l Label) String() string { return l.Text }

var _ fmt.Stringer = Label{}
var _ fmt.Stringer = (*Label)(nil)

func report(w io.Writer) error { _, err := fmt.Fprintln(w, "report ready"); return err }
func main() {
	var r Recorder
	r.Send("direct call") // compiler implicitly takes &r
	r.Reset()
	// notify(r) // intentionally invalid: Send has a pointer receiver
	if err := notify(&r); err != nil {
		panic(err)
	}
	fmt.Println("recorded:", r.Messages)
	if len(r.Messages) != 1 || r.Messages[0] != "report ready" {
		panic("unexpected recording")
	}
	var s Sender = &r
	fmt.Printf("dynamic type: %T\n", s)
	// s.Reset() // intentionally invalid: not in Sender's method set
	var empty Sender
	var p *Recorder
	var typed Sender = p
	fmt.Println("empty is nil:", empty == nil)
	fmt.Println("typed nil is nil:", typed == nil)
	fmt.Println("bad error is nil:", badResult() == nil)
	fmt.Println("good error is nil:", goodResult() == nil)
	if empty != nil || typed == nil || badResult() == nil || goodResult() != nil {
		panic("unexpected nil semantics")
	}
	var label fmt.Stringer = Label{"original"}
	fmt.Println("label:", label.String())
	var b bytes.Buffer
	if err := report(&b); err != nil {
		panic(err)
	}
	if b.String() != "report ready\n" {
		panic("unexpected report")
	}
	fmt.Print("buffer: ", b.String())
	if err := report(os.Stdout); err != nil {
		panic(err)
	}
}
