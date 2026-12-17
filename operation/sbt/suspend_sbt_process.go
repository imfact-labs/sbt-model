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

var suspendSBTProcessorPool = sync.Pool{New: func() interface{} { return new(SuspendSBTProcessor) }}

type SuspendSBTProcessor struct{ *base.BaseOperationProcessor }

func NewSuspendSBTProcessor() ctypes.GetNewProcessor {
	return func(h base.Height, g base.GetStateFunc, pre, pro base.NewOperationProcessorProcessFunc) (base.OperationProcessor, error) {
		p := suspendSBTProcessorPool.Get().(*SuspendSBTProcessor)
		b, e := base.NewBaseOperationProcessor(h, g, pre, pro)
		if e != nil {
			return nil, e
		}
		p.BaseOperationProcessor = b
		return p, nil
	}
}

func (p *SuspendSBTProcessor) PreProcess(ctx context.Context, op base.Operation, get base.GetStateFunc) (context.Context, base.OperationProcessReasonError, error) {
	f, ok := op.Fact().(SuspendSBTFact)
	if !ok {
		return ctx, base.NewBaseOperationProcessReasonError(
			"%v",
			common.ErrMPreProcess.
				Wrap(common.ErrMTypeMismatch).
				Errorf("expected %T, not %T", SuspendSBTFact{}, op.Fact()),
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
		if s.Status() != types.SBTStatusActive {
			return ctx, base.NewBaseOperationProcessReasonError(
				"%v",
				common.ErrMPreProcess.
					Wrap(common.ErrMValueInvalid).
					Errorf("sbt %v in contract account %v cannot be suspended in status %v", s.ID(), i.contract, s.Status()),
			), nil
		}
	}
	return ctx, nil, nil
}

func (p *SuspendSBTProcessor) Process(_ context.Context, op base.Operation, get base.GetStateFunc) ([]base.StateMergeValue, base.OperationProcessReasonError, error) {
	f := op.Fact().(SuspendSBTFact)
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
		suspended := types.NewSBT(s.ID(), types.SBTStatusSuspended, s.Issuer(), s.Owner(), s.SBTHash(), s.URI(), s.BurnAuth())
		sts = append(sts, cstate.NewStateMergeValue(state.StateKeySBT(i.contract, i.sbtIdx), state.NewSBTStateValue(suspended)))
	}
	return sts, nil, nil
}

func (p *SuspendSBTProcessor) Close() error { suspendSBTProcessorPool.Put(p); return nil }
