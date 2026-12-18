package state

import (
	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func (s CollectionStateValue) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(
		bson.M{
			"_hint":            s.Hint().String(),
			"collectiondesign": s.Design,
		},
	)
}

type CollectionStateValueBSONUnmarshaler struct {
	Hint   string   `bson:"_hint"`
	Design bson.Raw `bson:"collectiondesign"`
}

func (s *CollectionStateValue) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	e := util.StringError("failed to decode bson of CollectionStateValue")

	var u CollectionStateValueBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return e.Wrap(err)
	}
	s.BaseHinter = hint.NewBaseHinter(ht)

	var nd types.Design
	if err := nd.DecodeBSON(u.Design, enc); err != nil {
		return e.Wrap(err)
	}
	s.Design = nd

	return nil
}

func (s LastSBTIndexStateValue) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(
		bson.M{
			"_hint": s.Hint().String(),
			"index": s.id,
		},
	)
}

type CollectionLastSBTIndexStateValueBSONUnmarshaler struct {
	Hint  string `bson:"_hint"`
	Index uint64 `bson:"index"`
}

func (s *LastSBTIndexStateValue) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	e := util.StringError("failed to decode bson of CollectionLastSBTIndexStateValue")

	var u CollectionLastSBTIndexStateValueBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return e.Wrap(err)
	}
	s.BaseHinter = hint.NewBaseHinter(ht)

	s.id = u.Index

	return nil
}

func (s LastMintProposalIndexStateValue) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(bson.M{"_hint": s.Hint().String(), "index": s.id})
}
func (s *LastMintProposalIndexStateValue) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	var u struct {
		Hint  string `bson:"_hint"`
		Index uint64 `bson:"index"`
	}
	if err := enc.Unmarshal(b, &u); err != nil {
		return err
	}
	h, err := hint.ParseHint(u.Hint)
	if err != nil {
		return err
	}
	s.BaseHinter = hint.NewBaseHinter(h)
	s.id = u.Index
	return nil
}
func (s MintProposalStateValue) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(bson.M{"_hint": s.Hint().String(), "mintproposal": s.Proposal})
}
func (s *MintProposalStateValue) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	var u struct {
		Hint     string   `bson:"_hint"`
		Proposal bson.Raw `bson:"mintproposal"`
	}
	if err := enc.Unmarshal(b, &u); err != nil {
		return err
	}
	h, err := hint.ParseHint(u.Hint)
	if err != nil {
		return err
	}
	var p types.MintProposal
	if err := p.DecodeBSON(u.Proposal, enc); err != nil {
		return err
	}
	s.BaseHinter = hint.NewBaseHinter(h)
	s.Proposal = p
	return nil
}

func (s SBTStateValue) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(
		bson.M{
			"_hint": s.Hint().String(),
			"sbt":   s.SBT,
		},
	)
}

type SBTStateValueBSONUnmarshaler struct {
	Hint string   `bson:"_hint"`
	SBT  bson.Raw `bson:"sbt"`
}

func (s *SBTStateValue) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	e := util.StringError("failed to decode bson of SBTStateValue")

	var u SBTStateValueBSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	ht, err := hint.ParseHint(u.Hint)
	if err != nil {
		return e.Wrap(err)
	}
	s.BaseHinter = hint.NewBaseHinter(ht)

	var n types.SBT
	if err := n.DecodeBSON(u.SBT, enc); err != nil {
		return e.Wrap(err)
	}
	s.SBT = n

	return nil
}

func (s SBTFingerprintStateValue) MarshalBSON() ([]byte, error) {
	return bsonenc.Marshal(bson.M{"_hint": s.Hint().String(), "exists": s.exists})
}

func (s *SBTFingerprintStateValue) DecodeBSON(b []byte, enc *bsonenc.Encoder) error {
	var u struct {
		Hint   string `bson:"_hint"`
		Exists bool   `bson:"exists"`
	}
	if err := enc.Unmarshal(b, &u); err != nil {
		return err
	}
	h, err := hint.ParseHint(u.Hint)
	if err != nil {
		return err
	}
	s.BaseHinter = hint.NewBaseHinter(h)
	s.exists = u.Exists
	return nil
}
