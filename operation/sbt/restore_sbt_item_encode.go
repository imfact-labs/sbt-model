package sbt

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

func (i *RestoreSBTItem) unpack(
	enc encoder.Encoder,
	ht hint.Hint,
	ca string,
	sbt uint64,
) error {
	i.BaseHinter = hint.NewBaseHinter(ht)
	switch a, err := base.DecodeAddress(ca, enc); {
	case err != nil:
		return err
	default:
		i.contract = a
	}

	i.sbtIdx = sbt

	return nil
}
