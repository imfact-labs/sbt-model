package sbt

import (
	"context"
	"sync"

	"github.com/imfact-labs/currency-model/common"
	cstate "github.com/imfact-labs/currency-model/state"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/sbt-model/state"
	"github.com/imfact-labs/sbt-model/types"
)

var burnSBTProcessorPool = sync.Pool{New: func() interface{} { return new(BurnSBTProcessor) }}

type BurnSBTProcessor struct{ *base.BaseOperationProcessor }

func NewBurnSBTProcessor() ctypes.GetNewProcessor {
	return func(h base.Height, g base.GetStateFunc, pre, pro base.NewOperationProcessorProcessFunc) (base.OperationProcessor, error) {
		p := burnSBTProcessorPool.Get().(*BurnSBTProcessor)
		b, e := base.NewBaseOperationProcessor(h, g, pre, pro)
		if e != nil {
			return nil, e
		}
		p.BaseOperationProcessor = b
		return p, nil
	}
}

func (p *BurnSBTProcessor) PreProcess(ctx context.Context, op base.Operation, get base.GetStateFunc) (context.Context, base.OperationProcessReasonError, error) {
	f, ok := op.Fact().(BurnSBTFact)
	if !ok {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.
				Wrap(common.ErrMTypeMismatch).
				Errorf("expected %T, not %T", BurnSBTFact{}, op.Fact()),
		), nil
	}

	if err := f.IsValid(nil); err != nil {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.Errorf("%v", err),
		), nil
	}

	for _, i := range f.items {
		st, err := cstate.ExistsState(state.SBTStateKey(i.contract, state.CollectionKey), "collection", get)
		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMServiceNF).
					Errorf("sbt service state for contract account, %v: %v", i.contract, err),
			), nil
		}

		d, err := state.StateCollectionValue(st)
		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMStateInvalid).
					Errorf("sbt service state value for contract account, %v: %v", i.contract, err),
			), nil
		}

		policy, ok := d.Policy().(types.CollectionPolicy)
		if !ok || policy.IssuanceMode() == types.IssuanceModeInvalid {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMValueInvalid).
					Errorf("invalid issuance mode, contract %v", i.contract),
			), nil
		}

		st, err = cstate.ExistsState(state.StateKeySBT(i.contract, i.sbtIdx), "sbt", get)
		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMStateNF).
					Errorf("sbt, %v in contract account %v: %v", i.sbtIdx, i.contract, err),
			), nil
		}

		s, err := state.StateSBTValue(st)
		if err != nil {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMStateInvalid).
					Errorf("sbt, %v in contract account %v: %v", i.sbtIdx, i.contract, err),
			), nil
		}

		if s.Status() == types.SBTStatusBurned {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMValueInvalid).
					Errorf("already burned sbt, %v in contract account %v", s.ID(), i.contract),
			), nil
		}

		issuer := f.sender.Equal(s.Issuer())
		owner := f.sender.Equal(s.Owner())
		allowed := false
		switch s.BurnAuth() {
		case types.IssuerOnly:
			allowed = issuer
		case types.OwnerOnly:
			allowed = owner
		case types.Both:
			allowed = issuer || owner
		case types.Neither:
			allowed = false
		}
		if !allowed {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMAccountNAth).
					Errorf("sender, %v, is not authorized to burn sbt, %v. BurnAuth is %v", f.sender, s.ID(), s.BurnAuth()),
			), nil
		}
	}

	return ctx, nil, nil
}

func (p *BurnSBTProcessor) Process(_ context.Context, op base.Operation, get base.GetStateFunc) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	f := op.Fact().(BurnSBTFact)
	out := []base.StateMergeValue{}
	for _, i := range f.items {
		st, e := cstate.ExistsState(state.StateKeySBT(i.contract, i.sbtIdx), "sbt", get)
		if e != nil {
			return nil, base.NewBaseOperationProcessReasonError("sbt not found"), nil
		}
		s, e := state.StateSBTValue(st)
		if e != nil {
			return nil, base.NewBaseOperationProcessReasonError("invalid sbt"), nil
		}
		burned := types.NewSBT(s.ID(), types.SBTStatusBurned, s.Issuer(), s.Owner(), s.SBTHash(), s.URI(), s.BurnAuth())
		out = append(out, cstate.NewStateMergeValue(state.StateKeySBT(i.contract, i.sbtIdx), state.NewSBTStateValue(burned)))
	}
	return out, nil, nil
}

func (p *BurnSBTProcessor) Close() error { burnSBTProcessorPool.Put(p); return nil }
