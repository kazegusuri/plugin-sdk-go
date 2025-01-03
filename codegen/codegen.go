package codegen

import (
	"context"

	"github.com/newmo-oss/sqlc-plugin-sdk-go/internal/rpc"
	pb "github.com/newmo-oss/sqlc-plugin-sdk-go/plugin"
)

type Handler func(context.Context, *pb.GenerateRequest) (*pb.GenerateResponse, error)

func Run(h Handler) {
	rpc.Handle(&server{handler: h})
}
