package client

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/roachadam/mimicry/internal/rpc/pb"
	"github.com/roachadam/mimicry/internal/rpc/wire"
)

// TestContinuedReplyHostile checks that a core's continued Hello reply
// the client must refuse fails New at once: one longer than maxContinued
// (with no DATA behind it, reading it would stall), one whose DATA is
// itself a continued reply, and one of exactly maxContinued whose DATA
// ends short, which is read (the bound is inclusive) and fails reading.
func TestContinuedReplyHostile(t *testing.T) {
	nested, err := proto.Marshal(&pb.Reply{
		Continued: 5,
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		n    uint32
		data []byte
		// want is in the error, if set.
		want string
	}{
		{
			name: "too long",
			n:    maxContinued + 1,
		},
		{
			name: "continued again",
			n:    uint32(len(nested)),
			data: nested,
		},
		{
			name: "at the bound",
			n:    maxContinued,
			data: []byte("short"),
			want: "reading a continued message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := net.Pipe()

			core, err := wire.NewConn(b, wire.Config{
				Role: wire.RoleCore,
			})
			if err != nil {
				t.Fatal(err)
			}

			defer func() {
				_ = core.Close()
			}()

			go func() {
				st, err := core.Accept(context.Background())
				if err != nil {
					return
				}

				head, _ := proto.Marshal(&pb.Reply{
					Continued: tt.n,
				})
				if st.WriteReply(head, false) != nil {
					return
				}

				if tt.data != nil {
					_, _ = st.Write(tt.data)
					_ = st.CloseWrite()
				}
			}()

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()

			done := make(chan error, 1)

			go func() {
				c, err := New(ctx, a, Config{})
				if err == nil {
					c.Close()
				}

				done <- err
			}()

			select {
			case err := <-done:
				if err == nil {
					t.Fatal("New accepted the reply")
				}

				if !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("New: %v, want %q", err, tt.want)
				}

			case <-time.After(5 * time.Second):
				_ = core.Close()
				_ = a.Close()

				t.Fatal("New stalled reading the reply")
			}
		})
	}
}

// TestContinuedEventHostile checks that a reverse call whose continued
// Event the client must refuse is reset unanswered, and never reaches
// Verify: one longer than maxContinued (with no DATA behind it, reading it
// would stall), and one whose DATA is itself a continued Event.
func TestContinuedEventHostile(t *testing.T) {
	nested, err := proto.Marshal(&pb.Event{
		Continued: 5,
		Event: &pb.Event_VerifyConnection{
			VerifyConnection: &pb.VerifyConnection{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		n    uint32
		data []byte
	}{
		{
			name: "too long",
			n:    maxContinued + 1,
		},
		{
			name: "continued again",
			n:    uint32(len(nested)),
			data: nested,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, b := net.Pipe()

			core, err := wire.NewConn(b, wire.Config{
				Role: wire.RoleCore,
			})
			if err != nil {
				t.Fatal(err)
			}

			defer func() {
				_ = core.Close()
			}()

			go func() {
				st, err := core.Accept(context.Background())
				if err != nil {
					return
				}

				hello, _ := proto.Marshal(&pb.Reply{
					Result: &pb.Reply_Hello{
						Hello: &pb.HelloReply{},
					},
				})

				_ = st.WriteReply(hello, true)
			}()

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()

			verified := make(chan struct{}, 1)

			c, err := New(ctx, a, Config{
				Verify: func(context.Context, *pb.VerifyConnection) *pb.Error {
					verified <- struct{}{}

					return nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			head, _ := proto.Marshal(&pb.Event{
				Continued: tt.n,
			})

			// The client may reset the stream before Open returns: that is
			// the refusal this test wants, so it ends the same way as a
			// failed Reply.
			st, err := core.Open(ctx, head, false)
			if err != nil {
				if _, ok := errors.AsType[*wire.RemoteError](err); !ok {
					t.Fatal(err)
				}
			} else {
				if tt.data != nil {
					_, _ = st.Write(tt.data)
					_ = st.CloseWrite()
				}

				done := make(chan error, 1)

				go func() {
					_, err := st.Reply()
					done <- err
				}()

				select {
				case err := <-done:
					if err == nil {
						t.Fatal("the client answered the reverse call")
					}

				case <-time.After(5 * time.Second):
					t.Fatal("the client stalled reading the event")
				}
			}

			select {
			case <-verified:
				t.Fatal("the client passed the event to Verify")
			default:
			}
		})
	}
}
