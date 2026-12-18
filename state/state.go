package state

import (
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

var CollectionStateValueHint = hint.MustNewHint("mitum-sbt-collection-state-value-v0.0.1")

type CollectionStateValue struct {
	hint.BaseHinter
	Design types.Design
}

func NewCollectionStateValue(design types.Design) CollectionStateValue {
	return CollectionStateValue{
		BaseHinter: hint.NewBaseHinter(CollectionStateValueHint),
		Design:     design,
	}
}

func (cs CollectionStateValue) Hint() hint.Hint {
	return cs.BaseHinter.Hint()
}

func (cs CollectionStateValue) IsValid([]byte) error {
	e := util.ErrInvalid.Errorf("invalid CollectionStateValue")

	if err := cs.BaseHinter.IsValid(CollectionStateValueHint.Type().Bytes()); err != nil {
		return e.Wrap(err)
	}

	if err := cs.Design.IsValid(nil); err != nil {
		return e.Wrap(err)
	}

	return nil
}

func (cs CollectionStateValue) HashBytes() []byte {
	return cs.Design.Bytes()
}

func StateCollectionValue(st base.State) (*types.Design, error) {
	v := st.Value()
	if v == nil {
		return nil, util.ErrNotFound.Errorf("collection design not found in State")
	}

	d, ok := v.(CollectionStateValue)
	if !ok {
		return nil, errors.Errorf("invalid collection value found, %T", v)
	}

	return &d.Design, nil
}

var LastSBTIndexStateValueHint = hint.MustNewHint("mitum-sbt-collection-last-sbt-index-state-value-v0.0.1")

type LastSBTIndexStateValue struct {
	hint.BaseHinter
	id uint64
}

func NewLastSBTIndexStateValue( /*collection currencytypes.ContractID,*/ id uint64) LastSBTIndexStateValue {
	return LastSBTIndexStateValue{
		BaseHinter: hint.NewBaseHinter(LastSBTIndexStateValueHint),
		id:         id,
	}
}

func (is LastSBTIndexStateValue) Hint() hint.Hint {
	return is.BaseHinter.Hint()
}

func (is LastSBTIndexStateValue) IsValid([]byte) error {
	e := util.ErrInvalid.Errorf("invalid LastSBTIndexStateValue")

	if err := is.BaseHinter.IsValid(LastSBTIndexStateValueHint.Type().Bytes()); err != nil {
		return e.Wrap(err)
	}

	return nil
}

func (is LastSBTIndexStateValue) HashBytes() []byte {
	return util.Uint64ToBytes(is.id)
}

func StateLastSBTIndexValue(st base.State) (uint64, error) {
	v := st.Value()
	if v == nil {
		return 0, util.ErrNotFound.Errorf("collection last sbt index not found in State")
	}

	isv, ok := v.(LastSBTIndexStateValue)
	if !ok {
		return 0, errors.Errorf("invalid collection last sbt index value found, %T", v)
	}

	return isv.id, nil
}

var LastMintProposalIndexStateValueHint = hint.MustNewHint("mitum-sbt-collection-last-mint-proposal-index-state-value-v0.0.1")

type LastMintProposalIndexStateValue struct {
	hint.BaseHinter
	id uint64
}

func NewLastMintProposalIndexStateValue(id uint64) LastMintProposalIndexStateValue {
	return LastMintProposalIndexStateValue{BaseHinter: hint.NewBaseHinter(LastMintProposalIndexStateValueHint), id: id}
}
func (is LastMintProposalIndexStateValue) Hint() hint.Hint { return is.BaseHinter.Hint() }
func (is LastMintProposalIndexStateValue) IsValid([]byte) error {
	return is.BaseHinter.IsValid(LastMintProposalIndexStateValueHint.Type().Bytes())
}
func (is LastMintProposalIndexStateValue) HashBytes() []byte { return util.Uint64ToBytes(is.id) }
func StateLastMintProposalIndexValue(st base.State) (uint64, error) {
	v := st.Value()
	if v == nil {
		return 0, util.ErrNotFound.Errorf("collection last mint proposal index not found in State")
	}
	isv, ok := v.(LastMintProposalIndexStateValue)
	if !ok {
		return 0, errors.Errorf("invalid collection last mint proposal index value found, %T", v)
	}
	return isv.id, nil
}

var MintProposalStateValueHint = hint.MustNewHint("mitum-sbt-mint-proposal-state-value-v0.0.1")

type MintProposalStateValue struct {
	hint.BaseHinter
	Proposal types.MintProposal
}

func NewMintProposalStateValue(p types.MintProposal) MintProposalStateValue {
	return MintProposalStateValue{BaseHinter: hint.NewBaseHinter(MintProposalStateValueHint), Proposal: p}
}
func (ps MintProposalStateValue) Hint() hint.Hint { return ps.BaseHinter.Hint() }
func (ps MintProposalStateValue) IsValid([]byte) error {
	if err := ps.BaseHinter.IsValid(MintProposalStateValueHint.Type().Bytes()); err != nil {
		return err
	}
	return ps.Proposal.IsValid(nil)
}
func (ps MintProposalStateValue) HashBytes() []byte { return ps.Proposal.Bytes() }
func StateMintProposalValue(st base.State) (*types.MintProposal, error) {
	v := st.Value()
	if v == nil {
		return nil, util.ErrNotFound.Errorf("mint proposal not found in State")
	}
	ps, ok := v.(MintProposalStateValue)
	if !ok {
		return nil, errors.Errorf("invalid mint proposal value found, %T", v)
	}
	return &ps.Proposal, nil
}

var (
	SBTStateValueHint = hint.MustNewHint("mitum-sbt-sbt-state-value-v0.0.1")
)

type SBTStateValue struct {
	hint.BaseHinter
	SBT types.SBT
}

func NewSBTStateValue(n types.SBT) SBTStateValue {
	return SBTStateValue{
		BaseHinter: hint.NewBaseHinter(SBTStateValueHint),
		SBT:        n,
	}
}

func (ns SBTStateValue) Hint() hint.Hint {
	return ns.BaseHinter.Hint()
}

func (ns SBTStateValue) IsValid([]byte) error {
	e := util.ErrInvalid.Errorf("invalid SBTStateValue")

	if err := ns.BaseHinter.IsValid(SBTStateValueHint.Type().Bytes()); err != nil {
		return e.Wrap(err)
	}

	if err := ns.SBT.IsValid(nil); err != nil {
		return e.Wrap(err)
	}

	return nil
}

func (ns SBTStateValue) HashBytes() []byte {
	return ns.SBT.Bytes()
}

func StateSBTValue(st base.State) (*types.SBT, error) {
	v := st.Value()
	if v == nil {
		return nil, util.ErrNotFound.Errorf("sbt not found in State")
	}

	ns, ok := v.(SBTStateValue)
	if !ok {
		return nil, errors.Errorf("invalid sbt value found, %T", v)
	}

	return &ns.SBT, nil
}

var SBTFingerprintStateValueHint = hint.MustNewHint("mitum-sbt-fingerprint-state-value-v0.0.1")

type SBTFingerprintStateValue struct {
	hint.BaseHinter
	exists bool
}

func NewSBTFingerprintStateValue(exists bool) SBTFingerprintStateValue {
	return SBTFingerprintStateValue{
		BaseHinter: hint.NewBaseHinter(SBTFingerprintStateValueHint),
		exists:     exists,
	}
}

func (fs SBTFingerprintStateValue) Hint() hint.Hint {
	return fs.BaseHinter.Hint()
}

func (fs SBTFingerprintStateValue) IsValid([]byte) error {
	e := util.ErrInvalid.Errorf("invalid SBTFingerprintStateValue")

	if err := fs.BaseHinter.IsValid(SBTFingerprintStateValueHint.Type().Bytes()); err != nil {
		return e.Wrap(err)
	}

	return nil
}

func (fs SBTFingerprintStateValue) HashBytes() []byte {
	return util.BoolToBytes(fs.exists)
}

func StateSBTFingerprintValue(st base.State) (bool, error) {
	v := st.Value()
	if v == nil {
		return false, util.ErrNotFound.Errorf("sbt fingerprint not found in State")
	}

	fs, ok := v.(SBTFingerprintStateValue)
	if !ok {
		return false, errors.Errorf("invalid sbt fingerprint value found, %T", v)
	}

	return fs.exists, nil
}
