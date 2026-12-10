package sbt

import (
	"context"
	"sync"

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
		return ctx, base.NewBaseOperationProcessReasonError("expected BurnSBTFact"), nil
	}
	if e := f.IsValid(nil); e != nil {
		return ctx, base.NewBaseOperationProcessReasonError("%v", e), nil
	}
	for _, i := range f.items {
		st, e := cstate.ExistsState(state.SBTStateKey(i.contract, state.CollectionKey), "collection", get)
		if e != nil {
			return ctx, base.NewBaseOperationProcessReasonError("collection not found"), nil
		}
		d, e := state.StateCollectionValue(st)
		if e != nil {
			return ctx, base.NewBaseOperationProcessReasonError("invalid collection"), nil
		}
		policy, ok := d.Policy().(types.CollectionPolicy)
		if !ok || policy.IssuanceMode() == types.IssuanceModeInvalid {
			return ctx, base.NewBaseOperationProcessReasonError("invalid issuance mode"), nil
		}
		st, e = cstate.ExistsState(state.StateKeySBT(i.contract, i.sbtIdx), "sbt", get)
		if e != nil {
			return ctx, base.NewBaseOperationProcessReasonError("sbt not found"), nil
		}
		s, e := state.StateSBTValue(st)
		if e != nil || !s.Active() {
			return ctx, base.NewBaseOperationProcessReasonError("inactive sbt"), nil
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
			return ctx, base.NewBaseOperationProcessReasonError("sender, %v, is not authorized to burn sbt, %v. BurnAuth is %v", f.sender, s.ID(), s.BurnAuth()), nil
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
		burned := types.NewSBT(s.ID(), false, s.Issuer(), s.Owner(), s.SBTHash(), s.URI(), s.BurnAuth())
		out = append(out, cstate.NewStateMergeValue(state.StateKeySBT(i.contract, i.sbtIdx), state.NewSBTStateValue(burned)))
	}
	return out, nil, nil
}

func (p *BurnSBTProcessor) Close() error { burnSBTProcessorPool.Put(p); return nil }
