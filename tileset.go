package tile3d

import (
	"encoding/json"
	"errors"
	"io"
)

const (
	TILE_REFINE_ADD     = "ADD"
	TILE_REFINE_REPLACE = "REPLACE"
)

var (
	TileDefaultTransform = [16]float64{1.0, 0.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0, 1.0}
)

type Asset struct {
	Version        string `json:"version"`
	TilesetVersion string `json:"tilesetVersion,omitempty"`
	GltfUpAxis     string `json:"gltfUpAxis,omitempty"`
}

type Content struct {
	URI string `json:"uri"`
}

type Schema struct {
	Maximum float64 `json:"maximum,omitempty"`
	Minimum float64 `json:"minimum,omitempty"`
}

type BoundingVolume struct {
	Region *[]float64 `json:"region,omitempty"`
	Box    *[]float64 `json:"box,omitempty"`
	Sphere *[]float64 `json:"sphere,omitempty"`
}

func (b *BoundingVolume) SetBox(box []float64) error {
	if len(box) != 12 {
		return errors.New("box must 12 element")
	}
	if b.Region != nil || b.Sphere != nil {
		b.Region = nil
		b.Sphere = nil
	}
	b.Box = &box
	return nil
}

func (b *BoundingVolume) SetRegion(region []float64) error {
	if len(region) != 6 {
		return errors.New("region must 6 element")
	}
	if b.Box != nil || b.Sphere != nil {
		b.Box = nil
		b.Sphere = nil
	}
	b.Region = &region
	return nil
}

func (b *BoundingVolume) SetSphere(sphere []float64) error {
	if len(sphere) != 4 {
		return errors.New("sphere must 4 element")
	}
	if b.Box != nil || b.Region != nil {
		b.Box = nil
		b.Region = nil
	}
	b.Sphere = &sphere
	return nil
}

func (b *BoundingVolume) GetRegion() []float64 {
	return *b.Region
}

func (b *BoundingVolume) GetBox() []float64 {
	return *b.Box
}

func (b *BoundingVolume) GetSphere() []float64 {
	return *b.Sphere
}

func (b *BoundingVolume) GetData() []float64 {
	if b.Region != nil {
		return *b.Region
	}
	if b.Box != nil {
		return *b.Box
	}
	if b.Sphere != nil {
		return *b.Sphere
	}
	return nil
}

const MULTIPLE_CONTENTS = "3DTILES_multiple_contents"

type MultipleContent []*Content

type Tile struct {
	Content             *Content               `json:"content,omitempty"`
	Contents            []Content              `json:"contents,omitempty"`
	BoundingVolume      BoundingVolume         `json:"boundingVolume,omitempty"`
	ViewerRequestVolume *BoundingVolume        `json:"viewerRequestVolume,omitempty"`
	GeometricError      float64                `json:"geometricError"`
	// 3D Tiles 1.0 规范键为 "refine" — 旧值 "refinement" 是无效键, Cesium
	// 读不到 → 默认 REPLACE: 叶子细化时 b3dm 钢轨被子瓦片实例替换隐藏
	// (2026-11-09 "岔道全面混乱" 三层乱象同源根因; 写/读两侧同时修复)
	Refine string `json:"refine"`
	Transform           *[16]float64           `json:"transform,omitempty"`
	Children            []Tile                 `json:"children,omitempty"`
	Extensions          map[string]interface{} `json:"extensions,omitempty"`
	Extras              map[string]interface{} `json:"extras,omitempty"`
}

type Tileset struct {
	Asset              Asset                      `json:"asset"`
	GeometricError     float64                    `json:"geometricError"`
	Root               Tile                       `json:"root"`
	Properties         map[string]Schema          `json:"properties,omitempty"`
	ExtensionsUsed     []string                   `json:"extensionsUsed,omitempty"`
	ExtensionsRequired []string                   `json:"extensionsRequired,omitempty"`
	Extensions         map[string]interface{}     `json:"extensions,omitempty"`
	Extras             map[string]interface{}     `json:"extras,omitempty"`
}

func (ts *Tileset) ToJson() (string, error) {
	b, e := json.Marshal(ts)
	return string(b), e
}

func TilesetFromJson(data io.Reader) *Tileset {
	var ts *Tileset
	json.NewDecoder(data).Decode(&ts)
	return ts
}
