package protocol

import (
	"encoding/json"
	"fmt"
	"io"
)

func decodeSingleJSON(r io.Reader, dst any, strict bool) error {
	dec := json.NewDecoder(r)
	if strict {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("request must contain one JSON object")
	}
	return nil
}

func DecodeStrictBody(r io.Reader, dst any) error {
	return decodeSingleJSON(r, dst, true)
}

// DecodeRequestBody decodes a single JSON object while ignoring unknown
// provider or client extension fields (such as Gemini parametersJsonSchema,
// safetySettings, toolConfig, or OpenAI stream_options).
func DecodeRequestBody(r io.Reader, dst any) error {
	return decodeSingleJSON(r, dst, false)
}
