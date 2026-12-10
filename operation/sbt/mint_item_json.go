package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
)

type MintItemJSONMarshaler struct {
	hint.BaseHinter
	Contract base.Address   `json:"contract"`
	Receiver base.Address   `json:"receiver"`
	Hash     types.SBTHash  `json:"hash"`
	Uri      types.URI      `json:"uri"`
	BurnAuth types.BurnAuth `json:"burn_auth"`
}

func (it MintItem) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(MintItemJSONMarshaler{
		BaseHinter: it.BaseHinter,
		Contract:   it.contract,
		Receiver:   it.receiver,
		Hash:       it.hash,
		Uri:        it.uri,
		BurnAuth:   it.burnAuth,
	})
}

type MintItemJSONUnmarshaler struct {
	Hint     hint.Hint      `json:"_hint"`
	Contract string         `json:"contract"`
	Receiver string         `json:"receiver"`
	Hash     string         `json:"hash"`
	Uri      string         `json:"uri"`
	BurnAuth types.BurnAuth `json:"burn_auth"`
}

func (it *MintItem) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u MintItemJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *it)
	}

	if err := it.unpack(enc, u.Hint, u.Contract, u.Receiver, u.Hash, u.Uri, u.BurnAuth); err != nil {
		return common.DecorateError(err, common.ErrDecodeJson, *it)
	}

	return nil
}
