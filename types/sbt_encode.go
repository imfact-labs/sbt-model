package types

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
)

func (s *SBT) unpack(
	enc encoder.Encoder,
	ht hint.Hint,
	id uint64,
	st SBTStatus,
	is string,
	ow string,
	hs string,
	uri string,
	ba BurnAuth,
) error {
	s.BaseHinter = hint.NewBaseHinter(ht)
	s.status = st
	s.hash = SBTHash(hs)
	s.uri = URI(uri)
	s.burnAuth = ba

	issuer, err := base.DecodeAddress(is, enc)
	if err != nil {
		return err
	}
	s.issuer = issuer

	owner, err := base.DecodeAddress(ow, enc)
	if err != nil {
		return err
	}
	s.owner = owner
	s.id = id

	return nil
}
