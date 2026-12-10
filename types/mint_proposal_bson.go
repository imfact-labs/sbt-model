package types

import (
	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (mp MintProposal) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(bson.M{
		"_hint":     mp.Hint().String(),
		"id":        mp.id,
		"issuer":    mp.issuer,
		"receiver":  mp.receiver,
		"hash":      mp.hash,
		"uri":       mp.uri,
		"burn_auth": mp.burnAuth,
		"status":    mp.status,
	})
}

type MintProposalBSONUnmarshaler struct {
	Hint     string         `bson:"_hint"`
	ID       uint64         `bson:"id"`
	Issuer   string         `bson:"issuer"`
	Receiver string         `bson:"receiver"`
	Hash     string         `bson:"hash"`
	URI      string         `bson:"uri"`
	BurnAuth BurnAuth       `bson:"burn_auth"`
	Status   ProposalStatus `bson:"status"`
}

func (mp *MintProposal) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	e := util.StringError("failed to decode bson of MintProposal")

	var u MintProposalBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return e.Wrap(err)
	}

	return mp.unpack(enc, ht, u.ID, u.Issuer, u.Receiver, u.Hash, u.URI, u.BurnAuth, u.Status)
}
