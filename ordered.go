package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// OrderedMap 保持插入顺序的字符串表，用作表单（教务接口对字段顺序与浏览器保持一致）
// 以及 preload.json 中的 post_data。
type OrderedMap struct {
	keys   []string
	values map[string]string
}

func NewOrderedMap(pairs ...string) *OrderedMap {
	m := &OrderedMap{values: map[string]string{}}
	for i := 0; i+1 < len(pairs); i += 2 {
		m.Set(pairs[i], pairs[i+1])
	}
	return m
}

func (m *OrderedMap) Set(key, value string) {
	if _, ok := m.values[key]; !ok {
		m.keys = append(m.keys, key)
	}
	m.values[key] = value
}

func (m *OrderedMap) Get(key string) (string, bool) {
	v, ok := m.values[key]
	return v, ok
}

func (m *OrderedMap) Value(key string) string { return m.values[key] }

func (m *OrderedMap) Delete(key string) {
	if _, ok := m.values[key]; !ok {
		return
	}
	delete(m.values, key)
	for i, k := range m.keys {
		if k == key {
			m.keys = append(m.keys[:i:i], m.keys[i+1:]...)
			break
		}
	}
}

func (m *OrderedMap) Keys() []string { return append([]string(nil), m.keys...) }
func (m *OrderedMap) Len() int       { return len(m.keys) }

func (m *OrderedMap) Clone() *OrderedMap {
	c := NewOrderedMap()
	for _, k := range m.keys {
		c.Set(k, m.values[k])
	}
	return c
}

// Encode 按插入顺序编码为 application/x-www-form-urlencoded。
func (m *OrderedMap) Encode() string {
	var b strings.Builder
	for i, k := range m.keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(k))
		b.WriteByte('=')
		b.WriteString(url.QueryEscape(m.values[k]))
	}
	return b.String()
}

// CanonicalKey 按键排序后的 JSON，用于去重（与旧版 json.dumps(sort_keys=True) 等价）。
func (m *OrderedMap) CanonicalKey() string {
	keys := m.Keys()
	sort.Strings(keys)
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		writeJSONString(&b, k)
		b.WriteByte(':')
		writeJSONString(&b, m.values[k])
	}
	b.WriteByte('}')
	return b.String()
}

func writeJSONString(b *bytes.Buffer, s string) {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	b.Truncate(b.Len() - 1) // 去掉 Encode 追加的换行
}

func (m *OrderedMap) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range m.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		writeJSONString(&b, k)
		b.WriteByte(':')
		writeJSONString(&b, m.values[k])
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// UnmarshalJSON 保持字段顺序；数字、布尔按字面量转为字符串，null 视为空串。
func (m *OrderedMap) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return fmt.Errorf("期望 JSON 对象")
	}
	*m = *NewOrderedMap()
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return err
		}
		key, _ := keyTok.(string)
		var raw any
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		switch v := raw.(type) {
		case nil:
			m.Set(key, "")
		case string, json.Number, bool:
			m.Set(key, fmt.Sprint(v))
		default:
			return fmt.Errorf("字段 %s 不是简单值", key)
		}
	}
	_, err = dec.Token()
	return err
}
