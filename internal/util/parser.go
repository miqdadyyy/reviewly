package util

import (
	"encoding/json"
)

func ParseStringToStruct[T any](content string) (value T, err error) {
	if err = json.Unmarshal([]byte(content), &value); err != nil {
		return value, err
	}

	return value, nil
}

func ParseBufferToStruct[T any](data []byte) (value T, err error) {
	if err = json.Unmarshal(data, &value); err != nil {
		return value, err
	}

	return value, nil
}

func CastStruct[T any](value interface{}) (result T) {
	if value == nil {
		return result
	}

	jsonData, _ := json.Marshal(value)
	result, _ = ParseStringToStruct[T](string(jsonData))
	return result
}

func StructToString(value interface{}) (result string) {
	if value == nil {
		return ""
	}

	jsonData, _ := json.Marshal(value)
	return string(jsonData)
}

func StructToBuffer(value interface{}) (result []byte) {
	if value == nil {
		return nil
	}

	jsonData, _ := json.Marshal(value)
	return jsonData
}
