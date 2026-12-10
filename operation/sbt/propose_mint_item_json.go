package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
)

func (it ProposeMintItem) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(struct {
		hint.BaseHinter
		Contract base.Address   `json:"contract"`
		Receiver base.Address   `json:"receiver"`
		Hash     types.SBTHash  `json:"hash"`
		URI      types.URI      `json:"uri"`
		BurnAuth types.BurnAuth `json:"burn_auth"`
	}{it.BaseHinter, it.contract, it.receiver, it.hash, it.uri, it.burnAuth})
}
func (it *ProposeMintItem) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u struct {
		Hint     hint.Hint      `json:"_hint"`
		Contract string         `json:"contract"`
		Receiver string         `json:"receiver"`
		Hash     string         `json:"hash"`
		URI      string         `json:"uri"`
		BurnAuth types.BurnAuth `json:"burn_auth"`
	}
	if err := enc.Unmarshal(b, &u); err != nil {
		return err
	}
	return it.unpack(enc, u.Hint, u.Contract, u.Receiver, u.Hash, u.URI, u.BurnAuth)
}
