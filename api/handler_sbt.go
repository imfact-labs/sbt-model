package api

import (
	"net/http"
	"strconv"
	"time"

	apic "github.com/imfact-labs/currency-model/api"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/sbt-model/digest"
	"github.com/imfact-labs/sbt-model/types"
)

var (
	HandlerPathSBTCollection = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}`
	HandlerPathSBT           = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/sbtidx/{sbt_idx:[0-9]+}`
	HandlerPathSBTs          = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/sbts`
	HandlerPathMintProposal  = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/mintproposal/{mint_proposal_idx:[0-9]+}`
)

func SetHandlers(hd *apic.Handlers) {
	get := 1000
	_ = hd.SetHandler(HandlerPathSBTCollection, HandleSBTCollection, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathSBTs, HandleSBTs, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathSBT, HandleSBT, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathMintProposal, HandleMintProposal, true, get, get).
		Methods(http.MethodOptions, "GET")
}

func HandleMintProposal(hd *apic.Handlers, w http.ResponseWriter, r *http.Request) {
	cachekey := apic.CacheKeyPath(r)
	if err := apic.LoadFromCache(hd.Cache(), cachekey, w); err == nil {
		return
	}
	contract, err, status := apic.ParseRequest(w, r, "contract")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}
	id, err, status := apic.ParseRequest(w, r, "mint_proposal_idx")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}
	v, err, shared := hd.RG().Do(cachekey, func() (interface{}, error) {
		p, e := digest.MintProposal(hd.Database(), contract, id)
		if e != nil {
			return nil, e
		}
		h, e := hd.CombineURL(HandlerPathMintProposal, "contract", contract, "mint_proposal_idx", strconv.FormatUint(p.ID(), 10))
		if e != nil {
			return nil, e
		}
		return hd.Encoder().Marshal(apic.NewBaseHal(newMintProposalResponse(*p), apic.NewHalLink(h, nil)))
	})
	if err != nil {
		apic.HTTP2HandleError(w, err)
		return
	}
	apic.HTTP2WriteHalBytes(hd.Encoder(), w, v.([]byte), http.StatusOK)
	if !shared {
		apic.HTTP2WriteCache(w, cachekey, hd.ExpireShortLived())
	}
}

func HandleSBT(hd *apic.Handlers, w http.ResponseWriter, r *http.Request) {
	cachekey := apic.CacheKeyPath(r)
	if err := apic.LoadFromCache(hd.Cache(), cachekey, w); err == nil {
		return
	}

	contract, err, status := apic.ParseRequest(w, r, "contract")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}

	id, err, status := apic.ParseRequest(w, r, "sbt_idx")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}

	if v, err, shared := hd.RG().Do(cachekey, func() (interface{}, error) {
		return handleSBTInGroup(hd, contract, id)
	}); err != nil {
		apic.HTTP2HandleError(w, err)
	} else {
		apic.HTTP2WriteHalBytes(hd.Encoder(), w, v.([]byte), http.StatusOK)
		if !shared {
			apic.HTTP2WriteCache(w, cachekey, hd.ExpireShortLived())
		}
	}
}

func handleSBTInGroup(hd *apic.Handlers, contract, id string) (interface{}, error) {
	switch sbt, err := digest.SBT(hd.Database(), contract, id); {
	case err != nil:
		return nil, err
	default:
		hal, err := buildSBTHal(hd, contract, *sbt)
		if err != nil {
			return nil, err
		}
		return hd.Encoder().Marshal(hal)
	}
}

func buildSBTHal(hd *apic.Handlers, contract string, sbt types.SBT) (apic.Hal, error) {
	h, err := hd.CombineURL(HandlerPathSBT, "contract", contract, "sbt_idx", strconv.FormatUint(sbt.ID(), 10))
	if err != nil {
		return nil, err
	}

	hal := apic.NewBaseHal(newSBTResponse(sbt), apic.NewHalLink(h, nil))

	return hal, nil
}

// SBTResponse is the public API representation of an SBT.  The domain SBT
// keeps BurnAuth as its compact numeric enum for state and storage encoding;
// the API exposes its semantic name for human-readable responses.
type SBTResponse struct {
	Hint     string        `json:"_hint"`
	ID       uint64        `json:"sbt_idx"`
	Active   bool          `json:"active"`
	Issuer   string        `json:"issuer"`
	Owner    string        `json:"owner"`
	Hash     types.SBTHash `json:"hash"`
	URI      types.URI     `json:"uri"`
	BurnAuth string        `json:"burn_auth"`
}

// MintProposalResponse is the public API representation of a pending or
// accepted SBT issuance proposal.
type MintProposalResponse struct {
	Hint     string        `json:"_hint"`
	ID       uint64        `json:"id"`
	Issuer   string        `json:"issuer"`
	Receiver string        `json:"receiver"`
	Hash     types.SBTHash `json:"hash"`
	URI      types.URI     `json:"uri"`
	BurnAuth string        `json:"burn_auth"`
	Status   string        `json:"status"`
}

func newSBTResponse(sbt types.SBT) SBTResponse {
	return SBTResponse{
		Hint:     sbt.Hint().String(),
		ID:       sbt.ID(),
		Active:   sbt.Active(),
		Issuer:   sbt.Issuer().String(),
		Owner:    sbt.Owner().String(),
		Hash:     sbt.SBTHash(),
		URI:      sbt.URI(),
		BurnAuth: sbt.BurnAuth().String(),
	}
}

func newMintProposalResponse(proposal types.MintProposal) MintProposalResponse {
	return MintProposalResponse{
		Hint:     proposal.Hint().String(),
		ID:       proposal.ID(),
		Issuer:   proposal.Issuer().String(),
		Receiver: proposal.Receiver().String(),
		Hash:     proposal.SBTHash(),
		URI:      proposal.URI(),
		BurnAuth: proposal.BurnAuth().String(),
		Status:   proposal.Status().String(),
	}
}

func HandleSBTCollection(hd *apic.Handlers, w http.ResponseWriter, r *http.Request) {
	cachekey := apic.CacheKeyPath(r)
	if err := apic.LoadFromCache(hd.Cache(), cachekey, w); err == nil {
		return
	}

	contract, err, status := apic.ParseRequest(w, r, "contract")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)

		return
	}

	if v, err, shared := hd.RG().Do(cachekey, func() (interface{}, error) {
		return handleSBTCollectionInGroup(hd, contract)
	}); err != nil {
		apic.HTTP2HandleError(w, err)
	} else {
		apic.HTTP2WriteHalBytes(hd.Encoder(), w, v.([]byte), http.StatusOK)
		if !shared {
			apic.HTTP2WriteCache(w, cachekey, hd.ExpireShortLived())
		}
	}
}

func handleSBTCollectionInGroup(hd *apic.Handlers, contract string) (interface{}, error) {
	switch design, err := digest.SBTCollection(hd.Database(), contract); {
	case err != nil:
		return nil, err
	default:
		hal, err := buildSBTCollectionHal(hd, contract, *design)
		if err != nil {
			return nil, err
		}
		return hd.Encoder().Marshal(hal)
	}
}

func buildSBTCollectionHal(hd *apic.Handlers, contract string, design types.Design) (apic.Hal, error) {
	h, err := hd.CombineURL(HandlerPathSBTCollection, "contract", contract)
	if err != nil {
		return nil, err
	}

	designResponse, err := newDesignResponse(design)
	if err != nil {
		return nil, err
	}

	hal := apic.NewBaseHal(designResponse, apic.NewHalLink(h, nil))

	return hal, nil
}

// DesignResponse is the public API representation of an SBT collection.
type DesignResponse struct {
	Hint     string         `json:"_hint"`
	Contract string         `json:"contract"`
	Creator  string         `json:"creator"`
	Active   bool           `json:"active"`
	Count    uint64         `json:"count"`
	Policy   PolicyResponse `json:"policy"`
}

// PolicyResponse is the public API representation of a collection policy.
type PolicyResponse struct {
	Hint         string   `json:"_hint"`
	Name         string   `json:"name"`
	URI          string   `json:"uri"`
	IssuanceMode string   `json:"issuance_mode"`
	Whitelist    []string `json:"minter_whitelist"`
}

func newDesignResponse(design types.Design) (DesignResponse, error) {
	policy, ok := design.Policy().(types.CollectionPolicy)
	if !ok {
		return DesignResponse{}, util.ErrInvalid.Errorf(
			"expected %T, not %T", types.CollectionPolicy{}, design.Policy())
	}

	whitelist := policy.Whitelist()
	responseWhitelist := make([]string, len(whitelist))
	for i := range whitelist {
		responseWhitelist[i] = whitelist[i].String()
	}

	return DesignResponse{
		Hint:     design.Hint().String(),
		Contract: design.Contract().String(),
		Creator:  design.Creator().String(),
		Active:   design.Active(),
		Count:    design.Count(),
		Policy: PolicyResponse{
			Hint:         policy.Hint().String(),
			Name:         policy.Name().String(),
			URI:          policy.URI().String(),
			IssuanceMode: policy.IssuanceMode().String(),
			Whitelist:    responseWhitelist,
		},
	}, nil
}

func HandleSBTs(hd *apic.Handlers, w http.ResponseWriter, r *http.Request) {
	limit := apic.ParseLimitQuery(r.URL.Query().Get("limit"))
	offset := apic.ParseStringQuery(r.URL.Query().Get("offset"))
	reverse := apic.ParseBoolQuery(r.URL.Query().Get("reverse"))
	facthash := apic.ParseStringQuery(r.URL.Query().Get("facthash"))

	cachekey := apic.CacheKey(
		r.URL.Path, apic.StringOffsetQuery(offset),
		apic.StringBoolQuery("reverse", reverse),
	)

	contract, err, status := apic.ParseRequest(w, r, "contract")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)

		return
	}

	v, err, shared := hd.RG().Do(cachekey, func() (interface{}, error) {
		i, filled, err := handleSBTsInGroup(hd, contract, facthash, offset, reverse, limit)

		return []interface{}{i, filled}, err
	})

	if err != nil {
		apic.HTTP2HandleError(w, err)

		return
	}

	var b []byte
	var filled bool
	{
		l := v.([]interface{})
		b = l[0].([]byte)
		filled = l[1].(bool)
	}

	apic.HTTP2WriteHalBytes(hd.Encoder(), w, b, http.StatusOK)

	if !shared {
		expire := hd.ExpireNotFilled()
		if len(offset) > 0 && filled {
			expire = time.Minute
		}

		apic.HTTP2WriteCache(w, cachekey, expire)
	}
}

func handleSBTsInGroup(
	hd *apic.Handlers,
	contract, facthash, offset string,
	reverse bool,
	l int64,
) ([]byte, bool, error) {
	var limit int64
	if l < 0 {
		limit = hd.ItemsLimiter("collection-sbts")
	} else {
		limit = l
	}

	var vas []apic.Hal
	if err := digest.SBTsByCollection(
		hd.Database(), contract, facthash, offset, reverse, limit,
		func(sbt types.SBT, st base.State) (bool, error) {
			hal, err := buildSBTHal(hd, contract, sbt)
			if err != nil {
				return false, err
			}
			vas = append(vas, hal)

			return true, nil
		},
	); err != nil {
		return nil, false, util.ErrNotFound.WithMessage(err, "sbt tokens by contract, %s", contract)
	} else if len(vas) < 1 {
		return nil, false, util.ErrNotFound.Errorf("sbt tokens by contract, %s", contract)
	}

	i, err := buildSBTsHal(hd, contract, vas, offset, reverse)
	if err != nil {
		return nil, false, err
	}

	b, err := hd.Encoder().Marshal(i)
	return b, int64(len(vas)) == limit, err
}

func buildSBTsHal(
	hd *apic.Handlers,
	contract string,
	vas []apic.Hal,
	offset string,
	reverse bool,
) (apic.Hal, error) {
	baseSelf, err := hd.CombineURL(HandlerPathSBTs, "contract", contract)
	if err != nil {
		return nil, err
	}

	self := baseSelf
	if len(offset) > 0 {
		self = apic.AddQueryValue(baseSelf, apic.StringOffsetQuery(offset))
	}
	if reverse {
		self = apic.AddQueryValue(baseSelf, apic.StringBoolQuery("reverse", reverse))
	}

	var hal apic.Hal
	hal = apic.NewBaseHal(vas, apic.NewHalLink(self, nil))

	h, err := hd.CombineURL(HandlerPathSBTCollection, "contract", contract)
	if err != nil {
		return nil, err
	}
	hal = hal.AddLink("collection", apic.NewHalLink(h, nil))

	var nextoffset string

	if len(vas) > 0 {
		va := vas[len(vas)-1].Interface().(SBTResponse)
		nextoffset = strconv.FormatUint(va.ID, 10)
	}

	if len(nextoffset) > 0 {
		next := baseSelf
		next = apic.AddQueryValue(next, apic.StringOffsetQuery(nextoffset))

		if reverse {
			next = apic.AddQueryValue(next, apic.StringBoolQuery("reverse", reverse))
		}

		hal = hal.AddLink("next", apic.NewHalLink(next, nil))
	}

	hal = hal.AddLink(
		"reverse",
		apic.NewHalLink(
			apic.AddQueryValue(baseSelf, apic.StringBoolQuery("reverse", !reverse)),
			nil,
		),
	)

	return hal, nil
}
