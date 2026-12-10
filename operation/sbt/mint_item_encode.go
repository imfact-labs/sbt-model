package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
)

func (it *MintItem) unpack(
	enc encoder.Encoder,
	ht hint.Hint,
	ca, ra, hs, uri string,
	ba types.BurnAuth,
) error {
	it.BaseHinter = hint.NewBaseHinter(ht)
	it.hash = types.SBTHash(hs)
	it.uri = types.URI(uri)
	it.burnAuth = ba

	switch a, err := base.DecodeAddress(ca, enc); {
	case err != nil:
		return err
	default:
		it.contract = a
	}

	switch a, err := base.DecodeAddress(ra, enc); {
	case err != nil:
		return err
	default:
		it.receiver = a
	}

	return nil
}
