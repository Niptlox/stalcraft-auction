package models

import (
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"

	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)

	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type Item struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            int64                  `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Seed          string                 `protobuf:"bytes,2,opt,name=seed,proto3" json:"seed,omitempty"`
	Name          string                 `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Item) Reset() {
	*x = Item{}
	mi := &file_models_auction_model_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Item) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Item) ProtoMessage() {}

func (x *Item) ProtoReflect() protoreflect.Message {
	mi := &file_models_auction_model_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Item) Descriptor() ([]byte, []int) {
	return file_models_auction_model_proto_rawDescGZIP(), []int{0}
}

func (x *Item) GetId() int64 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *Item) GetSeed() string {
	if x != nil {
		return x.Seed
	}
	return ""
}

func (x *Item) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

type HistoryRecord struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Time          *timestamppb.Timestamp `protobuf:"bytes,1,opt,name=time,proto3" json:"time,omitempty"`
	Price         int64                  `protobuf:"varint,2,opt,name=price,proto3" json:"price,omitempty"`
	Amount        int32                  `protobuf:"varint,3,opt,name=amount,proto3" json:"amount,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *HistoryRecord) Reset() {
	*x = HistoryRecord{}
	mi := &file_models_auction_model_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *HistoryRecord) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*HistoryRecord) ProtoMessage() {}

func (x *HistoryRecord) ProtoReflect() protoreflect.Message {
	mi := &file_models_auction_model_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*HistoryRecord) Descriptor() ([]byte, []int) {
	return file_models_auction_model_proto_rawDescGZIP(), []int{1}
}

func (x *HistoryRecord) GetTime() *timestamppb.Timestamp {
	if x != nil {
		return x.Time
	}
	return nil
}

func (x *HistoryRecord) GetPrice() int64 {
	if x != nil {
		return x.Price
	}
	return 0
}

func (x *HistoryRecord) GetAmount() int32 {
	if x != nil {
		return x.Amount
	}
	return 0
}

var File_models_auction_model_proto protoreflect.FileDescriptor

const file_models_auction_model_proto_rawDesc = "" +
	"\n" +
	"\x1amodels/auction_model.proto\x12\x11auction.models.v1\x1a\x1fgoogle/protobuf/timestamp.proto\">\n" +
	"\x04Item\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\x03R\x02id\x12\x12\n" +
	"\x04seed\x18\x02 \x01(\tR\x04seed\x12\x12\n" +
	"\x04name\x18\x03 \x01(\tR\x04name\"m\n" +
	"\rHistoryRecord\x12.\n" +
	"\x04time\x18\x01 \x01(\v2\x1a.google.protobuf.TimestampR\x04time\x12\x14\n" +
	"\x05price\x18\x02 \x01(\x03R\x05price\x12\x16\n" +
	"\x06amount\x18\x03 \x01(\x05R\x06amountB9Z7github.com/Niptlox/stalcraft-auction/internal/pb/modelsb\x06proto3"

var (
	file_models_auction_model_proto_rawDescOnce sync.Once
	file_models_auction_model_proto_rawDescData []byte
)

func file_models_auction_model_proto_rawDescGZIP() []byte {
	file_models_auction_model_proto_rawDescOnce.Do(func() {
		file_models_auction_model_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_models_auction_model_proto_rawDesc), len(file_models_auction_model_proto_rawDesc)))
	})
	return file_models_auction_model_proto_rawDescData
}

var file_models_auction_model_proto_msgTypes = make([]protoimpl.MessageInfo, 2)
var file_models_auction_model_proto_goTypes = []any{
	(*Item)(nil),
	(*HistoryRecord)(nil),
	(*timestamppb.Timestamp)(nil),
}
var file_models_auction_model_proto_depIdxs = []int32{
	2,
	1,
	1,
	1,
	1,
	0,
}

func init() { file_models_auction_model_proto_init() }
func file_models_auction_model_proto_init() {
	if File_models_auction_model_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_models_auction_model_proto_rawDesc), len(file_models_auction_model_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   2,
			NumExtensions: 0,
			NumServices:   0,
		},
		GoTypes:           file_models_auction_model_proto_goTypes,
		DependencyIndexes: file_models_auction_model_proto_depIdxs,
		MessageInfos:      file_models_auction_model_proto_msgTypes,
	}.Build()
	File_models_auction_model_proto = out.File
	file_models_auction_model_proto_goTypes = nil
	file_models_auction_model_proto_depIdxs = nil
}
