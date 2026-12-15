package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

type RevokeSBTItemJSONMarshaler struct {
	hint.BaseHinter
	Contract base.Address `json:"contract"`
	SBTIdx   uint64       `json:"sbt_idx"`
}

func (i RevokeSBTItem) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(RevokeSBTItemJSONMarshaler{
		BaseHinter: i.BaseHinter,
		Contract:   i.contract,
		SBTIdx:     i.sbtIdx,
	})
}

type RevokeSBTItemJSONUnmarshaler struct {
	Hint     hint.Hint `json:"_hint"`
	Contract string    `json:"contract"`
	SBTIdx   uint64    `json:"sbt_idx"`
}

func (i *RevokeSBTItem) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u RevokeSBTItemJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *i)
	}

	if err := i.unpack(enc, u.Hint, u.Contract, u.SBTIdx); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *i)
	}

	return nil
}
