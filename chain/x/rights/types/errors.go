package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrUnauthorized       = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound           = errorsmod.Register(ModuleName, 2, "right not found")
	ErrInvalidDefinition  = errorsmod.Register(ModuleName, 3, "invalid rights definition")
	ErrInvalidState       = errorsmod.Register(ModuleName, 4, "invalid rights state")
	ErrReplay             = errorsmod.Register(ModuleName, 5, "action sequence mismatch")
	ErrExpired            = errorsmod.Register(ModuleName, 6, "right expired")
	ErrUnsupported        = errorsmod.Register(ModuleName, 7, "unsupported in this milestone")
	ErrApprovalRequired   = errorsmod.Register(ModuleName, 8, "approval required")
	ErrDuplicate          = errorsmod.Register(ModuleName, 9, "duplicate record")
	ErrInvalidComposition = errorsmod.Register(ModuleName, 10, "invalid composition")
)
