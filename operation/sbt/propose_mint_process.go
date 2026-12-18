package sbt

import (
	"context"
	"sync"

	"github.com/imfact-labs/currency-model/common"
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
	ctx context.Context, op base.Operation, getStateFunc base.GetStateFunc,
) (context.Context, base.OperationProcessReasonError, error) {
	f, ok := op.Fact().(ProposeMintFact)
	if !ok {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.
				Wrap(common.ErrMTypeMismatch).
				Errorf("expected %T, not %T", ProposeMintFact{}, op.Fact()),
		), nil
	}

	if err := f.IsValid(nil); err != nil {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.Errorf("%v", err),
		), nil
	}

	for _, item := range f.items {
		if _, _, _, cErr := cstate.ExistsCAccount(
			item.receiver, "receiver", true, false, getStateFunc); cErr != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMCAccountNA).
					Errorf("%v: receiver %v is contract account", cErr, item.Receiver())), nil
		}

		st, err := cstate.ExistsState(state.SBTStateKey(item.Contract(), state.CollectionKey), "design", getStateFunc)
		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMServiceNF).
					Errorf("sbt service state for contract account, %v: %v", item.Contract(), err),
			), nil
		}

		d, err := state.StateCollectionValue(st)
		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMStateInvalid).
					Errorf("sbt service state value for contract account, %v: %v", item.Contract(), err),
			), nil
		}

		if !d.Active() {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMServiceNF).
					Errorf("sbt service in contract account %v has already been deactivated", item.Contract()),
			), nil
		}

		policy, ok := d.Policy().(types.CollectionPolicy)
		if !ok {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMTypeMismatch).
					Errorf("expected %T, not %T", types.CollectionPolicy{}, d.Policy()),
			), nil
		}

		if policy.IssuanceMode() != types.IssuanceModeReceiverConsent {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMValueInvalid).
					Errorf("collection %v does not require receiver-consent issuance", item.Contract()),
			), nil
		}

		_, cs, aErr, cErr := cstate.ExistsCAccount(item.Contract(), "contract", true, true, getStateFunc)
		if aErr != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.Errorf("%v", aErr),
			), nil
		} else if cErr != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.Errorf("%v", cErr),
			), nil
		}

		ca, err := cestate.LoadCAStateValue(cs)
		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMStateInvalid).
					Errorf("contract account state value, %v: %v", item.Contract(), err),
			), nil
		}

		allowed := ca.Owner().Equal(f.Sender())

		for _, a := range policy.Whitelist() {
			allowed = allowed || a.Equal(f.Sender())
		}

		if !allowed {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMAccountNAth).
					Errorf("sender %v is neither the owner nor in the minter whitelist of contract account %v", f.Sender(), item.Contract()),
			), nil
		}
		fpKey := state.StateKeySBTFingerprint(
			item.Contract(), item.Receiver(), item.SBTHash(), item.URI(),
		)
		if found, _ := cstate.CheckNotExistsState(fpKey, getStateFunc); found {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMStateE).
					Errorf("sbt fingerprint already exists in contract account %v", item.Contract()),
			), nil
		}

	}

	return ctx, nil, nil
}

func (opp *ProposeMintProcessor) Process(
	_ context.Context, op base.Operation, get base.GetStateFunc) (
	[]base.StateMergeValue, base.OperationProcessReasonError, error) {
	f := op.Fact().(ProposeMintFact)
	next := map[string]uint64{}
	sts := []base.StateMergeValue{}

	for _, item := range f.items {
		smv, err := cstate.CreateNotExistAccount(item.Receiver(), get)
		if err != nil {
			return nil, base.NewBaseOperationProcessReasonError("failed to create receiver account: %w", err), nil
		} else if smv != nil {
			sts = append(sts, smv)
		}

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
		fpKey := state.StateKeySBTFingerprint(
			item.Contract(), item.Receiver(), item.SBTHash(), item.URI(),
		)
		sts = append(
			sts,
			cstate.NewStateMergeValue(state.StateKeyMintProposal(item.Contract(), id), state.NewMintProposalStateValue(proposal)),
			cstate.NewStateMergeValue(fpKey, state.NewSBTFingerprintStateValue(true)),
		)
		next[k]++
	}

	for k, id := range next {
		sts = append(sts, cstate.NewStateMergeValue(k, state.NewLastMintProposalIndexStateValue(id)))
	}

	return sts, nil, nil
}

func (opp *ProposeMintProcessor) Close() error {
	proposeMintProcessorPool.Put(opp)

	return nil
}
