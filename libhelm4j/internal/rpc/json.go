package rpc

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
)

// decodeOptions rejects members that the Go type does not declare, so a mismatch
// with the Java side fails instead of dropping an option.
var decodeOptions = json.JoinOptions(
	json.RejectUnknownMembers(true),
	json.WithUnmarshalers(json.UnmarshalFromFunc(unmarshalInteger)),
)

// unmarshalInteger decodes integers held in an untyped value, such as a chart
// value, as int64. The default float64 loses precision and makes templates
// render 10000000 as 1e+07.
func unmarshalInteger(dec *jsontext.Decoder, target *any) error {
	if dec.PeekKind() != jsontext.KindNumber {
		return errors.ErrUnsupported
	}
	token, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if integer, err := token.Int(); err == nil {
		*target = integer
		return nil
	}
	*target, err = token.Float()
	return err
}

func decode(document []byte, target any) error {
	return json.Unmarshal(document, target, decodeOptions)
}

// encode replaces invalid UTF-8, which chart files may contain.
func encode(value any) ([]byte, error) {
	return json.Marshal(value, jsontext.AllowInvalidUTF8(true))
}
