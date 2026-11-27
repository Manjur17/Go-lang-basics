const (
	StatusPending  = iota // 0
	StatusApproved        // 1 (implicitly repeats '= iota')
	StatusRejected        // 2
)

// Common bitmask pattern with iota:
const (
	ReadPermission  = 1 << iota // 1 (001)
	WritePermission             // 2 (010)
	ExecPermission              // 4 (100)
)
