package auction_api

import (
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"

	models "github.com/Niptlox/stalcraft-auction/internal/pb/models"
	_ "google.golang.org/genproto/googleapis/api/annotations"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)

	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type GetItemsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetItemsRequest) Reset() {
	*x = GetItemsRequest{}
	mi := &file_auction_api_auction_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetItemsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetItemsRequest) ProtoMessage() {}

func (x *GetItemsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetItemsRequest) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{0}
}

type GetItemsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Items         []*models.Item         `protobuf:"bytes,1,rep,name=items,proto3" json:"items,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetItemsResponse) Reset() {
	*x = GetItemsResponse{}
	mi := &file_auction_api_auction_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetItemsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetItemsResponse) ProtoMessage() {}

func (x *GetItemsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetItemsResponse) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{1}
}

func (x *GetItemsResponse) GetItems() []*models.Item {
	if x != nil {
		return x.Items
	}
	return nil
}

type GetItemHistoryRequest struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	ItemId         int64                  `protobuf:"varint,1,opt,name=item_id,json=itemId,proto3" json:"item_id,omitempty"`
	Limit          int32                  `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
	TimestampLeft  *timestamppb.Timestamp `protobuf:"bytes,3,opt,name=timestamp_left,json=timestampLeft,proto3" json:"timestamp_left,omitempty"`
	TimestampRight *timestamppb.Timestamp `protobuf:"bytes,4,opt,name=timestamp_right,json=timestampRight,proto3" json:"timestamp_right,omitempty"`
	Offset         int32                  `protobuf:"varint,5,opt,name=offset,proto3" json:"offset,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *GetItemHistoryRequest) Reset() {
	*x = GetItemHistoryRequest{}
	mi := &file_auction_api_auction_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetItemHistoryRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetItemHistoryRequest) ProtoMessage() {}

func (x *GetItemHistoryRequest) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetItemHistoryRequest) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{2}
}

func (x *GetItemHistoryRequest) GetItemId() int64 {
	if x != nil {
		return x.ItemId
	}
	return 0
}

func (x *GetItemHistoryRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *GetItemHistoryRequest) GetTimestampLeft() *timestamppb.Timestamp {
	if x != nil {
		return x.TimestampLeft
	}
	return nil
}

func (x *GetItemHistoryRequest) GetTimestampRight() *timestamppb.Timestamp {
	if x != nil {
		return x.TimestampRight
	}
	return nil
}

func (x *GetItemHistoryRequest) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

type GetItemHistoryResponse struct {
	state         protoimpl.MessageState  `protogen:"open.v1"`
	Records       []*models.HistoryRecord `protobuf:"bytes,1,rep,name=records,proto3" json:"records,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetItemHistoryResponse) Reset() {
	*x = GetItemHistoryResponse{}
	mi := &file_auction_api_auction_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetItemHistoryResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetItemHistoryResponse) ProtoMessage() {}

func (x *GetItemHistoryResponse) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetItemHistoryResponse) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{3}
}

func (x *GetItemHistoryResponse) GetRecords() []*models.HistoryRecord {
	if x != nil {
		return x.Records
	}
	return nil
}

type HistoryRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Limit         int32                  `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
	TimestampLeft *timestamppb.Timestamp `protobuf:"bytes,3,opt,name=timestamp_left,json=timestampLeft,proto3" json:"timestamp_left,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *HistoryRequest) Reset() {
	*x = HistoryRequest{}
	mi := &file_auction_api_auction_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *HistoryRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*HistoryRequest) ProtoMessage() {}

func (x *HistoryRequest) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*HistoryRequest) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{4}
}

func (x *HistoryRequest) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *HistoryRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *HistoryRequest) GetTimestampLeft() *timestamppb.Timestamp {
	if x != nil {
		return x.TimestampLeft
	}
	return nil
}

type CollectHistoryBatchRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Items         []*HistoryRequest      `protobuf:"bytes,1,rep,name=items,proto3" json:"items,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CollectHistoryBatchRequest) Reset() {
	*x = CollectHistoryBatchRequest{}
	mi := &file_auction_api_auction_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CollectHistoryBatchRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CollectHistoryBatchRequest) ProtoMessage() {}

func (x *CollectHistoryBatchRequest) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CollectHistoryBatchRequest) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{5}
}

func (x *CollectHistoryBatchRequest) GetItems() []*HistoryRequest {
	if x != nil {
		return x.Items
	}
	return nil
}

type CollectHistoryBatchResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RequestId     string                 `protobuf:"bytes,1,opt,name=request_id,json=requestId,proto3" json:"request_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CollectHistoryBatchResponse) Reset() {
	*x = CollectHistoryBatchResponse{}
	mi := &file_auction_api_auction_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CollectHistoryBatchResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CollectHistoryBatchResponse) ProtoMessage() {}

func (x *CollectHistoryBatchResponse) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CollectHistoryBatchResponse) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{6}
}

func (x *CollectHistoryBatchResponse) GetRequestId() string {
	if x != nil {
		return x.RequestId
	}
	return ""
}

type GetCollectionStatusRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RequestId     string                 `protobuf:"bytes,1,opt,name=request_id,json=requestId,proto3" json:"request_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetCollectionStatusRequest) Reset() {
	*x = GetCollectionStatusRequest{}
	mi := &file_auction_api_auction_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetCollectionStatusRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetCollectionStatusRequest) ProtoMessage() {}

func (x *GetCollectionStatusRequest) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetCollectionStatusRequest) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{7}
}

func (x *GetCollectionStatusRequest) GetRequestId() string {
	if x != nil {
		return x.RequestId
	}
	return ""
}

type CollectionItem struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Status        string                 `protobuf:"bytes,2,opt,name=status,proto3" json:"status,omitempty"`
	Received      int32                  `protobuf:"varint,3,opt,name=received,proto3" json:"received,omitempty"`
	Error         string                 `protobuf:"bytes,4,opt,name=error,proto3" json:"error,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CollectionItem) Reset() {
	*x = CollectionItem{}
	mi := &file_auction_api_auction_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CollectionItem) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CollectionItem) ProtoMessage() {}

func (x *CollectionItem) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CollectionItem) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{8}
}

func (x *CollectionItem) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *CollectionItem) GetStatus() string {
	if x != nil {
		return x.Status
	}
	return ""
}

func (x *CollectionItem) GetReceived() int32 {
	if x != nil {
		return x.Received
	}
	return 0
}

func (x *CollectionItem) GetError() string {
	if x != nil {
		return x.Error
	}
	return ""
}

type GetCollectionStatusResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RequestId     string                 `protobuf:"bytes,1,opt,name=request_id,json=requestId,proto3" json:"request_id,omitempty"`
	Items         []*CollectionItem      `protobuf:"bytes,2,rep,name=items,proto3" json:"items,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetCollectionStatusResponse) Reset() {
	*x = GetCollectionStatusResponse{}
	mi := &file_auction_api_auction_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetCollectionStatusResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetCollectionStatusResponse) ProtoMessage() {}

func (x *GetCollectionStatusResponse) ProtoReflect() protoreflect.Message {
	mi := &file_auction_api_auction_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetCollectionStatusResponse) Descriptor() ([]byte, []int) {
	return file_auction_api_auction_proto_rawDescGZIP(), []int{9}
}

func (x *GetCollectionStatusResponse) GetRequestId() string {
	if x != nil {
		return x.RequestId
	}
	return ""
}

func (x *GetCollectionStatusResponse) GetItems() []*CollectionItem {
	if x != nil {
		return x.Items
	}
	return nil
}

var File_auction_api_auction_proto protoreflect.FileDescriptor

const file_auction_api_auction_proto_rawDesc = "" +
	"\n" +
	"\x19auction_api/auction.proto\x12\x12auction.service.v1\x1a\x1amodels/auction_model.proto\x1a\x1cgoogle/api/annotations.proto\x1a\x1fgoogle/protobuf/timestamp.proto\"\x11\n" +
	"\x0fGetItemsRequest\"A\n" +
	"\x10GetItemsResponse\x12-\n" +
	"\x05items\x18\x01 \x03(\v2\x17.auction.models.v1.ItemR\x05items\"\xe6\x01\n" +
	"\x15GetItemHistoryRequest\x12\x17\n" +
	"\aitem_id\x18\x01 \x01(\x03R\x06itemId\x12\x14\n" +
	"\x05limit\x18\x02 \x01(\x05R\x05limit\x12A\n" +
	"\x0etimestamp_left\x18\x03 \x01(\v2\x1a.google.protobuf.TimestampR\rtimestampLeft\x12C\n" +
	"\x0ftimestamp_right\x18\x04 \x01(\v2\x1a.google.protobuf.TimestampR\x0etimestampRight\x12\x16\n" +
	"\x06offset\x18\x05 \x01(\x05R\x06offset\"T\n" +
	"\x16GetItemHistoryResponse\x12:\n" +
	"\arecords\x18\x01 \x03(\v2 .auction.models.v1.HistoryRecordR\arecords\"y\n" +
	"\x0eHistoryRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x14\n" +
	"\x05limit\x18\x02 \x01(\x05R\x05limit\x12A\n" +
	"\x0etimestamp_left\x18\x03 \x01(\v2\x1a.google.protobuf.TimestampR\rtimestampLeft\"V\n" +
	"\x1aCollectHistoryBatchRequest\x128\n" +
	"\x05items\x18\x01 \x03(\v2\".auction.service.v1.HistoryRequestR\x05items\"<\n" +
	"\x1bCollectHistoryBatchResponse\x12\x1d\n" +
	"\n" +
	"request_id\x18\x01 \x01(\tR\trequestId\";\n" +
	"\x1aGetCollectionStatusRequest\x12\x1d\n" +
	"\n" +
	"request_id\x18\x01 \x01(\tR\trequestId\"j\n" +
	"\x0eCollectionItem\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x16\n" +
	"\x06status\x18\x02 \x01(\tR\x06status\x12\x1a\n" +
	"\breceived\x18\x03 \x01(\x05R\breceived\x12\x14\n" +
	"\x05error\x18\x04 \x01(\tR\x05error\"v\n" +
	"\x1bGetCollectionStatusResponse\x12\x1d\n" +
	"\n" +
	"request_id\x18\x01 \x01(\tR\trequestId\x128\n" +
	"\x05items\x18\x02 \x03(\v2\".auction.service.v1.CollectionItemR\x05items2\xd5\x04\n" +
	"\x0eAuctionService\x12\xa4\x01\n" +
	"\x13GetCollectionStatus\x12..auction.service.v1.GetCollectionStatusRequest\x1a/.auction.service.v1.GetCollectionStatusResponse\",\x82\xd3\xe4\x93\x02&\x12$/api/v1/history/collect/{request_id}\x12l\n" +
	"\bGetItems\x12#.auction.service.v1.GetItemsRequest\x1a$.auction.service.v1.GetItemsResponse\"\x15\x82\xd3\xe4\x93\x02\x0f\x12\r/api/v1/items\x12\x90\x01\n" +
	"\x0eGetItemHistory\x12).auction.service.v1.GetItemHistoryRequest\x1a*.auction.service.v1.GetItemHistoryResponse\"'\x82\xd3\xe4\x93\x02!\x12\x1f/api/v1/items/{item_id}/history\x12\x9a\x01\n" +
	"\x13CollectHistoryBatch\x12..auction.service.v1.CollectHistoryBatchRequest\x1a/.auction.service.v1.CollectHistoryBatchResponse\"\"\x82\xd3\xe4\x93\x02\x1c:\x01*\"\x17/api/v1/history/collectB>Z<github.com/Niptlox/stalcraft-auction/internal/pb/auction_apib\x06proto3"

var (
	file_auction_api_auction_proto_rawDescOnce sync.Once
	file_auction_api_auction_proto_rawDescData []byte
)

func file_auction_api_auction_proto_rawDescGZIP() []byte {
	file_auction_api_auction_proto_rawDescOnce.Do(func() {
		file_auction_api_auction_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_auction_api_auction_proto_rawDesc), len(file_auction_api_auction_proto_rawDesc)))
	})
	return file_auction_api_auction_proto_rawDescData
}

var file_auction_api_auction_proto_msgTypes = make([]protoimpl.MessageInfo, 10)
var file_auction_api_auction_proto_goTypes = []any{
	(*GetItemsRequest)(nil),
	(*GetItemsResponse)(nil),
	(*GetItemHistoryRequest)(nil),
	(*GetItemHistoryResponse)(nil),
	(*HistoryRequest)(nil),
	(*CollectHistoryBatchRequest)(nil),
	(*CollectHistoryBatchResponse)(nil),
	(*GetCollectionStatusRequest)(nil),
	(*CollectionItem)(nil),
	(*GetCollectionStatusResponse)(nil),
	(*models.Item)(nil),
	(*timestamppb.Timestamp)(nil),
	(*models.HistoryRecord)(nil),
}
var file_auction_api_auction_proto_depIdxs = []int32{
	10,
	11,
	11,
	12,
	11,
	4,
	8,
	7,
	0,
	2,
	5,
	9,
	1,
	3,
	6,
	11,
	7,
	7,
	7,
	0,
}

func init() { file_auction_api_auction_proto_init() }
func file_auction_api_auction_proto_init() {
	if File_auction_api_auction_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_auction_api_auction_proto_rawDesc), len(file_auction_api_auction_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   10,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_auction_api_auction_proto_goTypes,
		DependencyIndexes: file_auction_api_auction_proto_depIdxs,
		MessageInfos:      file_auction_api_auction_proto_msgTypes,
	}.Build()
	File_auction_api_auction_proto = out.File
	file_auction_api_auction_proto_goTypes = nil
	file_auction_api_auction_proto_depIdxs = nil
}
