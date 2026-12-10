package types

import (
	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (policy CollectionPolicy) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(bson.M{
		"_hint":            policy.Hint().String(),
		"name":             policy.name,
		"uri":              policy.uri,
		"minter_whitelist": policy.whitelist,
		"issuance_mode":    policy.issuanceMode,
	})
}

type PolicyBSONUnmarshaler struct {
	Hint         string       `bson:"_hint"`
	Name         string       `bson:"name"`
	URI          string       `bson:"uri"`
	Whites       []string     `bson:"minter_whitelist"`
	IssuanceMode IssuanceMode `bson:"issuance_mode"`
}

func (policy *CollectionPolicy) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	e := util.StringError("failed to decode bson of CollectionPolicy")

	var u PolicyBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return e.Wrap(err)
	}

	return policy.unpack(enc, ht, u.Name, u.URI, u.Whites, u.IssuanceMode)
}
