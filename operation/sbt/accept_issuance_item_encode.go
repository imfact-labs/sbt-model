package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

func (it *AcceptIssuanceItem) unpack(
	enc encoder.Encoder,
	ht hint.Hint,
	ca string,
	mp uint64,
) error {
	it.BaseHinter = hint.NewBaseHinter(ht)
	switch a, err := base.DecodeAddress(ca, enc); {
	case err != nil:
		return err
	default:
		it.contract = a
	}

	it.mintProposalIdx = mp

	return nil
}
