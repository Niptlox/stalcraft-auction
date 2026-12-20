package auction_api

import (
	context "context"

	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	AuctionService_GetCollectionStatus_FullMethodName = "/auction.service.v1.AuctionService/GetCollectionStatus"
	AuctionService_GetItems_FullMethodName            = "/auction.service.v1.AuctionService/GetItems"
	AuctionService_GetItemHistory_FullMethodName      = "/auction.service.v1.AuctionService/GetItemHistory"
	AuctionService_CollectHistoryBatch_FullMethodName = "/auction.service.v1.AuctionService/CollectHistoryBatch"
)

type AuctionServiceClient interface {
	GetCollectionStatus(ctx context.Context, in *GetCollectionStatusRequest, opts ...grpc.CallOption) (*GetCollectionStatusResponse, error)
	GetItems(ctx context.Context, in *GetItemsRequest, opts ...grpc.CallOption) (*GetItemsResponse, error)
	GetItemHistory(ctx context.Context, in *GetItemHistoryRequest, opts ...grpc.CallOption) (*GetItemHistoryResponse, error)
	CollectHistoryBatch(ctx context.Context, in *CollectHistoryBatchRequest, opts ...grpc.CallOption) (*CollectHistoryBatchResponse, error)
}

type auctionServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewAuctionServiceClient(cc grpc.ClientConnInterface) AuctionServiceClient {
	return &auctionServiceClient{cc}
}

func (c *auctionServiceClient) GetCollectionStatus(ctx context.Context, in *GetCollectionStatusRequest, opts ...grpc.CallOption) (*GetCollectionStatusResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetCollectionStatusResponse)
	err := c.cc.Invoke(ctx, AuctionService_GetCollectionStatus_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *auctionServiceClient) GetItems(ctx context.Context, in *GetItemsRequest, opts ...grpc.CallOption) (*GetItemsResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetItemsResponse)
	err := c.cc.Invoke(ctx, AuctionService_GetItems_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *auctionServiceClient) GetItemHistory(ctx context.Context, in *GetItemHistoryRequest, opts ...grpc.CallOption) (*GetItemHistoryResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetItemHistoryResponse)
	err := c.cc.Invoke(ctx, AuctionService_GetItemHistory_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *auctionServiceClient) CollectHistoryBatch(ctx context.Context, in *CollectHistoryBatchRequest, opts ...grpc.CallOption) (*CollectHistoryBatchResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CollectHistoryBatchResponse)
	err := c.cc.Invoke(ctx, AuctionService_CollectHistoryBatch_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type AuctionServiceServer interface {
	GetCollectionStatus(context.Context, *GetCollectionStatusRequest) (*GetCollectionStatusResponse, error)
	GetItems(context.Context, *GetItemsRequest) (*GetItemsResponse, error)
	GetItemHistory(context.Context, *GetItemHistoryRequest) (*GetItemHistoryResponse, error)
	CollectHistoryBatch(context.Context, *CollectHistoryBatchRequest) (*CollectHistoryBatchResponse, error)
	mustEmbedUnimplementedAuctionServiceServer()
}

type UnimplementedAuctionServiceServer struct{}

func (UnimplementedAuctionServiceServer) GetCollectionStatus(context.Context, *GetCollectionStatusRequest) (*GetCollectionStatusResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetCollectionStatus not implemented")
}
func (UnimplementedAuctionServiceServer) GetItems(context.Context, *GetItemsRequest) (*GetItemsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetItems not implemented")
}
func (UnimplementedAuctionServiceServer) GetItemHistory(context.Context, *GetItemHistoryRequest) (*GetItemHistoryResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetItemHistory not implemented")
}
func (UnimplementedAuctionServiceServer) CollectHistoryBatch(context.Context, *CollectHistoryBatchRequest) (*CollectHistoryBatchResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CollectHistoryBatch not implemented")
}
func (UnimplementedAuctionServiceServer) mustEmbedUnimplementedAuctionServiceServer() {}
func (UnimplementedAuctionServiceServer) testEmbeddedByValue()                        {}

type UnsafeAuctionServiceServer interface {
	mustEmbedUnimplementedAuctionServiceServer()
}

func RegisterAuctionServiceServer(s grpc.ServiceRegistrar, srv AuctionServiceServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&AuctionService_ServiceDesc, srv)
}

func _AuctionService_GetCollectionStatus_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetCollectionStatusRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AuctionServiceServer).GetCollectionStatus(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AuctionService_GetCollectionStatus_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AuctionServiceServer).GetCollectionStatus(ctx, req.(*GetCollectionStatusRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AuctionService_GetItems_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetItemsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AuctionServiceServer).GetItems(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AuctionService_GetItems_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AuctionServiceServer).GetItems(ctx, req.(*GetItemsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AuctionService_GetItemHistory_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetItemHistoryRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AuctionServiceServer).GetItemHistory(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AuctionService_GetItemHistory_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AuctionServiceServer).GetItemHistory(ctx, req.(*GetItemHistoryRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AuctionService_CollectHistoryBatch_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CollectHistoryBatchRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AuctionServiceServer).CollectHistoryBatch(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AuctionService_CollectHistoryBatch_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AuctionServiceServer).CollectHistoryBatch(ctx, req.(*CollectHistoryBatchRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var AuctionService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "auction.service.v1.AuctionService",
	HandlerType: (*AuctionServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetCollectionStatus",
			Handler:    _AuctionService_GetCollectionStatus_Handler,
		},
		{
			MethodName: "GetItems",
			Handler:    _AuctionService_GetItems_Handler,
		},
		{
			MethodName: "GetItemHistory",
			Handler:    _AuctionService_GetItemHistory_Handler,
		},
		{
			MethodName: "CollectHistoryBatch",
			Handler:    _AuctionService_CollectHistoryBatch_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "auction_api/auction.proto",
}
