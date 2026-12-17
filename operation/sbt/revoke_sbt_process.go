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

var revokeSBTProcessorPool = sync.Pool{New: func() interface{} { return new(RevokeSBTProcessor) }}

type RevokeSBTProcessor struct{ *base.BaseOperationProcessor }

func NewRevokeSBTProcessor() ctypes.GetNewProcessor {
	return func(h base.Height, g base.GetStateFunc, pre, pro base.NewOperationProcessorProcessFunc) (base.OperationProcessor, error) {
		p := revokeSBTProcessorPool.Get().(*RevokeSBTProcessor)
		b, e := base.NewBaseOperationProcessor(h, g, pre, pro)
		if e != nil {
			return nil, e
		}
		p.BaseOperationProcessor = b
		return p, nil
	}
}

func (p *RevokeSBTProcessor) PreProcess(ctx context.Context, op base.Operation, get base.GetStateFunc) (context.Context, base.OperationProcessReasonError, error) {
	f, ok := op.Fact().(RevokeSBTFact)
	if !ok {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.
				Wrap(common.ErrMTypeMismatch).
				Errorf("expected %T, not %T", RevokeSBTFact{}, op.Fact()),
		), nil
	}
	if e := f.IsValid(nil); e != nil {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.Errorf("%v", e),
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
		if !f.sender.Equal(s.Issuer()) {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMAccountNAth).
					Errorf("sender %v is not issuer of sbt, %v in contract account %v", f.sender, s.ID(), i.contract),
			), nil
		}
		if s.Status() != types.SBTStatusActive && s.Status() != types.SBTStatusSuspended {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMValueInvalid).
					Errorf("sbt %v in contract account %v cannot be revoked in status %v", s.ID(), i.contract, s.Status()),
			), nil
		}
	}
	return ctx, nil, nil
}

func (p *RevokeSBTProcessor) Process(_ context.Context, op base.Operation, get base.GetStateFunc) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	f := op.Fact().(RevokeSBTFact)
	sts := []base.StateMergeValue{}
	for _, i := range f.items {
		st, err := cstate.ExistsState(state.StateKeySBT(i.contract, i.sbtIdx), "sbt", get)
		if err != nil {
			return nil, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMStateNF).
					Errorf("sbt, %v in contract account %v: %v", i.sbtIdx, i.contract, err),
			), nil
		}
		s, err := state.StateSBTValue(st)
		if err != nil {
			return nil, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMStateInvalid).
					Errorf("sbt, %v in contract account %v: %v", i.sbtIdx, i.contract, err),
			), nil
		}
		revoked := types.NewSBT(s.ID(), types.SBTStatusRevoked, s.Issuer(), s.Owner(), s.SBTHash(), s.URI(), s.BurnAuth())
		sts = append(sts, cstate.NewStateMergeValue(state.StateKeySBT(i.contract, i.sbtIdx), state.NewSBTStateValue(revoked)))
	}
	return sts, nil, nil
}

func (p *RevokeSBTProcessor) Close() error { revokeSBTProcessorPool.Put(p); return nil }
