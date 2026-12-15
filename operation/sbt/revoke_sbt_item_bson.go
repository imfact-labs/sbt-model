package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/util/hint"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (i RevokeSBTItem) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(
		bson.M{
			"_hint":    i.Hint().String(),
			"contract": i.contract,
			"sbt_idx":  i.sbtIdx,
		},
	)
}

type RevokeSBTItemBSONUnmarshaler struct {
	Hint     string `bson:"_hint"`
	Contract string `bson:"contract"`
	SBTIdx   uint64 `bson:"sbt_idx"`
}

func (i *RevokeSBTItem) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	var u RevokeSBTItemBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *i)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *i)
	}

	if err := i.unpack(enc, ht, u.Contract, u.SBTIdx); err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *i)
	}

	return nil
}
