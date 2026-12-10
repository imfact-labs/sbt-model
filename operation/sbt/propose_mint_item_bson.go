package sbt

import (
	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (it ProposeMintItem) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(bson.M{"_hint": it.Hint().String(), "contract": it.contract, "receiver": it.receiver, "hash": it.hash, "uri": it.uri, "burn_auth": it.burnAuth})
}
func (it *ProposeMintItem) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	var u struct {
		Hint     string         `bson:"_hint"`
		Contract string         `bson:"contract"`
		Receiver string         `bson:"receiver"`
		Hash     string         `bson:"hash"`
		URI      string         `bson:"uri"`
		BurnAuth types.BurnAuth `bson:"burn_auth"`
	}
	if err := enc.Unmarshal(b, &u); err != nil {
		return err
	}
	h, err := hint.ParseHint(u.Hint)
	if err != nil {
		return err
	}
	return it.unpack(enc, h, u.Contract, u.Receiver, u.Hash, u.URI, u.BurnAuth)
}
