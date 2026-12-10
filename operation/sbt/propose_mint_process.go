package sbt

import (
	"context"
	"sync"

	cstate "github.com/imfact-labs/currency-model/state"
	cestate "github.com/imfact-labs/currency-model/state/extension"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/sbt-model/state"
	"github.com/imfact-labs/sbt-model/types"
)

var proposeMintProcessorPool = sync.Pool{
	New: func() interface{} {
		return new(ProposeMintProcessor)
	}}

type ProposeMintProcessor struct {
	*base.BaseOperationProcessor
}

func NewProposeMintProcessor() ctypes.GetNewProcessor {
	return func(
		height base.Height,
		getStateFunc base.GetStateFunc,
		newPreProcessConstraintFunc,
		newProcessConstraintFunc base.NewOperationProcessorProcessFunc,
	) (base.OperationProcessor, error) {
		opp := proposeMintProcessorPool.Get().(*ProposeMintProcessor)

		b, err := base.NewBaseOperationProcessor(
			height, getStateFunc, newPreProcessConstraintFunc, newProcessConstraintFunc)
		if err != nil {
			return nil, err
		}

		opp.BaseOperationProcessor = b

		return opp, nil
	}
}
func (op ProposeMint) Process(
	context.Context, base.GetStateFunc) (
	[]base.StateMergeValue, base.OperationProcessReasonError, error,
) {
	return nil, nil, nil
}

func (opp *ProposeMintProcessor) PreProcess(
	ctx context.Context, op base.Operation, get base.GetStateFunc,
) (context.Context, base.OperationProcessReasonError, error) {
	f, ok := op.Fact().(ProposeMintFact)
	if !ok {
		return ctx, base.NewBaseOperationProcessReasonError("expected ProposeMintFact"), nil
	}

	if err := f.IsValid(nil); err != nil {
		return ctx, base.NewBaseOperationProcessReasonError("%v", err), nil
	}

	for _, item := range f.items {
		st, err := cstate.ExistsState(state.SBTStateKey(item.Contract(), state.CollectionKey), "design", get)

		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"collection not found: %v", err,
			), nil
		}

		d, err := state.StateCollectionValue(st)

		if err != nil || !d.Active() {
			return ctx, base.NewBaseOperationProcessReasonError("inactive collection"), nil
		}

		policy, ok := d.Policy().(types.CollectionPolicy)
		if !ok || policy.IssuanceMode() != types.IssuanceModeReceiverConsent {
			return ctx, base.NewBaseOperationProcessReasonError(
				"collection does not require receiver consent",
			), nil
		}
		_, cs, aerr, cerr := cstate.ExistsCAccount(item.Contract(), "contract", true, true, get)

		if aerr != nil || cerr != nil {
			return ctx, base.NewBaseOperationProcessReasonError("contract account not available"), nil
		}

		ca, err := cestate.LoadCAStateValue(cs)
		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError("invalid contract account"), nil
		}

		allowed := ca.Owner().Equal(f.Sender())

		for _, a := range policy.Whitelist() {
			allowed = allowed || a.Equal(f.Sender())
		}

		if !allowed {
			return ctx, base.NewBaseOperationProcessReasonError("sender is not a minter"), nil
		}

	}

	return ctx, nil, nil
}

func (opp *ProposeMintProcessor) Process(
	_ context.Context, op base.Operation, get base.GetStateFunc) (
	[]base.StateMergeValue, base.OperationProcessReasonError, error) {
	f := op.Fact().(ProposeMintFact)
	next := map[string]uint64{}
	out := []base.StateMergeValue{}

	for _, item := range f.items {
		k := state.SBTStateKey(item.Contract(), state.LastMintProposalIDXKey)
		id, ok := next[k]

		if !ok {
			st, err := cstate.ExistsState(k, "proposal index", get)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError("proposal index not found: %w", err), nil
			}
			id, err = state.StateLastMintProposalIndexValue(st)
			if err != nil {
				return nil, base.NewBaseOperationProcessReasonError("invalid proposal index: %w", err), nil
			}
			next[k] = id
		}

		proposal := types.NewMintProposal(
			id, f.Sender(), item.Receiver(), item.SBTHash(), item.URI(), item.BurnAuth(), types.ProposalStatusPending)
		out = append(out, cstate.NewStateMergeValue(state.StateKeyMintProposal(item.Contract(), id), state.NewMintProposalStateValue(proposal)))
		next[k]++
	}

	for k, id := range next {
		out = append(out, cstate.NewStateMergeValue(k, state.NewLastMintProposalIndexStateValue(id)))
	}

	return out, nil, nil
}

func (opp *ProposeMintProcessor) Close() error {
	proposeMintProcessorPool.Put(opp)

	return nil
}
