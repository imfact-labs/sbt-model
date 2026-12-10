package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
)

func (it *ProposeMintItem) unpack(enc encoder.Encoder, h hint.Hint, c, r, hs, u string, b types.BurnAuth) error {
	ca, err := base.DecodeAddress(c, enc)
	if err != nil {
		return err
	}
	ra, err := base.DecodeAddress(r, enc)
	if err != nil {
		return err
	}
	it.BaseHinter = hint.NewBaseHinter(h)
	it.contract = ca
	it.receiver = ra
	it.hash = types.SBTHash(hs)
	it.uri = types.URI(u)
	it.burnAuth = b
	return nil
}
