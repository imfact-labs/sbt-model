package sbt

import (
	"context"
	"sync"

	"github.com/imfact-labs/currency-model/common"
	cstate "github.com/imfact-labs/currency-model/state"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/sbt-model/state"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

var AcceptIssuanceItemProcessorPool = sync.Pool{
	New: func() interface{} {
		return new(AcceptIssuanceItemProcessor)
	},
}

var AcceptIssuanceProcessorPool = sync.Pool{
	New: func() interface{} {
		return new(AcceptIssuanceProcessor)
	},
}

func (AcceptIssuance) Process(
	_ context.Context, _ base.GetStateFunc,
) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	return nil, nil, nil
}

type AcceptIssuanceItemProcessor struct {
	h      util.Hash
	sender base.Address
	item   AcceptIssuanceItem
	idx    uint64
}

func (ipp *AcceptIssuanceItemProcessor) PreProcess(
	_ context.Context, _ base.Operation, getStateFunc base.GetStateFunc,
) error {
	e := util.StringError("preprocess AcceptIssuanceItemProcessor")

	it := ipp.item

	if err := it.IsValid(nil); err != nil {
		return e.Wrap(err)
	}

	nid := ipp.item.MintProposal()

	st, err := cstate.ExistsState(state.SBTStateKey(ipp.item.Contract(), state.CollectionKey), "design", getStateFunc)
	if err != nil {
		return e.Wrap(common.ErrServiceNF.Errorf("sbt service state for contract account %v: %v", it.Contract(), err))
	}

	design, err := state.StateCollectionValue(st)
	if err != nil {
		return e.Wrap(common.ErrServiceNF.Errorf("sbt service state value for contract account %v: %v", it.Contract(), err))

	}

	if !design.Active() {
		return e.Wrap(common.ErrServiceNF.
			Errorf("sbt service in contract account %v has already been deactivated", ipp.item.Contract()))
	}

	policy, ok := design.Policy().(types.CollectionPolicy)
	if !ok || policy.IssuanceMode() != types.IssuanceModeReceiverConsent {
		return e.Wrap(common.ErrValueInvalid.Errorf("collection does not use receiver-consent issuance"))
	}

	st, err = cstate.ExistsState(state.StateKeyMintProposal(ipp.item.Contract(), nid), "mint proposal", getStateFunc)
	if err != nil {
		return e.Wrap(common.ErrStateNF.Errorf("mint proposal idx %v in contract account %v", nid, ipp.item.Contract()))
	}

	nv, err := state.StateMintProposalValue(st)
	if err != nil {
		return e.Wrap(
			common.ErrStateValInvalid.Errorf("mint proposal idx %v in contract account %v", nid, ipp.item.Contract()))
	}

	if !ipp.sender.Equal(nv.Receiver()) {
		return e.Wrap(common.ErrAccountNAth.Errorf("sender %v is not receiver of mint proposal %v", ipp.sender, nid))
	}
	if nv.Status() != types.ProposalStatusPending {
		return e.Wrap(common.ErrValueInvalid.Errorf("mint proposal %v has already been accepted", nid))
	}

	return nil
}

func (ipp *AcceptIssuanceItemProcessor) Process(
	_ context.Context, _ base.Operation, getStateFunc base.GetStateFunc,
) ([]base.StateMergeValue, error) {
	sid := ipp.item.MintProposal()

	st, err := cstate.ExistsState(state.StateKeyMintProposal(ipp.item.Contract(), sid), "mint proposal", getStateFunc)
	if err != nil {
		return nil, errors.Errorf("mint proposal not found, %v: %v", sid, err)
	}

	nv, err := state.StateMintProposalValue(st)
	if err != nil {
		return nil, errors.Errorf("mint proposal value not found, %v: %v", sid, err)
	}

	signer := nv.Receiver()

	if !ipp.sender.Equal(signer) {
		return nil, errors.Errorf("sender %v is not receiver of mint proposal %v in contract account %v", ipp.sender, sid, ipp.item.Contract())
	}

	n := types.NewSBT(ipp.idx, types.SBTStatusActive, nv.Issuer(), nv.Receiver(), nv.SBTHash(), nv.URI(), nv.BurnAuth())

	if err := n.IsValid(nil); err != nil {
		return nil, errors.Errorf("invalid sbt, %v: %v", n.ID(), err)
	}

	fpKey := state.StateKeySBTFingerprint(
		ipp.item.Contract(), nv.Receiver(), nv.SBTHash(), nv.URI(),
	)

	sts := []base.StateMergeValue{
		cstate.NewStateMergeValue(state.StateKeySBT(ipp.item.Contract(), n.ID()), state.NewSBTStateValue(n)),
		cstate.NewStateMergeValue(state.StateKeyMintProposal(ipp.item.Contract(), sid), state.NewMintProposalStateValue(
			types.NewMintProposal(nv.ID(), nv.Issuer(), nv.Receiver(), nv.SBTHash(), nv.URI(), nv.BurnAuth(), types.ProposalStatusAccepted))),
		cstate.NewStateMergeValue(fpKey, state.NewSBTFingerprintStateValue(true)),
	}

	return sts, nil
}

func (ipp *AcceptIssuanceItemProcessor) Close() {
	ipp.h = nil
	ipp.sender = nil
	ipp.item = AcceptIssuanceItem{}
	ipp.idx = 0

	AcceptIssuanceItemProcessorPool.Put(ipp)
}

type AcceptIssuanceProcessor struct {
	*base.BaseOperationProcessor
}

func NewAcceptIssuanceProcessor() ctypes.GetNewProcessor {
	return func(
		height base.Height,
		getStateFunc base.GetStateFunc,
		newPreProcessConstraintFunc base.NewOperationProcessorProcessFunc,
		newProcessConstraintFunc base.NewOperationProcessorProcessFunc,
	) (base.OperationProcessor, error) {
		e := util.StringError("failed to create new AcceptIssuanceProcessor")

		nopp := AcceptIssuanceProcessorPool.Get()
		opp, ok := nopp.(*AcceptIssuanceProcessor)
		if !ok {
			return nil, e.Errorf("expected SignProcessor, not %T", nopp)
		}

		b, err := base.NewBaseOperationProcessor(
			height, getStateFunc, newPreProcessConstraintFunc, newProcessConstraintFunc)
		if err != nil {
			return nil, e.Wrap(err)
		}

		opp.BaseOperationProcessor = b

		return opp, nil
	}
}

func (opp *AcceptIssuanceProcessor) PreProcess(
	ctx context.Context, op base.Operation, getStateFunc base.GetStateFunc,
) (context.Context, base.OperationProcessReasonError, error) {
	fact, ok := op.Fact().(AcceptIssuanceFact)
	if !ok {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.
				Wrap(common.ErrMTypeMismatch).
				Errorf("expected %T, not %T", AcceptIssuanceFact{}, op.Fact())), nil
	}

	if err := fact.IsValid(nil); err != nil {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.
				Errorf("%v", err)), nil
	}

	for _, item := range fact.Items() {
		ip := AcceptIssuanceItemProcessorPool.Get()
		ipc, ok := ip.(*AcceptIssuanceItemProcessor)
		if !ok {
			return nil, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMTypeMismatch.Errorf("expected AcceptIssuanceItemProcessor, not %T", ip)), nil
		}

		ipc.h = op.Hash()
		ipc.sender = fact.Sender()
		ipc.item = item

		if err := ipc.PreProcess(ctx, op, getStateFunc); err != nil {
			return nil, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.Errorf("%v", err),
			), nil
		}

		ipc.Close()
	}

	return ctx, nil, nil
}

func (opp *AcceptIssuanceProcessor) Process( // nolint:dupl
	ctx context.Context, op base.Operation, getStateFunc base.GetStateFunc) (
	[]base.StateMergeValue, base.OperationProcessReasonError, error,
) {
	e := util.StringError("failed to process AcceptIssuance")

	fact, _ := op.Fact().(AcceptIssuanceFact)
	idxes := map[string]uint64{}
	designs := map[string]types.Design{}

	for _, item := range fact.items {
		idxKey := state.SBTStateKey(item.contract, state.LastIDXKey)
		if _, found := idxes[idxKey]; !found {
			st, err := cstate.ExistsState(idxKey, "collection index", getStateFunc)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError("collection last index state not found, %v: %w", item.contract, err), nil
			}

			sbtID, err := state.StateLastSBTIndexValue(st)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError("collection last index value not found, %v: %w", item.contract, err), nil
			}

			idxes[idxKey] = sbtID
		}

		if d, found := designs[item.contract.String()]; !found {
			st, _ := cstate.ExistsState(state.SBTStateKey(item.contract, state.CollectionKey), "design", getStateFunc)
			design, _ := state.StateCollectionValue(st)
			de := types.NewDesign(design.Contract(), design.Creator(), design.Active(), design.Count()+1, design.Policy())
			designs[item.contract.String()] = de
		} else {
			de := types.NewDesign(d.Contract(), d.Creator(), d.Active(), d.Count()+1, d.Policy())
			designs[item.contract.String()] = de
		}
	}

	var sts []base.StateMergeValue
	ipcs := make([]*AcceptIssuanceItemProcessor, len(fact.Items()))
	for i, item := range fact.Items() {
		idxKey := state.SBTStateKey(item.contract, state.LastIDXKey)
		ip := AcceptIssuanceItemProcessorPool.Get()
		ipc, ok := ip.(*AcceptIssuanceItemProcessor)
		if !ok {
			return nil, nil, e.Errorf("expected AcceptIssuanceItemProcessor, not %T", ip)
		}

		ipc.h = op.Hash()
		ipc.sender = fact.Sender()
		ipc.item = item
		ipc.idx = idxes[idxKey]

		s, err := ipc.Process(ctx, op, getStateFunc)
		if err != nil {
			return nil, base.NewBaseOperationProcessReasonError("failed to process AcceptIssuanceItem; %w", err), nil
		}
		sts = append(sts, s...)

		idxes[idxKey] += 1
		ipcs[i] = ipc
	}

	for _, design := range designs {
		sts = append(
			sts,
			cstate.NewStateMergeValue(
				state.SBTStateKey(design.Contract(), state.CollectionKey),
				state.NewCollectionStateValue(design)),
		)
	}

	for key, idx := range idxes {
		iv := cstate.NewStateMergeValue(key, state.NewLastSBTIndexStateValue(idx))
		sts = append(sts, iv)
	}

	for _, ipc := range ipcs {
		ipc.Close()
	}

	idxes = nil

	return sts, nil, nil
}

func (opp *AcceptIssuanceProcessor) Close() error {
	AcceptIssuanceProcessorPool.Put(opp)

	return nil
}
