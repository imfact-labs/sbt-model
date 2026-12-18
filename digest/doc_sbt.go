package digest

import (
	mongodbst "github.com/imfact-labs/currency-model/digest/mongodb"
	cstate "github.com/imfact-labs/currency-model/state"
	"github.com/imfact-labs/currency-model/utils/bsonenc"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/sbt-model/state"
	"github.com/imfact-labs/sbt-model/types"
)

type SBTCollectionDoc struct {
	mongodbst.BaseDoc
	st base.State
	de types.Design
}

func NewSBTCollectionDoc(st base.State, enc encoder.Encoder) (SBTCollectionDoc, error) {
	de, err := state.StateCollectionValue(st)
	if err != nil {
		return SBTCollectionDoc{}, err
	}
	b, err := mongodbst.NewBaseDoc(nil, st, enc)
	if err != nil {
		return SBTCollectionDoc{}, err
	}

	return SBTCollectionDoc{
		BaseDoc: b,
		st:      st,
		de:      *de,
	}, nil
}

func (doc SBTCollectionDoc) MarshalBSON() ([]byte, error) {
	m, err := doc.BaseDoc.M()
	if err != nil {
		return nil, err
	}

	m["contract"] = doc.de.Contract()
	m["height"] = doc.st.Height()
	m["design"] = doc.de

	return bsonenc.Marshal(m)
}

type SBTDoc struct {
	mongodbst.BaseDoc
	st        base.State
	sbt       types.SBT
	addresses []base.Address
	owner     string
}

func NewSBTDoc(st base.State, enc encoder.Encoder) (*SBTDoc, error) {
	sbt, err := state.StateSBTValue(st)
	if err != nil {
		return nil, err
	}

	b, err := mongodbst.NewBaseDoc(nil, st, enc)
	if err != nil {
		return nil, err
	}

	return &SBTDoc{
		BaseDoc:   b,
		st:        st,
		sbt:       *sbt,
		addresses: sbt.Addresses(),
		owner:     sbt.Owner().String(),
	}, nil
}

func (doc SBTDoc) MarshalBSON() ([]byte, error) {
	m, err := doc.BaseDoc.M()
	if err != nil {
		return nil, err
	}

	parsedKey, err := cstate.ParseStateKey(doc.st.Key(), state.SBTPrefix, 4)
	if err != nil {
		return nil, err
	}

	m["contract"] = parsedKey[1]
	m["sbt_idx"] = doc.sbt.ID()
	m["owner"] = doc.sbt.Owner()
	m["addresses"] = doc.addresses
	m["istoken"] = true
	m["height"] = doc.st.Height()

	return bsonenc.Marshal(m)
}

type SBTLastIndexDoc struct {
	mongodbst.BaseDoc
	st    base.State
	sbtID uint64
}

type MintProposalDoc struct {
	mongodbst.BaseDoc
	st       base.State
	proposal types.MintProposal
}

func NewMintProposalDoc(st base.State, enc encoder.Encoder) (*MintProposalDoc, error) {
	p, err := state.StateMintProposalValue(st)
	if err != nil {
		return nil, err
	}
	b, err := mongodbst.NewBaseDoc(nil, st, enc)
	if err != nil {
		return nil, err
	}
	return &MintProposalDoc{BaseDoc: b, st: st, proposal: *p}, nil
}
func (doc MintProposalDoc) MarshalBSON() ([]byte, error) {
	m, err := doc.BaseDoc.M()
	if err != nil {
		return nil, err
	}
	parsed, err := cstate.ParseStateKey(doc.st.Key(), state.SBTPrefix, 4)
	if err != nil {
		return nil, err
	}
	m["contract"] = parsed[1]
	m["mint_proposal_idx"] = doc.proposal.ID()
	m["receiver"] = doc.proposal.Receiver()
	m["issuer"] = doc.proposal.Issuer()
	m["height"] = doc.st.Height()
	return bsonenc.Marshal(m)
}

func NewSBTLastIndexDoc(st base.State, enc encoder.Encoder) (*SBTLastIndexDoc, error) {
	sbtID, err := state.StateLastSBTIndexValue(st)
	if err != nil {
		return nil, err
	}
	b, err := mongodbst.NewBaseDoc(nil, st, enc)
	if err != nil {
		return nil, err
	}

	return &SBTLastIndexDoc{
		BaseDoc: b,
		st:      st,
		sbtID:   sbtID,
	}, nil
}

func (doc SBTLastIndexDoc) MarshalBSON() ([]byte, error) {
	m, err := doc.BaseDoc.M()
	if err != nil {
		return nil, err
	}
	parsedKey, err := cstate.ParseStateKey(doc.st.Key(), state.SBTPrefix, 3)
	if err != nil {
		return nil, err
	}

	m["contract"] = parsedKey[1]
	m["sbt_idx"] = doc.sbtID
	m["height"] = doc.st.Height()

	return bsonenc.Marshal(m)
}

type SBTFingerprintDoc struct {
	mongodbst.BaseDoc
	st     base.State
	exists bool
}

func NewSBTFingerprintDoc(st base.State, enc encoder.Encoder) (*SBTFingerprintDoc, error) {
	exists, err := state.StateSBTFingerprintValue(st)
	if err != nil {
		return nil, err
	}

	b, err := mongodbst.NewBaseDoc(nil, st, enc)
	if err != nil {
		return nil, err
	}

	return &SBTFingerprintDoc{
		BaseDoc: b,
		st:      st,
		exists:  exists,
	}, nil
}

func (doc SBTFingerprintDoc) MarshalBSON() ([]byte, error) {
	m, err := doc.BaseDoc.M()
	if err != nil {
		return nil, err
	}

	parsedKey, err := cstate.ParseStateKey(doc.st.Key(), state.SBTPrefix, 4)
	if err != nil {
		return nil, err
	}

	m["contract"] = parsedKey[1]
	m["fingerprint"] = parsedKey[2]
	m["exists"] = doc.exists
	m["height"] = doc.st.Height()

	return bsonenc.Marshal(m)
}
