package types

import (
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
)

func (s SBT) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(bson.M{
		"_hint":     s.Hint().String(),
		"sbt_idx":   s.id,
		"status":    s.status,
		"issuer":    s.issuer,
		"owner":     s.owner,
		"hash":      s.hash,
		"uri":       s.uri,
		"burn_auth": s.burnAuth,
	})
}

type SBTBSONUnmarshaler struct {
	Hint     string    `bson:"_hint"`
	ID       uint64    `bson:"sbt_idx"`
	Status   SBTStatus `bson:"status"`
	Issuer   string    `bson:"issuer"`
	Owner    string    `bson:"owner"`
	Hash     string    `bson:"hash"`
	URI      string    `bson:"uri"`
	BurnAuth BurnAuth  `bson:"burn_auth"`
}

func (s *SBT) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	e := util.StringError("failed to decode bson of SBT")

	var u SBTBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return e.Wrap(err)
	}

	return s.unpack(enc, ht, u.ID, u.Status, u.Issuer, u.Owner, u.Hash, u.URI, u.BurnAuth)
}
