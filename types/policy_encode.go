package types

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

func (policy *CollectionPolicy) unpack(
	enc encoder.Encoder,
	ht hint.Hint,
	nm string,
	uri string,
	bws []string,
	im IssuanceMode,
) error {
	policy.BaseHinter = hint.NewBaseHinter(ht)
	policy.name = CollectionName(nm)
	policy.uri = URI(uri)
	policy.issuanceMode = im

	whitelist := make([]base.Address, len(bws))
	for i, bw := range bws {
		white, err := base.DecodeAddress(bw, enc)
		if err != nil {
			return err
		}
		whitelist[i] = white
	}
	policy.whitelist = whitelist

	return nil
}
