package cmds

type SBTCommand struct {
	RegisterModel     RegisterModelCommand     `cmd:"" name:"register-model" help:"register new sbt service"`
	UpdateModelConfig UpdateModelConfigCommand `cmd:"" name:"update-model-config" help:"update model config"`
	Mint              MintCommand              `cmd:"" name:"mint" help:"mint new sbt to collection"`
	ProposeMint       ProposeMintCommand       `cmd:"" name:"propose-mint" help:"propose an SBT issuance requiring receiver consent"`
	AcceptIssuance    AcceptIssuanceCommand    `cmd:"" name:"accept-issuance" help:"accept sbt issuance"`
	BurnSBT           BurnSBTCommand           `cmd:"" name:"burn-sbt" help:"burn an SBT"`
	RevokeSBT         RevokeSBTCommand         `cmd:"" name:"revoke-sbt" help:"revoke an SBT"`
	SuspendSBT        SuspendSBTCommand        `cmd:"" name:"suspend-sbt" help:"suspend an SBT"`
	RestoreSBT        RestoreSBTCommand        `cmd:"" name:"restore-sbt" help:"restore a suspended SBT"`
}
