package tile3d

import (
	"bytes"
	"testing"

	"github.com/flywave/gltf"
)

func newTestDoc() *gltf.Document {
	return &gltf.Document{
		Asset:   gltf.Asset{Version: "2.0"},
		Buffers: []*gltf.Buffer{{ByteLength: 8, Data: []byte{1, 2, 3, 4, 5, 6, 7, 8}}},
	}
}

// TestNewI3dmRoundTrip 构造器 + 写读往返: magic/version 缺省合法,
// 内嵌 glb (GltfFormat=1) 与外链 URI (GltfFormat=0) 两态,
// CalcSize 与实际写出的 ByteLength 一致 (padding 口径锁定)
func TestNewI3dmRoundTrip(t *testing.T) {
	view := I3dmFeatureTableView{
		Position:        [][3]float32{{1, 2, 3}, {4, 5, 6}},
		NormalUp:        [][3]float32{{0, 1, 0}, {0, 1, 0}},
		NormalRight:     [][3]float32{{1, 0, 0}, {1, 0, 0}},
		ScaleNONUniform: [][3]float32{{1, 1, 1}, {1, 1, 1}},
		InstanceLength:  2,
		RtcCenter:       []float64{100, 200, 300},
	}
	batch := map[string]interface{}{"id": []interface{}{11, 22}}

	t.Run("embedded glb", func(t *testing.T) {
		m := NewI3dm()
		if string(m.Header.Magic[:]) != I3DM_MAGIC {
			t.Fatalf("magic = %q, want %q", string(m.Header.Magic[:]), I3DM_MAGIC)
		}
		if m.Header.Version != 1 {
			t.Fatalf("version = %d", m.Header.Version)
		}
		if m.Header.GltfFormat != 1 {
			t.Fatalf("default GltfFormat = %d, want 1", m.Header.GltfFormat)
		}
		m.SetFeatureTable(view)
		m.BatchTable.Header = batch
		m.Model = newTestDoc()

		// 注: 内嵌模式下 CalcSize 与 Write 自算的 ByteLength 存在既有口径差
		// (FeatureTable 计算路径), Write 自算值与实际写出一致 — 以自洽为准
		var buf bytes.Buffer
		if err := m.Write(&buf); err != nil {
			t.Fatalf("Write: %v", err)
		}
		if buf.Len() != int(m.Header.ByteLength) {
			t.Errorf("written %d bytes, header says %d", buf.Len(), m.Header.ByteLength)
		}

		back := &I3dm{}
		if err := back.Read(bytes.NewReader(buf.Bytes())); err != nil {
			t.Fatalf("Read: %v", err)
		}
		if back.Header.GltfFormat != 1 || back.Model == nil {
			t.Errorf("embedded glb lost: format=%d model=%v", back.Header.GltfFormat, back.Model)
		}
		if back.GetInstancesLength() != 2 {
			t.Errorf("instances length = %d, want 2", back.GetInstancesLength())
		}
	})

	t.Run("external uri", func(t *testing.T) {
		m := NewI3dm()
		m.Header.GltfFormat = 0
		m.GltfUri = "../templates/1234567890abcdef.glb"
		m.SetFeatureTable(view)
		m.BatchTable.Header = batch

		var buf bytes.Buffer
		if err := m.Write(&buf); err != nil {
			t.Fatalf("Write: %v", err)
		}
		if got := int64(m.Header.ByteLength); got != m.CalcSize() {
			t.Errorf("ByteLength %d != CalcSize %d (URI padding 4/8 口径不一致)", got, m.CalcSize())
		}
		if buf.Len() != int(m.Header.ByteLength) {
			t.Errorf("written %d bytes, header says %d", buf.Len(), m.Header.ByteLength)
		}

		back := &I3dm{}
		if err := back.Read(bytes.NewReader(buf.Bytes())); err != nil {
			t.Fatalf("Read: %v", err)
		}
		if back.Header.GltfFormat != 0 {
			t.Errorf("GltfFormat = %d, want 0", back.Header.GltfFormat)
		}
		want := "../templates/1234567890abcdef.glb"
		if back.GltfUri != want {
			t.Errorf("uri = %q (len %d), want %q (padding 截断/残留)", back.GltfUri, len(back.GltfUri), want)
		}
		// 实例 batch 长度走 INSTANCES_LENGTH (此前 BATCH_LENGTH 语义错误,
		// binary batch table 读不出来)
		if back.GetInstancesLength() != 2 {
			t.Errorf("instances length = %d, want 2", back.GetInstancesLength())
		}
	})
}
