package sbt

import (
	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/util/hint"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (it AcceptIssuanceItem) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(
		bson.M{
			"_hint":             it.Hint().String(),
			"contract":          it.contract,
			"mint_proposal_idx": it.mintProposalIdx,
		},
	)
}

type AcceptIssuanceItemBSONUnmarshaler struct {
	Hint            string `bson:"_hint"`
	Contract        string `bson:"contract"`
	MintProposalIdx uint64 `bson:"mint_proposal_idx"`
}

func (it *AcceptIssuanceItem) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	var u AcceptIssuanceItemBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *it)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *it)
	}

	if err := it.unpack(enc, ht, u.Contract, u.MintProposalIdx); err != nil {
		return common.DecorateError(err, common.ErrDecodeBson, *it)
	}
	return nil
}
