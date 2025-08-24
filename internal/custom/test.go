package custom

import (
	"bytes"
	"fmt"
	"net/http"
	"reflect"
	"sync"
	"testing"
	"unsafe"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/runtime/protoimpl"
)

// MakeRecommenderRequest creates and sends a recommender request.
func MakeRecommenderRequest() (*http.Response, error) {
	// Create a mock request with correct types (int64)
	mockRequest := &RecommenderRequest{
		WidgetUuids:     []string{"1001", "1002"}, // Widget IDs as int64
		WidgetItemCount: []int64{10, 10},          // Counts as int64
		ScreenWidth:     1920,
		ScreenHeight:    1080,
		Dauid:           "test-uuid",
		RequestId:       "test-request-1",
		ItemsInRows:     []int64{1, 1},
		MediaUuid:       "EEE",
	}

	// Serialize request to protobuf
	reqBytes, err := proto.Marshal(mockRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Make actual HTTP call
	return http.Post("https://api-recommender.digities.io/api/v1/recommend", "application/x-protobuf", bytes.NewReader(reqBytes))
}

func TestApi(t *testing.T) {
	resp, err := MakeRecommenderRequest()
	if err != nil {
		t.Fatalf("MakeRecommenderRequest failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status OK; got %v", resp.Status)
	}
}

const (
	// Verify that this generated code is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// Verify that runtime/protoimpl is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type SpendType int32

const (
	SpendType_CPC SpendType = 0
)

// Enum value maps for SpendType.
var (
	SpendType_name = map[int32]string{
		0: "CPC",
	}
	SpendType_value = map[string]int32{
		"CPC": 0,
	}
)

func (x SpendType) Enum() *SpendType {
	p := new(SpendType)
	*p = x
	return p
}

func (x SpendType) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (SpendType) Descriptor() protoreflect.EnumDescriptor {
	return file_v1_recommender_proto_enumTypes[0].Descriptor()
}

func (SpendType) Type() protoreflect.EnumType {
	return &file_v1_recommender_proto_enumTypes[0]
}

func (x SpendType) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

// Deprecated: Use SpendType.Descriptor instead.
func (SpendType) EnumDescriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{0}
}

type DeviceType int32

const (
	DeviceType_DESKTOP DeviceType = 0
	DeviceType_MOBILE  DeviceType = 1
)

// Enum value maps for DeviceType.
var (
	DeviceType_name = map[int32]string{
		0: "DESKTOP",
		1: "MOBILE",
	}
	DeviceType_value = map[string]int32{
		"DESKTOP": 0,
		"MOBILE":  1,
	}
)

func (x DeviceType) Enum() *DeviceType {
	p := new(DeviceType)
	*p = x
	return p
}

func (x DeviceType) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (DeviceType) Descriptor() protoreflect.EnumDescriptor {
	return file_v1_recommender_proto_enumTypes[1].Descriptor()
}

func (DeviceType) Type() protoreflect.EnumType {
	return &file_v1_recommender_proto_enumTypes[1]
}

func (x DeviceType) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

// Deprecated: Use DeviceType.Descriptor instead.
func (DeviceType) EnumDescriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{1}
}

type OsType int32

const (
	OsType_IOS     OsType = 0
	OsType_ANDROID OsType = 1
	OsType_WINDOWS OsType = 2
	OsType_LINUX   OsType = 3
	OsType_MAC     OsType = 4
)

// Enum value maps for OsType.
var (
	OsType_name = map[int32]string{
		0: "IOS",
		1: "ANDROID",
		2: "WINDOWS",
		3: "LINUX",
		4: "MAC",
	}
	OsType_value = map[string]int32{
		"IOS":     0,
		"ANDROID": 1,
		"WINDOWS": 2,
		"LINUX":   3,
		"MAC":     4,
	}
)

func (x OsType) Enum() *OsType {
	p := new(OsType)
	*p = x
	return p
}

func (x OsType) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (OsType) Descriptor() protoreflect.EnumDescriptor {
	return file_v1_recommender_proto_enumTypes[2].Descriptor()
}

func (OsType) Type() protoreflect.EnumType {
	return &file_v1_recommender_proto_enumTypes[2]
}

func (x OsType) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

// Deprecated: Use OsType.Descriptor instead.
func (OsType) EnumDescriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{2}
}

type UtmPlatforms int32

const (
	UtmPlatforms_NETWORK UtmPlatforms = 0
)

// Enum value maps for UtmPlatforms.
var (
	UtmPlatforms_name = map[int32]string{
		0: "NETWORK",
	}
	UtmPlatforms_value = map[string]int32{
		"NETWORK": 0,
	}
)

func (x UtmPlatforms) Enum() *UtmPlatforms {
	p := new(UtmPlatforms)
	*p = x
	return p
}

func (x UtmPlatforms) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (UtmPlatforms) Descriptor() protoreflect.EnumDescriptor {
	return file_v1_recommender_proto_enumTypes[3].Descriptor()
}

func (UtmPlatforms) Type() protoreflect.EnumType {
	return &file_v1_recommender_proto_enumTypes[3]
}

func (x UtmPlatforms) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

// Deprecated: Use UtmPlatforms.Descriptor instead.
func (UtmPlatforms) EnumDescriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{3}
}

type AdTargetType int32

const (
	AdTargetType_TARGETING   AdTargetType = 0
	AdTargetType_RETARGETING AdTargetType = 1
	AdTargetType_ALL         AdTargetType = 2
)

// Enum value maps for AdTargetType.
var (
	AdTargetType_name = map[int32]string{
		0: "TARGETING",
		1: "RETARGETING",
		2: "ALL",
	}
	AdTargetType_value = map[string]int32{
		"TARGETING":   0,
		"RETARGETING": 1,
		"ALL":         2,
	}
)

func (x AdTargetType) Enum() *AdTargetType {
	p := new(AdTargetType)
	*p = x
	return p
}

func (x AdTargetType) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (AdTargetType) Descriptor() protoreflect.EnumDescriptor {
	return file_v1_recommender_proto_enumTypes[4].Descriptor()
}

func (AdTargetType) Type() protoreflect.EnumType {
	return &file_v1_recommender_proto_enumTypes[4]
}

func (x AdTargetType) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

// Deprecated: Use AdTargetType.Descriptor instead.
func (AdTargetType) EnumDescriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{4}
}

type WidgetType int32

const (
	WidgetType_NATIVE WidgetType = 0
	WidgetType_BANNER WidgetType = 1
)

// Enum value maps for WidgetType.
var (
	WidgetType_name = map[int32]string{
		0: "NATIVE",
		1: "BANNER",
	}
	WidgetType_value = map[string]int32{
		"NATIVE": 0,
		"BANNER": 1,
	}
)

func (x WidgetType) Enum() *WidgetType {
	p := new(WidgetType)
	*p = x
	return p
}

func (x WidgetType) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (WidgetType) Descriptor() protoreflect.EnumDescriptor {
	return file_v1_recommender_proto_enumTypes[5].Descriptor()
}

func (WidgetType) Type() protoreflect.EnumType {
	return &file_v1_recommender_proto_enumTypes[5]
}

func (x WidgetType) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

// Deprecated: Use WidgetType.Descriptor instead.
func (WidgetType) EnumDescriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{5}
}

type CustomConfig struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Config        map[string]string      `protobuf:"bytes,1,rep,name=config,proto3" json:"config,omitempty" protobuf_key:"bytes,1,opt,name=key" protobuf_val:"bytes,2,opt,name=value"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CustomConfig) Reset() {
	*x = CustomConfig{}
	mi := &file_v1_recommender_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CustomConfig) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CustomConfig) ProtoMessage() {}

func (x *CustomConfig) ProtoReflect() protoreflect.Message {
	mi := &file_v1_recommender_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use CustomConfig.ProtoReflect.Descriptor instead.
func (*CustomConfig) Descriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{0}
}

func (x *CustomConfig) GetConfig() map[string]string {
	if x != nil {
		return x.Config
	}
	return nil
}

type Recomad struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	RecomadUuid    string                 `protobuf:"bytes,1,opt,name=recomad_uuid,json=recomadUuid,proto3" json:"recomad_uuid,omitempty"`
	ImpressionUuid string                 `protobuf:"bytes,2,opt,name=impression_uuid,json=impressionUuid,proto3" json:"impression_uuid,omitempty"`
	ClickUuid      string                 `protobuf:"bytes,3,opt,name=click_uuid,json=clickUuid,proto3" json:"click_uuid,omitempty"`
	Title          string                 `protobuf:"bytes,4,opt,name=title,proto3" json:"title,omitempty"`
	ImageUrl       string                 `protobuf:"bytes,5,opt,name=image_url,json=imageUrl,proto3" json:"image_url,omitempty"`
	ImageExtension string                 `protobuf:"bytes,6,opt,name=image_extension,json=imageExtension,proto3" json:"image_extension,omitempty"`
	LandingUrl     string                 `protobuf:"bytes,7,opt,name=landing_url,json=landingUrl,proto3" json:"landing_url,omitempty"`
	ImageBaseUrl   string                 `protobuf:"bytes,8,opt,name=image_base_url,json=imageBaseUrl,proto3" json:"image_base_url,omitempty"`
	ActionText     string                 `protobuf:"bytes,9,opt,name=action_text,json=actionText,proto3" json:"action_text,omitempty"`
	ColorHex       string                 `protobuf:"bytes,10,opt,name=color_hex,json=colorHex,proto3" json:"color_hex,omitempty"`
	ImpressionUrl  string                 `protobuf:"bytes,11,opt,name=impression_url,json=impressionUrl,proto3" json:"impression_url,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *Recomad) Reset() {
	*x = Recomad{}
	mi := &file_v1_recommender_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Recomad) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Recomad) ProtoMessage() {}

func (x *Recomad) ProtoReflect() protoreflect.Message {
	mi := &file_v1_recommender_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use Recomad.ProtoReflect.Descriptor instead.
func (*Recomad) Descriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{1}
}

func (x *Recomad) GetRecomadUuid() string {
	if x != nil {
		return x.RecomadUuid
	}
	return ""
}

func (x *Recomad) GetImpressionUuid() string {
	if x != nil {
		return x.ImpressionUuid
	}
	return ""
}

func (x *Recomad) GetClickUuid() string {
	if x != nil {
		return x.ClickUuid
	}
	return ""
}

func (x *Recomad) GetTitle() string {
	if x != nil {
		return x.Title
	}
	return ""
}

func (x *Recomad) GetImageUrl() string {
	if x != nil {
		return x.ImageUrl
	}
	return ""
}

func (x *Recomad) GetImageExtension() string {
	if x != nil {
		return x.ImageExtension
	}
	return ""
}

func (x *Recomad) GetLandingUrl() string {
	if x != nil {
		return x.LandingUrl
	}
	return ""
}

func (x *Recomad) GetImageBaseUrl() string {
	if x != nil {
		return x.ImageBaseUrl
	}
	return ""
}

func (x *Recomad) GetActionText() string {
	if x != nil {
		return x.ActionText
	}
	return ""
}

func (x *Recomad) GetColorHex() string {
	if x != nil {
		return x.ColorHex
	}
	return ""
}

func (x *Recomad) GetImpressionUrl() string {
	if x != nil {
		return x.ImpressionUrl
	}
	return ""
}

type WidgetData struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	WidgetUuid    string                 `protobuf:"bytes,1,opt,name=widget_uuid,json=widgetUuid,proto3" json:"widget_uuid,omitempty"`
	RecomadList   []*Recomad             `protobuf:"bytes,2,rep,name=recomad_list,json=recomadList,proto3" json:"recomad_list,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *WidgetData) Reset() {
	*x = WidgetData{}
	mi := &file_v1_recommender_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *WidgetData) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*WidgetData) ProtoMessage() {}

func (x *WidgetData) ProtoReflect() protoreflect.Message {
	mi := &file_v1_recommender_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use WidgetData.ProtoReflect.Descriptor instead.
func (*WidgetData) Descriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{2}
}

func (x *WidgetData) GetWidgetUuid() string {
	if x != nil {
		return x.WidgetUuid
	}
	return ""
}

func (x *WidgetData) GetRecomadList() []*Recomad {
	if x != nil {
		return x.RecomadList
	}
	return nil
}

type RecommenderRequest struct {
	state                protoimpl.MessageState `protogen:"open.v1"`
	MediaUuid            string                 `protobuf:"bytes,1,opt,name=media_uuid,json=mediaUuid,proto3" json:"media_uuid,omitempty"`
	WidgetUuids          []string               `protobuf:"bytes,2,rep,name=widget_uuids,json=widgetUuids,proto3" json:"widget_uuids,omitempty"`
	WidgetItemCount      []int64                `protobuf:"varint,3,rep,packed,name=widget_item_count,json=widgetItemCount,proto3" json:"widget_item_count,omitempty"`
	RequestId            string                 `protobuf:"bytes,4,opt,name=request_id,json=requestId,proto3" json:"request_id,omitempty"`
	ScreenWidth          int64                  `protobuf:"varint,5,opt,name=screen_width,json=screenWidth,proto3" json:"screen_width,omitempty"`
	ScreenHeight         int64                  `protobuf:"varint,6,opt,name=screen_height,json=screenHeight,proto3" json:"screen_height,omitempty"`
	DeviceType           DeviceType             `protobuf:"varint,7,opt,name=device_type,json=deviceType,proto3,enum=proto.network_recommender_proto.v1.DeviceType" json:"device_type,omitempty"`
	OsType               OsType                 `protobuf:"varint,8,opt,name=os_type,json=osType,proto3,enum=proto.network_recommender_proto.v1.OsType" json:"os_type,omitempty"`
	Dauid                string                 `protobuf:"bytes,9,opt,name=dauid,proto3" json:"dauid,omitempty"`
	PageUrl              string                 `protobuf:"bytes,10,opt,name=page_url,json=pageUrl,proto3" json:"page_url,omitempty"`
	BasePageUrl          string                 `protobuf:"bytes,11,opt,name=base_page_url,json=basePageUrl,proto3" json:"base_page_url,omitempty"`
	IsSuperScriptEnabled bool                   `protobuf:"varint,12,opt,name=is_super_script_enabled,json=isSuperScriptEnabled,proto3" json:"is_super_script_enabled,omitempty"`
	ItemsInRows          []int64                `protobuf:"varint,13,rep,packed,name=items_in_rows,json=itemsInRows,proto3" json:"items_in_rows,omitempty"`
	AbTest               map[string]string      `protobuf:"bytes,14,rep,name=ab_test,json=abTest,proto3" json:"ab_test,omitempty" protobuf_key:"bytes,1,opt,name=key" protobuf_val:"bytes,2,opt,name=value"`
	RequestIp            string                 `protobuf:"bytes,15,opt,name=request_ip,json=requestIp,proto3" json:"request_ip,omitempty"`
	RequestPort          string                 `protobuf:"bytes,16,opt,name=request_port,json=requestPort,proto3" json:"request_port,omitempty"`
	unknownFields        protoimpl.UnknownFields
	sizeCache            protoimpl.SizeCache
}

func (x *RecommenderRequest) Reset() {
	*x = RecommenderRequest{}
	mi := &file_v1_recommender_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RecommenderRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RecommenderRequest) ProtoMessage() {}

func (x *RecommenderRequest) ProtoReflect() protoreflect.Message {
	mi := &file_v1_recommender_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use RecommenderRequest.ProtoReflect.Descriptor instead.
func (*RecommenderRequest) Descriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{3}
}

func (x *RecommenderRequest) GetMediaUuid() string {
	if x != nil {
		return x.MediaUuid
	}
	return ""
}

func (x *RecommenderRequest) GetWidgetUuids() []string {
	if x != nil {
		return x.WidgetUuids
	}
	return nil
}

func (x *RecommenderRequest) GetWidgetItemCount() []int64 {
	if x != nil {
		return x.WidgetItemCount
	}
	return nil
}

func (x *RecommenderRequest) GetRequestId() string {
	if x != nil {
		return x.RequestId
	}
	return ""
}

func (x *RecommenderRequest) GetScreenWidth() int64 {
	if x != nil {
		return x.ScreenWidth
	}
	return 0
}

func (x *RecommenderRequest) GetScreenHeight() int64 {
	if x != nil {
		return x.ScreenHeight
	}
	return 0
}

func (x *RecommenderRequest) GetDeviceType() DeviceType {
	if x != nil {
		return x.DeviceType
	}
	return DeviceType_DESKTOP
}

func (x *RecommenderRequest) GetOsType() OsType {
	if x != nil {
		return x.OsType
	}
	return OsType_IOS
}

func (x *RecommenderRequest) GetDauid() string {
	if x != nil {
		return x.Dauid
	}
	return ""
}

func (x *RecommenderRequest) GetPageUrl() string {
	if x != nil {
		return x.PageUrl
	}
	return ""
}

func (x *RecommenderRequest) GetBasePageUrl() string {
	if x != nil {
		return x.BasePageUrl
	}
	return ""
}

func (x *RecommenderRequest) GetIsSuperScriptEnabled() bool {
	if x != nil {
		return x.IsSuperScriptEnabled
	}
	return false
}

func (x *RecommenderRequest) GetItemsInRows() []int64 {
	if x != nil {
		return x.ItemsInRows
	}
	return nil
}

func (x *RecommenderRequest) GetAbTest() map[string]string {
	if x != nil {
		return x.AbTest
	}
	return nil
}

func (x *RecommenderRequest) GetRequestIp() string {
	if x != nil {
		return x.RequestIp
	}
	return ""
}

func (x *RecommenderRequest) GetRequestPort() string {
	if x != nil {
		return x.RequestPort
	}
	return ""
}

type RecommenderResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	RequestUuid   string                 `protobuf:"bytes,1,opt,name=request_uuid,json=requestUuid,proto3" json:"request_uuid,omitempty"`
	WidgetsData   []*WidgetData          `protobuf:"bytes,2,rep,name=widgets_data,json=widgetsData,proto3" json:"widgets_data,omitempty"`
	CustomConfig  *CustomConfig          `protobuf:"bytes,3,opt,name=custom_config,json=customConfig,proto3" json:"custom_config,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RecommenderResponse) Reset() {
	*x = RecommenderResponse{}
	mi := &file_v1_recommender_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RecommenderResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RecommenderResponse) ProtoMessage() {}

func (x *RecommenderResponse) ProtoReflect() protoreflect.Message {
	mi := &file_v1_recommender_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use RecommenderResponse.ProtoReflect.Descriptor instead.
func (*RecommenderResponse) Descriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{4}
}

func (x *RecommenderResponse) GetRequestUuid() string {
	if x != nil {
		return x.RequestUuid
	}
	return ""
}

func (x *RecommenderResponse) GetWidgetsData() []*WidgetData {
	if x != nil {
		return x.WidgetsData
	}
	return nil
}

func (x *RecommenderResponse) GetCustomConfig() *CustomConfig {
	if x != nil {
		return x.CustomConfig
	}
	return nil
}

type RecomadEvent struct {
	state                       protoimpl.MessageState `protogen:"open.v1"`
	RecomadUuid                 string                 `protobuf:"bytes,1,opt,name=recomad_uuid,json=recomadUuid,proto3" json:"recomad_uuid,omitempty"`
	RecommendationAlgorithmUuid string                 `protobuf:"bytes,2,opt,name=recommendation_algorithm_uuid,json=recommendationAlgorithmUuid,proto3" json:"recommendation_algorithm_uuid,omitempty"`
	ImpressionHash              string                 `protobuf:"bytes,3,opt,name=impression_hash,json=impressionHash,proto3" json:"impression_hash,omitempty"`
	RequestUuid                 string                 `protobuf:"bytes,4,opt,name=request_uuid,json=requestUuid,proto3" json:"request_uuid,omitempty"`
	WidgetUuid                  string                 `protobuf:"bytes,5,opt,name=widget_uuid,json=widgetUuid,proto3" json:"widget_uuid,omitempty"`
	WidgetUnitRow               int64                  `protobuf:"varint,6,opt,name=widget_unit_row,json=widgetUnitRow,proto3" json:"widget_unit_row,omitempty"`
	WidgetUnitColumn            int64                  `protobuf:"varint,7,opt,name=widget_unit_column,json=widgetUnitColumn,proto3" json:"widget_unit_column,omitempty"`
	ImpressionUuid              string                 `protobuf:"bytes,8,opt,name=impression_uuid,json=impressionUuid,proto3" json:"impression_uuid,omitempty"`
	ClickUuid                   string                 `protobuf:"bytes,9,opt,name=click_uuid,json=clickUuid,proto3" json:"click_uuid,omitempty"`
	IsWinner                    bool                   `protobuf:"varint,10,opt,name=is_winner,json=isWinner,proto3" json:"is_winner,omitempty"`
	CampaignUuid                string                 `protobuf:"bytes,11,opt,name=campaign_uuid,json=campaignUuid,proto3" json:"campaign_uuid,omitempty"`
	AdGroupUuid                 string                 `protobuf:"bytes,12,opt,name=ad_group_uuid,json=adGroupUuid,proto3" json:"ad_group_uuid,omitempty"`
	AdItemUuid                  string                 `protobuf:"bytes,13,opt,name=ad_item_uuid,json=adItemUuid,proto3" json:"ad_item_uuid,omitempty"`
	AdvertiserUuid              string                 `protobuf:"bytes,14,opt,name=advertiser_uuid,json=advertiserUuid,proto3" json:"advertiser_uuid,omitempty"`
	LandingUrl                  string                 `protobuf:"bytes,15,opt,name=landing_url,json=landingUrl,proto3" json:"landing_url,omitempty"`
	Dauid                       string                 `protobuf:"bytes,16,opt,name=dauid,proto3" json:"dauid,omitempty"`
	BidPrice                    int64                  `protobuf:"varint,17,opt,name=bid_price,json=bidPrice,proto3" json:"bid_price,omitempty"`
	UtmData                     map[string]string      `protobuf:"bytes,18,rep,name=utm_data,json=utmData,proto3" json:"utm_data,omitempty" protobuf_key:"bytes,1,opt,name=key" protobuf_val:"bytes,2,opt,name=value"`
	UtmSign                     string                 `protobuf:"bytes,19,opt,name=utm_sign,json=utmSign,proto3" json:"utm_sign,omitempty"`
	UtmMedium                   string                 `protobuf:"bytes,20,opt,name=utm_medium,json=utmMedium,proto3" json:"utm_medium,omitempty"`
	UtmDgPlt                    UtmPlatforms           `protobuf:"varint,21,opt,name=utm_dg_plt,json=utmDgPlt,proto3,enum=proto.network_recommender_proto.v1.UtmPlatforms" json:"utm_dg_plt,omitempty"`
	UtmCampaign                 string                 `protobuf:"bytes,22,opt,name=utm_campaign,json=utmCampaign,proto3" json:"utm_campaign,omitempty"`
	UtmSource                   string                 `protobuf:"bytes,23,opt,name=utm_source,json=utmSource,proto3" json:"utm_source,omitempty"`
	UtmContent                  string                 `protobuf:"bytes,24,opt,name=utm_content,json=utmContent,proto3" json:"utm_content,omitempty"`
	UtmTerm                     string                 `protobuf:"bytes,25,opt,name=utm_term,json=utmTerm,proto3" json:"utm_term,omitempty"`
	SpendType                   SpendType              `protobuf:"varint,26,opt,name=spend_type,json=spendType,proto3,enum=proto.network_recommender_proto.v1.SpendType" json:"spend_type,omitempty"`
	AdTargetType                AdTargetType           `protobuf:"varint,27,opt,name=ad_target_type,json=adTargetType,proto3,enum=proto.network_recommender_proto.v1.AdTargetType" json:"ad_target_type,omitempty"`
	WidgetType                  WidgetType             `protobuf:"varint,28,opt,name=widget_type,json=widgetType,proto3,enum=proto.network_recommender_proto.v1.WidgetType" json:"widget_type,omitempty"`
	unknownFields               protoimpl.UnknownFields
	sizeCache                   protoimpl.SizeCache
}

func (x *RecomadEvent) Reset() {
	*x = RecomadEvent{}
	mi := &file_v1_recommender_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RecomadEvent) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RecomadEvent) ProtoMessage() {}

func (x *RecomadEvent) ProtoReflect() protoreflect.Message {
	mi := &file_v1_recommender_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use RecomadEvent.ProtoReflect.Descriptor instead.
func (*RecomadEvent) Descriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{5}
}

func (x *RecomadEvent) GetRecomadUuid() string {
	if x != nil {
		return x.RecomadUuid
	}
	return ""
}

func (x *RecomadEvent) GetRecommendationAlgorithmUuid() string {
	if x != nil {
		return x.RecommendationAlgorithmUuid
	}
	return ""
}

func (x *RecomadEvent) GetImpressionHash() string {
	if x != nil {
		return x.ImpressionHash
	}
	return ""
}

func (x *RecomadEvent) GetRequestUuid() string {
	if x != nil {
		return x.RequestUuid
	}
	return ""
}

func (x *RecomadEvent) GetWidgetUuid() string {
	if x != nil {
		return x.WidgetUuid
	}
	return ""
}

func (x *RecomadEvent) GetWidgetUnitRow() int64 {
	if x != nil {
		return x.WidgetUnitRow
	}
	return 0
}

func (x *RecomadEvent) GetWidgetUnitColumn() int64 {
	if x != nil {
		return x.WidgetUnitColumn
	}
	return 0
}

func (x *RecomadEvent) GetImpressionUuid() string {
	if x != nil {
		return x.ImpressionUuid
	}
	return ""
}

func (x *RecomadEvent) GetClickUuid() string {
	if x != nil {
		return x.ClickUuid
	}
	return ""
}

func (x *RecomadEvent) GetIsWinner() bool {
	if x != nil {
		return x.IsWinner
	}
	return false
}

func (x *RecomadEvent) GetCampaignUuid() string {
	if x != nil {
		return x.CampaignUuid
	}
	return ""
}

func (x *RecomadEvent) GetAdGroupUuid() string {
	if x != nil {
		return x.AdGroupUuid
	}
	return ""
}

func (x *RecomadEvent) GetAdItemUuid() string {
	if x != nil {
		return x.AdItemUuid
	}
	return ""
}

func (x *RecomadEvent) GetAdvertiserUuid() string {
	if x != nil {
		return x.AdvertiserUuid
	}
	return ""
}

func (x *RecomadEvent) GetLandingUrl() string {
	if x != nil {
		return x.LandingUrl
	}
	return ""
}

func (x *RecomadEvent) GetDauid() string {
	if x != nil {
		return x.Dauid
	}
	return ""
}

func (x *RecomadEvent) GetBidPrice() int64 {
	if x != nil {
		return x.BidPrice
	}
	return 0
}

func (x *RecomadEvent) GetUtmData() map[string]string {
	if x != nil {
		return x.UtmData
	}
	return nil
}

func (x *RecomadEvent) GetUtmSign() string {
	if x != nil {
		return x.UtmSign
	}
	return ""
}

func (x *RecomadEvent) GetUtmMedium() string {
	if x != nil {
		return x.UtmMedium
	}
	return ""
}

func (x *RecomadEvent) GetUtmDgPlt() UtmPlatforms {
	if x != nil {
		return x.UtmDgPlt
	}
	return UtmPlatforms_NETWORK
}

func (x *RecomadEvent) GetUtmCampaign() string {
	if x != nil {
		return x.UtmCampaign
	}
	return ""
}

func (x *RecomadEvent) GetUtmSource() string {
	if x != nil {
		return x.UtmSource
	}
	return ""
}

func (x *RecomadEvent) GetUtmContent() string {
	if x != nil {
		return x.UtmContent
	}
	return ""
}

func (x *RecomadEvent) GetUtmTerm() string {
	if x != nil {
		return x.UtmTerm
	}
	return ""
}

func (x *RecomadEvent) GetSpendType() SpendType {
	if x != nil {
		return x.SpendType
	}
	return SpendType_CPC
}

func (x *RecomadEvent) GetAdTargetType() AdTargetType {
	if x != nil {
		return x.AdTargetType
	}
	return AdTargetType_TARGETING
}

func (x *RecomadEvent) GetWidgetType() WidgetType {
	if x != nil {
		return x.WidgetType
	}
	return WidgetType_NATIVE
}

type RequestEvent struct {
	state                protoimpl.MessageState `protogen:"open.v1"`
	RequestUuid          string                 `protobuf:"bytes,1,opt,name=request_uuid,json=requestUuid,proto3" json:"request_uuid,omitempty"`
	MediaUuid            string                 `protobuf:"bytes,2,opt,name=media_uuid,json=mediaUuid,proto3" json:"media_uuid,omitempty"`
	WidgetUuidList       []string               `protobuf:"bytes,3,rep,name=widget_uuid_list,json=widgetUuidList,proto3" json:"widget_uuid_list,omitempty"`
	TotalWidgetItemCount int64                  `protobuf:"varint,4,opt,name=total_widget_item_count,json=totalWidgetItemCount,proto3" json:"total_widget_item_count,omitempty"`
	RecomadCount         int64                  `protobuf:"varint,5,opt,name=recomad_count,json=recomadCount,proto3" json:"recomad_count,omitempty"`
	Extra                map[string]string      `protobuf:"bytes,6,rep,name=extra,proto3" json:"extra,omitempty" protobuf_key:"bytes,1,opt,name=key" protobuf_val:"bytes,2,opt,name=value"`
	Dauid                string                 `protobuf:"bytes,7,opt,name=dauid,proto3" json:"dauid,omitempty"`
	PublisherUuid        string                 `protobuf:"bytes,8,opt,name=publisher_uuid,json=publisherUuid,proto3" json:"publisher_uuid,omitempty"`
	RequestIp            string                 `protobuf:"bytes,9,opt,name=request_ip,json=requestIp,proto3" json:"request_ip,omitempty"`
	RequestPort          string                 `protobuf:"bytes,10,opt,name=request_port,json=requestPort,proto3" json:"request_port,omitempty"`
	DeviceType           DeviceType             `protobuf:"varint,11,opt,name=device_type,json=deviceType,proto3,enum=proto.network_recommender_proto.v1.DeviceType" json:"device_type,omitempty"`
	OsType               OsType                 `protobuf:"varint,12,opt,name=os_type,json=osType,proto3,enum=proto.network_recommender_proto.v1.OsType" json:"os_type,omitempty"`
	unknownFields        protoimpl.UnknownFields
	sizeCache            protoimpl.SizeCache
}

func (x *RequestEvent) Reset() {
	*x = RequestEvent{}
	mi := &file_v1_recommender_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RequestEvent) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RequestEvent) ProtoMessage() {}

func (x *RequestEvent) ProtoReflect() protoreflect.Message {
	mi := &file_v1_recommender_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use RequestEvent.ProtoReflect.Descriptor instead.
func (*RequestEvent) Descriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{6}
}

func (x *RequestEvent) GetRequestUuid() string {
	if x != nil {
		return x.RequestUuid
	}
	return ""
}

func (x *RequestEvent) GetMediaUuid() string {
	if x != nil {
		return x.MediaUuid
	}
	return ""
}

func (x *RequestEvent) GetWidgetUuidList() []string {
	if x != nil {
		return x.WidgetUuidList
	}
	return nil
}

func (x *RequestEvent) GetTotalWidgetItemCount() int64 {
	if x != nil {
		return x.TotalWidgetItemCount
	}
	return 0
}

func (x *RequestEvent) GetRecomadCount() int64 {
	if x != nil {
		return x.RecomadCount
	}
	return 0
}

func (x *RequestEvent) GetExtra() map[string]string {
	if x != nil {
		return x.Extra
	}
	return nil
}

func (x *RequestEvent) GetDauid() string {
	if x != nil {
		return x.Dauid
	}
	return ""
}

func (x *RequestEvent) GetPublisherUuid() string {
	if x != nil {
		return x.PublisherUuid
	}
	return ""
}

func (x *RequestEvent) GetRequestIp() string {
	if x != nil {
		return x.RequestIp
	}
	return ""
}

func (x *RequestEvent) GetRequestPort() string {
	if x != nil {
		return x.RequestPort
	}
	return ""
}

func (x *RequestEvent) GetDeviceType() DeviceType {
	if x != nil {
		return x.DeviceType
	}
	return DeviceType_DESKTOP
}

func (x *RequestEvent) GetOsType() OsType {
	if x != nil {
		return x.OsType
	}
	return OsType_IOS
}

type RecommendationAlgorithm struct {
	state                       protoimpl.MessageState `protogen:"open.v1"`
	RecommendationAlgorithmUuid string                 `protobuf:"bytes,1,opt,name=recommendation_algorithm_uuid,json=recommendationAlgorithmUuid,proto3" json:"recommendation_algorithm_uuid,omitempty"`
	RecomadUuid                 string                 `protobuf:"bytes,2,opt,name=recomad_uuid,json=recomadUuid,proto3" json:"recomad_uuid,omitempty"`
	ExtraConfig                 map[string]string      `protobuf:"bytes,3,rep,name=extra_config,json=extraConfig,proto3" json:"extra_config,omitempty" protobuf_key:"bytes,1,opt,name=key" protobuf_val:"bytes,2,opt,name=value"`
	unknownFields               protoimpl.UnknownFields
	sizeCache                   protoimpl.SizeCache
}

func (x *RecommendationAlgorithm) Reset() {
	*x = RecommendationAlgorithm{}
	mi := &file_v1_recommender_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RecommendationAlgorithm) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RecommendationAlgorithm) ProtoMessage() {}

func (x *RecommendationAlgorithm) ProtoReflect() protoreflect.Message {
	mi := &file_v1_recommender_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use RecommendationAlgorithm.ProtoReflect.Descriptor instead.
func (*RecommendationAlgorithm) Descriptor() ([]byte, []int) {
	return file_v1_recommender_proto_rawDescGZIP(), []int{7}
}

func (x *RecommendationAlgorithm) GetRecommendationAlgorithmUuid() string {
	if x != nil {
		return x.RecommendationAlgorithmUuid
	}
	return ""
}

func (x *RecommendationAlgorithm) GetRecomadUuid() string {
	if x != nil {
		return x.RecomadUuid
	}
	return ""
}

func (x *RecommendationAlgorithm) GetExtraConfig() map[string]string {
	if x != nil {
		return x.ExtraConfig
	}
	return nil
}

var File_v1_recommender_proto protoreflect.FileDescriptor

const file_v1_recommender_proto_rawDesc = "" +
	"\n" +
	"\x14v1/recommender.proto\x12\"proto.network_recommender_proto.v1\"\x9f\x01\n" +
	"\fCustomConfig\x12T\n" +
	"\x06config\x18\x01 \x03(\v2<.proto.network_recommender_proto.v1.CustomConfig.ConfigEntryR\x06config\x1a9\n" +
	"\vConfigEntry\x12\x10\n" +
	"\x03key\x18\x01 \x01(\tR\x03key\x12\x14\n" +
	"\x05value\x18\x02 \x01(\tR\x05value:\x028\x01\"\xfc\x02\n" +
	"\aRecomad\x12!\n" +
	"\frecomad_uuid\x18\x01 \x01(\tR\vrecomadUuid\x12'\n" +
	"\x0fimpression_uuid\x18\x02 \x01(\tR\x0eimpressionUuid\x12\x1d\n" +
	"\n" +
	"click_uuid\x18\x03 \x01(\tR\tclickUuid\x12\x14\n" +
	"\x05title\x18\x04 \x01(\tR\x05title\x12\x1b\n" +
	"\timage_url\x18\x05 \x01(\tR\bimageUrl\x12'\n" +
	"\x0fimage_extension\x18\x06 \x01(\tR\x0eimageExtension\x12\x1f\n" +
	"\vlanding_url\x18\a \x01(\tR\n" +
	"landingUrl\x12$\n" +
	"\x0eimage_base_url\x18\b \x01(\tR\fimageBaseUrl\x12\x1f\n" +
	"\vaction_text\x18\t \x01(\tR\n" +
	"actionText\x12\x1b\n" +
	"\tcolor_hex\x18\n" +
	" \x01(\tR\bcolorHex\x12%\n" +
	"\x0eimpression_url\x18\v \x01(\tR\rimpressionUrl\"}\n" +
	"\n" +
	"WidgetData\x12\x1f\n" +
	"\vwidget_uuid\x18\x01 \x01(\tR\n" +
	"widgetUuid\x12N\n" +
	"\frecomad_list\x18\x02 \x03(\v2+.proto.network_recommender_proto.v1.RecomadR\vrecomadList\"\x89\x06\n" +
	"\x12RecommenderRequest\x12\x1d\n" +
	"\n" +
	"media_uuid\x18\x01 \x01(\tR\tmediaUuid\x12!\n" +
	"\fwidget_uuids\x18\x02 \x03(\tR\vwidgetUuids\x12*\n" +
	"\x11widget_item_count\x18\x03 \x03(\x03R\x0fwidgetItemCount\x12\x1d\n" +
	"\n" +
	"request_id\x18\x04 \x01(\tR\trequestId\x12!\n" +
	"\fscreen_width\x18\x05 \x01(\x03R\vscreenWidth\x12#\n" +
	"\rscreen_height\x18\x06 \x01(\x03R\fscreenHeight\x12O\n" +
	"\vdevice_type\x18\a \x01(\x0e2..proto.network_recommender_proto.v1.DeviceTypeR\n" +
	"deviceType\x12C\n" +
	"\aos_type\x18\b \x01(\x0e2*.proto.network_recommender_proto.v1.OsTypeR\x06osType\x12\x14\n" +
	"\x05dauid\x18\t \x01(\tR\x05dauid\x12\x19\n" +
	"\bpage_url\x18\n" +
	" \x01(\tR\apageUrl\x12\"\n" +
	"\rbase_page_url\x18\v \x01(\tR\vbasePageUrl\x125\n" +
	"\x17is_super_script_enabled\x18\f \x01(\bR\x14isSuperScriptEnabled\x12\"\n" +
	"\ritems_in_rows\x18\r \x03(\x03R\vitemsInRows\x12[\n" +
	"\aab_test\x18\x0e \x03(\v2B.proto.network_recommender_proto.v1.RecommenderRequest.AbTestEntryR\x06abTest\x12\x1d\n" +
	"\n" +
	"request_ip\x18\x0f \x01(\tR\trequestIp\x12!\n" +
	"\frequest_port\x18\x10 \x01(\tR\vrequestPort\x1a9\n" +
	"\vAbTestEntry\x12\x10\n" +
	"\x03key\x18\x01 \x01(\tR\x03key\x12\x14\n" +
	"\x05value\x18\x02 \x01(\tR\x05value:\x028\x01\"\xe2\x01\n" +
	"\x13RecommenderResponse\x12!\n" +
	"\frequest_uuid\x18\x01 \x01(\tR\vrequestUuid\x12Q\n" +
	"\fwidgets_data\x18\x02 \x03(\v2..proto.network_recommender_proto.v1.WidgetDataR\vwidgetsData\x12U\n" +
	"\rcustom_config\x18\x03 \x01(\v20.proto.network_recommender_proto.v1.CustomConfigR\fcustomConfig\"\x9a\n" +
	"\n" +
	"\fRecomadEvent\x12!\n" +
	"\frecomad_uuid\x18\x01 \x01(\tR\vrecomadUuid\x12B\n" +
	"\x1drecommendation_algorithm_uuid\x18\x02 \x01(\tR\x1brecommendationAlgorithmUuid\x12'\n" +
	"\x0fimpression_hash\x18\x03 \x01(\tR\x0eimpressionHash\x12!\n" +
	"\frequest_uuid\x18\x04 \x01(\tR\vrequestUuid\x12\x1f\n" +
	"\vwidget_uuid\x18\x05 \x01(\tR\n" +
	"widgetUuid\x12&\n" +
	"\x0fwidget_unit_row\x18\x06 \x01(\x03R\rwidgetUnitRow\x12,\n" +
	"\x12widget_unit_column\x18\a \x01(\x03R\x10widgetUnitColumn\x12'\n" +
	"\x0fimpression_uuid\x18\b \x01(\tR\x0eimpressionUuid\x12\x1d\n" +
	"\n" +
	"click_uuid\x18\t \x01(\tR\tclickUuid\x12\x1b\n" +
	"\tis_winner\x18\n" +
	" \x01(\bR\bisWinner\x12#\n" +
	"\rcampaign_uuid\x18\v \x01(\tR\fcampaignUuid\x12\"\n" +
	"\rad_group_uuid\x18\f \x01(\tR\vadGroupUuid\x12 \n" +
	"\fad_item_uuid\x18\r \x01(\tR\n" +
	"adItemUuid\x12'\n" +
	"\x0fadvertiser_uuid\x18\x0e \x01(\tR\x0eadvertiserUuid\x12\x1f\n" +
	"\vlanding_url\x18\x0f \x01(\tR\n" +
	"landingUrl\x12\x14\n" +
	"\x05dauid\x18\x10 \x01(\tR\x05dauid\x12\x1b\n" +
	"\tbid_price\x18\x11 \x01(\x03R\bbidPrice\x12X\n" +
	"\butm_data\x18\x12 \x03(\v2=.proto.network_recommender_proto.v1.RecomadEvent.UtmDataEntryR\autmData\x12\x19\n" +
	"\butm_sign\x18\x13 \x01(\tR\autmSign\x12\x1d\n" +
	"\n" +
	"utm_medium\x18\x14 \x01(\tR\tutmMedium\x12N\n" +
	"\n" +
	"utm_dg_plt\x18\x15 \x01(\x0e20.proto.network_recommender_proto.v1.UtmPlatformsR\butmDgPlt\x12!\n" +
	"\futm_campaign\x18\x16 \x01(\tR\vutmCampaign\x12\x1d\n" +
	"\n" +
	"utm_source\x18\x17 \x01(\tR\tutmSource\x12\x1f\n" +
	"\vutm_content\x18\x18 \x01(\tR\n" +
	"utmContent\x12\x19\n" +
	"\butm_term\x18\x19 \x01(\tR\autmTerm\x12L\n" +
	"\n" +
	"spend_type\x18\x1a \x01(\x0e2-.proto.network_recommender_proto.v1.SpendTypeR\tspendType\x12V\n" +
	"\x0ead_target_type\x18\x1b \x01(\x0e20.proto.network_recommender_proto.v1.AdTargetTypeR\fadTargetType\x12O\n" +
	"\vwidget_type\x18\x1c \x01(\x0e2..proto.network_recommender_proto.v1.WidgetTypeR\n" +
	"widgetType\x1a:\n" +
	"\fUtmDataEntry\x12\x10\n" +
	"\x03key\x18\x01 \x01(\tR\x03key\x12\x14\n" +
	"\x05value\x18\x02 \x01(\tR\x05value:\x028\x01\"\xf8\x04\n" +
	"\fRequestEvent\x12!\n" +
	"\frequest_uuid\x18\x01 \x01(\tR\vrequestUuid\x12\x1d\n" +
	"\n" +
	"media_uuid\x18\x02 \x01(\tR\tmediaUuid\x12(\n" +
	"\x10widget_uuid_list\x18\x03 \x03(\tR\x0ewidgetUuidList\x125\n" +
	"\x17total_widget_item_count\x18\x04 \x01(\x03R\x14totalWidgetItemCount\x12#\n" +
	"\rrecomad_count\x18\x05 \x01(\x03R\frecomadCount\x12Q\n" +
	"\x05extra\x18\x06 \x03(\v2;.proto.network_recommender_proto.v1.RequestEvent.ExtraEntryR\x05extra\x12\x14\n" +
	"\x05dauid\x18\a \x01(\tR\x05dauid\x12%\n" +
	"\x0epublisher_uuid\x18\b \x01(\tR\rpublisherUuid\x12\x1d\n" +
	"\n" +
	"request_ip\x18\t \x01(\tR\trequestIp\x12!\n" +
	"\frequest_port\x18\n" +
	" \x01(\tR\vrequestPort\x12O\n" +
	"\vdevice_type\x18\v \x01(\x0e2..proto.network_recommender_proto.v1.DeviceTypeR\n" +
	"deviceType\x12C\n" +
	"\aos_type\x18\f \x01(\x0e2*.proto.network_recommender_proto.v1.OsTypeR\x06osType\x1a8\n" +
	"\n" +
	"ExtraEntry\x12\x10\n" +
	"\x03key\x18\x01 \x01(\tR\x03key\x12\x14\n" +
	"\x05value\x18\x02 \x01(\tR\x05value:\x028\x01\"\xb1\x02\n" +
	"\x17RecommendationAlgorithm\x12B\n" +
	"\x1drecommendation_algorithm_uuid\x18\x01 \x01(\tR\x1brecommendationAlgorithmUuid\x12!\n" +
	"\frecomad_uuid\x18\x02 \x01(\tR\vrecomadUuid\x12o\n" +
	"\fextra_config\x18\x03 \x03(\v2L.proto.network_recommender_proto.v1.RecommendationAlgorithm.ExtraConfigEntryR\vextraConfig\x1a>\n" +
	"\x10ExtraConfigEntry\x12\x10\n" +
	"\x03key\x18\x01 \x01(\tR\x03key\x12\x14\n" +
	"\x05value\x18\x02 \x01(\tR\x05value:\x028\x01*\x14\n" +
	"\tSpendType\x12\a\n" +
	"\x03CPC\x10\x00*%\n" +
	"\n" +
	"DeviceType\x12\v\n" +
	"\aDESKTOP\x10\x00\x12\n" +
	"\n" +
	"\x06MOBILE\x10\x01*?\n" +
	"\x06OsType\x12\a\n" +
	"\x03IOS\x10\x00\x12\v\n" +
	"\aANDROID\x10\x01\x12\v\n" +
	"\aWINDOWS\x10\x02\x12\t\n" +
	"\x05LINUX\x10\x03\x12\a\n" +
	"\x03MAC\x10\x04*\x1b\n" +
	"\fUtmPlatforms\x12\v\n" +
	"\aNETWORK\x10\x00*7\n" +
	"\fAdTargetType\x12\r\n" +
	"\tTARGETING\x10\x00\x12\x0f\n" +
	"\vRETARGETING\x10\x01\x12\a\n" +
	"\x03ALL\x10\x02*$\n" +
	"\n" +
	"WidgetType\x12\n" +
	"\n" +
	"\x06NATIVE\x10\x00\x12\n" +
	"\n" +
	"\x06BANNER\x10\x01BBZ@adverge-group/network/ad-servers/network-recommender-proto/v1;v1b\x06proto3"

var (
	file_v1_recommender_proto_rawDescOnce sync.Once
	file_v1_recommender_proto_rawDescData []byte
)

func file_v1_recommender_proto_rawDescGZIP() []byte {
	file_v1_recommender_proto_rawDescOnce.Do(func() {
		file_v1_recommender_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_v1_recommender_proto_rawDesc), len(file_v1_recommender_proto_rawDesc)))
	})
	return file_v1_recommender_proto_rawDescData
}

var file_v1_recommender_proto_enumTypes = make([]protoimpl.EnumInfo, 6)
var file_v1_recommender_proto_msgTypes = make([]protoimpl.MessageInfo, 13)
var file_v1_recommender_proto_goTypes = []any{
	(SpendType)(0),                  // 0: proto.network_recommender_proto.v1.SpendType
	(DeviceType)(0),                 // 1: proto.network_recommender_proto.v1.DeviceType
	(OsType)(0),                     // 2: proto.network_recommender_proto.v1.OsType
	(UtmPlatforms)(0),               // 3: proto.network_recommender_proto.v1.UtmPlatforms
	(AdTargetType)(0),               // 4: proto.network_recommender_proto.v1.AdTargetType
	(WidgetType)(0),                 // 5: proto.network_recommender_proto.v1.WidgetType
	(*CustomConfig)(nil),            // 6: proto.network_recommender_proto.v1.CustomConfig
	(*Recomad)(nil),                 // 7: proto.network_recommender_proto.v1.Recomad
	(*WidgetData)(nil),              // 8: proto.network_recommender_proto.v1.WidgetData
	(*RecommenderRequest)(nil),      // 9: proto.network_recommender_proto.v1.RecommenderRequest
	(*RecommenderResponse)(nil),     // 10: proto.network_recommender_proto.v1.RecommenderResponse
	(*RecomadEvent)(nil),            // 11: proto.network_recommender_proto.v1.RecomadEvent
	(*RequestEvent)(nil),            // 12: proto.network_recommender_proto.v1.RequestEvent
	(*RecommendationAlgorithm)(nil), // 13: proto.network_recommender_proto.v1.RecommendationAlgorithm
	nil,                             // 14: proto.network_recommender_proto.v1.CustomConfig.ConfigEntry
	nil,                             // 15: proto.network_recommender_proto.v1.RecommenderRequest.AbTestEntry
	nil,                             // 16: proto.network_recommender_proto.v1.RecomadEvent.UtmDataEntry
	nil,                             // 17: proto.network_recommender_proto.v1.RequestEvent.ExtraEntry
	nil,                             // 18: proto.network_recommender_proto.v1.RecommendationAlgorithm.ExtraConfigEntry
}
var file_v1_recommender_proto_depIdxs = []int32{
	14, // 0: proto.network_recommender_proto.v1.CustomConfig.config:type_name -> proto.network_recommender_proto.v1.CustomConfig.ConfigEntry
	7,  // 1: proto.network_recommender_proto.v1.WidgetData.recomad_list:type_name -> proto.network_recommender_proto.v1.Recomad
	1,  // 2: proto.network_recommender_proto.v1.RecommenderRequest.device_type:type_name -> proto.network_recommender_proto.v1.DeviceType
	2,  // 3: proto.network_recommender_proto.v1.RecommenderRequest.os_type:type_name -> proto.network_recommender_proto.v1.OsType
	15, // 4: proto.network_recommender_proto.v1.RecommenderRequest.ab_test:type_name -> proto.network_recommender_proto.v1.RecommenderRequest.AbTestEntry
	8,  // 5: proto.network_recommender_proto.v1.RecommenderResponse.widgets_data:type_name -> proto.network_recommender_proto.v1.WidgetData
	6,  // 6: proto.network_recommender_proto.v1.RecommenderResponse.custom_config:type_name -> proto.network_recommender_proto.v1.CustomConfig
	16, // 7: proto.network_recommender_proto.v1.RecomadEvent.utm_data:type_name -> proto.network_recommender_proto.v1.RecomadEvent.UtmDataEntry
	3,  // 8: proto.network_recommender_proto.v1.RecomadEvent.utm_dg_plt:type_name -> proto.network_recommender_proto.v1.UtmPlatforms
	0,  // 9: proto.network_recommender_proto.v1.RecomadEvent.spend_type:type_name -> proto.network_recommender_proto.v1.SpendType
	4,  // 10: proto.network_recommender_proto.v1.RecomadEvent.ad_target_type:type_name -> proto.network_recommender_proto.v1.AdTargetType
	5,  // 11: proto.network_recommender_proto.v1.RecomadEvent.widget_type:type_name -> proto.network_recommender_proto.v1.WidgetType
	17, // 12: proto.network_recommender_proto.v1.RequestEvent.extra:type_name -> proto.network_recommender_proto.v1.RequestEvent.ExtraEntry
	1,  // 13: proto.network_recommender_proto.v1.RequestEvent.device_type:type_name -> proto.network_recommender_proto.v1.DeviceType
	2,  // 14: proto.network_recommender_proto.v1.RequestEvent.os_type:type_name -> proto.network_recommender_proto.v1.OsType
	18, // 15: proto.network_recommender_proto.v1.RecommendationAlgorithm.extra_config:type_name -> proto.network_recommender_proto.v1.RecommendationAlgorithm.ExtraConfigEntry
	16, // [16:16] is the sub-list for method output_type
	16, // [16:16] is the sub-list for method input_type
	16, // [16:16] is the sub-list for extension type_name
	16, // [16:16] is the sub-list for extension extendee
	0,  // [0:16] is the sub-list for field type_name
}

func init() { file_v1_recommender_proto_init() }
func file_v1_recommender_proto_init() {
	if File_v1_recommender_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_v1_recommender_proto_rawDesc), len(file_v1_recommender_proto_rawDesc)),
			NumEnums:      6,
			NumMessages:   13,
			NumExtensions: 0,
			NumServices:   0,
		},
		GoTypes:           file_v1_recommender_proto_goTypes,
		DependencyIndexes: file_v1_recommender_proto_depIdxs,
		EnumInfos:         file_v1_recommender_proto_enumTypes,
		MessageInfos:      file_v1_recommender_proto_msgTypes,
	}.Build()
	File_v1_recommender_proto = out.File
	file_v1_recommender_proto_goTypes = nil
	file_v1_recommender_proto_depIdxs = nil
}
