package main

import (
	"context"

	pb "github.com/nezhahq/agent/proto"
)

// gRPC Go ClientStream does not allow concurrent SendMsg calls. The retained
// dashboard-delivered upgrade task shares one IOStream between keepalive
// frames and protocol frames, so all sends go through ioStreamWriteOwner.
type ioStreamSender interface {
	Send(*pb.IOStreamData) error
}

type fsTransferStream interface {
	ioStreamSender
	Recv() (*pb.IOStreamData, error)
}

// drainToEOF discards frames until the peer closes the stream. The dashboard
// closes the stream after reading the final result, which surfaces as io.EOF.
func drainToEOF(stream pb.NezhaService_IOStreamClient) {
	for {
		if _, err := stream.Recv(); err != nil {
			return
		}
	}
}

// streamWithSerialSender exposes a stream as fsTransferStream while routing
// every Send through the serialized sender (keepalive included). Recv still
// passes straight through to the underlying stream.
type streamWithSerialSender struct {
	stream pb.NezhaService_IOStreamClient
	sender ioStreamSender
}

func (s streamWithSerialSender) Context() context.Context { return s.stream.Context() }

func (s streamWithSerialSender) Send(d *pb.IOStreamData) error {
	return s.sender.Send(d)
}

func (s streamWithSerialSender) Recv() (*pb.IOStreamData, error) {
	return s.stream.Recv()
}
