package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (it MintItem) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(
		bson.M{
			"_hint":     it.Hint().String(),
			"contract":  it.contract,
			"receiver":  it.receiver,
			"hash":      it.hash,
			"uri":       it.uri,
			"burn_auth": it.burnAuth,
		},
	)
}

type MintItemBSONUnmarshaler struct {
	Hint     string         `bson:"_hint"`
	Contract string         `bson:"contract"`
	Receiver string         `bson:"receiver"`
	Hash     string         `bson:"hash"`
	Uri      string         `bson:"uri"`
	BurnAuth types.BurnAuth `bson:"burn_auth"`
}

func (it *MintItem) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	var u MintItemBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *it)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *it)
	}

	if err := it.unpack(enc, ht, u.Contract, u.Receiver, u.Hash, u.Uri, u.BurnAuth); err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *it)
	}
	return nil
}
