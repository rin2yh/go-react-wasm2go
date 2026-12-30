package engine

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p94"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, host base.HostImports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Host: host}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 34275328 {
		__memcap = 34275328
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 4294967296
	m.Memory = base.InitLinearMemory(m, uint64(34275328), uint64(__memcap))
	m.MemSize.Store(34275328)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 1880)
	m.G0 = int32(33554432)
	InitElemSeg_0_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_93_1(m)
	InitElemSeg_94_0(m)
	InitElemSeg_94_1(m)
	m.DataEnd = 34165380
	initData_0(m)
	return m
}
// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, host base.HostImports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, host, 42844160)
}
// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New(host base.HostImports) *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}), host)
}

const InitialMemoryBytes = 34275328

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, host base.HostImports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Host: host}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 1880)
	m.G0 = int32(33554432)
	InitElemSeg_0_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_93_1(m)
	InitElemSeg_94_0(m)
	InitElemSeg_94_1(m)
	m.DataEnd = 34165380
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, host base.HostImports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, Host: host}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 1880)
	m.G0 = int32(33554432)
	InitElemSeg_0_0(m)
	InitElemSeg_6_0(m)
	InitElemSeg_7_0(m)
	InitElemSeg_8_0(m)
	InitElemSeg_9_0(m)
	InitElemSeg_13_0(m)
	InitElemSeg_16_0(m)
	InitElemSeg_17_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_25_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_37_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_93_1(m)
	InitElemSeg_94_0(m)
	InitElemSeg_94_1(m)
	m.DataEnd = 34165380
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	copy(m.Memory[33554432:], wasm2goData_data_bin[0:610948])
}
// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &base.Module{}
	m.Memory = memory
	initData_0(m)
}
func Initialize(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn18(m)
}
func Drop(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1495(m, l0, l1)
}
func Init(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1496(m)
}
func Call(m *base.Module, l0 int32, l1 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1497(m, l0, l1)
}
func Enter(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1498(m)
}
func Leave(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1499(m)
}
func Send(m *base.Module, l0 int32, l1 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1500(m, l0, l1)
}
func Ask(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1501(m)
}
func Out(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn1502(m)
}
func Letgo(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn1503(m, l0)
}
func Buf(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3820(m)
}
func Alloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn3821(m, l0)
}
// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func Memory(m *base.Module) []byte {
	return m.Memory
}
// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func GrowMemory(m *base.Module, pages int32) int32 {
	return base.MemoryGrow(m, pages)
}
// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func ReleaseMemory(m *base.Module) {
	base.ReleaseMemory(m)
}
//go:embed data.bin
var wasm2goData_data_bin []byte
