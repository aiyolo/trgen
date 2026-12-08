package parser

import "testing"

func TestParsesAndFlattensNestedStructs(t *testing.T) {
	source := `
            typedef struct {
                uint16_t code; // 状态码
                float voltage;
            } Sensor;

            typedef struct Device {
                uint32_t id;
                Sensor sensors[2];
                char name[8];
            } Device;
        `
	result, err := Parse(source, "Device")
	if err != nil {
		t.Fatal(err)
	}
	if result.RootName != "Device" {
		t.Fatalf("root = %q", result.RootName)
	}
	if result.TotalSize != 28 {
		t.Fatalf("total = %d", result.TotalSize)
	}
	// 默认不展开：sensors[2] 整体成一行，只写数组名；name[8] 同理。
	if len(result.Rows) != 3 {
		t.Fatalf("rows = %d", len(result.Rows))
	}
	if result.Rows[1].ParameterName != "sensors" || result.Rows[1].SystemParameterName != "sensors" {
		t.Fatalf("row1 = %q/%q", result.Rows[1].ParameterName, result.Rows[1].SystemParameterName)
	}
	if result.Rows[1].DataType != "Sensor[2]" || result.Rows[1].DataSize != 128 {
		t.Fatalf("row1 = %s/%d", result.Rows[1].DataType, result.Rows[1].DataSize)
	}
	if result.Rows[1].IOBufferOffset != 4 {
		t.Fatalf("offset1 = %d", result.Rows[1].IOBufferOffset)
	}
	if result.Rows[2].ParameterName != "name" || result.Rows[2].DataType != "INT8[8]" {
		t.Fatalf("row2 = %q/%s", result.Rows[2].ParameterName, result.Rows[2].DataType)
	}
	if result.Rows[2].IOBufferOffset != 20 {
		t.Fatalf("offset2 = %d", result.Rows[2].IOBufferOffset)
	}
	if result.Rows[2].DataSize != 64 {
		t.Fatalf("size2 = %d", result.Rows[2].DataSize)
	}
	// 根级字段共享同一分组键。
	if result.Rows[0].GroupKey != result.Rows[2].GroupKey {
		t.Fatal("root fields share the root group key")
	}

	// 勾选展开后：结构体数组逐元素展开，名称带数组名和下标。
	expanded, err := ParseWithOptions(source, "Device", ParseOptions{ExpandArrayElements: true})
	if err != nil {
		t.Fatal(err)
	}
	if expanded.TotalSize != 28 {
		t.Fatalf("expanded total = %d", expanded.TotalSize)
	}
	if len(expanded.Rows) != 13 {
		t.Fatalf("expanded rows = %d", len(expanded.Rows))
	}
	if expanded.Rows[1].ParameterName != "sensors[0].code" || expanded.Rows[1].Comments != "状态码" {
		t.Fatalf("expanded row1 = %q/%q", expanded.Rows[1].ParameterName, expanded.Rows[1].Comments)
	}
	if expanded.Rows[3].ParameterName != "sensors[1].code" {
		t.Fatalf("expanded row3 = %q", expanded.Rows[3].ParameterName)
	}
	// 同一元素内的字段共享分组键，不同元素分组键不同。
	if expanded.Rows[1].GroupKey != expanded.Rows[2].GroupKey {
		t.Fatal("group keys should match within nested struct")
	}
	if expanded.Rows[1].GroupKey == expanded.Rows[3].GroupKey {
		t.Fatal("group keys should differ across array elements")
	}
	if expanded.Rows[0].GroupKey != expanded.Rows[12].GroupKey {
		t.Fatal("root fields share the root group key")
	}
	if expanded.Rows[3].IOBufferOffset != 12 {
		t.Fatalf("offset3 = %d", expanded.Rows[3].IOBufferOffset)
	}
	if expanded.Rows[4].IOBufferOffset != 16 || expanded.Rows[5].ParameterName != "name[0]" {
		t.Fatalf("row4/5 = %+v / %q", expanded.Rows[4], expanded.Rows[5].ParameterName)
	}
	if expanded.Rows[5].IOBufferOffset != 20 {
		t.Fatalf("name[0] offset = %d", expanded.Rows[5].IOBufferOffset)
	}
	if expanded.Rows[12].ParameterName != "name[7]" {
		t.Fatalf("name elements = %q", expanded.Rows[12].ParameterName)
	}
	if expanded.Rows[12].DataSize != 8 || expanded.Rows[12].IOBufferOffset != 27 {
		t.Fatalf("name[7] = %+v", expanded.Rows[12])
	}
}

func TestSupportsNamedStructReferencesAndPointers(t *testing.T) {
	source := `
            struct Node {
                int value;
                struct Node *next;
            };
        `
	result, err := Parse(source, "")
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalSize != 16 {
		t.Fatalf("total = %d", result.TotalSize)
	}
	if result.Rows[1].DataType != "POINTER" {
		t.Fatalf("type = %q", result.Rows[1].DataType)
	}
	if result.Rows[1].IOBufferOffset != 8 {
		t.Fatalf("offset = %d", result.Rows[1].IOBufferOffset)
	}
}

func TestUsesLastStructAsDefaultRoot(t *testing.T) {
	source := "typedef struct { int x; } A; typedef struct { A a; int y; } B;"
	result, err := Parse(source, "")
	if err != nil {
		t.Fatal(err)
	}
	if result.RootName != "B" {
		t.Fatalf("root = %q", result.RootName)
	}
	if result.Rows[0].ParameterName != "x" {
		t.Fatalf("row0 = %q", result.Rows[0].ParameterName)
	}
}

func TestParsesRealisticHeaderAndAllowsAnyRoot(t *testing.T) {
	source := `
            #ifndef DEVICE_PROTOCOL_H
            #define DEVICE_PROTOCOL_H
            #include <stdint.h>
            #define CHANNEL_COUNT (1U << 1)
            #define DEFAULT_SCALE 1.0f

            typedef unsigned char U8;
            typedef unsigned int U32;

            typedef struct __attribute__((packed)) _Sensor {
                U8 status;
                uint16_t code;
            } Sensor, *PSensor;

            typedef struct {
                U32 id;
                Sensor sensors[CHANNEL_COUNT];
            } Packet, *PPacket;

            int decode_packet(const Packet *packet);
            #endif
        `

	catalog, err := Discover(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.AvailableStructs) != 2 || catalog.AvailableStructs[0] != "Sensor" || catalog.AvailableStructs[1] != "Packet" {
		t.Fatalf("catalog = %v", catalog.AvailableStructs)
	}
	if catalog.DefaultRoot != "Packet" {
		t.Fatalf("default = %q", catalog.DefaultRoot)
	}

	sensor, err := Parse(source, "Sensor")
	if err != nil {
		t.Fatal(err)
	}
	if sensor.RootName != "Sensor" || len(sensor.Rows) != 2 {
		t.Fatalf("sensor rows = %v", sensor.Rows)
	}
	if sensor.Rows[0].DataSize != 8 {
		t.Fatalf("size = %d", sensor.Rows[0].DataSize)
	}
	if sensor.Rows[1].IOBufferOffset != 1 {
		t.Fatalf("offset = %d", sensor.Rows[1].IOBufferOffset)
	}

	packet, err := Parse(source, "Packet")
	if err != nil {
		t.Fatal(err)
	}
	// 默认不展开：sensors[CHANNEL_COUNT] 整体成一行，只写数组名。
	if len(packet.Rows) != 2 {
		t.Fatalf("packet rows = %d", len(packet.Rows))
	}
	if packet.Rows[1].ParameterName != "sensors" || packet.Rows[1].SystemParameterName != "sensors" {
		t.Fatalf("packet names = %v", packet.Rows)
	}
	if packet.Rows[1].DataType != "Sensor[2]" || packet.Rows[1].DataSize != 48 {
		t.Fatalf("packet sensors = %s/%d", packet.Rows[1].DataType, packet.Rows[1].DataSize)
	}
	if packet.Rows[1].IOBufferOffset != 4 {
		t.Fatalf("packet sensors offset = %d", packet.Rows[1].IOBufferOffset)
	}
	if packet.TotalSize != 12 {
		t.Fatalf("packet total = %d", packet.TotalSize)
	}

	// 展开后逐元素成行，名称带数组名和下标；总大小不变。
	expanded, err := ParseWithOptions(source, "Packet", ParseOptions{ExpandArrayElements: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(expanded.Rows) != 5 {
		t.Fatalf("expanded rows = %d", len(expanded.Rows))
	}
	if expanded.Rows[1].ParameterName != "sensors[0].status" || expanded.Rows[3].ParameterName != "sensors[1].status" {
		t.Fatalf("expanded names = %v", expanded.Rows)
	}
	if expanded.TotalSize != 12 {
		t.Fatalf("expanded total = %d", expanded.TotalSize)
	}
}

func TestExpandsObjectFunctionAndMultilineMacros(t *testing.T) {
	source := `
            #define BASE_COUNT 2U
            #define CHANNEL_COUNT (BASE_COUNT * 2U)
            #define FIELD(type, name) type name;
            #define ARRAY_FIELD(type, name, count) \
                type name[count];
            #define COMMON_FIELDS \
                FIELD(uint32_t, id) \
                FIELD(uint8_t, mode)
            #define FLAG_BITS (1U + 2U)

            typedef struct {
                COMMON_FIELDS
                ARRAY_FIELD(uint16_t, samples, CHANNEL_COUNT)
                unsigned int flags : FLAG_BITS;
            } MacroRecord;
        `

	result, err := Parse(source, "MacroRecord")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 4 {
		t.Fatalf("rows = %d", len(result.Rows))
	}
	if result.Rows[2].DataType != "UINT16[4]" {
		t.Fatalf("type = %q", result.Rows[2].DataType)
	}
	if result.Rows[2].DataSize != 64 {
		t.Fatalf("size = %d", result.Rows[2].DataSize)
	}
	if result.Rows[2].IOBufferOffset != 6 {
		t.Fatalf("offset = %d", result.Rows[2].IOBufferOffset)
	}
	if result.Rows[3].DataSize != 3 {
		t.Fatalf("bit size = %d", result.Rows[3].DataSize)
	}
	if result.Rows[3].IOBufferOffset != 16 {
		t.Fatalf("bit offset = %d", result.Rows[3].IOBufferOffset)
	}
	if result.TotalSize != 20 {
		t.Fatalf("total = %d", result.TotalSize)
	}
}

func TestHonorsConditionalMacros(t *testing.T) {
	source := `
            #define ENABLE_EXTRA 1
            #define MODE 2

            typedef struct {
                uint8_t prefix;
            #if ENABLE_EXTRA && MODE >= 2
                uint16_t enabled_value;
            #else
                uint64_t disabled_value;
            #endif
            #if 0
                uint32_t omitted_value;
            #endif
            #if defined(_WIN64) && !defined(NOT_DEFINED)
                uint32_t windows_value;
            #endif
            } ConditionalRecord;
        `

	result, err := Parse(source, "ConditionalRecord")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 3 {
		t.Fatalf("rows = %v", result.Rows)
	}
	if result.Rows[1].ParameterName != "enabled_value" || result.Rows[1].IOBufferOffset != 2 {
		t.Fatalf("row1 = %+v", result.Rows[1])
	}
	if result.Rows[2].ParameterName != "windows_value" || result.Rows[2].IOBufferOffset != 4 {
		t.Fatalf("row2 = %+v", result.Rows[2])
	}
	if result.TotalSize != 8 {
		t.Fatalf("total = %d", result.TotalSize)
	}
}

func TestHonorsPragmaPackAndBitfields(t *testing.T) {
	source := `
            #pragma pack(push, 1)
            typedef struct {
                uint8_t first;
                uint32_t value;
                uint16_t last;
            } PackedRecord;

            typedef struct {
                uint8_t prefix;
                unsigned int low : 3;
                unsigned int high : 5;
                uint8_t suffix;
            } PackedBits;
            #pragma pack(pop)

            typedef struct {
                uint8_t first;
                uint32_t value;
                uint16_t last;
            } NaturalRecord;
        `

	packed, err := Parse(source, "PackedRecord")
	if err != nil {
		t.Fatal(err)
	}
	if packed.TotalSize != 7 || packed.Rows[1].IOBufferOffset != 1 || packed.Rows[2].IOBufferOffset != 5 {
		t.Fatalf("packed = %+v", packed)
	}

	bits, err := Parse(source, "PackedBits")
	if err != nil {
		t.Fatal(err)
	}
	if bits.TotalSize != 6 {
		t.Fatalf("bits total = %d", bits.TotalSize)
	}
	if bits.Rows[1].IOBufferOffset != 1 || bits.Rows[2].IOBufferOffset != 1 {
		t.Fatalf("bit offsets = %d/%d", bits.Rows[1].IOBufferOffset, bits.Rows[2].IOBufferOffset)
	}
	if bits.Rows[1].DataSize != 3 || bits.Rows[2].DataSize != 5 {
		t.Fatalf("bit sizes = %d/%d", bits.Rows[1].DataSize, bits.Rows[2].DataSize)
	}
	if bits.Rows[3].IOBufferOffset != 5 {
		t.Fatalf("suffix offset = %d", bits.Rows[3].IOBufferOffset)
	}

	natural, err := Parse(source, "NaturalRecord")
	if err != nil {
		t.Fatal(err)
	}
	if natural.TotalSize != 12 || natural.Rows[1].IOBufferOffset != 4 || natural.Rows[2].IOBufferOffset != 8 {
		t.Fatalf("natural = %+v", natural)
	}
}

func TestUsesUnionSizeWhenCalculatingOffsets(t *testing.T) {
	source := `
            typedef union {
                uint8_t byte_value;
                uint64_t wide_value;
            } Value;

            typedef struct {
                uint8_t tag;
                Value value;
                uint16_t tail;
            } WithUnion;
        `

	result, err := Parse(source, "WithUnion")
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalSize != 24 {
		t.Fatalf("total = %d", result.TotalSize)
	}
	if result.Rows[1].IOBufferOffset != 8 || result.Rows[2].IOBufferOffset != 8 || result.Rows[3].IOBufferOffset != 16 {
		t.Fatalf("offsets = %+v", result.Rows)
	}
}

func TestCamelCaseJSONShape(t *testing.T) {
	result, err := Parse("typedef struct { uint32_t id; } Packet;", "")
	if err != nil {
		t.Fatal(err)
	}
	if result.Rows[0].ParameterName == "" || result.Rows[0].IOBufferOffset != 0 {
		t.Fatalf("row = %+v", result.Rows[0])
	}
}

func TestExpandArrayElementsOption(t *testing.T) {
	source := `
            typedef struct {
                uint32_t id;
                uint16_t samples[3];
                uint8_t tail[2];
                uint8_t flag : 1;
            } Packet;
        `
	compact, err := Parse(source, "Packet")
	if err != nil {
		t.Fatal(err)
	}
	if compact.ExpandArrayElements {
		t.Fatal("default should not expand")
	}
	// 默认行为：数组整体成一行，类型带 [N]，大小为整个数组。
	if len(compact.Rows) != 4 {
		t.Fatalf("compact rows = %d", len(compact.Rows))
	}
	if compact.Rows[1].DataType != "UINT16[3]" || compact.Rows[1].DataSize != 48 {
		t.Fatalf("compact row1 = %+v", compact.Rows[1])
	}

	expanded, err := ParseWithOptions(source, "Packet", ParseOptions{ExpandArrayElements: true})
	if err != nil {
		t.Fatal(err)
	}
	if !expanded.ExpandArrayElements {
		t.Fatal("result should report expansion enabled")
	}
	// 总大小与偏移布局不受展开影响。
	if expanded.TotalSize != compact.TotalSize {
		t.Fatalf("total = %d, want %d", expanded.TotalSize, compact.TotalSize)
	}

	// id + samples[0..2] + tail[0..1] + flag
	want := []struct {
		name string
		typ  string
		size uint64
	}{
		{"id", "UINT", 32},
		{"samples[0]", "UINT16", 16},
		{"samples[1]", "UINT16", 16},
		{"samples[2]", "UINT16", 16},
		{"tail[0]", "UINT8", 8},
		{"tail[1]", "UINT8", 8},
		{"flag", "UINT8", 1},
	}
	if len(expanded.Rows) != len(want) {
		t.Fatalf("expanded rows = %d, want %d", len(expanded.Rows), len(want))
	}
	for i, w := range want {
		row := expanded.Rows[i]
		if row.ParameterName != w.name || row.SystemParameterName != w.name {
			t.Fatalf("row%d name = %q/%q, want %q", i, row.ParameterName, row.SystemParameterName, w.name)
		}
		if row.DataType != w.typ || row.DataSize != w.size {
			t.Fatalf("row%d = %s/%d, want %s/%d", i, row.DataType, row.DataSize, w.typ, w.size)
		}
	}
	// 每个元素的偏移按元素大小递增，且与紧凑模式的首元素偏移一致。
	if expanded.Rows[1].IOBufferOffset != compact.Rows[1].IOBufferOffset {
		t.Fatalf("samples[0] offset = %d, want %d", expanded.Rows[1].IOBufferOffset, compact.Rows[1].IOBufferOffset)
	}
	if expanded.Rows[2].IOBufferOffset != 6 || expanded.Rows[3].IOBufferOffset != 8 {
		t.Fatalf("samples offsets = %d/%d", expanded.Rows[2].IOBufferOffset, expanded.Rows[3].IOBufferOffset)
	}
	if expanded.Rows[4].IOBufferOffset != compact.Rows[2].IOBufferOffset || expanded.Rows[5].IOBufferOffset != 11 {
		t.Fatalf("tail offsets = %d/%d", expanded.Rows[4].IOBufferOffset, expanded.Rows[5].IOBufferOffset)
	}
	if expanded.Rows[6].IOBufferOffset != compact.Rows[3].IOBufferOffset || expanded.Rows[6].DataSize != 1 {
		t.Fatalf("flag row = %+v, want offset %d", expanded.Rows[6], compact.Rows[3].IOBufferOffset)
	}
}

func TestExpandArrayElementsKeepsNestedStructArraysPerElement(t *testing.T) {
	source := `
            typedef struct { uint16_t code; } Sensor;
            typedef struct {
                Sensor sensors[2];
                uint32_t values[2];
            } Device;
        `
	expanded, err := ParseWithOptions(source, "Device", ParseOptions{ExpandArrayElements: true})
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(expanded.Rows))
	for _, row := range expanded.Rows {
		names = append(names, row.ParameterName)
	}
	// 结构体数组的每个元素按“数组名[下标].成员名”命名；基础类型数组
	// 按“数组名[下标]”命名。
	want := []string{"sensors[0].code", "sensors[1].code", "values[0]", "values[1]"}
	if len(names) != len(want) {
		t.Fatalf("names = %v", names)
	}
	for i, w := range want {
		if names[i] != w {
			t.Fatalf("names[%d] = %q, want %q", i, names[i], w)
		}
	}
	// sensors[2] 共 4 字节，values 从偏移 4 开始，values[1] 在偏移 8。
	if expanded.Rows[3].IOBufferOffset != 8 {
		t.Fatalf("values[1] offset = %d", expanded.Rows[3].IOBufferOffset)
	}
}

func TestExpandArrayElementsNamesStructArrayMembers(t *testing.T) {
	source := `
            typedef struct {
                float value;
                uint32_t source;
                uint32_t status;
            } Reading;

            typedef struct {
                Reading readings[2];
            } Packet;
        `
	compact, err := Parse(source, "Packet")
	if err != nil {
		t.Fatal(err)
	}
	// 默认不展开：readings[2] 整体成一行，只写数组名。
	if len(compact.Rows) != 1 {
		t.Fatalf("compact rows = %d", len(compact.Rows))
	}
	if compact.Rows[0].ParameterName != "readings" || compact.Rows[0].SystemParameterName != "readings" {
		t.Fatalf("compact name = %q/%q", compact.Rows[0].ParameterName, compact.Rows[0].SystemParameterName)
	}
	if compact.Rows[0].DataType != "Reading[2]" || compact.Rows[0].DataSize != 192 {
		t.Fatalf("compact row = %s/%d", compact.Rows[0].DataType, compact.Rows[0].DataSize)
	}

	expanded, err := ParseWithOptions(source, "Packet", ParseOptions{ExpandArrayElements: true})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"readings[0].value",
		"readings[0].source",
		"readings[0].status",
		"readings[1].value",
		"readings[1].source",
		"readings[1].status",
	}
	if len(expanded.Rows) != len(want) {
		t.Fatalf("expanded rows = %d", len(expanded.Rows))
	}
	for i, name := range want {
		row := expanded.Rows[i]
		if row.ParameterName != name || row.SystemParameterName != name {
			t.Fatalf("row%d name = %q/%q, want %q", i, row.ParameterName, row.SystemParameterName, name)
		}
	}
}
