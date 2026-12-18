package state

import (
	"encoding/json"

	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/encoder"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
)

type CollectionDesignStateValueJSONMarshaler struct {
	hint.BaseHinter
	Design types.Design `json:"collectiondesign"`
}

func (s CollectionStateValue) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(CollectionDesignStateValueJSONMarshaler{
		BaseHinter: s.BaseHinter,
		Design:     s.Design,
	})
}

type CollectionDesignStateValueJSONUnmarshaler struct {
	Hint   hint.Hint       `json:"_hint"`
	Design json.RawMessage `json:"collectiondesign"`
}

func (s *CollectionStateValue) DecodeJSON(b []byte, enc encoder.Encoder) error {
	e := util.StringError("failed to decode json of CollectionDesignStateValue")

	var u CollectionDesignStateValueJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	s.BaseHinter = hint.NewBaseHinter(u.Hint)

	var nd types.Design
	if err := nd.DecodeJSON(u.Design, enc); err != nil {
		return e.Wrap(err)
	}
	s.Design = nd

	return nil
}

type LastSBTIndexStateValueJSONMarshaler struct {
	hint.BaseHinter
	Index uint64 `json:"index"`
}

func (s LastSBTIndexStateValue) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(
		LastSBTIndexStateValueJSONMarshaler{
			BaseHinter: s.BaseHinter,
			Index:      s.id,
		},
	)
}

type LastSBTIndexStateValueJSONUnmarshaler struct {
	Hint  hint.Hint `json:"_hint"`
	Index uint64    `json:"index"`
}

func (s *LastSBTIndexStateValue) DecodeJSON(b []byte, enc encoder.Encoder) error {
	e := util.StringError("failed to decode json of CollectionLastSBTIndexStateValue")

	var u LastSBTIndexStateValueJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	s.BaseHinter = hint.NewBaseHinter(u.Hint)

	s.id = u.Index
	return nil
}

func (s LastMintProposalIndexStateValue) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(struct {
		hint.BaseHinter
		Index uint64 `json:"index"`
	}{s.BaseHinter, s.id})
}
func (s *LastMintProposalIndexStateValue) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u struct {
		Hint  hint.Hint `json:"_hint"`
		Index uint64    `json:"index"`
	}
	if err := enc.Unmarshal(b, &u); err != nil {
		return err
	}
	s.BaseHinter = hint.NewBaseHinter(u.Hint)
	s.id = u.Index
	return nil
}

func (s MintProposalStateValue) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(struct {
		hint.BaseHinter
		Proposal types.MintProposal `json:"mintproposal"`
	}{s.BaseHinter, s.Proposal})
}
func (s *MintProposalStateValue) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u struct {
		Hint     hint.Hint       `json:"_hint"`
		Proposal json.RawMessage `json:"mintproposal"`
	}
	if err := enc.Unmarshal(b, &u); err != nil {
		return err
	}
	var p types.MintProposal
	if err := p.DecodeJSON(u.Proposal, enc); err != nil {
		return err
	}
	s.BaseHinter = hint.NewBaseHinter(u.Hint)
	s.Proposal = p
	return nil
}

type SBTStateValueJSONMarshaler struct {
	hint.BaseHinter
	SBT types.SBT `json:"sbt"`
}

func (s SBTStateValue) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(
		SBTStateValueJSONMarshaler(s),
	)
}

type SBTStateValueJSONUnmarshaler struct {
	Hint hint.Hint       `json:"_hint"`
	SBT  json.RawMessage `json:"sbt"`
}

func (s *SBTStateValue) DecodeJSON(b []byte, enc encoder.Encoder) error {
	e := util.StringError("failed to decode json of SBTStateValue")

	var u SBTStateValueJSONUnmarshaler
	if err := enc.Unmarshal(b, &u); err != nil {
		return e.Wrap(err)
	}

	s.BaseHinter = hint.NewBaseHinter(u.Hint)

	var n types.SBT
	if err := n.DecodeJSON(u.SBT, enc); err != nil {
		return e.Wrap(err)
	}
	s.SBT = n

	return nil
}

func (s SBTFingerprintStateValue) MarshalJSON() ([]byte, error) {
	return util.MarshalJSON(struct {
		hint.BaseHinter
		Exists bool `json:"exists"`
	}{s.BaseHinter, s.exists})
}

func (s *SBTFingerprintStateValue) DecodeJSON(b []byte, enc encoder.Encoder) error {
	var u struct {
		Hint   hint.Hint `json:"_hint"`
		Exists bool      `json:"exists"`
	}
	if err := enc.Unmarshal(b, &u); err != nil {
		return err
	}
	s.BaseHinter = hint.NewBaseHinter(u.Hint)
	s.exists = u.Exists
	return nil
}
