package cmds

import (
	"context"
	ccmds "github.com/imfact-labs/currency-model/app/cmds"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/sbt-model/operation/sbt"
	"github.com/imfact-labs/sbt-model/types"
	"github.com/pkg/errors"
)

type ProposeMintCommand struct {
	BaseCommand
	ccmds.OperationFlags
	Sender                     ccmds.AddressFlag    `arg:"" required:"true"`
	Contract                   ccmds.AddressFlag    `arg:"" required:"true"`
	Receiver                   ccmds.AddressFlag    `arg:"" required:"true"`
	Hash                       string               `arg:"" required:"true"`
	URI                        string               `arg:"" required:"true"`
	BurnAuth                   string               `arg:"" enum:"IssuerOnly,OwnerOnly,Both,Neither" required:"true"`
	Currency                   ccmds.CurrencyIDFlag `arg:"" required:"true"`
	sender, contract, receiver base.Address
	hash                       types.SBTHash
	uri                        types.URI
	burnAuth                   types.BurnAuth
}

func (c *ProposeMintCommand) Run(ctx context.Context) error {
	if _, e := c.prepare(ctx); e != nil {
		return e
	}
	if e := c.parse(); e != nil {
		return e
	}
	op, e := sbt.NewProposeMint(sbt.NewProposeMintFact([]byte(c.Token), c.sender, []sbt.ProposeMintItem{sbt.NewProposeMintItem(c.contract, c.receiver, c.hash, c.uri, c.burnAuth)}, c.Currency.CID))
	if e != nil {
		return e
	}
	if e = op.Sign(c.Privatekey, c.NetworkID.NetworkID()); e != nil {
		return e
	}
	ccmds.PrettyPrint(c.Out, op)
	return nil
}
func (c *ProposeMintCommand) parse() error {
	if e := c.OperationFlags.IsValid(nil); e != nil {
		return e
	}
	var e error
	if c.sender, e = c.Sender.Encode(c.Encoders.JSON()); e != nil {
		return e
	}
	if c.contract, e = c.Contract.Encode(c.Encoders.JSON()); e != nil {
		return e
	}
	if c.receiver, e = c.Receiver.Encode(c.Encoders.JSON()); e != nil {
		return e
	}
	c.hash = types.SBTHash(c.Hash)
	if e = c.hash.IsValid(nil); e != nil {
		return e
	}
	c.uri = types.URI(c.URI)
	if e = c.uri.IsValid(nil); e != nil {
		return e
	}
	switch c.BurnAuth {
	case "IssuerOnly":
		c.burnAuth = types.IssuerOnly
	case "OwnerOnly":
		c.burnAuth = types.OwnerOnly
	case "Both":
		c.burnAuth = types.Both
	case "Neither":
		c.burnAuth = types.Neither
	default:
		return errors.Errorf("invalid burn auth, %s", c.BurnAuth)
	}
	return nil
}
