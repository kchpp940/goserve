package micro

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestNewMessage tests the NewMessage function.
func TestNewMessage(t *testing.T) {
	t.Run("with data and no error", func(t *testing.T) {
		data := "test data"
		msg := NewMessage(&data, nil)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, data, *msg.Data)
		assert.Nil(t, msg.Error)
	})

	t.Run("with data and error", func(t *testing.T) {
		data := "test data"
		err := errors.New("test error")
		msg := NewMessage(&data, err)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, data, *msg.Data)
		assert.NotNil(t, msg.Error)
		assert.Equal(t, "test error", *msg.Error)
	})

	t.Run("with nil data and error", func(t *testing.T) {
		var data *string = nil
		err := errors.New("test error")
		msg := NewMessage(data, err)
		assert.Nil(t, msg.Data)
		assert.NotNil(t, msg.Error)
		assert.Equal(t, "test error", *msg.Error)
	})

	t.Run("with nil error", func(t *testing.T) {
		data := 42
		msg := NewMessage(&data, nil)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, 42, *msg.Data)
		assert.Nil(t, msg.Error)
	})
}

// TestNewMsgToJson tests the MsgToJson function.
func TestNewMsgToJson(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("valid dto", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		jsonBytes, err := MsgToJson(&dto)
		assert.NoError(t, err)
		assert.NotNil(t, jsonBytes)

		var msg message[TestDTO]
		err = json.Unmarshal(jsonBytes, &msg)
		assert.NoError(t, err)
		assert.NotNil(t, msg.Data)
		assert.Equal(t, "John Doe", msg.Data.Name)
		assert.Equal(t, 30, msg.Data.Age)
		assert.Nil(t, msg.Error)
	})

	t.Run("validation error - missing required field", func(t *testing.T) {
		dto := TestDTO{Name: "", Age: 25}
		jsonBytes, err := MsgToJson(&dto)
		assert.Error(t, err)
		assert.Nil(t, jsonBytes)
		assert.Contains(t, err.Error(), "name is required")
	})

	t.Run("validation error - age constraint", func(t *testing.T) {
		dto := TestDTO{Name: "Jane Doe", Age: 17}
		jsonBytes, err := MsgToJson(&dto)
		assert.Error(t, err)
		assert.Nil(t, jsonBytes)
		assert.Contains(t, err.Error(), "age must be greater than or equal to 18")
	})

	t.Run("with nil dto", func(t *testing.T) {
		var dto *TestDTO = nil
		jsonBytes, err := MsgToJson(dto)
		assert.Error(t, err)
		assert.Nil(t, jsonBytes)
	})

	t.Run("with simple type", func(t *testing.T) {
		data := "hello world"
		jsonBytes, err := MsgToJson(&data)
		assert.Error(t, err)
		assert.Nil(t, jsonBytes)
	})
}

// TestNewJsonToMsg tests the JsonToMsg function.
func TestNewJsonToMsg(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("valid json message", func(t *testing.T) {
		dto := TestDTO{Name: "John Doe", Age: 30}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "John Doe", parsed.Name)
		assert.Equal(t, 30, parsed.Age)
	})

	t.Run("message with error", func(t *testing.T) {
		errMsg := "an error occurred"
		msg := message[TestDTO]{
			Data:  nil,
			Error: &errMsg,
		}
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Equal(t, errMsg, err.Error())
		assert.Nil(t, parsed)
	})

	t.Run("invalid json", func(t *testing.T) {
		jsonBytes := []byte(`{"data": "invalid"`)
		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
	})

	t.Run("validation error - age constraint", func(t *testing.T) {
		dto := TestDTO{Name: "Jane Doe", Age: 17}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
		assert.Contains(t, err.Error(), "age must be greater than or equal to 18")
	})

	t.Run("validation error - missing required field", func(t *testing.T) {
		dto := TestDTO{Name: "", Age: 25}
		msg := NewMessage(&dto, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
		assert.Contains(t, err.Error(), "name is required")
	})

	t.Run("empty json object", func(t *testing.T) {
		jsonBytes := []byte(`{}`)
		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
	})

	t.Run("with simple type", func(t *testing.T) {
		data := "hello world"
		msg := NewMessage(&data, nil)
		jsonBytes, _ := json.Marshal(msg)

		parsed, err := JsonToMsg[string](jsonBytes)
		assert.Error(t, err)
		assert.Nil(t, parsed)
		assert.Contains(t, err.Error(), "only struct payloads are valid for validation")
	})
}

func TestMessageRegression_ValidData(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	dto := TestDTO{Name: "Alice", Age: 25}

	jsonBytes, err := MsgToJson(&dto)
	assert.NoError(t, err)
	assert.NotNil(t, jsonBytes)

	parsed, err := JsonToMsg[TestDTO](jsonBytes)
	assert.NoError(t, err)
	assert.NotNil(t, parsed)
	assert.Equal(t, "Alice", parsed.Name)
	assert.Equal(t, 25, parsed.Age)
}

func TestMessageRegression_EmptyData(t *testing.T) {
	type EmptyDTO struct{}

	dto := EmptyDTO{}

	jsonBytes, err := MsgToJson(&dto)
	assert.NoError(t, err)
	assert.NotNil(t, jsonBytes)

	parsed, err := JsonToMsg[EmptyDTO](jsonBytes)
	assert.NoError(t, err)
	assert.NotNil(t, parsed)
}

func TestMessageRegression_ErrorOnly(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
	}

	errMsg := "service unavailable"
	msg := NewMessage[TestDTO](nil, errors.New(errMsg))
	jsonBytes, err := json.Marshal(msg)
	assert.NoError(t, err)

	parsed, err := JsonToMsg[TestDTO](jsonBytes)
	assert.Error(t, err)
	assert.Equal(t, errMsg, err.Error())
	assert.Nil(t, parsed)
}

func TestMessageRegression_InvalidDTO(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required,min=3"`
	}

	invalidDto := TestDTO{Name: "AB"}

	jsonBytes, err := MsgToJson(&invalidDto)
	assert.Error(t, err)
	assert.Nil(t, jsonBytes)
	assert.Contains(t, err.Error(), "name")

	msg := NewMessage(&invalidDto, nil)
	jsonBytes, _ = json.Marshal(msg)

	parsed, err := JsonToMsg[TestDTO](jsonBytes)
	assert.Error(t, err)
	assert.Nil(t, parsed)
	assert.Contains(t, err.Error(), "name")
}

func TestMessageRegression_SliceAndMap(t *testing.T) {
	sliceData := []string{"a", "b", "c"}
	jsonBytes, err := MsgToJson(&sliceData)
	assert.NoError(t, err)
	assert.NotNil(t, jsonBytes)

	parsed, err := JsonToMsg[[]string](jsonBytes)
	assert.NoError(t, err)
	assert.NotNil(t, parsed)
	assert.Equal(t, sliceData, *parsed)

	mapData := map[string]string{"key": "value"}
	jsonBytes, err = MsgToJson(&mapData)
	assert.NoError(t, err)
	assert.NotNil(t, jsonBytes)

	parsedMap, err := JsonToMsg[map[string]string](jsonBytes)
	assert.NoError(t, err)
	assert.NotNil(t, parsedMap)
	assert.Equal(t, mapData, *parsedMap)
}

type testDTO struct {
	Name string `json:"name" validate:"required,min=2"`
	Age  int    `json:"age" validate:"gte=0"`
}

func TestMsgToJson_TableDriven(t *testing.T) {
	tests := []struct {
		name       string
		input      *testDTO
		wantErr    bool
		wantNil    bool
		errContains string
	}{
		{
			name:    "valid dto",
			input:   &testDTO{Name: "Alice", Age: 25},
			wantErr: false,
			wantNil: false,
		},
		{
			name:        "empty data - empty struct values",
			input:       &testDTO{Name: "AB", Age: 0},
			wantErr:     false,
			wantNil:     false,
		},
		{
			name:        "invalid dto - missing required field",
			input:       &testDTO{Name: "", Age: 30},
			wantErr:     true,
			wantNil:     true,
			errContains: "name",
		},
		{
			name:        "invalid dto - name too short",
			input:       &testDTO{Name: "A", Age: 30},
			wantErr:     true,
			wantNil:     true,
			errContains: "name",
		},
		{
			name:        "nil input",
			input:       nil,
			wantErr:     true,
			wantNil:     true,
			errContains: "invalid payload",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonBytes, err := MsgToJson(tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}

			if tt.wantNil {
				assert.Nil(t, jsonBytes)
			} else {
				assert.NotNil(t, jsonBytes)
			}

			if !tt.wantErr {
				var msg message[testDTO]
				err = json.Unmarshal(jsonBytes, &msg)
				assert.NoError(t, err)
				assert.NotNil(t, msg.Data)
				assert.Nil(t, msg.Error)
				assert.Equal(t, tt.input.Name, msg.Data.Name)
				assert.Equal(t, tt.input.Age, msg.Data.Age)
			}
		})
	}
}

func TestJsonToMsg_TableDriven(t *testing.T) {
	validDTO := testDTO{Name: "Alice", Age: 25}
	invalidDTO := testDTO{Name: "A", Age: 25}

	validMsg := NewMessage(&validDTO, nil)
	validBytes, _ := json.Marshal(validMsg)

	errorOnlyMsg := NewMessage[testDTO](nil, errors.New("service error"))
	errorOnlyBytes, _ := json.Marshal(errorOnlyMsg)

	errorWithDataMsg := NewMessage(&validDTO, errors.New("partial error"))
	errorWithDataBytes, _ := json.Marshal(errorWithDataMsg)

	errorWithInvalidDataMsg := NewMessage(&invalidDTO, errors.New("error with invalid data"))
	errorWithInvalidDataBytes, _ := json.Marshal(errorWithInvalidDataMsg)

	invalidDataMsg := NewMessage(&invalidDTO, nil)
	invalidDataBytes, _ := json.Marshal(invalidDataMsg)

	emptyMsg := NewMessage[testDTO](nil, nil)
	emptyBytes, _ := json.Marshal(emptyMsg)

	tests := []struct {
		name         string
		input        []byte
		wantErr      bool
		wantDataNil  bool
		errContains  string
		dataAssert   func(*testing.T, *testDTO)
	}{
		{
			name:        "valid dto",
			input:       validBytes,
			wantErr:     false,
			wantDataNil: false,
			dataAssert: func(t *testing.T, d *testDTO) {
				assert.Equal(t, "Alice", d.Name)
				assert.Equal(t, 25, d.Age)
			},
		},
		{
			name:        "error message - no data",
			input:       errorOnlyBytes,
			wantErr:     true,
			wantDataNil: true,
			errContains: "service error",
		},
		{
			name:        "error message - with data (partial success)",
			input:       errorWithDataBytes,
			wantErr:     true,
			wantDataNil: false,
			errContains: "partial error",
			dataAssert: func(t *testing.T, d *testDTO) {
				assert.Equal(t, "Alice", d.Name)
				assert.Equal(t, 25, d.Age)
			},
		},
		{
			name:        "error message - with invalid data (error优先, 跳过data校验)",
			input:       errorWithInvalidDataBytes,
			wantErr:     true,
			wantDataNil: false,
			errContains: "error with invalid data",
			dataAssert: func(t *testing.T, d *testDTO) {
				assert.Equal(t, "A", d.Name)
				assert.Equal(t, 25, d.Age)
			},
		},
		{
			name:        "invalid dto in normal message",
			input:       invalidDataBytes,
			wantErr:     true,
			wantDataNil: true,
			errContains: "name",
		},
		{
			name:        "invalid json",
			input:       []byte(`{invalid`),
			wantErr:     true,
			wantDataNil: true,
		},
		{
			name:        "empty data (nil data, no error) - validation fails for nil",
			input:       emptyBytes,
			wantErr:     true,
			wantDataNil: true,
			errContains: "invalid payload",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := JsonToMsg[testDTO](tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}

			if tt.wantDataNil {
				assert.Nil(t, parsed)
			} else {
				assert.NotNil(t, parsed)
				if tt.dataAssert != nil {
					tt.dataAssert(t, parsed)
				}
			}
		})
	}
}

func TestMsgToJson_EmptyStruct(t *testing.T) {
	type EmptyDTO struct{}

	dto := EmptyDTO{}
	jsonBytes, err := MsgToJson(&dto)
	assert.NoError(t, err)
	assert.NotNil(t, jsonBytes)

	var msg message[EmptyDTO]
	err = json.Unmarshal(jsonBytes, &msg)
	assert.NoError(t, err)
	assert.NotNil(t, msg.Data)
	assert.Nil(t, msg.Error)
}

func TestMessageNilEmptySymmetry(t *testing.T) {
	type TestDTO struct {
		Name string `json:"name" validate:"required"`
	}

	t.Run("MsgToJson(nil) vs JsonToMsg(nil data + no error)", func(t *testing.T) {
		sendNilResult, sendErr := MsgToJson[TestDTO](nil)
		assert.Error(t, sendErr)
		assert.Nil(t, sendNilResult)
		assert.Contains(t, sendErr.Error(), "invalid payload")

		nilDataMsg := NewMessage[TestDTO](nil, nil)
		nilDataBytes, _ := json.Marshal(nilDataMsg)

		recvNilResult, recvErr := JsonToMsg[TestDTO](nilDataBytes)
		assert.Error(t, recvErr)
		assert.Nil(t, recvNilResult)
		assert.Contains(t, recvErr.Error(), "invalid payload")

		t.Logf("Symmetry: MsgToJson(nil) and JsonToMsg({data:null}) both return nil+error")
	})

	t.Run("MsgToJson(valid) round-trips through JsonToMsg", func(t *testing.T) {
		dto := TestDTO{Name: "test"}

		jsonBytes, err := MsgToJson(&dto)
		assert.NoError(t, err)
		assert.NotNil(t, jsonBytes)

		parsed, err := JsonToMsg[TestDTO](jsonBytes)
		assert.NoError(t, err)
		assert.NotNil(t, parsed)
		assert.Equal(t, "test", parsed.Name)
	})

	t.Run("MsgToJson(invalid) never produces message; JsonToMsg(manual invalid) rejects", func(t *testing.T) {
		invalidDto := TestDTO{Name: ""}

		sendResult, sendErr := MsgToJson(&invalidDto)
		assert.Error(t, sendErr)
		assert.Nil(t, sendResult)

		invalidMsg := NewMessage(&invalidDto, nil)
		invalidBytes, _ := json.Marshal(invalidMsg)

		recvResult, recvErr := JsonToMsg[TestDTO](invalidBytes)
		assert.Error(t, recvErr)
		assert.Nil(t, recvResult)

		t.Logf("Symmetry: Sender refuses invalid DTO; Receiver also refuses invalid DTO in normal messages")
	})
}
