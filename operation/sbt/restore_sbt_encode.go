package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/pkg/errors"
)

func (fact *RestoreSBTFact) unpack(
	enc encoder.Encoder,
	sd string,
	bits []byte,
	cid string,
) error {
	switch sender, err := base.DecodeAddress(sd, enc); {
	case err != nil:
		return err
	default:
		fact.sender = sender
	}
	fact.currency = types.CurrencyID(cid)

	hits, err := enc.DecodeSlice(bits)
	if err != nil {
		return err
	}

	items := make([]RestoreSBTItem, len(hits))
	for i, hinter := range hits {
		item, ok := hinter.(RestoreSBTItem)
		if !ok {
			return common.ErrTypeMismatch.Wrap(errors.Errorf("expected RestoreSBTItem, not %T", hinter))
		}

		items[i] = item
	}
	fact.items = items

	return nil
}
