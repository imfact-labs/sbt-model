package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

type RestoreSBTItemJSONMarshaler struct {
	hint.BaseHinter
	Contract base.Address `json:"contract"`
	SBTIdx   uint64       `json:"sbt_idx"`
}

func (i RestoreSBTItem) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(RestoreSBTItemJSONMarshaler{
		BaseHinter: i.BaseHinter,
		Contract:   i.contract,
		SBTIdx:     i.sbtIdx,
	})
}

type RestoreSBTItemJSONUnmarshaler struct {
	Hint     hint.Hint `json:"_hint"`
	Contract string    `json:"contract"`
	SBTIdx   uint64    `json:"sbt_idx"`
}

func (i *RestoreSBTItem) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u RestoreSBTItemJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *i)
	}

	if err := i.unpack(enc, u.Hint, u.Contract, u.SBTIdx); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *i)
	}

	return nil
}
