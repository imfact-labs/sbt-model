package types

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

func (mp *MintProposal) unpack(
	enc encoder.Encoder,
	ht hint.Hint,
	id uint64,
	is string,
	rc string,
	hs string,
	uri string,
	ba BurnAuth,
	st ProposalStatus,
) error {
	mp.BaseHinter = hint.NewBaseHinter(ht)
	mp.id = id
	mp.hash = SBTHash(hs)
	mp.uri = URI(uri)
	mp.burnAuth = ba
	mp.status = st

	issuer, err := base.DecodeAddress(is, enc)
	if err != nil {
		return err
	}
	mp.issuer = issuer

	receiver, err := base.DecodeAddress(rc, enc)
	if err != nil {
		return err
	}
	mp.receiver = receiver

	return nil
}
