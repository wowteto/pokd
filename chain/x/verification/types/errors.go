package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrUnauthorized     = errorsmod.Register(ModuleName, 1, "unauthorized")
	ErrNotFound         = errorsmod.Register(ModuleName, 2, "not found")
	ErrDuplicate        = errorsmod.Register(ModuleName, 3, "duplicate record")
	ErrInvalidSignature = errorsmod.Register(ModuleName, 4, "invalid signature")
	ErrInvalidTask      = errorsmod.Register(ModuleName, 5, "invalid task")
	ErrInvalidParams    = errorsmod.Register(ModuleName, 6, "invalid params")
	ErrDeadline         = errorsmod.Register(ModuleName, 7, "deadline passed")
	ErrNotAssigned      = errorsmod.Register(ModuleName, 8, "verifier not assigned")
	ErrTaskClosed       = errorsmod.Register(ModuleName, 9, "task closed")
	ErrInsufficientPool = errorsmod.Register(ModuleName, 10, "insufficient verifier pool")
)
