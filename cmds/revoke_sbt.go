package cmds

import (
	"context"

	ccmds "github.com/imfact-labs/currency-model/app/cmds"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/sbt-model/operation/sbt"
)

type RevokeSBTCommand struct {
	BaseCommand
	ccmds.OperationFlags
	Sender           ccmds.AddressFlag    `arg:"" required:"true"`
	Contract         ccmds.AddressFlag    `arg:"" required:"true"`
	SBT              uint64               `arg:"" required:"true"`
	Currency         ccmds.CurrencyIDFlag `arg:"" required:"true"`
	sender, contract base.Address
}

func (c *RevokeSBTCommand) Run(ctx context.Context) error {
	if _, e := c.prepare(ctx); e != nil {
		return e
	}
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
	op, e := sbt.NewRevokeSBT(sbt.NewRevokeSBTFact([]byte(c.Token), c.sender, []sbt.RevokeSBTItem{sbt.NewRevokeSBTItem(c.contract, c.SBT)}, c.Currency.CID))
	if e != nil {
		return e
	}
	if e = op.Sign(c.Privatekey, c.NetworkID.NetworkID()); e != nil {
		return e
	}
	ccmds.PrettyPrint(c.Out, op)
	return nil
}
