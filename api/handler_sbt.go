package api

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	apic "github.com/imfact-labs/currency-model/api"
	ctypes "github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/sbt-model/digest"
	"github.com/imfact-labs/sbt-model/state"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

var (
	HandlerPathSBTCollection = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}`
	HandlerPathSBT           = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/sbtidx/{sbt_idx:[0-9]+}`
	HandlerPathSBTHistory    = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/sbtidx/{sbt_idx:[0-9]+}/history`
	HandlerPathSBTs          = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/sbts`
	HandlerPathSBTOwner       = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/owner/{owner:(?i)` + ctypes.REStringAddressString + `}/sbts`
	HandlerPathMintProposal   = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/mintproposal/{mint_proposal_idx:[0-9]+}`
	HandlerPathSBTFingerprint = `/sbt/{contract:(?i)` + ctypes.REStringAddressString + `}/fingerprint`
)

func SetHandlers(hd *apic.Handlers) {
	get := 1000
	_ = hd.SetHandler(HandlerPathSBTCollection, HandleSBTCollection, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathSBTs, HandleSBTs, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathSBTOwner, HandleSBTOwner, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathSBT, HandleSBT, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathSBTHistory, HandleSBTHistory, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathMintProposal, HandleMintProposal, true, get, get).
		Methods(http.MethodOptions, "GET")
	_ = hd.SetHandler(HandlerPathSBTFingerprint, HandleSBTFingerprint, true, get, get).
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
	case sbt.Status() == types.SBTStatusBurned:
		return nil, util.ErrNotFound.Errorf("sbt burned")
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
	Status   string        `json:"status"`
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
		Status:   sbt.Status().String(),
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

type SBTHistoryItem struct {
	SBT    SBTResponse `json:"sbt"`
	Height int64       `json:"height"`
}

func HandleSBTHistory(hd *apic.Handlers, w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	limit := apic.ParseLimitQuery(r.URL.Query().Get("limit"))
	offset := apic.ParseStringQuery(r.URL.Query().Get("offset"))
	reverse := apic.ParseBoolQuery(r.URL.Query().Get("reverse"))

	cacheKey := apic.CacheKey(
		r.URL.Path, apic.StringOffsetQuery(offset),
		apic.StringBoolQuery("reverse", reverse),
	)

	contract, err, status := apic.ParseRequest(w, r, "contract")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}

	sbtIdx, err, status := apic.ParseRequest(w, r, "sbt_idx")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}

	v, err, shared := hd.RG().Do(cacheKey, func() (interface{}, error) {
		i, filled, err := handleSBTHistoryInGroup(hd, contract, sbtIdx, offset, reverse, limit)

		return []interface{}{i, filled}, err
	})

	if err != nil {
		hd.Log().Err(err).Str("contract", contract).Str("sbt_idx", sbtIdx).Msg("failed to get sbt history")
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

		apic.HTTP2WriteCache(w, cacheKey, expire)
	}
}

func handleSBTHistoryInGroup(
	hd *apic.Handlers,
	contract, sbtIdx string,
	offset string,
	reverse bool,
	l int64,
) ([]byte, bool, error) {
	var limit int64
	if l < 0 {
		limit = hd.ItemsLimiter("service-sbts")
	} else {
		limit = l
	}

	var vas []apic.Hal
	if err := digest.SBTHistoryBySBTIdx(
		hd.Database(), contract, sbtIdx, reverse, offset, limit,
		func(sbt *types.SBT, height int64) (bool, error) {
			h, err := hd.CombineURL(HandlerPathSBT, "contract", contract, "sbt_idx", strconv.FormatUint(sbt.ID(), 10))
			if err != nil {
				return false, err
			}
			hal := apic.NewBaseHal(
				SBTHistoryItem{
					SBT:    newSBTResponse(*sbt),
					Height: height,
				},
				apic.NewHalLink(h, nil),
			)
			vas = append(vas, hal)

			return true, nil
		},
	); err != nil {
		return nil, false, util.ErrNotFound.WithMessage(err, "sbt history by contract %s, sbt_idx %s", contract, sbtIdx)
	} else if len(vas) < 1 {
		return nil, false, util.ErrNotFound.Errorf("sbt history by contract %s, sbt_idx %s", contract, sbtIdx)
	}

	i, err := buildSBTHistoryHal(hd, contract, sbtIdx, vas, offset, reverse)
	if err != nil {
		return nil, false, err
	}

	b, err := hd.Encoder().Marshal(i)
	return b, int64(len(vas)) == limit, err
}

func buildSBTHistoryHal(
	hd *apic.Handlers,
	contract, sbtIdx string,
	vas []apic.Hal,
	offset string,
	reverse bool,
) (apic.Hal, error) {
	baseSelf, err := hd.CombineURL(
		HandlerPathSBTHistory,
		"contract", contract,
		"sbt_idx", sbtIdx,
	)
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

	var hal apic.Hal = apic.NewBaseHal(vas, apic.NewHalLink(self, nil))

	h, err := hd.CombineURL(HandlerPathSBTCollection, "contract", contract)
	if err != nil {
		return nil, err
	}
	hal = hal.AddLink("collection", apic.NewHalLink(h, nil))

	var nextOffset string
	if len(vas) > 0 {
		va, ok := vas[len(vas)-1].Interface().(SBTHistoryItem)
		if !ok {
			return nil, errors.Errorf("failed to build sbt history hal")
		}
		nextOffset = strconv.FormatInt(va.Height, 10)
	}

	if len(nextOffset) > 0 {
		next := baseSelf
		next = apic.AddQueryValue(next, apic.StringOffsetQuery(nextOffset))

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

func HandleSBTOwner(hd *apic.Handlers, w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	limit := apic.ParseLimitQuery(r.URL.Query().Get("limit"))
	offset := apic.ParseStringQuery(r.URL.Query().Get("offset"))
	reverse := apic.ParseBoolQuery(r.URL.Query().Get("reverse"))

	cacheKey := apic.CacheKey(
		r.URL.Path, apic.StringOffsetQuery(offset),
		apic.StringBoolQuery("reverse", reverse),
	)

	contract, err, status := apic.ParseRequest(w, r, "contract")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}

	owner, err, status := apic.ParseRequest(w, r, "owner")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}

	v, err, shared := hd.RG().Do(cacheKey, func() (interface{}, error) {
		i, filled, err := handleSBTOwnerInGroup(hd, contract, owner, offset, reverse, limit)

		return []interface{}{i, filled}, err
	})

	if err != nil {
		hd.Log().Err(err).Str("contract", contract).Str("owner", owner).Msg("failed to get sbts by owner")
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

		apic.HTTP2WriteCache(w, cacheKey, expire)
	}
}

func handleSBTOwnerInGroup(
	hd *apic.Handlers,
	contract, owner, offset string,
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
	if err := digest.SBTsByOwner(
		hd.Database(), contract, owner, offset, reverse, limit,
		func(sbt types.SBT, st base.State) (bool, error) {
			hal, err := buildSBTHal(hd, contract, sbt)
			if err != nil {
				return false, err
			}
			vas = append(vas, hal)

			return true, nil
		},
	); err != nil {
		return nil, false, util.ErrNotFound.WithMessage(err, "sbt tokens by contract %s, owner %s", contract, owner)
	} else if len(vas) < 1 {
		return nil, false, util.ErrNotFound.Errorf("sbt tokens by contract %s, owner %s", contract, owner)
	}

	i, err := buildSBTOwnerHal(hd, contract, owner, vas, offset, reverse)
	if err != nil {
		return nil, false, err
	}

	b, err := hd.Encoder().Marshal(i)
	return b, int64(len(vas)) == limit, err
}

func buildSBTOwnerHal(
	hd *apic.Handlers,
	contract, owner string,
	vas []apic.Hal,
	offset string,
	reverse bool,
) (apic.Hal, error) {
	baseSelf, err := hd.CombineURL(
		HandlerPathSBTOwner,
		"contract", contract,
		"owner", owner,
	)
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

	var hal apic.Hal = apic.NewBaseHal(vas, apic.NewHalLink(self, nil))

	h, err := hd.CombineURL(HandlerPathSBTCollection, "contract", contract)
	if err != nil {
		return nil, err
	}
	hal = hal.AddLink("collection", apic.NewHalLink(h, nil))

	var nextOffset string
	if len(vas) > 0 {
		va, ok := vas[len(vas)-1].Interface().(SBTResponse)
		if !ok {
			return nil, errors.Errorf("failed to build sbt owner hal")
		}
		nextOffset = strconv.FormatUint(va.ID, 10)
	}

	if len(nextOffset) > 0 {
		next := baseSelf
		next = apic.AddQueryValue(next, apic.StringOffsetQuery(nextOffset))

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

type SBTFingerprintResponse struct {
	Hint        string        `json:"_hint"`
	Contract    string        `json:"contract"`
	Receiver    string        `json:"receiver"`
	Hash        types.SBTHash `json:"hash"`
	URI         types.URI     `json:"uri"`
	Fingerprint string        `json:"fingerprint"`
	Exists      bool          `json:"exists"`
}

func HandleSBTFingerprint(hd *apic.Handlers, w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	contract, err, status := apic.ParseRequest(w, r, "contract")
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, status)
		return
	}

	q := r.URL.Query()

	receiverStr := apic.ParseStringQuery(q.Get("receiver"))
	if len(receiverStr) < 1 {
		apic.HTTP2ProblemWithError(w, errors.Errorf("receiver query parameter is missing"), http.StatusBadRequest)
		return
	}

	receiverAddr, err := base.DecodeAddress(receiverStr, hd.Encoder())
	if err != nil {
		apic.HTTP2ProblemWithError(w, err, http.StatusBadRequest)
		return
	}
	if err := receiverAddr.IsValid(nil); err != nil {
		apic.HTTP2ProblemWithError(w, err, http.StatusBadRequest)
		return
	}

	if !q.Has("hash") {
		apic.HTTP2ProblemWithError(w, errors.Errorf("hash query parameter is missing"), http.StatusBadRequest)
		return
	}
	sbtHash := types.SBTHash(q.Get("hash"))
	if err := sbtHash.IsValid(nil); err != nil {
		apic.HTTP2ProblemWithError(w, err, http.StatusBadRequest)
		return
	}

	uriStr := q.Get("uri")
	if len(strings.TrimSpace(uriStr)) < 1 {
		apic.HTTP2ProblemWithError(w, errors.Errorf("uri query parameter is missing"), http.StatusBadRequest)
		return
	}
	sbtURI := types.URI(uriStr)
	if err := sbtURI.IsValid(nil); err != nil {
		apic.HTTP2ProblemWithError(w, err, http.StatusBadRequest)
		return
	}

	fingerprint := state.SBTFingerprintDigest(receiverAddr, sbtHash, sbtURI)
	cacheKey := apic.CacheKey(r.URL.Path, fingerprint)
	if err := apic.LoadFromCache(hd.Cache(), cacheKey, w); err == nil {
		return
	}

	if v, err, shared := hd.RG().Do(cacheKey, func() (interface{}, error) {
		return handleSBTFingerprintInGroup(hd, contract, receiverAddr, sbtHash, sbtURI, fingerprint)
	}); err != nil {
		apic.HTTP2HandleError(w, err)
	} else {
		apic.HTTP2WriteHalBytes(hd.Encoder(), w, v.([]byte), http.StatusOK)
		if !shared {
			apic.HTTP2WriteCache(w, cacheKey, hd.ExpireShortLived())
		}
	}
}

func handleSBTFingerprintInGroup(
	hd *apic.Handlers,
	contract string,
	receiver base.Address,
	hash types.SBTHash,
	uri types.URI,
	fingerprint string,
) (interface{}, error) {
	exists, err := digest.SBTFingerprint(hd.Database(), contract, fingerprint)
	if err != nil {
		return nil, err
	}

	hal, err := buildSBTFingerprintHal(hd, contract, receiver, hash, uri, fingerprint, exists)
	if err != nil {
		return nil, err
	}

	return hd.Encoder().Marshal(hal)
}

func buildSBTFingerprintHal(
	hd *apic.Handlers,
	contract string,
	receiver base.Address,
	hash types.SBTHash,
	uri types.URI,
	fingerprint string,
	exists bool,
) (apic.Hal, error) {
	baseSelf, err := hd.CombineURL(HandlerPathSBTFingerprint, "contract", contract)
	if err != nil {
		return nil, err
	}

	qv := url.Values{}
	qv.Set("receiver", receiver.String())
	qv.Set("hash", hash.String())
	qv.Set("uri", uri.String())
	self := apic.AddQueryValue(baseSelf, qv.Encode())

	var hal apic.Hal = apic.NewBaseHal(
		SBTFingerprintResponse{
			Hint:        state.SBTFingerprintStateValueHint.String(),
			Contract:    contract,
			Receiver:    receiver.String(),
			Hash:        hash,
			URI:         uri,
			Fingerprint: fingerprint,
			Exists:      exists,
		},
		apic.NewHalLink(self, nil),
	)

	h, err := hd.CombineURL(HandlerPathSBTCollection, "contract", contract)
	if err != nil {
		return nil, err
	}
	hal = hal.AddLink("collection", apic.NewHalLink(h, nil))

	return hal, nil
}
