package p198

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p197"
	"unsafe"
)

func Fn337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a1, b, a2, a3, d, l, a4, r, e, a5, a6, a7, K, a8, a9, ba int32
	var L, bb, bc, bd, N, be, bf, bg, bh, O, bi, P, Q, i, bj, R int32
	var bk, bl, s, y, bm, f, S, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var T, U, j, bw, V, bx, by, t, z, bz, g, W, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, X, bK, bL, bM, Y, Z, k, bN, aa, bO int32
	var bP, u, A, bQ, h, ab, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var c, ac, b1, ad, ae, n, af, ag, b2, ah, b3, ai, aj, b4, o, b5 int64
	var D, ak, b6, b7, E, al, p, am, an, b8, ao, ap, b9, ca, aq, ar int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, as, ck, cl, cm, cn, co, cp int64
	var cq, cr, at, au, av, aw, cs, F, ax, ay, ct, cu, cv, az, cw, cx int64
	var cy, cz, aA, cA, cB, cC, cD, cE, cF, cG, cH, cI, aB, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, aC, aD, aE, aF, cR, G, aG, aH, cS, cT, q int64
	var cU, H, aI, cV, cW, B, aJ, cX, cY, cZ, c0, aK, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, aL, da, db, dc, dd, de, df, dg, dh, aM, aN int64
	var aO, aP, di, I, aQ, aR, dj, dk int64
	var dl, dm, aS, dn, do, dp, aT, dq, J, dr, v, ds, aU, aV, dt, du float64
	var dv, w, dw, aW, aX, dx, aY, dy, C, dz, dA, x, dB, aZ, a0 float64
	a1 = m.G0
	b = a1 - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a2-(b+1056)) < 131073 {
		goto k
	}
	Fn8678(m, b+1056)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	dl = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	l = d + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	dm = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b1
	Fn10157(m, b+832, b+632, 80, 5647200)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+832))
	r = base.I32_trunc_sat_f64_u(dl)
	e = d + r
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a6 != 0 {
		goto z
	}
y:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
b:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ag
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b2
	if base.I32_wrap_i64(ag) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(r)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b3
	Fn9424(m, b+1024, b+616, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
A:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai
	Fn8719(m, b+832, b+600)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_eq(dn, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aS
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	L = d + ba
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b4
	do = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = do
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bc == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+bd)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto C
	}
	J = base.F64_reinterpret_i64(o)
	E = 1
l:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bf) < 2 {
		goto D
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(bg) {
		goto E
	}
D:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = al
d:
	an = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = an
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b8
	ao = an & 4294967295
	if ao != 0 {
		aq = ao
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(r)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	Fn9424(m, b+976, b+360, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+984))
	aq = ca
F:
	dr = *(*float64)(unsafe.Add(a, uint32(b)+976))
	P = 3
	Fn9120(m, b+960, P)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(b)+960))
	Q = base.I32_trunc_sat_f64_u(v)
	i = d + Q
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(E)
	bj = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694443372432064512
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dr
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(P)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if R != 0 {
		goto G
	}
	bk = Fn10115(m, 758360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bk)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	cb = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	Fn9394(m, b+832, b+344, 2504472, b+328)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
H:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cf
	s = b + 752
	y = b + 312
	bm = m.G0
	f = bm - 48
	m.G0 = f
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if S == 6 {
		goto I
	}
	if S != 33 {
		goto J
	}
	cg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ch
	Fn8721(m, f+32, f+16)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cj
	Fn8779(m, s, f)
	a = m.M
m:
	m.G0 = f + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(as+-1) {
		goto K
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto n
	}
o:
	Fn10017(m, 42, 243456)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+a7)))
	if n == 0 {
		af = 0
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = af
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = af
		goto b
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = n
		goto b
	}
	if n&4398046511104 != 0 {
		K = b + 832
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto b
f:
	Fn10017(m, 42, 243456)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 3104
	return
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aS
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if bH == 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI == 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+bJ)))
	if q == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(q) {
		goto L
	}
	C = base.F64_reinterpret_i64(q)
	B = 1
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = B
	dz = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dz
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cX
	Fn10157(m, b+992, b+568, 758112, 5647560)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cZ
	Fn10157(m, b+832, b+552, 513560, 5647632)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+832))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	Y = 3
	Fn9120(m, b+976, Y)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(b)+976))
	Z = base.I32_trunc_sat_f64_u(x)
	k = d + Z
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(B)
	bN = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(c0)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681374714663272448
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = C
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = dA
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Y)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if aa != 0 {
		goto M
	}
	bO = Fn10115(m, 758440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(bO)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aK
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c3
	Fn9394(m, b+832, b+536, 2504616, b+520)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
N:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c5
	u = b + 656
	A = b + 504
	bQ = m.G0
	h = bQ - 48
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ab == 6 {
		goto O
	}
	if ab != 33 {
		goto P
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = c7
	Fn8721(m, h+32, h+16)
	a = m.M
	c8 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = c9
	Fn8779(m, u, h)
	a = m.M
r:
	m.G0 = h + 48
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(aL+-1) {
		goto Q
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto s
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(r)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	Fn9424(m, b+832, b+376, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+832))
	J = dq
	E = b7
	goto l
C:
	if o&4398046511104 == 0 {
		goto R
	}
	N = b + 832
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+840)))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aT = dp
	D = b5
S:
	if base.I32_wrap_i64(D) != 0 {
		J = aT
		E = D
		goto l
	}
	goto c
R:
	aT = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	D = int64(uint64(o)>>43) & 255
	goto S
E:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+bh)+8))
	if p == 0 {
		am = 0
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = am
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = am
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		O = b + 832
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
G:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(R)
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = *(*float64)(unsafe.Add(a, uint32(y)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(ds))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[6]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(bp)>>4) & 1)
	goto m
J:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto m
n:
	Fn9120(m, b+944, 4)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cn
	Fn10157(m, b+928, b+280, 376, 5647272)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	Fn9306(m, b+832, b+264, b+248)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+968))
	au = at + -1
	if 3 < uint64(au) {
		goto h
	}
	switch base.I32_wrap_i64(au) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	av = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(av) {
		goto U
	}
	aw = av
V:
	F = aw
t:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	ct = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	Fn9895(m, b+832, b+232, b+216, b+200, 1, b+744)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	du = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = du
	az = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	cw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	Fn10157(m, b+896, b+184, 758112, 5647344)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	Fn10157(m, b+832, b+168, 513560, 5647416)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	T = 3
	Fn9120(m, b+880, T)
	a = m.M
	w = *(*float64)(unsafe.Add(a, uint32(b)+880))
	U = base.I32_trunc_sat_f64_u(w)
	j = d + U
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(cv)
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cz)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4681374714663272448
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = dt
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = dv
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(T)
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if V != 0 {
		goto W
	}
	bx = Fn10115(m, 758400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_u(bx)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	cA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	Fn9394(m, b+832, b+152, 2504544, b+136)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
X:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	t = b + 712
	z = b + 120
	bz = m.G0
	g = bz - 48
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if W == 6 {
		goto Y
	}
	if W != 33 {
		goto Z
	}
	cF = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cG
	Fn8721(m, g+32, g+16)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = cI
	Fn8779(m, t, g)
	a = m.M
u:
	m.G0 = g + 48
	aB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	if 1 < uint64(aB+-1) {
		goto aa
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+712))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto v
	}
	goto f
K:
	if as == 0 {
		goto o
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cl
	bq = Fn10003(m, b+296)
	a = m.M
	if bq == 0 {
		goto o
	}
	goto n
h:
	F = at<<43 | base.I64_extend_i32_u(Q) | -2251799813685248
	goto t
T:
	if base.F64_ge(v, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto h
	}
ab:
	cs = Fn9997(m, v)
	a = m.M
	F = cs
	goto t
U:
	aw = 9221120237041090560
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(V)
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*float64)(unsafe.Add(a, uint32(z)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+base.I32_trunc_sat_f64_u(dw))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[6]))))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(int32(uint32(bC)>>4) & 1)
	goto u
Z:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto u
v:
	Fn9120(m, b+864, 4)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	Fn10157(m, b+848, b+88, 376, 5647488)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	Fn9306(m, b+832, b+72, b+56)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	aD = aC + -1
	if 3 < uint64(aD) {
		goto i
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ac
	}
	aE = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(aE) {
		goto ad
	}
	aF = aE
ae:
	G = aF
w:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	cS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+704)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto p
aa:
	if aB == 0 {
		goto f
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	bD = Fn10003(m, b+104)
	a = m.M
	if bD == 0 {
		goto f
	}
	goto v
i:
	G = aC<<43 | base.I64_extend_i32_u(U) | -2251799813685248
	goto w
ac:
	if base.F64_ge(w, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto i
	}
af:
	cR = Fn9997(m, w)
	a = m.M
	G = cR
	goto w
ad:
	aF = 9221120237041090560
	goto ae
e:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(r)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
	cV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cV
	Fn9424(m, b+832, b+584, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+832))
	C = dy
	B = cW
	goto q
L:
	if q&4398046511104 == 0 {
		goto ag
	}
	X = b + 832
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aY = dx
	H = cU
ah:
	if base.I32_wrap_i64(H) != 0 {
		C = aY
		B = H
		goto q
	}
	goto e
ag:
	aY = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	H = int64(uint64(q)>>43) & 255
	goto ah
M:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aa)
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = *(*float64)(unsafe.Add(a, uint32(A)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+base.I32_trunc_sat_f64_u(dB))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[6]))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(int32(uint32(bT)>>4) & 1)
	goto r
P:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto r
s:
	Fn9120(m, b+960, 4)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	Fn10157(m, b+944, b+472, 376, 5647704)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dh
	Fn9306(m, b+832, b+456, b+440)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto j
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ai
	}
	aO = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(aO) {
		goto aj
	}
	aP = aO
ak:
	I = aP
x:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	dj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	Fn9895(m, l0, b+424, b+408, b+392, 1, b+648)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto p
Q:
	if aL == 0 {
		goto g
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = db
	bU = Fn10003(m, b+488)
	a = m.M
	if bU == 0 {
		goto g
	}
	goto s
j:
	I = aM<<43 | base.I64_extend_i32_u(Z) | -2251799813685248
	goto x
ai:
	if base.F64_ge(x, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto j
	}
al:
	di = Fn9997(m, x)
	a = m.M
	I = di
	goto x
aj:
	aP = 9221120237041090560
	goto ak
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ae, b, af, ag, ah, l, d, c, ai, e, aj, g, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, v, aF, n, aG, w, aH, aI, aJ, aK, o, aL, aM, x, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, y, f, t, a7, z, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, i, bi, bj, bk, A, bl, bm, bn, bo, bp, bq, br int32
	var h, B, C, D, bs, E, F, bt, bu, bv, p, bw, bx, by, bz, G int64
	var bA, bB, bC, q, bD, bE, bF, bG, H, I, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, r, bY, bZ, J, K int64
	var j, L, s, b0, b1, N, O, k, P, Q, u, R, S, T, U, b2 int64
	var b3, V, W, X, Y, b4, b5, b6, b7, Z int64
	var b8, b9, ca, cb, aa, cc, ab, ac, cd, ce, cf, cg, ad float64
	ae = m.G0
	b = ae - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+800)) < 131073 {
		goto b
	}
	Fn8678(m, b+800)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	ah = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, ah, 43)
	a = m.M
	c = l + d
	b8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = b8
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	b9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = b9
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	ai = 0
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = Fn10113(m, e+2828, d)
	a = m.M
	g = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+440)) = base.F64_convert_i32_u(aj)
	Fn10056(m, d)
	a = m.M
	ak = Fn10113(m, e+2832, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+632)) = base.F64_convert_i32_u(ak)
	Fn10056(m, d)
	a = m.M
	al = Fn10113(m, e+2833, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+648)) = base.F64_convert_i32_u(al)
	Fn10056(m, d)
	a = m.M
	am = Fn10113(m, e+2834, ai)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+576)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+568)) = base.F64_convert_i32_u(am)
	Fn10056(m, d)
	a = m.M
	an = Fn10113(m, e+2845, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = base.F64_convert_i32_u(an)
	Fn10056(m, d)
	a = m.M
	ao = Fn10113(m, e+2839, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+536)) = base.F64_convert_i32_u(ao)
	Fn10056(m, d)
	a = m.M
	ap = Fn10113(m, e+2838, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+528)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+520)) = base.F64_convert_i32_u(ap)
	Fn10056(m, d)
	a = m.M
	aq = Fn10113(m, e+2844, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = base.F64_convert_i32_u(aq)
	Fn10056(m, d)
	a = m.M
	ar = Fn10113(m, e+2846, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = base.F64_convert_i32_u(ar)
	Fn10056(m, d)
	a = m.M
	as = Fn10113(m, e+2847, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = base.F64_convert_i32_u(as)
	Fn10056(m, d)
	a = m.M
	at = Fn10113(m, e+2848, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = base.F64_convert_i32_u(at)
	Fn10056(m, d)
	a = m.M
	au = Fn10113(m, e+2849, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_u(au)
	Fn10056(m, d)
	a = m.M
	av = Fn10113(m, e+2850, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = base.F64_convert_i32_u(av)
	Fn10056(m, d)
	a = m.M
	aw = Fn10113(m, e+2852, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = base.F64_convert_i32_u(aw)
	Fn10056(m, d)
	a = m.M
	ax = Fn10113(m, e+2853, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = base.F64_convert_i32_u(ax)
	Fn10056(m, d)
	a = m.M
	ay = Fn10113(m, e+2854, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = base.F64_convert_i32_u(ay)
	Fn10056(m, d)
	a = m.M
	az = Fn10113(m, e+2855, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = base.F64_convert_i32_u(az)
	Fn10056(m, d)
	a = m.M
	aA = Fn10113(m, e+2856, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = base.F64_convert_i32_u(aA)
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4680877185651703808
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4680878285163331584
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4680880484186587136
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4680881583698214912
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 4680882683209842688
	Fn10056(m, d)
	a = m.M
	aB = Fn9364(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aB)
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	bs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	Fn10157(m, b+672, b+464, 96544, 2257512)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+672))
	E = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ca
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	aE = Fn10113(m, e+2798, d)
	a = m.M
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(aE)
	Fn10056(m, d)
	a = m.M
	aF = Fn10113(m, e+2802, d)
	a = m.M
	Fn9120(m, b+752, 2)
	a = m.M
	cb = *(*float64)(unsafe.Add(a, uint32(b)+752))
	n = l + base.I32_trunc_sat_f64_u(cb)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = base.F64_convert_i32_u(aF)
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aG)
	w = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if w != 0 {
		goto f
	}
	aH = Fn10115(m, 437624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aH)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	Fn9394(m, b+672, b+448, 2257800, b+432)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	Fn363(m, b+768, d, b+416, b+400)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn10113(m, e+2803, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	aa = base.F64_convert_i32_u(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aa
	Fn9120(m, b+672, 2)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bz
	cc = *(*float64)(unsafe.Add(a, uint32(b)+752))
	o = l + base.I32_trunc_sat_f64_u(cc)
	aL = 6
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = aa
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aM)
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	if x != 0 {
		goto h
	}
	aN = Fn10115(m, 437680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aN)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	Fn9394(m, b+672, b+384, 2257872, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	Fn363(m, b+736, d, b+352, b+336)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn9120(m, b+784, 2)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	aQ = Fn10113(m, e+2804, d)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	ab = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ab
	aR = Fn10113(m, e+2805, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	ac = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ac
	aS = Fn10113(m, e+2806, d)
	a = m.M
	aT = Fn10113(m, e+2807, d)
	a = m.M
	aU = Fn10113(m, e+2808, d)
	a = m.M
	aV = Fn10113(m, e+2809, d)
	a = m.M
	aW = Fn10113(m, e+2810, d)
	a = m.M
	aX = Fn10113(m, e+2811, d)
	a = m.M
	aY = Fn10113(m, e+2812, d)
	a = m.M
	aZ = Fn10113(m, e+2813, d)
	a = m.M
	a0 = Fn10113(m, e+2814, d)
	a = m.M
	a1 = Fn10113(m, e+2815, d)
	a = m.M
	a2 = Fn10113(m, e+2816, d)
	a = m.M
	a3 = Fn10113(m, e+2817, d)
	a = m.M
	a4 = Fn10113(m, e+2818, d)
	a = m.M
	a5 = Fn10113(m, e+2819, d)
	a = m.M
	a6 = Fn10113(m, e+2820, d)
	a = m.M
	y = 17
	Fn9120(m, b+704, y)
	a = m.M
	cd = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = l + base.I32_trunc_sat_f64_u(cd)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ac
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = base.F64_convert_i32_u(aV)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(aW)
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = base.F64_convert_i32_u(aX)
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = base.F64_convert_i32_u(aY)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(f)+104)) = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, uint32(f)+112)) = base.F64_convert_i32_u(a0)
	*(*float64)(unsafe.Add(a, uint32(f)+120)) = base.F64_convert_i32_u(a1)
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(f)+128)) = base.F64_convert_i32_u(a2)
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(f)+136)) = base.F64_convert_i32_u(a3)
	a7 = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+93)) = uint16(a7)
	*(*uint8)(unsafe.Add(a, uint32(f)+95)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(f)+160)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(f)+144)) = base.F64_convert_i32_u(a4)
	*(*float64)(unsafe.Add(a, uint32(f)+152)) = base.F64_convert_i32_u(a5)
	*(*float64)(unsafe.Add(a, uint32(f)+168)) = base.F64_convert_i32_u(a6)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if z != 0 {
		goto j
	}
	a8 = Fn10115(m, 438704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(a8)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	Fn9394(m, b+672, b+320, 2258376, b+304)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	Fn364(m, b+672, d, b+288, b+272)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	Fn365(m, b+672, d, b+256)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	bc = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if bc == 0 {
		goto l
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	Fn9166(m, b+672, b+240, 96504, b+224, 3759792, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	Fn9881(m, b+672, b+208, b+192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = K
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn366(m, b+672, d, b+176, b+160, b+144)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+672))
	L = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+592)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+584)) = ce
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn9881(m, b+672, b+128, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = O
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn366(m, b+672, d, b+96, b+80, b+64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+672))
	P = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = cf
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+688)) = uint8(i)
	Q = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = Q
	*(*uint8)(unsafe.Add(a, uint32(c)+672)) = uint8(i)
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = 4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = 4613937818241073152
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = Q
	*(*uint8)(unsafe.Add(a, uint32(c)+464)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(i)
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = R
	bi = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = R
	bj = Fn10113(m, e+2837, d)
	a = m.M
	bk = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(bk)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(bj)
	Fn10056(m, d)
	a = m.M
	A = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+608)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = 4691285849914998784
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+624)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = 4691286949426626560
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -4616189618054758400
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = u
	S = int64(*(*uint32)(unsafe.Add(a, uint32(b)+696)))
	if S == 6 {
		U = S
		goto o
	}
	bl = Fn10113(m, e+2842, d)
	a = m.M
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bl)
	U = T
o:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	Fn10157(m, b+672, b+48, 376, 3763680)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = W
	X = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9136(m, b+672, b+32, b+16, b, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if base.I32_wrap_i64(U) != 6 {
		goto p
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ad = cg
q:
	bp = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(bp)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = ad
	Fn10056(m, d)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq == 0 {
		goto r
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
s:
	m.G0 = b + 2848
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(w)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(x)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(z)
	goto k
l:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bo = Fn10113(m, e+2842, d)
	a = m.M
	ad = base.F64_convert_i32_u(bo)
	goto q
r:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto s
}
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bd, b, be, bf, bg, c, f, bh, bi, bj, o, u, bk, e, O, bl int32
	var bm, bn, bo, bp, bq, P, br, d, bs, v, E, bt, Q, R, S, T int32
	var bu, bv, bw, w, F, bx, U, V, W, X, by, bz, bA, x, G, bB int32
	var Y, Z, aa, ab, bC, ac, p, bD, y, H, bE, ad, ae, af, ag, bF int32
	var ah, q, bG, z, I, bH, ai, aj, ak, al, bI, am, r, bJ, A, J int32
	var bK, an, ao, ap, aq, bL, ar, s, bM, B, K, bN, as, at, au, av int32
	var bO, bP, bQ, bR, C, L, bS, aw, ax, ay, az, bT, bU, bV, bW int32
	var g, aA, bX, bY, aB, aC, aD, aE, h, aF, bZ, aG, b0, b1, b2, b3 int64
	var aH, aI, i, aJ, b4, D, b5, b6, b7, b8, b9, ca, cb, cc, aK, j int64
	var cd, ce, cf, cg, ch, aL, ci, cj, ck, cl, cm, cn, co, cp, aM, aN int64
	var cq, cr, cs, ct, aO, cu, cv, cw, cx, aP, aQ, k, aR, aS, cy, cz int64
	var cA, cB, cC, cD, aT, aU, l, aV, N, cE, cF, cG, cH, cI, cJ, aW int64
	var cK, cL, cM, cN, cO, aX, cP, cQ, cR, cS, cT, aY, cU, cV, cW, cX int64
	var cY, aZ, cZ, c0, c1, c2, a0, a1, a2, a3, c3, c4, c5, c6, a4, a5 int64
	var n, a6, c7, c8, a7, c9, da, db, dc, dd, de int64
	var a8, a9, df, dg, dh, ba, di, dj, t, dk, bb, bc, dl, dm, dn, do float64
	var dp, dq, dr, ds, dt, du, dv, dw, dx float64
	bd = m.G0
	b = bd - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(be-(b+1184)) < 131073 {
		goto c
	}
	Fn8678(m, b+1184)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aA+-1) {
		goto x
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 883208)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if aB != 0 {
		aD = aB
		goto y
	}
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	aD = aC
y:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + l1
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aE
	df = *(*float64)(unsafe.Add(a, uint32(f)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = df
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aF
	dg = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aG
	Fn9933(m, b+3248, b+776, b+760, b+744, b+728, b+712)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
	dh = *(*float64)(unsafe.Add(a, uint32(f)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dh
	ba = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ba
	aH = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aH
	aI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aI
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b4
	di = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	Fn8869(m, b+1104, b+696, b+680, b+664)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b7
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cc
	Fn9933(m, b+3248, b+648, b+632, b+616, b+600, b+584)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	dj = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dj
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aK
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cd
	o = b + 992
	u = b + 568
	bk = m.G0
	e = bk - 48
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if O == 6 {
		goto z
	}
	if O != 33 {
		goto A
	}
	ce = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cf
	Fn8721(m, e+32, e+16)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = ch
	Fn8779(m, o, e)
	a = m.M
f:
	m.G0 = e + 48
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aL+-1) {
		goto B
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if aA == 0 {
		goto e
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bg = Fn10003(m, b+792)
	a = m.M
	if bg == 0 {
		goto e
	}
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = *(*float64)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+base.I32_trunc_sat_f64_u(dk))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[6]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(bn)>>4) & 1)
	goto f
A:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto f
g:
	Fn9120(m, b+1136, 4)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	Fn10157(m, b+1120, b+536, 376, 6001584)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	Fn9306(m, b+3248, b+520, b+504)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = -2251799813685248
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	P = 0
	Fn9895(m, b+3248, b+488, b+472, b+456, P, b+984)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ct
	if base.I32_wrap_i64(j) == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = t
	if j == 7 {
		goto D
	}
	d = 0
E:
	if d == 0 {
		v = P
		goto F
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = bs
F:
	if v == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[16])))
	if int32(uint32(E)>>16) != v {
		goto i
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	bt = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	Q = c + bt
	R = E & 65535
	S = 3
	T = R << (uint(S) % 32)
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(Q+T+E&65528)+8)) = dl
	*(*uint8)(unsafe.Add(a, uint32(Q+R+T&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(S) {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	aP = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aQ
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	Fn9121(m, b+1168, b+408, b+392, b+376)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = t
	if d != 0 {
		goto G
	}
	w = 0
H:
	if w == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[17])))
	if int32(uint32(F)>>16) != w {
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	bx = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	U = c + bx
	V = F & 65535
	W = 3
	X = V << (uint(W) % 32)
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(U+X+F&65528)+8)) = dm
	*(*uint8)(unsafe.Add(a, uint32(U+V+X&524224))) = uint8(aS)
	if uint32(base.I32_wrap_i64(aS)) < uint32(W) {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cD
	aT = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aT
	aU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aU
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	Fn9121(m, b+3248, b+328, b+312, b+296)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = t
	if d != 0 {
		goto I
	}
	x = 0
J:
	if x == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[18])))
	if int32(uint32(G)>>16) != x {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	Y = c + bB
	Z = G & 65535
	aa = 3
	ab = Z << (uint(aa) % 32)
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(Y+ab+G&65528)+8)) = dn
	*(*uint8)(unsafe.Add(a, uint32(Y+Z+ab&524224))) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < uint32(aa) {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	ac = 0
	do = *(*float64)(unsafe.Add(a, uint32(l3)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cJ == 7 {
		goto K
	}
	p = ac
L:
	if p == 0 {
		y = ac
		goto M
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	y = bD
M:
	if y == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[19])))
	if int32(uint32(H)>>16) != y {
		goto o
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ad = c + bE
	ae = H & 65535
	af = 3
	ag = ae << (uint(af) % 32)
	dp = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(ad+ag+H&65528)+8)) = dp
	*(*uint8)(unsafe.Add(a, uint32(ad+ae+ag&524224))) = uint8(aW)
	if uint32(base.I32_wrap_i64(aW)) < uint32(af) {
		goto p
	}
	Fn10056(m, p)
	a = m.M
p:
	ah = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cO == 7 {
		goto N
	}
	q = ah
O:
	if q == 0 {
		z = ah
		goto P
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	z = bG
P:
	if z == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[20])))
	if int32(uint32(I)>>16) != z {
		goto q
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ai = c + bH
	aj = I & 65535
	ak = 3
	al = aj << (uint(ak) % 32)
	dr = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(ai+al+I&65528)+8)) = dr
	*(*uint8)(unsafe.Add(a, uint32(ai+aj+al&524224))) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < uint32(ak) {
		goto r
	}
	Fn10056(m, q)
	a = m.M
r:
	am = 0
	ds = *(*float64)(unsafe.Add(a, uint32(l3)))
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT == 7 {
		goto Q
	}
	r = am
R:
	if r == 0 {
		A = am
		goto S
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	A = bJ
S:
	if A == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[21])))
	if int32(uint32(J)>>16) != A {
		goto s
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	an = c + bK
	ao = J & 65535
	ap = 3
	aq = ao << (uint(ap) % 32)
	dt = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(an+aq+J&65528)+8)) = dt
	*(*uint8)(unsafe.Add(a, uint32(an+ao+aq&524224))) = uint8(aY)
	if uint32(base.I32_wrap_i64(aY)) < uint32(ap) {
		goto t
	}
	Fn10056(m, r)
	a = m.M
t:
	ar = 0
	du = *(*float64)(unsafe.Add(a, uint32(l3)))
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cY == 7 {
		goto T
	}
	s = ar
U:
	if s == 0 {
		B = ar
		goto V
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	B = bM
V:
	if B == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[22])))
	if int32(uint32(K)>>16) != B {
		goto u
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	as = c + bN
	at = K & 65535
	au = 3
	av = at << (uint(au) % 32)
	dv = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(as+av+K&65528)+8)) = dv
	*(*uint8)(unsafe.Add(a, uint32(as+at+av&524224))) = uint8(aZ)
	if uint32(base.I32_wrap_i64(aZ)) < uint32(au) {
		goto v
	}
	Fn10056(m, s)
	a = m.M
v:
	if base.I32_wrap_i64(aD) != 7 {
		goto W
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(dw) == 0 {
		goto X
	}
W:
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a1
	a2 = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	c3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	Fn9121(m, b+3248, b+120, b+104, b+88)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c6
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = t
	if d != 0 {
		goto Z
	}
	C = 0
aa:
	if C == 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[23])))
	if int32(uint32(L)>>16) != C {
		goto w
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	bS = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aw = c + bS
	ax = L & 65535
	ay = 3
	az = ax << (uint(ay) % 32)
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(aw+az+L&65528)+8)) = dx
	*(*uint8)(unsafe.Add(a, uint32(aw+ax+az&524224))) = uint8(a7)
	if uint32(base.I32_wrap_i64(a7)) < uint32(ay) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = de
	m.G0 = b + 3264
	return
B:
	if aL == 0 {
		goto h
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cj
	bo = Fn10003(m, b+552)
	a = m.M
	if bo == 0 {
		goto h
	}
	goto g
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	d = base.I32_trunc_sat_f64_u(t)
	goto E
i:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cx
	Fn9166(m, b+3248, b+440, 262976, b+424, 6001656, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto j
G:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = bw
	goto H
k:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	Fn9166(m, b+3248, b+360, 696736, b+344, 6001728, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto l
I:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = bA
	goto J
m:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	Fn9166(m, b+3248, b+280, 883184, b+264, 6001800, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto n
K:
	p = base.I32_trunc_sat_f64_u(do)
	goto L
o:
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	Fn9166(m, b+3248, b+248, 316048, b+232, 6001872, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto p
N:
	q = base.I32_trunc_sat_f64_u(dq)
	goto O
q:
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	Fn9166(m, b+3248, b+216, 699728, b+200, 6001944, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto r
Q:
	r = base.I32_trunc_sat_f64_u(ds)
	goto R
s:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	Fn9166(m, b+3248, b+184, 694648, b+168, 6002016, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto t
T:
	s = base.I32_trunc_sat_f64_u(du)
	goto U
u:
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	Fn9166(m, b+3248, b+152, 694672, b+136, 6002088, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto v
X:
	a4 = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a5
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9121(m, b+3248, b+72, b+56, b+40)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c8
	goto Y
Z:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	C = bR
	goto aa
w:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	Fn9166(m, b+3248, b+24, 433832, b+8, 6002160, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, an, ao, d, e, x, ap, aq, ar, y, s int32
	var as, at, z, au, av, aw, ax, ay, A, az, B, aA, g, aB, k, aC int32
	var C, aD, aE, t, aF, aG, aH, D, h, aI, E, aJ, aK, aL, aM, aN int32
	var F, i, aO, G, aP, aQ, aR, aS, H, aT, aU, u, I, f, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, a3, l, n, K, L, a4, a5, a6, a7 int32
	var c, a8, a9, N, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, v, O, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, P, bH, bI, bJ, bK, bL, bM, bN, j int64
	var Q, bO, bP, R, o, bQ, bR, bS, bT, S, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, T, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, U int64
	var ce, cf, cg, V, W, p, ch, ci, cj, ck, cl, cm, X, cn, co, Y int64
	var cp, cq, Z, aa, cr, cs, ct, q, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, ab, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, ac int64
	var r, cV, w, ad, cW, ae, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 float64
	var c7, c8, af, c9, da, ag, ah, db float64
	ai = m.G0
	b = ai - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+1312)) < 131073 {
		goto e
	}
	Fn8678(m, b+1312)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	Fn10157(m, b+1280, b+880, 3152, 5539488)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = N
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ba
	switch base.I32_wrap_i64(N) + -11 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bk
	Fn10157(m, b+3360, b+832, 293344, 5539560)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bm
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = r
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	cV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cV
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = base.I64_extend_i32_u(x)
	switch x + -11 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	Fn10157(m, b+3360, b+784, 293344, 5539632)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	w = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	v = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = w
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	O = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if O != 1 {
		goto r
	}
	if v != 1 {
		goto c
	}
	if base.F64_ne(ad, w) != 0 {
		goto c
	}
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 3376
	return
a:
	return
n:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bg
	Fn8796(m, b+3360, b+864)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bi
	goto f
o:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	Fn8760(m, b+3360, b+848)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = be
	goto f
p:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bq
	Fn8796(m, b+3360, b+816)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
q:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	Fn8760(m, b+3360, b+800)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto g
h:
	Fn10017(m, 42, 97192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = r
	cW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cW
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = base.I64_extend_i32_u(z)
	switch z + -11 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bG
	Fn10157(m, b+3360, b+672, 293344, 5539704)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	ae = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	P = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ae
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if bH != 1 {
		goto j
	}
	if P != 1 {
		goto j
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	A = base.F64_gt(cX, ae)
u:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	Fn10157(m, b+3360, b+624, 710344, 5539776)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Q
	if j == 0 {
		goto h
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	B = base.I32_trunc_sat_f64_u(cY)
	if j != 7 {
		goto v
	}
	if B == 0 {
		goto h
	}
v:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	g = d + aA
	cZ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = r
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bO
	c0 = *(*float64)(unsafe.Add(a, uint32(g)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = c0
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bP
	c1 = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = R
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	Fn9870(m, b+3360, b+608, b+592, b+576)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	Fn9120(m, b+1184, 2)
	a = m.M
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	k = d + base.I32_trunc_sat_f64_u(c3)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bT)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = c2
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aC)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if C != 0 {
		goto w
	}
	aD = Fn10115(m, 749576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aD)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	Fn9394(m, b+3360, b+560, 2493600, b+544)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	c4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(t)
	if A == 0 {
		goto y
	}
	switch t + -11 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	Fn10157(m, b+3360, b+416, 293344, 5539848)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
k:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	D = 2
	Fn9120(m, b+1120, D)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	h = d + base.I32_trunc_sat_f64_u(c6)
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(b3)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = c5
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694671040058490880
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if E != 0 {
		goto B
	}
	aJ = Fn10115(m, 749600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aJ)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	Fn9394(m, b+3360, b+400, 2493672, b+384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = W
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = p
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	Fn9876(m, b+1152, b+368, b+352, b+336, b+320)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cm
	Fn10157(m, b+1136, b+304, 3152, 5539992)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	af = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(H) & 255
	c9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c9
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	co = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	da = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	Fn10157(m, b+1088, b+288, 721672, 5540064)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(Y+-1) {
		goto C
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ah = float64(0)
	u = base.F64_gt(ag, ah) | base.F64_lt(ag, ah) ^ 1
l:
	I = 5
	Fn9120(m, b+1072, I)
	a = m.M
	db = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	f = d + base.I32_trunc_sat_f64_u(db)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(H)
	aV = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aV)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(co)
	aW = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aW)
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = da
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = af
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(u)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if J != 0 {
		goto D
	}
	aX = Fn10115(m, 749664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aX)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	Fn9394(m, b+3360, b+256, 2493816, b+240)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
E:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = q
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cz
	Fn9876(m, b+1056, b+224, b+208, b+192, b+176)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if base.I32_wrap_i64(j) != 72 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+B)+12))
	if a0 == 0 {
		goto G
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	Fn10157(m, b+1040, b+96, 111680, 5540136)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	Fn9870(m, b+3360, b+80, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
r:
	y = base.I32_wrap_i64(v)
	s = base.I32_wrap_i64(O)
	if s&-129 != 67 {
		goto H
	}
	if y&-129 == 67 {
		goto I
	}
H:
	if s != y {
		goto c
	}
	if s != 4 {
		goto J
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	as = Fn10146(m, b+768, b+752)
	a = m.M
	if as != 0 {
		goto c
	}
	goto b
I:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bA
	at = Fn10130(m, b+736, b+720)
	a = m.M
	if at != 0 {
		goto b
	}
	goto c
J:
	if base.I32_trunc_sat_f64_u(ad) != base.I32_trunc_sat_f64_u(w) {
		goto c
	}
	goto b
s:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	Fn8796(m, b+3360, b+704)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
t:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	Fn8760(m, b+3360, b+688)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto i
j:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	ax = Fn10149(m, b+656, b+640)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = base.B2i32(ax == 1)
	goto u
w:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(C)
	goto x
y:
	switch t + -11 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	Fn10157(m, b+3360, b+496, 293344, 5539920)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
m:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	F = 2
	Fn9120(m, b+1120, F)
	a = m.M
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	i = d + base.I32_trunc_sat_f64_u(c8)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cd)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = c7
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694672758045409280
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if G != 0 {
		goto M
	}
	aP = Fn10115(m, 749632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aP)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cg
	Fn9394(m, b+3360, b+480, 2493744, b+464)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
z:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
	Fn8796(m, b+3360, b+448)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
A:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	Fn8760(m, b+3360, b+432)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
B:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto d
K:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	Fn8796(m, b+3360, b+528)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto m
L:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	Fn8760(m, b+3360, b+512)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto m
M:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(G)
	goto d
C:
	if base.B2i32(Y == 0) != 0 {
		u = 1
		goto l
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cq
	aU = Fn10003(m, b+272)
	a = m.M
	u = base.B2i32(aU == 0)
	goto l
D:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(J)
	goto E
F:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
	Fn10157(m, b+1024, b+160, 111680, 6296712)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	Fn9870(m, b+3360, b+144, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
G:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	l = Fn10049(m, a3, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	K = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + K
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	Fn10109(m, l, L, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	Fn9301(m, b+3360, b+K, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var a0, b, a1, a2, R, S, a3, T, U, a4, V, W, a5, X, Y, w int32
	var d, a6, Z, a7, a8, e, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk int32
	var f, aa, ab, x, ac, ad, y, ae, af, q, ag, bl, bm, bn, bo, z int64
	var bp, bq, ah, br, bs, bt, bu, bv, ai, bw, aj, ak, bx, A, by, r int64
	var al, am, an, bz, B, g, ao, ap, aq, bA, C, ar, as, at, bB, D int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, E, bL, s, au, av, aw, bM int64
	var F, ax, ay, az, bN, G, aA, aB, aC, bO, H, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, I, bY, t, aD, aE, aF, bZ, J, aG, aH, aI, b0 int64
	var K, aJ, aK, aL, b1, L, b2, b3, b4, b5, b6, b7, b8, b9, ca, N int64
	var cb, u, aM, aN, aO, cc, O, aP, aQ, aR, cd, P, aS, aT, aU, ce int64
	var Q, cf, cg, ch, ci, cj, ck, cl, cm, cn, aV, aW, v, aX, aY, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, aZ, h, i, cB, cC, cD, cE, cF, j, c, cG, k, l, cH, n float64
	var o, cI, p, cJ float64
	a0 = m.G0
	b = a0 - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a1-(b+880)) < 131073 {
		goto n
	}
	Fn8678(m, b+880)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(aa) != 0 {
		x = aa
		goto A
	}
	ab = 72
	R = 0
	S = Fn10106(m, R, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(S)
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S+a3))) = R
	x = ab
A:
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(ac) != 0 {
		y = ac
		goto B
	}
	ad = 72
	T = 0
	U = Fn10106(m, T, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ad
	*(*float64)(unsafe.Add(a, uint32(l6))) = base.F64_convert_i32_u(U)
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U+a4))) = T
	y = ad
B:
	ae = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(ae) != 0 {
		q = ae
		goto C
	}
	af = 72
	V = 0
	W = Fn10106(m, V, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(l7))) = base.F64_convert_i32_u(W)
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W+a5))) = V
	q = af
C:
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if ag == 0 {
		goto D
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l8)))
	X = base.I32_wrap_i64(ag)
	aZ = cA
E:
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bo
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	Y = 6
	Fn9120(m, b+816, Y)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = w + base.I32_trunc_sat_f64_u(cB)
	cC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cC
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681822765651591168
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(z)
	bp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bp)
	cD = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cD
	bq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Y)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	if Z != 0 {
		goto F
	}
	a7 = Fn10115(m, 186896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(a7)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	Fn9394(m, b+768, b+432, 2173416, b+416)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
G:
	e = w + l1
	cE = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cE
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	Fn10157(m, b+832, b+400, 103120, 2798016)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ak
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	cF = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	Fn10157(m, b+768, b+384, 130624, 2798088)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = by
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	j = *(*float64)(unsafe.Add(a, uint32(b)+832))
	al = A + -1
	if 3 < uint64(al) {
		goto b
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto H
	}
	am = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(am) {
		goto I
	}
	an = am
J:
	B = an
o:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	c = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	ao = g + -1
	if 3 < uint64(ao) {
		goto c
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto K
	}
	ap = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ap) {
		goto L
	}
	aq = ap
M:
	C = aq
p:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -536561674224064
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = C
	ar = z + -1
	if 3 < uint64(ar) {
		goto d
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto N
	}
	as = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(as) {
		goto O
	}
	at = as
P:
	D = at
q:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = D
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	Fn9895(m, b+768, b+368, b+352, b+336, 5, b+696)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bI
	cG = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cG
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bK
	Fn10157(m, b+768, b+320, 159568, 2798160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bL
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+832))
	au = E + -1
	if 3 < uint64(au) {
		goto e
	}
	switch base.I32_wrap_i64(au) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	av = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(av) {
		goto R
	}
	aw = av
S:
	F = aw
r:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	ax = g + -1
	if 3 < uint64(ax) {
		goto f
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto T
	}
	ay = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ay) {
		goto U
	}
	az = ay
V:
	G = az
s:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = -536561674195120
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	aA = x + -1
	if 3 < uint64(aA) {
		goto g
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto W
	}
	aB = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aB) {
		goto X
	}
	aC = aB
Y:
	H = aC
t:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	bP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	Fn9895(m, b+768, b+304, b+288, b+272, 5, b+624)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bV
	cH = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cH
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	Fn10157(m, b+768, b+256, 159584, 2798232)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bY
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	n = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aD = I + -1
	if 3 < uint64(aD) {
		goto h
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Z
	}
	aE = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aE) {
		goto aa
	}
	aF = aE
ab:
	J = aF
u:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	aG = g + -1
	if 3 < uint64(aG) {
		goto i
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ac
	}
	aH = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aH) {
		goto ad
	}
	aI = aH
ae:
	K = aI
v:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674195104
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	o = *(*float64)(unsafe.Add(a, uint32(l6)))
	aJ = y + -1
	if 3 < uint64(aJ) {
		goto j
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto af
	}
	aK = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aK) {
		goto ag
	}
	aL = aK
ah:
	L = aL
w:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = L
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	Fn9895(m, b+768, b+240, b+224, b+208, 5, b+552)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b8
	cI = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cI
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ca
	Fn10157(m, b+768, b+192, 159608, 2798304)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cb
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aM = N + -1
	if 3 < uint64(aM) {
		goto k
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ai
	}
	aN = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aN) {
		goto aj
	}
	aO = aN
ak:
	O = aO
x:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	aP = g + -1
	if 3 < uint64(aP) {
		goto l
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto al
	}
	aQ = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aQ) {
		goto am
	}
	aR = aQ
an:
	P = aR
y:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674195080
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	aS = q + -1
	if 3 < uint64(aS) {
		goto m
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ao
	}
	aT = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aT) {
		goto ap
	}
	aU = aT
aq:
	Q = aU
z:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	Fn9895(m, b+768, b+176, b+160, b+144, 5, b+480)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cl
	cJ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cJ
	cm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	Fn10157(m, b+768, b+128, 159704, 2798376)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aW
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	aY = 4684727400494268416
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	cs = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	Fn9924(m, b+768, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bk == 0 {
		goto ar
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	Fn10004(m, l0, b+16, b)
	a = m.M
as:
	m.G0 = b + 2928
	return
a:
	return
D:
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	X = 2
	aZ = float64(0)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(Z)
	goto G
b:
	B = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
H:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
at:
	bz = Fn9997(m, j)
	a = m.M
	B = bz
	goto o
I:
	an = 9221120237041090560
	goto J
c:
	C = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
K:
	if base.F64_ge(c, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
au:
	bA = Fn9997(m, c)
	a = m.M
	C = bA
	goto p
L:
	aq = 9221120237041090560
	goto M
d:
	D = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto q
N:
	if base.F64_ge(i, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
av:
	bB = Fn9997(m, i)
	a = m.M
	D = bB
	goto q
O:
	at = 9221120237041090560
	goto P
e:
	F = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto r
Q:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
aw:
	bM = Fn9997(m, k)
	a = m.M
	F = bM
	goto r
R:
	aw = 9221120237041090560
	goto S
f:
	G = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
T:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ax:
	bN = Fn9997(m, c)
	a = m.M
	G = bN
	goto s
U:
	az = 9221120237041090560
	goto V
g:
	H = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto t
W:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ay:
	bO = Fn9997(m, l)
	a = m.M
	H = bO
	goto t
X:
	aC = 9221120237041090560
	goto Y
h:
	J = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto u
Z:
	if base.F64_ge(n, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
az:
	bZ = Fn9997(m, n)
	a = m.M
	J = bZ
	goto u
aa:
	aF = 9221120237041090560
	goto ab
i:
	K = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ac:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aA:
	b0 = Fn9997(m, c)
	a = m.M
	K = b0
	goto v
ad:
	aI = 9221120237041090560
	goto ae
j:
	L = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
af:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
aB:
	b1 = Fn9997(m, o)
	a = m.M
	L = b1
	goto w
ag:
	aL = 9221120237041090560
	goto ah
k:
	O = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ai:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aC:
	cc = Fn9997(m, p)
	a = m.M
	O = cc
	goto x
aj:
	aO = 9221120237041090560
	goto ak
l:
	P = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
al:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aD:
	cd = Fn9997(m, c)
	a = m.M
	P = cd
	goto y
am:
	aR = 9221120237041090560
	goto an
m:
	Q = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
ao:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto m
	}
aE:
	ce = Fn9997(m, h)
	a = m.M
	Q = ce
	goto z
ap:
	aU = 9221120237041090560
	goto aq
ar:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto as
}
func Fn3700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, i, n, c, o, p, q, ae, af, r, j, ag, s int32
	var ah, ai, t, k, aj, u, ak, al, v, l, am, w, an, ao, x, f int32
	var y, ap, aq, h, z, e, A, B, ar, as, at, au, av, aw, C, d int32
	var D, E, ax, ay, az, aA int32
	var g, aB, aC, F, aD, aE, aF, aG, G, aH, aI, aJ, aK, H, aL, aM int64
	var aN, aO, I, aP, aQ, aR, aS, J, aT, aU, aV, K, aW, aX, L, aY int64
	var aZ, a0, N, a1, a2, O, P, a3, a4, a5, Q int64
	var a6, a7, a8, a9, R, ba, S, T, U, V, W, bb, bc, bd, be, bf float64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv float64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL float64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, X, bX, Y, bY, bZ float64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf float64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv float64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL float64
	var cM, cN, cO, cP, cQ, cR, Z, cS, aa float64
	ab = m.G0
	b = ab - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	i = Fn10114(m, l1, 4)
	a = m.M
	n = 2
	Fn9120(m, b+336, n)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(a6))+24)) = 4694906679144218624
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(a7))+16)) = uint8(o)
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(a8))+32)) = 4694906816583172096
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(a9))+17)) = uint8(o)
	R = *(*float64)(unsafe.Add(a, uint32(b)+416))
	p = c + base.I32_trunc_sat_f64_u(R)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(n)
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if q != 0 {
		goto c
	}
	ae = Fn10115(m, 775296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ae)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	Fn9394(m, b+336, b+208, 2512464, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+416))
	S = ba
d:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	r = 2
	Fn9120(m, b+400, r)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+400))
	j = c + base.I32_trunc_sat_f64_u(T)
	ag = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694906816583172096
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694832187231436800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if s != 0 {
		goto e
	}
	ah = Fn10115(m, 775328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(ah)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn9394(m, b+336, b+176, 2512536, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	t = 2
	Fn9120(m, b+384, t)
	a = m.M
	U = *(*float64)(unsafe.Add(a, uint32(b)+384))
	k = c + base.I32_trunc_sat_f64_u(U)
	aj = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694906816583172096
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694907503777939456
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if u != 0 {
		goto g
	}
	ak = Fn10115(m, 775376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ak)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	Fn9394(m, b+336, b+144, 2512608, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	v = 2
	Fn9120(m, b+368, v)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+368))
	l = c + base.I32_trunc_sat_f64_u(V)
	am = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694906816583172096
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694907503777939456
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if w != 0 {
		goto i
	}
	an = Fn10115(m, 775408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(an)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	Fn9394(m, b+336, b+112, 2512680, b+96)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	x = 4
	Fn9120(m, b+352, x)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(b)+352))
	f = c + base.I32_trunc_sat_f64_u(W)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = T
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = S
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = V
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if y != 0 {
		goto k
	}
	ap = Fn10115(m, 775440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ap)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	Fn9394(m, b+336, b+80, 2512752, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
l:
	h = c + i
	K = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = W
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto m
	}
	Fn10056(m, i)
	a = m.M
m:
	z = 24
	Fn9120(m, b+336, z)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	bb = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bb))+24)) = 4694908603289567232
	bc = *(*float64)(unsafe.Add(a, uint32(b)+416))
	e = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bc))+16)) = uint8(e)
	bd = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bd))+32)) = 4694908740728520704
	be = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(be))+17)) = uint8(e)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bf))+40)) = 4694908878167474176
	bg = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bg))+18)) = uint8(e)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bh))+48)) = 4694909015606427648
	bi = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bi))+19)) = uint8(e)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bj))+56)) = 4694909153045381120
	bk = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bk))+20)) = uint8(e)
	bl = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bl))+64)) = 4694909290484334592
	bm = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bm))+21)) = uint8(e)
	bn = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bn))+72)) = 4694909427923288064
	bo = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bo))+22)) = uint8(e)
	bp = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bp))+80)) = 4694909565362241536
	bq = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bq))+23)) = uint8(e)
	br = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(br))+96)) = 4694909702801195008
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bs))+88)) = uint8(e)
	bt = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bt))+104)) = 4694909908959625216
	bu = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bu))+89)) = uint8(e)
	bv = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bv))+112)) = 4694910046398578688
	bw = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bw))+90)) = uint8(e)
	bx = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bx))+120)) = 4694910183837532160
	by = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(by))+91)) = uint8(e)
	bz = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bz))+128)) = 4694910252557008896
	bA = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bA))+92)) = uint8(e)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bB))+136)) = 4694910389995962368
	bC = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bC))+93)) = uint8(e)
	bD = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bD))+144)) = 4694910458715439104
	bE = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bE))+94)) = uint8(e)
	bF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bF))+152)) = 4694910596154392576
	bG = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bG))+95)) = uint8(e)
	bH = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bH))+168)) = 4694910733593346048
	bI = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bI))+160)) = uint8(e)
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bJ))+176)) = 4694910871032299520
	bK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bK))+161)) = uint8(e)
	bL = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bL))+184)) = 4685220531459325952
	bM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bM))+162)) = uint8(e)
	bN = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bN))+192)) = 4694911008471252992
	bO = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bO))+163)) = uint8(e)
	bP = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bP))+200)) = 4694911145910206464
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bQ))+164)) = uint8(e)
	bR = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bR))+208)) = 4694911283349159936
	bS = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bS))+165)) = uint8(e)
	bT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bT))+216)) = 4694911420788113408
	bU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bU))+166)) = uint8(e)
	bV = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bV))+224)) = 4694911558227066880
	bW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bW))+167)) = uint8(e)
	X = *(*float64)(unsafe.Add(a, uint32(b)+416))
	A = c + base.I32_trunc_sat_f64_u(X)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(z)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if B != 0 {
		goto n
	}
	ar = Fn10115(m, 775848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ar)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn9394(m, b+336, b+48, 2512824, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Y = bX
o:
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = Y
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto p
	}
	Fn10056(m, i)
	a = m.M
p:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	av = Fn10113(m, au+6520, at)
	a = m.M
	aw = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(av)
	Fn10056(m, i)
	a = m.M
	C = 28
	Fn9120(m, b+336, C)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	bY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	O = 4694833561620971520
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bY))+24)) = O
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bZ))+16)) = uint8(d)
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b0))+32)) = 4694913482372415488
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b1))+17)) = uint8(d)
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b2))+40)) = 4694703544370987008
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b3))+18)) = uint8(d)
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b4))+48)) = 4694453680353574912
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b5))+19)) = uint8(d)
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b6))+56)) = 4694781815854989312
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b7))+20)) = uint8(d)
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b8))+64)) = 4694781884574466048
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b9))+21)) = uint8(d)
	ca = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ca))+72)) = 4694782022013419520
	cb = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cb))+22)) = uint8(d)
	cc = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cc))+80)) = 4694477800889909248
	cd = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cd))+23)) = uint8(d)
	ce = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ce))+96)) = 4694782159452372992
	cf = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cf))+88)) = uint8(d)
	cg = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cg))+104)) = 4694450656696598528
	ch = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ch))+89)) = uint8(d)
	ci = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ci))+112)) = 4694451137732935680
	cj = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cj))+90)) = uint8(d)
	ck = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ck))+120)) = 4694782228171849728
	cl = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cl))+91)) = uint8(d)
	cm = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cm))+128)) = 4694782296891326464
	cn = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cn))+92)) = uint8(d)
	co = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(co))+136)) = 4694782365610803200
	cp = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cp))+93)) = uint8(d)
	cq = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cq))+144)) = 4694913825969799168
	cr = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cr))+94)) = uint8(d)
	cs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cs))+152)) = 4694914032128229376
	ct = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ct))+95)) = uint8(d)
	cu = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cu))+168)) = 4694834248815738880
	cv = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cv))+160)) = uint8(d)
	cw = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cw))+176)) = 4694914169567182848
	cx = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cx))+161)) = uint8(d)
	cy = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cy))+184)) = 4694914307006136320
	cz = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cz))+162)) = uint8(d)
	cA = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cA))+192)) = 4694914513164566528
	cB = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cB))+163)) = uint8(d)
	cC = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cC))+200)) = 4694914719322996736
	cD = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cD))+164)) = uint8(d)
	cE = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cE))+208)) = 4694914856761950208
	cF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cF))+165)) = uint8(d)
	cG = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cG))+216)) = 4694835073449459712
	cH = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cH))+166)) = uint8(d)
	cI = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cI))+224)) = 4694914994200903680
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cJ))+167)) = uint8(d)
	cK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cK))+240)) = 4694835691924750336
	cL = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cL))+232)) = uint8(d)
	cM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cM))+248)) = 4694835829363703808
	cN = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cN))+233)) = uint8(d)
	cO = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cO))+256)) = 4694548032195133440
	cP = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cP))+234)) = uint8(d)
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cQ))+264)) = O
	cR = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cR))+235)) = uint8(d)
	Z = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = c + base.I32_trunc_sat_f64_u(Z)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(C)
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if E != 0 {
		goto q
	}
	ax = Fn10115(m, 776264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ax)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn9394(m, b+336, b+16, 2512896, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+416))
	aa = cS
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(h)+64)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = aa
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto s
	}
	Fn10056(m, i)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = Fn10113(m, az+6521, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aA)
	m.G0 = b + 2480
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(q)
	S = R
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(s)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(w)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(B)
	Y = X
	goto o
q:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(E)
	aa = Z
	goto r
}
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var an, b, ao, ap, aq, ar, as, A, B, C, at, au, av, aw, ax, ay int32
	var az, aA, e, k, aB, aC, aD, aE, aF, aG, p, aH, aI, D, g, aJ int32
	var aK, E, aL, aM, F, f, aN, aO, G, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, H, h, aY, I, aZ, a0, a1, q, a2, a3, a4, a5, J, d int32
	var a6, K, a7, a8, a9, ba int32
	var c, bb, bc, bd, be, l, L, N, bf, bg, bh, bi, O, P, bj, bk int64
	var Q, bl, bm, i, bn, bo, bp, bq, br, bs, bt, R, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, S, T, U int64
	var bL, bM, bN, bO, bP, n, r, V, bQ, bR, bS, bT, bU, W, X, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, Y, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var j, cr, cs, o, ct, cu, cv, cw, Z, cx, cy, cz, cA, cB, cC, cD int64
	var cE, s, aa, ab, cF, cG, ac, ad, ae, af, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, ag, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4 int64
	var t, ah, ai, aj, ak, c5, c6, c7, c8, u, v, c9, da, al, am, w float64
	var db, x, dc, y, dd, de, df, z, dg, dh float64
	_ = ay
	an = m.G0
	b = an - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+1296)) < 131073 {
		goto c
	}
	Fn8678(m, b+1296)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bc
	Fn10157(m, b+1280, b+864, 214592, 4575120)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = be
	Fn10157(m, b+1264, b+848, 128032, 4575192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if l == 0 {
		goto d
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if l != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto d
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	ai = t
	C = base.I32_wrap_i64(l)
j:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = L
	N = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = N
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	Fn9900(m, b+1232, b+832, b+816)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bi
	Fn10157(m, b+3360, b+800, 105288, 4575264)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	Fn9881(m, b+1040, b+784, b+768)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(Q+-1) {
		goto k
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l2)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = e + l2
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1120)))
	c6 = *(*float64)(unsafe.Add(a, uint32(k)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bu
	Fn10157(m, b+3360, b+656, 487464, 4575336)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bv
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = c7
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bx
	Fn10157(m, b+1184, b+640, 105264, 4575408)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	Fn9881(m, b+1168, b+624, b+608)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	Fn10157(m, b+1152, b+592, 214592, 4575480)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	Fn10157(m, b+1136, b+576, 97528, 4575552)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if bG&4294967167 != 67 {
		goto l
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bI
m:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4693434433074626560
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4681425292198150144
	Fn10143(m, b+3360, 3, b+960)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	p = Fn10106(m, 0, 2)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
	Fn10157(m, b+1104, b+544, 214592, 4575624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bP
	Fn10157(m, b+3360, b+528, 128032, 4575696)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if n == 0 {
		goto n
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if n != 7 {
		r = n
		v = u
		goto g
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		r = n
		v = u
		goto g
	}
n:
	r = 7
	v = float64(0)
g:
	D = 3
	Fn9120(m, b+1088, D)
	a = m.M
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	g = e + base.I32_trunc_sat_f64_u(c9)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(r)
	aJ = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aJ)
	aK = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if E != 0 {
		goto o
	}
	aL = Fn10115(m, 603936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aL)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	Fn9394(m, b+3360, b+512, 2359032, b+496)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
p:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	Fn10112(m, p, 0, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+p))) = 1
	F = 4
	Fn9120(m, b+1072, F)
	a = m.M
	da = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	f = e + base.I32_trunc_sat_f64_u(da)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bL)
	aN = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aN)
	aO = 1864
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(aO)
	W = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = W
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = c8
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = W
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	if G != 0 {
		goto q
	}
	aP = Fn10115(m, 603976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aP)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bX
	Fn9394(m, b+3360, b+464, 2359104, b+448)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
r:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	Fn9876(m, b+3360, b+432, b+416, b+400, b+384)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b7
	Fn10157(m, b+3344, b+368, 594864, 4551432)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ca
	Fn9870(m, b+3360, b+352, b+336, b+320)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if 1 < uint64(Y+-1) {
		goto s
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto b
	}
t:
	w = float64(595872)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = w
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	Fn6925(m, b+3360, l2, b+288, b+272)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	db = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	cn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	Fn10157(m, b+1200, b+256, 214592, 4575768)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	Fn10157(m, b+3360, b+240, 128032, 4575840)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cr
	if j == 0 {
		goto v
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if j != 7 {
		o = j
		y = x
		goto h
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		o = j
		y = x
		goto h
	}
v:
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))))
	dc = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	o = cs
	y = dc
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = o
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ct
	H = 3
	Fn9120(m, b+3360, H)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cv
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	h = e + base.I32_trunc_sat_f64_u(dd)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = db
	aY = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = w
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cm)
	de = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = de
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cw)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if I != 0 {
		goto w
	}
	aZ = Fn10115(m, 604024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aZ)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	Fn9394(m, b+3360, b+224, 2359176, b+208)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
x:
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	Fn6919(m, b+3360, l2, b+192, b+176)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	df = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	s = cE
	q = e
	z = df
y:
	aa = 4682411554128265216
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	cF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn9900(m, b+3360, b+160, b+144)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn10157(m, b+3360, b+128, 214592, 4575912)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn10157(m, b+1248, b+112, 368, 4575984)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = z
	cH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	Fn4000(m, b+3360, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cM
	J = 4
	Fn9120(m, b+3360, J)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cO
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	d = q + base.I32_trunc_sat_f64_u(dg)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = z
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693390796206899200
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(s)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dh
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ai
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	if K != 0 {
		goto z
	}
	a7 = Fn10115(m, 604064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(a7)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	Fn9394(m, b+3360, b+80, 2359248, b+64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
A:
	cT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn6919(m, b+3360, l2, b+48, b+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cY
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba == 0 {
		goto B
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	Fn10004(m, l0, b+16, b)
	a = m.M
C:
	m.G0 = b + 3376
	return
a:
	return
d:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	A = as + l2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[41]))))
	ah = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = base.I64_extend_i32_u(B) & 255
	ai = ah
	C = B
	goto j
e:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	ay = Fn10113(m, ax+7511, l2)
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	Fn4002(m, b+3360, b+736, l2, b+720, b+704, b+688, b+672)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	s = bt
	q = aA
	z = c5
	goto y
k:
	if Q == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bm
	aw = Fn10003(m, b+752)
	a = m.M
	if aw == 0 {
		goto f
	}
	goto e
l:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bK
	Fn9072(m, b+3360, b+560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto m
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(E)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(G)
	goto r
b:
	w = float64(594400)
	goto u
s:
	if Y == 0 {
		goto b
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	aU = Fn10003(m, b+304)
	a = m.M
	if aU != 0 {
		goto t
	}
	goto b
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(I)
	goto x
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(K)
	goto A
B:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
	goto C
}
func Fn5280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aP, a, aQ, aR, aS, aT, f, e, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, K, y, d, L, bd int32
	var be, N, bf, bg, z, bh, bi, bj, O, bk, j, bl, bm, P, n, Q int32
	var k, R, A, bn, bo, S, bp, bq, br, bs, bt, T, U, bu int32
	var c, V, bv, bw, bx, by, bz, W, bA, o, bB, bC, bD, bE, X, bF int64
	var bG, bH, bI, Y, Z, p, bJ, bK, aa, bL, bM, ab, q, bN, bO, bP int64
	var ac, bQ, bR, bS, bT, B, bU, bV, bW, ad, ae, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, r, b7, af, ag, b8, b9, ca, cb, ah, s, cc int64
	var cd, ce, ai, cf, cg, ch, ci, aj, ak, cj, al, ck, cl, cm, cn, co int64
	var am, g, cp, C, an, cq, cr, D, cs, ct, E, h, ao, ap, cu, cv int64
	var l, t, aq, cw, cx, cy, cz, i, cA, F, ar, cB, cC, G, cD, cE int64
	var as, at, cF, cG, cH, cI, u, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, au int64
	var cT, cU, cV, av, aw, cW, cX, ax, ay, az, cY, aA, aB, aC, aD, aE float64
	var v, aF, cZ, aG, aH, c0, c1, aI, c2, aJ, c3, H, I, c4, aK, aL float64
	var w, c5, c6, c7, aM, c8, J, aN, x, aO, c9 float64
	aP = m.G0
	a = aP - 3328
	m.G0 = a
	if 33030144 <= uint32(a+1280) {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aQ-(a+1280)) < 131073 {
		goto m
	}
	Fn8678(m, a+1280)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	V = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if V == c {
		goto n
	}
	if V != 7 {
		goto r
	}
	cT = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto n
	}
r:
	bv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bw
	Fn10157(m, a+992, a+784, 214592, 3707088)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bx
	cU = *(*float64)(unsafe.Add(b, uint32(a)+992))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = cU
	by = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bz
	Fn10157(m, a+1232, a+768, 268120, 3707160)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	e = f + l1
	W = int64(*(*uint8)(unsafe.Add(b, uint32(e)+48)))
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	cV = *(*float64)(unsafe.Add(b, uint32(e)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = cV
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = o
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bA
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = W
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bE
	Fn9870(m, a+976, a+752, a+736, a+720)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if 1 < uint64(X+-1) {
		goto s
	}
	av = *(*float64)(unsafe.Add(b, uint32(a)+976))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto e
	}
b:
	au = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(b, uint32(l0))) = au
	m.G0 = a + 3328
	return
a:
	return
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = az
	ah = int64(*(*uint8)(unsafe.Add(b, uint32(e)+240)))
	cZ = *(*float64)(unsafe.Add(b, uint32(e)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = cZ
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ce
	Fn9870(m, a+880, a+368, a+352, a+336)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if 1 < uint64(ai+-1) {
		goto t
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+880))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto b
	}
u:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ci
	Fn10157(m, a+1152, a+304, 143416, 3707592)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ak
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cj
	al = ak & 4294967295
	if al == 72 {
		goto v
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cl
	Fn9115(m, a+1120, a+288)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cn
	Fn10116(m, a+272)
	b = m.M
v:
	c0 = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	K = base.I32_trunc_sat_f64_u(c0)
	y = f + K
	co = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	aI = c1
	d = 0
	am = co
o:
	if al != 72 {
		goto w
	}
	L = *(*int32)(unsafe.Add(b, uint32(y)))
	if L <= d {
		goto g
	}
	if uint32(L) <= uint32(d) {
		goto c
	}
	bd = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(bd) <= uint32(d) {
		goto c
	}
	be = *(*int32)(unsafe.Add(b, uint32(y)+4))
	g = *(*int64)(unsafe.Add(b, uint32(f+be+d<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	D = 1
	H = base.F64_reinterpret_i64(g)
p:
	l = D
	w = H
	j = d + 1
h:
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = w
	c5 = *(*float64)(unsafe.Add(b, uint32(e)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = l
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = t
	aq = int64(*(*uint8)(unsafe.Add(b, uint32(e)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aq
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cx
	Fn9870(m, a+1072, a+192, a+176, a+160)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cz
	Fn9551(m, a+992, a+144)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(b, uint32(a)+992))
	P = base.I32_trunc_sat_f64_u(c6)
	n = f + P
	Q = *(*int32)(unsafe.Add(b, uint32(n)))
	if Q < 1 {
		d = j
		goto o
	}
	k = 0
	R = Q
	A = f
y:
	if uint32(R) <= uint32(k) {
		goto d
	}
	bn = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(bn) <= uint32(k) {
		goto d
	}
	bo = *(*int32)(unsafe.Add(b, uint32(n)+4))
	i = *(*int64)(unsafe.Add(b, uint32(A+bo)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	G = 1
	J = base.F64_reinterpret_i64(i)
q:
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = J
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cE
	Fn10157(m, a+1024, a+112, 433120, 3707664)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = as
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cI
	Fn9870(m, a+992, a+96, a+80, a+64)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+992))
	u = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if base.B2i32(u == 0) == 0 {
		goto A
	}
	x = float64(1)
B:
	aO = float64(0)
	if base.F64_gt(x, aO)|base.F64_lt(x, aO) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cJ
	Fn10157(m, a+1008, a+48, 431352, 3707736)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cP
	Fn9870(m, a+992, a+32, a+16, a)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
C:
	T = k + 1
	U = *(*int32)(unsafe.Add(b, uint32(n)))
	if T < U {
		k = T
		R = U
		A = A + 8
		goto y
	}
	aI = x
	d = j
	am = 2
	goto o
n:
	Fn10017(m, 42, 96968)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bI
	Fn10157(m, a+992, a+688, 146776, 3707232)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(b, uint32(a)+992))
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = cW
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	Z = int64(*(*uint8)(unsafe.Add(b, uint32(e)+208)))
	cX = *(*float64)(unsafe.Add(b, uint32(e)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = cX
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Y
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = Z
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bK
	Fn9870(m, a+944, a+672, a+656, a+640)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(aa+-1) {
		goto D
	}
	ax = *(*float64)(unsafe.Add(b, uint32(a)+944))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto i
	}
j:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bT
	Fn10157(m, a+1200, a+544, 111736, 3707304)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = B
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bU
	if 1 < uint64(B+-1) {
		goto E
	}
	aC = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto b
	}
F:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ad
	Fn10157(m, a+1184, a+512, 433120, 3707376)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b0
	Fn10157(m, a+1136, a+496, 368, 3707448)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b6
	Fn9870(m, a+992, a+480, a+464, a+448)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+992))
	r = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if base.B2i32(r == 0) == 0 {
		goto G
	}
	v = float64(1)
H:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = v
	aF = float64(0)
	if base.F64_gt(v, aF)|base.F64_lt(v, aF) != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = r
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b7
	Fn10157(m, a+1152, a+432, 431352, 3707520)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = af
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cb
	Fn9870(m, a+992, a+416, a+400, a+384)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
s:
	if X == 0 {
		goto e
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bG
	aV = Fn10003(m, a+704)
	b = m.M
	if aV != 0 {
		goto b
	}
	goto e
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 37
	az = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = az
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(e)+224)))
	cY = *(*float64)(unsafe.Add(b, uint32(e)+216))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = cY
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = q
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bP
	Fn9870(m, a+912, a+608, a+592, a+576)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if 1 < uint64(ac+-1) {
		goto I
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+912))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto j
	}
	goto f
D:
	if aa == 0 {
		goto i
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bM
	aY = Fn10003(m, a+624)
	b = m.M
	if aY != 0 {
		goto j
	}
	goto i
I:
	if ac == 0 {
		goto f
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bR
	a0 = Fn10003(m, a+560)
	b = m.M
	if a0 == 0 {
		goto f
	}
	goto j
E:
	if B == 0 {
		goto b
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bW
	a2 = Fn10003(m, a+528)
	b = m.M
	if a2 == 0 {
		goto b
	}
	goto F
G:
	v = base.F64_convert_i32_u(base.B2i32(r == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aE) == 0))
	goto H
t:
	if ai == 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cg
	ba = Fn10003(m, a+320)
	b = m.M
	if ba == 0 {
		goto b
	}
	goto u
g:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = am
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = aI
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if cQ != 0 {
		goto J
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	if base.I32_trunc_sat_f64_u(c9) == 0 {
		goto b
	}
J:
	Fn10117(m)
	b = m.M
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cS
	Fn9116(m, a+992, a+224)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
w:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ct
	Fn9207(m, a+992, a+256)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	I = *(*float64)(unsafe.Add(b, uint32(a)+992))
	c4 = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	z = f + base.I32_trunc_sat_f64_u(c4)
	bh = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(bh) < 3 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(bi) <= 2 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(b, uint32(z)+4))
	h = *(*int64)(unsafe.Add(b, uint32(f+bj)+16))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = h
l:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if 1 < uint64(ap+-1) {
		goto L
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+832))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		l = E
		w = I
		j = d
		goto h
	}
	goto g
c:
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(K)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = an
	cq = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cq
	Fn9424(m, a+992, a+208, d)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+992))
	D = cr
	H = c3
	goto p
x:
	if g&4398046511104 == 0 {
		goto M
	}
	N = a + 992
	*(*int64)(unsafe.Add(b, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+992))
	C = cp
	aJ = c2
N:
	if base.I32_wrap_i64(C) != 0 {
		D = C
		H = aJ
		goto p
	}
	goto c
M:
	C = int64(uint64(g)>>43) & 255
	aJ = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto N
k:
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ao
	goto l
K:
	if h&4398046511104 != 0 {
		O = a + 832
		*(*int64)(unsafe.Add(b, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
L:
	if ap == 0 {
		l = E
		w = I
		j = d
		goto h
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cv
	bk = Fn10003(m, a+240)
	b = m.M
	if bk != 0 {
		goto g
	}
	l = E
	w = I
	j = d
	goto h
d:
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(P)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ar
	cB = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cB
	Fn9424(m, a+992, a+128, k)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+992))
	G = cC
	J = c8
	goto q
z:
	if i&4398046511104 == 0 {
		goto O
	}
	S = a + 992
	*(*int64)(unsafe.Add(b, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+992))
	F = cA
	aM = c7
P:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		J = aM
		goto q
	}
	goto d
O:
	F = int64(uint64(i)>>43) & 255
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto P
A:
	x = base.F64_convert_i32_u(base.B2i32(u == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aN) == 0))
	goto B
}
func Fn5465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, b, av, aw, d, z, A, ax, ay, az, aA, aB, B, h, aC, C int32
	var f, aD, aE, aF, D, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, E, i, aT, j, n, aU, F, G, H, aV, I, J, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, K, k, ba, l int32
	var o, bb, L, N, O, bc, P, bd, Q, be, bf, bg int32
	var c, R, bh, bi, S, T, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, g, bB, bC, bD, bE, U, V, bF int64
	var W, bG, bH, bI, p, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, q, bS int64
	var bT, bU, r, bV, bW, bX, bY, bZ, b0, b1, X, b2, b3, b4, b5, b6 int64
	var Y, b7, b8, b9, ca, cb, cc, cd, ce, Z, aa, ab, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, ac, ad, cr, cs, ae, af, ct, cu int64
	var cv, cw, s, cx, cy, cz, t, cA, cB, cC, cD, cE, u, v, ag, ah int64
	var cF, cG, w, cH, cI, cJ, x, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var ai, aj, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var e, ak, c6, al, am, c7, an, ao, c8, c9, ap, aq, da, db, dc, dd float64
	var de, df, ar, as, dg, y, at, dh, di, dj float64
	au = m.G0
	b = au - 2976
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+896)) < 131073 {
		goto k
	}
	Fn8678(m, b+896)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	z = d + l1
	e = float64(0)
u:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = base.I32_wrap_i64(R)
	if A == 72 {
		goto v
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	Fn9872(m, b+2960, b+704)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	S = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = ak
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = T
	if S != T {
		goto w
	}
	if base.F64_lt(e, ak) != 0 {
		goto l
	}
m:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	m.G0 = b + 2976
	return
a:
	return
f:
	p = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = p
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bJ
	if 1 < uint64(p+-1) {
		goto x
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+848))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto n
	}
b:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if ac == 0 {
		goto y
	}
	if ac != 7 {
		goto o
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(de) != 0 {
		goto o
	}
y:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ad
z:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	a0 = Fn10129(m, b+256, 97912, 20)
	a = m.M
	if a0 == 0 {
		goto c
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	Fn10157(m, b+2960, b+240, 207456, 3200352)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = s
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	if s == 0 {
		goto d
	}
	if s != 7 {
		goto A
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(df) == 0 {
		goto d
	}
A:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	Fn10157(m, b+2960, b+224, 244688, 3200424)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cA
	if 1 < uint64(t+-1) {
		goto B
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+832))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		goto d
	}
c:
	e = base.F64_add(e, float64(1))
	goto u
C:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(e)
D:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aD) <= uint32(f) {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aE) <= uint32(f) {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+aF+f<<3)))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g
j:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bF
	if base.I32_wrap_i64(V) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(B)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	bG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bG
	Fn9424(m, b+832, b+560, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
F:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bI
	goto f
v:
	c6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = base.I32_trunc_sat_f64_u(c6)
	h = d + B
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(e, base.F64_convert_i32_u(aC)) != 0 {
		goto C
	}
	goto m
l:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e
	if A&-129 != 67 {
		goto G
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	Fn9060(m, b+2960, b+624, b+608)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bs
	goto f
w:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bm
	ay = Fn10149(m, b+688, b+672)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto m
	}
	goto l
G:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	Fn9878(m, b+2960, b+656, b+640)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	goto f
p:
	if base.F64_gt(e, float64(0)) != 0 {
		goto H
	}
	C = 0
I:
	f = C
	goto D
H:
	C = -1
	goto I
i:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = U
	goto j
q:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	Fn9878(m, b+848, b+592, b+576)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto f
E:
	if g&4398046511104 != 0 {
		D = b + 2960
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
n:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bN
	Fn10157(m, b+864, b+528, 97528, 3199848)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bP
	aK = Fn10129(m, b+512, 102184, 18)
	a = m.M
	if aK == 0 {
		goto b
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bR
	Fn10157(m, b+2960, b+496, 207456, 3199920)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bS
	if q == 0 {
		goto g
	}
	if q != 7 {
		goto J
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(c7) == 0 {
		goto g
	}
J:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	Fn10157(m, b+2960, b+480, 244688, 3199992)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bV
	if 1 < uint64(r+-1) {
		goto K
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto b
	}
g:
	if R&4294967295 != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	c8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aO = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(c8))))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aO)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 4607182418800017408
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = X
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if b2 != X {
		goto N
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_gt(c9, float64(1)) == 0 {
		goto r
	}
h:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ca
	E = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto O
	}
	i = E
P:
	if i == 0 {
		j = E
		goto Q
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aT
Q:
	if j == 0 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+3200064+j<<2&28)))
	if int32(uint32(n)>>16) != j {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	F = d + aU
	G = n & 65535
	H = G << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cc
	db = *(*float64)(unsafe.Add(a, uint32(F+H+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = db
R:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	J = d + I
	dc = *(*float64)(unsafe.Add(a, uint32(J)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(I)
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(J)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	Fn10157(m, b+2960, b+368, 275952, 3200136)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cg
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dd
	ch = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ci
	Fn10157(m, b+768, b+352, 127912, 3200208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cl
	Fn9876(m, b+2960, b+336, b+320, b+304, b+288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto c
x:
	if p == 0 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	aI = Fn10003(m, b+544)
	a = m.M
	if aI == 0 {
		goto b
	}
	goto n
K:
	if r == 0 {
		goto g
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	aN = Fn10003(m, b+464)
	a = m.M
	if aN != 0 {
		goto b
	}
	goto g
L:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	Fn9872(m, b+2960, b+448)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b1
	goto M
r:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(Y+-1) {
		goto S
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto b
	}
	goto h
N:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	aQ = Fn10149(m, b+432, b+416)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 1 {
		goto h
	}
	goto r
S:
	if Y == 0 {
		goto h
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	aS = Fn10003(m, b+400)
	a = m.M
	if aS != 0 {
		goto b
	}
	goto h
O:
	i = base.I32_trunc_sat_f64_u(da)
	goto P
s:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	Fn9162(m, b+2960, b+384, 245448, 3200064)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto R
o:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cs
	Fn10157(m, b+2960, b+272, 97528, 3200280)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	goto z
d:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	Fn10157(m, b+2960, b+192, 127160, 3200496)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	Fn10157(m, b+2960, b+176, 97528, 3200568)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	a6 = Fn10129(m, b+160, 102184, 18)
	a = m.M
	if a6 == 0 {
		goto c
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	Fn10157(m, b+2960, b+144, 207456, 3200640)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cH
	if w == 0 {
		goto e
	}
	if w != 7 {
		goto T
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(dg) == 0 {
		goto e
	}
T:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	Fn10157(m, b+2960, b+128, 244688, 3200712)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = y
	if 1 < uint64(x+-1) {
		goto U
	}
	at = float64(0)
	if base.F64_gt(y, at)|base.F64_lt(y, at) != 1 {
		goto e
	}
	goto c
B:
	if t == 0 {
		goto d
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cC
	a3 = Fn10003(m, b+208)
	a = m.M
	if a3 != 0 {
		goto c
	}
	goto d
e:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	K = 0
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cO == 7 {
		goto V
	}
	k = K
W:
	if k == 0 {
		l = K
		goto X
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = ba
X:
	if l == 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+3200784+l<<2&28)))
	if int32(uint32(o)>>16) != l {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	L = d + bb
	N = o & 65535
	O = N << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	P = L + O + o&65528 + 8
	ai = cP
Y:
	di = *(*float64)(unsafe.Add(a, uint32(P)))
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = d + bd
	dj = *(*float64)(unsafe.Add(a, uint32(Q)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = di
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	cT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	Fn10157(m, b+2960, b+80, 275952, 3200856)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	Fn10157(m, b+736, b+64, 127912, 3200928)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	Fn9876(m, b+2960, b+48, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
U:
	if x == 0 {
		goto e
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	a9 = Fn10003(m, b+112)
	a = m.M
	if a9 != 0 {
		goto c
	}
	goto e
V:
	k = base.I32_trunc_sat_f64_u(dh)
	goto W
t:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cR
	Fn9162(m, b+2960, b+96, 245448, 3200784)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	P = b + 2960
	ai = cS
	goto Y
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, ax, n, i, A, o, ay, f, az, B, aA, aB, C, aC int32
	var aD, D, aE, aF, aG, aH, E, aI, aJ, aK, aL, aM, aN, F, d, aO int32
	var aP, aQ, G, aR, aS, aT, aU, aV, aW, p, aX, j, aY, q, aZ, a0 int32
	var H, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var c, bb, bc, I, bd, be, bf, bg, bh, bi, J, bj, bk, bl, K, bm int64
	var L, g, N, O, bn, P, bo, r, bp, bq, br, bs, Q, R, s, bt int64
	var bu, bv, bw, t, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var S, bJ, bK, bL, T, bM, bN, U, bO, V, W, u, bP, bQ, bR, bS int64
	var bT, bU, X, Y, Z, bV, bW, bX, v, bY, bZ, b0, b1, b2, b3, aa int64
	var b4, b5, b6, b7, ab, b8, b9, ca, ac, cb, w, ad, cc, cd, ce, x int64
	var cf, cg, ch, ci, cj, ck, y, cl, cm, cn, co, cp, cq, ae, k, af int64
	var ag, ah, ai, cr, cs, aj, l, ak, al, am, an, ct, cu, z, h, ao int64
	var ap, aq, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, ar, as, cI, cJ, cK, cL, at float64
	var au, cM, cN, cO, cP, cQ, cR, cS, cT, e float64
	av = m.G0
	b = av - 3808
	m.G0 = b
	if 33030144 <= uint32(b+1760) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aw-(b+1760)) < 131073 {
		goto f
	}
	Fn8678(m, b+1760)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bc
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n&-129 != 67 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	A = base.I32_trunc_sat_f64_u(cz)
	o = i + A
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 <= uint32(ay) {
		goto l
	}
	f = i + l1
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	B = i + az
	I = int64(*(*uint8)(unsafe.Add(a, uint32(B)+32)))
	cA = *(*float64)(unsafe.Add(a, uint32(B)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	Fn10157(m, b+1696, b+336, 6328, 3669792)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	C = i + aB
	cB = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cB
	be = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bf
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bg
	cC = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cC
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bi
	J = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	Fn10157(m, b+1344, b+320, 221328, 3669864)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	D = i + aD
	cE = *(*float64)(unsafe.Add(a, uint32(D)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cD
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bl
	cF = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = cF
	K = int64(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	Fn10157(m, b+1520, b+304, 129600, 3669936)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aG != 0 {
		goto n
	}
m:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = L
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bn
	if base.I32_wrap_i64(O) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(A)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	Fn9424(m, b+1488, b+288, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
o:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = r
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	br = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	Fn9870(m, b+1344, b+272, b+256, b+240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = R
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	Fn9876(m, b+1472, b+224, b+208, b+192, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	Fn9933(m, b+1456, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	Fn5471(m, l0, b+80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	m.G0 = b + 3808
	return
a:
	return
d:
	switch n {
	case 0:
		goto p
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto q
	case 3:
		goto h
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	default:
	}
	if n == 67 {
		goto u
	}
	if n != 195 {
		goto h
	}
u:
	e = float64(2856)
b:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4689213133057687552
	Fn10143(m, b+1712, 3, b+1072)
	a = m.M
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = h
	aq = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cw
	Fn9118(m, b+1056, b+672, b+656, b+640, b+624)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cy
	Fn10015(m, b+608)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aj
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = l
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ak
	al = 4689212583301873664
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = l
	an = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l
	Fn9118(m, b+1232, b+960, b+944, b+928, b+912)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cu
	Fn10015(m, b+896)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ae
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	ag = 4689212583301873664
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = k
	ai = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	Fn9118(m, b+1424, b+64, b+48, b+32, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	Fn10015(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bI
	Fn8719(m, b+1344, b+992)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_eq(cG, float64(0)) != 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	d = F + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cH = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	Fn9900(m, b+1440, b+592, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(T+-1) {
		goto x
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		goto e
	}
i:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = v
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b1
	Fn9870(m, b+1728, b+400, b+384, b+368)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	Fn5471(m, l0, b+352)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto g
n:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+aH)))
	if g == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1352)) = N
		*(*int64)(unsafe.Add(a, uint32(b)+1344)) = N
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		E = b + 1344
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
w:
	if uint32(n&-5) < 3 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aa+-1) {
		goto y
	}
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto j
	}
	goto d
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	G = F + aQ
	U = int64(*(*uint8)(unsafe.Add(a, uint32(G)+48)))
	cI = *(*float64)(unsafe.Add(a, uint32(G)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bO
	Fn10157(m, b+1696, b+544, 6328, 3670008)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cJ
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = V
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = W
	cK = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cK
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bU
	Fn9933(m, b+1344, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Fn9901(m, b+1344, b+448, b+432, b+416)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto i
x:
	if T == 0 {
		goto e
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	aP = Fn10003(m, b+560)
	a = m.M
	if aP != 0 {
		goto i
	}
	goto e
j:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	aX = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(cM))))
	if aX != 0 {
		goto v
	}
	j = p + l1
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	q = p + aY
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+64)))
	cN = *(*float64)(unsafe.Add(a, uint32(q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b6
	cO = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cO
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b7
	cP = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cP
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ab
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	Fn10157(m, b+1344, b+880, 221328, 3670080)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	H = p + a0
	cR = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cQ
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ca
	cS = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cS
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ac
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cb
	Fn10157(m, b+1344, b+864, 129600, 3670152)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = cT
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	Fn9870(m, b+1520, b+848, b+832, b+816)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ck
	Fn9876(m, b+1504, b+800, b+784, b+768, b+752)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cq
	Fn9876(m, l0, b+736, b+720, b+704, b+688)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto g
y:
	if aa == 0 {
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b5
	aW = Fn10003(m, b+976)
	a = m.M
	if aW == 0 {
		goto d
	}
	goto j
q:
	e = float64(96584)
	goto b
h:
	e = float64(111656)
	goto b
r:
	e = float64(96632)
	goto b
s:
	e = float64(96616)
	goto b
t:
	e = float64(96600)
	goto b
p:
	e = float64(536)
	goto b
}
func Fn5699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var az, b, aA, aB, y, aC, aD, aE, z, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, e, f, A, aT, aU, aV, B, i, aW int32
	var aX, C, aY, aZ, D, k, a0, E, a1, a2, F, G, j, a3, H, a4 int32
	var a5, I, g, a6, J, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var u, v, d, bi, K, bj, bk, L, h, bl, N, bm, bn, bo, O, P int32
	var w, n, bp, bq, br, bs, l, Q, bt, o int32
	var c, p, bu, bv, bw, bx, by, R, bz, bA, bB, bC, bD, q, bE, bF int64
	var bG, bH, bI, bJ, S, bK, bL, bM, bN, bO, bP, T, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, U, V, bZ, b0, b1, b2, b3, r, b4, b5, b6 int64
	var b7, b8, W, X, Y, Z, b9, ca, cb, cc, cd, ce, cf, aa, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, ab, cp, cq, cr, cs, ct, cu, ac, cv int64
	var cw, cx, cy, cz, ad, cA, cB, cC, ae, af, ag, ah, cD, cE, ai, aj int64
	var cF, cG, ak, al, cH, cI, am, an, cJ, cK, cL, cM, s, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, ao, cW, cX, cY, cZ, c0, ap, c1, c2, c3 int64
	var c4, c5, c6, c7 int64
	var c8, c9, aq, ar, da, db, dc, as, t, at, dd, de, au, df, av, dg float64
	var dh, aw, ax, di, dj, dk, dl, dm, dn, x, ay, do, dp, dq float64
	az = m.G0
	b = az - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+1216)) < 131073 {
		goto d
	}
	Fn8678(m, b+1216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bu
	if p == c {
		goto e
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	y = base.I32_trunc_sat_f64_u(c8)
	if p != 7 {
		goto g
	}
	if y == 0 {
		goto e
	}
g:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = Fn10113(m, aD+8438, aC)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aE)
	z = base.I32_wrap_i64(p)
	if z == 81 {
		goto h
	}
	if z != 72 {
		goto i
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+y)+12))
	if aH == aF {
		goto j
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	Fn10157(m, b+3296, b+640, 97256, 5105832)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = c9
	R = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	Fn9870(m, b+1168, b+624, b+608, b+592)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	W = b8
	as = dc
k:
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	Fn3492(m, b+1200, l1, b+464)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Z
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = t
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Z
	at = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = base.I64_extend_i32_u(A) & 255
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ca
	Fn10157(m, b+3296, b+448, 621792, 4642224)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	Fn2987(m, b+3280, l1, b+432, b+416)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	de = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	B = 5
	Fn9120(m, b+928, B)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(b)+928))
	i = e + base.I32_trunc_sat_f64_u(au)
	aW = 49922
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(aW)
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dd
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = de
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if C != 0 {
		goto l
	}
	aY = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(aY)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	cg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	Fn9394(m, b+3264, b+400, 2378112, b+384)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+928))
	av = df
m:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cl
	D = 2
	Fn9120(m, b+3296, D)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cn
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	k = e + base.I32_trunc_sat_f64_u(dg)
	a0 = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a0)
	co = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693623755233034240
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = dh
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	if E != 0 {
		goto n
	}
	a1 = Fn10115(m, 674328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(a1)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	Fn9394(m, b+3296, b+368, 2429448, b+352)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
o:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ct
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	aw = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = base.I64_extend_i32_u(F) & 255
	G = 3
	Fn9120(m, b+1056, G)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	j = e + base.I32_trunc_sat_f64_u(ax)
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693365232561553408
	di = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = di
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = aw
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	if H != 0 {
		goto p
	}
	a4 = Fn10115(m, 674360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(a4)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	Fn9394(m, b+3296, b+336, 2429520, b+320)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
q:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	I = 5
	Fn9120(m, b+1040, I)
	a = m.M
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	g = e + base.I32_trunc_sat_f64_u(dj)
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dk
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cj)
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = at
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = av
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if J != 0 {
		goto r
	}
	a7 = Fn10115(m, 674400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(a7)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	Fn9394(m, b+3296, b+304, 2429592, b+288)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
s:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	Fn10157(m, b+3296, b+272, 594632, 2429880)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	Fn10157(m, b+1184, b+256, 183536, 5106336)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	Fn5681(m, b+3296, l1, b+240)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn3492(m, b+3296, l1, b+224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = t
	ak = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	dl = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	Fn9940(m, b+3296, b+208, b+192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn10157(m, b+1152, b+176, 594632, 5106408)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cJ
	dm = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dm
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	Fn9120(m, b+1088, 2)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	Fn10157(m, b+1072, b+160, 594632, 2429952)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	Fn9876(m, b+3296, b+144, b+128, b+112, b+96)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	x = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	v = 7
	Fn9120(m, b+1024, v)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	d = e + base.I32_trunc_sat_f64_u(ay)
	bi = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693453537089159168
	do = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = do
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = x
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if K != 0 {
		goto t
	}
	bj = Fn10115(m, 674584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bj)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	Fn9394(m, b+3296, b+80, 2430024, b+64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
u:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	L = 5
	Fn9120(m, b+1008, L)
	a = m.M
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	h = e + base.I32_trunc_sat_f64_u(dp)
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dq
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(c0)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cK)
	bl = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dl
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dn
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	if N != 0 {
		goto v
	}
	bm = Fn10115(m, 674656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bm)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c3
	Fn9394(m, b+3296, b+48, 2430096, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
w:
	bo = 2
	O = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[51]))))
	w = O * 12
	n = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	if uint32(bp) <= uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52]))) = n + P
	bq = *(*int32)(unsafe.Add(a, _consts[54]))
	br = 72
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(n)>>4)))) = uint8(br)
	l = n
y:
	Q = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bt + l
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	Fn10109(m, l, 0, b+16)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	Fn10109(m, l, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	m.G0 = b + 3312
	return
a:
	return
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	Fn9106(m, b+1168, b+688, b+672, b+656)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
e:
	Fn10017(m, 42, 97192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	Fn10157(m, b+1104, b+528, 97256, 6278208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bZ
	Fn9870(m, b+3296, b+512, b+496, b+480)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	db = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	W = b3
	as = db
	goto k
h:
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bJ
	Fn8778(m, b+976, b+784)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(S+-1) {
		goto z
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto f
	}
	goto c
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	Fn8733(m, b+1168, b+576, b+560, b+544)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
f:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bP
	Fn10157(m, b+3296, b+752, 97256, 5105904)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = da
	T = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bR
	Fn9870(m, b+1168, b+736, b+720, b+704)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
z:
	if S == 0 {
		goto c
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	aL = Fn10003(m, b+768)
	a = m.M
	if aL == 0 {
		goto c
	}
	goto f
l:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(C)
	av = au
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(E)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(H)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(J)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(K)
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(N)
	goto w
x:
	bs = Fn10019(m, P, 72)
	a = m.M
	l = bs
	goto y
}
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ar, b, as, at, l, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var e, w, aF, aG, aH, aI, aJ, n, aK, x, aL, aM, y, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, z, aW, aX, A, d, B, aY, aZ, a0, a1 int32
	var a2, a3, f, g, C, D, a4, a5, a6 int32
	var c, E, F, a7, a8, a9, ba, G, H, bb, bc, bd, be, bf, bg, I int64
	var J, bh, bi, bj, bk, K, bl, bm, bn, bo, o, p, L, N, bp, bq int64
	var br, bs, bt, bu, O, P, bv, bw, bx, by, q, r, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, Q, R, bI, bJ, S, bK, bL, bM, bN, bO, bP int64
	var T, U, V, W, bQ, bR, bS, bT, s, bU, bV, bW, bX, bY, t, X int64
	var bZ, b0, h, Y, b1, b2, Z, aa, b3, b4, b5, b6, ab, ac, ad, ae int64
	var af, ag, b7, b8, b9, ca, cb, cc, u, v, ah, ai, i, cd, ce, cf int64
	var cg, ch, ci, aj, ak, cj, ck, cl, cm, cn, co, cp, cq, j, cr, cs int64
	var ct, k, cu, cv, cw, cx, cy, cz, al, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, am, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX int64
	var cY, an, ao, cZ, ap, aq, c0, c1, c2, c3, c4 float64
	ar = m.G0
	b = ar - 3536
	m.G0 = b
	if 33030144 <= uint32(b+1488) {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+1488)) < 131073 {
		goto f
	}
	Fn8678(m, b+1488)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 6 {
		goto d
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cY) == 0) != 0 {
		goto d
	}
	if l|128 == 195 {
		goto d
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = E
	F = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = F
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = E
	Fn9293(m, b+1456, b+1056, b+1040)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = G
	H = 4691638518269607936
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	Fn9233(m, b+1472, b+1024, b+1008)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bg
	Fn10157(m, b+1440, b+992, 434584, 4112376)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bh
	Fn9870(m, l0, b+976, b+960, b+944)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(K+-1) {
		goto k
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto e
	}
b:
	m.G0 = b + 3536
	return
a:
	return
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ba
	goto j
e:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bo
	Fn10157(m, b+1216, b+912, 268120, 4112448)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	Fn10157(m, b+1424, b+896, 433736, 4112520)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bs
	Fn9870(m, b+1408, b+880, b+864, b+848)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	Fn10157(m, b+1216, b+832, 368, 4112592)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = by
	Fn10157(m, b+1216, b+816, 434568, 4112664)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bz
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	Fn9876(m, b+1216, b+800, b+784, b+768, b+752)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	w = e + l1
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(w)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bF
	cZ = *(*float64)(unsafe.Add(a, uint32(w)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cZ
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bH
	Fn10157(m, b+1216, b+736, 214592, 4112736)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = R
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	Fn9886(m, b+1200, b+720, b+704)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(S+-1) {
		goto l
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto g
	}
h:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	Fn10157(m, b+1392, b+256, 268120, 4113168)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = j
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cr
	if j == 0 {
		goto m
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	z = base.I32_trunc_sat_f64_u(c1)
	if j != 7 {
		goto i
	}
	if z != 0 {
		goto i
	}
m:
	Fn10017(m, 42, 97192)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if K == 0 {
		goto e
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bm
	ay = Fn10003(m, b+928)
	a = m.M
	if ay != 0 {
		goto b
	}
	goto e
g:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	Fn10157(m, b+1360, b+672, 434760, 4112808)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = 4683884624831578112
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bT
	Fn9876(m, b+1376, b+656, b+640, b+624, b+608)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = s
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	n = base.I32_wrap_i64(bU)
	if uint32(n+-80) < 12 {
		h = s
		goto c
	}
	if n == 72 {
		h = 0
		goto c
	}
	if n == 195 {
		h = 0
		goto c
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bW
	Fn9115(m, b+1328, b+592)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bY
	Fn10116(m, b+576)
	a = m.M
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	x = base.I32_trunc_sat_f64_u(c0)
	t = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	X = t & 4294967295
	if X != 0 {
		goto n
	}
	if x == 0 {
		h = t
		goto c
	}
n:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	Fn9207(m, b+1312, b+560)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	y = base.B2i32(X == 0) | base.B2i32(x != 0)
	aa = t
o:
	if aa != 0 {
		goto p
	}
	if y == 0 {
		goto q
	}
p:
	Fn10117(m)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	Fn9116(m, b+1216, b+512)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
q:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	Fn10157(m, b+1392, b+496, 268120, 4112880)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	Fn10157(m, b+1344, b+480, 433048, 4112952)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ad = 4683806559506006016
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ca
	Fn9876(m, b+1216, b+464, b+448, b+432, b+416)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	Fn10157(m, b+1216, b+400, 428544, 4113024)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	Fn10157(m, b+1216, b+384, 434760, 4113096)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ai
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ah
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	Fn9870(m, b+1296, b+368, b+352, b+336)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aj
	ak = 4683291163430486016
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	Fn9876(m, b+1216, b+320, b+304, b+288, b+272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
l:
	if S == 0 {
		goto h
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bL
	aH = Fn10003(m, b+688)
	a = m.M
	if aH == 0 {
		goto h
	}
	goto g
c:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Y
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	Fn9878(m, b+1312, b+544, b+528)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	y = 0
	aa = h
	goto o
i:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ct
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	Fn9870(m, b+1312, b+240, b+224, b+208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	A = 2
	Fn9120(m, b+1296, A)
	a = m.M
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	d = e + base.I32_trunc_sat_f64_u(c2)
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = c3
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cy)
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c4
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cz)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	if B != 0 {
		goto r
	}
	aY = Fn10115(m, 459560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aY)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	Fn9394(m, b+1216, b+192, 2272200, b+176)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
s:
	if base.I32_wrap_i64(j) != 72 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e+z)+12))
	if a0 == 0 {
		goto u
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	Fn10157(m, b+1280, b+96, 111680, 4113240)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cK
	Fn9870(m, b+1216, b+80, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto s
t:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	Fn10157(m, b+1264, b+160, 111680, 6233280)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cX
	Fn9870(m, b+1216, b+144, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	f = Fn10049(m, a3, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	C = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	Fn10109(m, f, D, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(f)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	Fn9301(m, b+1216, b+C, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var bB, a, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, Y, ce, Z, p, E, aa, ab, ac int32
	var q, ad, ae, af, ag, F, r, s, ah, ai, G, aj, ak, t, cf, al int32
	var cg, ch, ci, am, cj int32
	var c, ck, cl, an, ao, cm, cn, ap, aq, co, cp, ar, cq, cr, cs, ct int64
	var cu, cv, cw, cx, as, at, cy, cz, au, av, aw, ax, H, cA, cB, cC int64
	var cD, cE, j, cF, ay, h, az, u, aA, aB, aC, aD, cG, cH, aE, aF int64
	var I, J, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aG, cU int64
	var cV, aH, v, aI, aJ, aK, cW, cX, aL, aM, aN, aO, cY, cZ, c0, c1 int64
	var aP, c2, c3, aQ, K, c4, c5, aR, aS, w, d, c6, c7, c8, c9, da int64
	var db, dc, aT, aU, dd, de, aV, aW, aX, x, aY, aZ, a0, y, df, dg int64
	var dh, di, a1, a2, a3, z, a4, a5, a6, A, l, L, k, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, N, O, P, Q, bi, bj, R, S int64
	var B, T, bk, U, bl, V, bm, C, bn, dj, dk, dl, W, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var bo, bp, dz, bq, br, dA, bs, n, D, i, bt, bu, bv, bw, dB, bx float64
	var by, dC, e, dD, f, g, bz, bA, o, X, dE, dF float64
	bB = m.G0
	a = bB - 3504
	m.G0 = a
	if 33030144 <= uint32(a+1440) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bC-(a+1440)) < 131073 {
		goto g
	}
	Fn8678(m, a+1440)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	ck = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cl
	Fn9896(m, a+1408, a+960)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = an
	ao = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = an
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cn
	Fn9888(m, a+1392, a+944, a+928)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ap = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ap
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ap
	co = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cp
	Fn9878(m, a+1376, a+912, a+896)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if 1 < uint64(ar+-1) {
		goto w
	}
	bo = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto e
	}
x:
	bI = *(*int32)(unsafe.Add(b, uint32(a)+1384))
	if bI != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	bJ = *(*int32)(unsafe.Add(b, _consts[0]))
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	bK = *(*int32)(unsafe.Add(b, uint32(bJ+base.I32_trunc_sat_f64_u(dz))))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(bK)
y:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cx
	Fn9896(m, a+1344, a+848)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	as = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = at
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cz
	Fn9888(m, a+3488, a+832, a+816)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = av
	aw = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aw
	ax = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = au
	Fn9878(m, a+3488, a+800, a+784)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = H
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cA
	if 1 < uint64(H+-1) {
		goto z
	}
	bq = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) != 1 {
		goto f
	}
A:
	bQ = *(*int32)(unsafe.Add(b, uint32(a)+1400))
	if bQ != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	bR = *(*int32)(unsafe.Add(b, _consts[0]))
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	bS = *(*int32)(unsafe.Add(b, uint32(bR+base.I32_trunc_sat_f64_u(dA))))
	bs = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = bs
	D = bs
B:
	ay = 1
	if base.F64_eq(D, float64(0)) != 0 {
		h = ay
		i = D
		goto j
	}
	d = ay
	e = D
b:
	*(*float64)(unsafe.Add(b, uint32(a)+3488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = d
	if d != 1 {
		goto k
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if c6 != 1 {
		goto k
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.F64_gt(dD, e) != 0 {
		goto l
	}
C:
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = e
D:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aU
	dd = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aT
	Fn9947(m, a+3488, a+352, a+336)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aW
	aX = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aX
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = x
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aV
	Fn9898(m, a+3488, a+320, a+304, a+288)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = a0
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aZ
	f = Fn9548(m, a+272, a+256)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = di
	Fn9947(m, a+3488, a+240, a+224)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a2
	a3 = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a3
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a1
	Fn9898(m, a+3488, a+208, a+192, a+176)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = a6
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	g = Fn9548(m, a+160, a+144)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if base.F64_le(g, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(f, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ge(g, float64(1)) == 0 {
		goto c
	}
	if base.F64_ne(f, base.F64_trunc(f)) != 0 {
		goto c
	}
	Y = base.I32_trunc_sat_f64_s(g)
	if base.F64_ne(g, base.F64_convert_i32_s(Y)) != 0 {
		goto c
	}
	ce = base.I32_rem_s(base.I32_trunc_sat_f64_s(f), Y)
	X = base.F64_convert_i32_s(ce)
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 37
	V = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = V
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = X
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(l1)
	cf = *(*int32)(unsafe.Add(b, _consts[0]))
	al = cf + l1
	bm = int64(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[56]))))
	dE = *(*float64)(unsafe.Add(b, uint32(al)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = bm
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = C
	bn = 4621819117588971520
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = V
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dl
	Fn9876(m, a+3488, a+128, a+112, a+96, a+80)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = W
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dm
	if base.I32_wrap_i64(W) != 4 {
		goto F
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dq
	Fn9070(m, a+1328, 3, a+48, a+32)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
G:
	cj = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cj == 0 {
		goto H
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dw
	Fn10004(m, l0, a+16, a)
	b = m.M
I:
	m.G0 = a + 3504
	return
a:
	return
h:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ct
	Fn9872(m, a+1360, a+864)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto y
e:
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = 0
	goto h
w:
	if ar == 0 {
		goto e
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cr
	bH = Fn10003(m, a+880)
	b = m.M
	if bH != 0 {
		goto x
	}
	goto e
j:
	az = 4694606718628265984
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = az
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = u
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = u
	Fn9329(m, a+3488, a+736, a+720)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aB
	Fn8778(m, a+1184, a+704)
	b = m.M
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if 1 < uint64(aD+-1) {
		goto J
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto m
	}
n:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cR
	Fn8800(m, a+3488, a+608, a+592)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cT
K:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(aG+-1) {
		goto L
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto o
	}
	d = h
	e = i
	goto b
M:
	if base.I32_wrap_i64(j) != 1 {
		d = j
		e = n
		goto b
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		d = j
		e = n
		goto b
	}
	h = j
	i = n
	goto j
i:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cE
	Fn9872(m, a+3488, a+752)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = j
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cF
	n = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	if j != 1 {
		goto M
	}
	D = n
	goto B
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = 0
	goto i
z:
	if H == 0 {
		goto f
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cC
	bP = Fn10003(m, a+768)
	b = m.M
	if bP != 0 {
		goto A
	}
	goto f
m:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aE
	Fn10157(m, a+3488, a+672, 97168, 5512056)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = I
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cL
	Fn9870(m, a+3488, a+656, a+640, a+624)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cN
	goto K
J:
	if aD == 0 {
		goto n
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cH
	bV = Fn10003(m, a+688)
	b = m.M
	if bV == 0 {
		goto n
	}
	goto m
o:
	aH = 4694606856067219456
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aH
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = v
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = v
	Fn9329(m, a+3488, a+560, a+544)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aK
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aJ
	Fn9906(m, a+1312, a+528, a+512)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if aL == 0 {
		goto N
	}
	if aL != 7 {
		goto p
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	if base.I32_trunc_sat_f64_u(dB) != 0 {
		goto p
	}
N:
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aM
O:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if 1 < uint64(aP+-1) {
		goto P
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto q
	}
	d = h
	e = i
	goto b
L:
	if aG == 0 {
		d = h
		e = i
		goto b
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cV
	bZ = Fn10003(m, a+576)
	b = m.M
	if bZ == 0 {
		d = h
		e = i
		goto b
	}
	goto o
p:
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aN
	aO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aO
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aO
	Fn9878(m, a+3488, a+496, a+480)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c1
	goto O
q:
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aQ
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = K
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = K
	Fn9878(m, a+3488, a+448, a+432)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aS
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aR
	dC = Fn9548(m, a+416, a+400)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = K
	e = dC
	goto b
P:
	if aP == 0 {
		d = h
		e = i
		goto b
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c3
	b3 = Fn10003(m, a+464)
	b = m.M
	if b3 == 0 {
		d = h
		e = i
		goto b
	}
	goto q
l:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dc
	goto D
k:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = da
	b6 = Fn10149(m, a+384, a+368)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 1 {
		goto C
	}
	goto l
c:
	l = base.I64_reinterpret_f64(g)
	L = l << 1
	if L == 0 {
		goto r
	}
	if base.F64_ne(g, g) != 0 {
		goto r
	}
	k = base.I64_reinterpret_f64(f)
	Z = 2047
	p = base.I32_wrap_i64(int64(uint64(k)>>52)) & Z
	if p != Z {
		goto Q
	}
r:
	bz = base.F64_mul(f, g)
	o = base.F64_div(bz, bz)
d:
	X = o
	goto E
Q:
	a7 = k << 1
	if uint64(L) < uint64(a7) {
		goto R
	}
	if a7 == L {
		goto S
	}
	bA = f
T:
	o = bA
	goto d
R:
	E = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if p != 0 {
		goto U
	}
	aa = 0
	a8 = k << 12
	if a8 < 0 {
		q = aa
		goto V
	}
	a9 = a8
	ab = aa
W:
	ac = ab + -1
	ba = a9 << 1
	if -1 < ba {
		a9 = ba
		ab = ac
		goto W
	}
	q = ac
V:
	bb = k << (uint(base.I64_extend_i32_u(1-q)) % 64)
	if E != 0 {
		bd = bb
		ad = q
		goto s
	}
	be = bb
	ae = q
X:
	bf = l << 12
	if 0 <= bf {
		goto Y
	}
	F = 0
Z:
	N = l << (uint(base.I64_extend_i32_u(1-F)) % 64)
	O = be
	r = ae
	s = F
aa:
	if r <= s {
		R = O
		G = r
		goto t
	}
	P = O
	ah = r
ab:
	Q = P - N
	if Q <= -1 {
		bi = P
		goto u
	}
	if Q != 0 {
		bi = Q
		goto u
	}
	o = base.F64_mul(f, float64(0))
	goto d
S:
	bA = base.F64_mul(f, float64(0))
	goto T
s:
	N = l&4503599627370495 | 4503599627370496
	O = bd
	r = ad
	s = E
	goto aa
U:
	bc = k&4503599627370495 | 4503599627370496
	if E == 0 {
		be = bc
		ae = p
		goto X
	}
	bd = bc
	ad = p
	goto s
Y:
	bg = bf
	af = 0
ac:
	ag = af + -1
	bh = bg << 1
	if -1 < bh {
		bg = bh
		af = ag
		goto ac
	}
	F = ag
	goto Z
t:
	S = R - N
	if S <= -1 {
		B = R
		goto v
	}
	if S != 0 {
		B = S
		goto v
	}
	o = base.F64_mul(f, float64(0))
	goto d
ad:
	R = bj
	G = s
	goto t
u:
	bj = bi << 1
	ai = ah + -1
	if s < ai {
		P = bj
		ah = ai
		goto ab
	}
	goto ad
v:
	if 4503599627370495 < uint64(B) {
		U = B
		t = G
		goto ae
	}
	T = B
	aj = G
af:
	ak = aj + -1
	bk = T << 1
	if uint64(T) < 2251799813685248 {
		T = bk
		aj = ak
		goto af
	}
	U = bk
	t = ak
ae:
	if t <= 0 {
		goto ag
	}
	bl = U + -4503599627370496 | base.I64_extend_i32_u(t)<<52
ah:
	o = base.F64_reinterpret_i64(bl | k&int64(-9223372036854775807-1))
	goto d
ag:
	bl = int64(uint64(U) >> (uint(base.I64_extend_i32_u(1-t)) % 64))
	goto ah
F:
	if W == 1 {
		am = a + 1360
		goto ai
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ds
	Fn9067(m, a+3488, a+64)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	am = a + 3488
ai:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 1
	dF = *(*float64)(unsafe.Add(b, uint32(am)))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_div(X, dF)
	goto G
H:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dy
	goto I
}
func Fn9190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, X, J, e, aO, aP, aQ, aR, Y, Z, aa, ab, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, k, a5, a6, a7, a8, a9, ba int64
	var ac, bb, bc, bd, v, be, bf, bg, bh, bi, ad, bj, bk, bl, bm, ae int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, l, af, bx, by, bz, ag int64
	var bA, bB, bC, w, bD, ah, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, ai, bT, bU, aj, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, ak int64
	var b4, b, b5, K, b6, b7, b8, b9, f, q, ca, L, al, am, cb, an int32
	var x, cc, y, z, ao, r, ap, aq, s, N, cd, O, P, ce, ar, as int32
	var cf, at, n, Q, cg, ch, ci, au, cj, ck, av, aw, cl, ax, A, ay int32
	var az, aA, cm, aB, B, cn, C, D, aC, t, aD, aE, u, R, co, S int32
	var T, cp, aF, aG, cq, cr, cs, ct, cu, cv, aH, cw, U, o, g, cx int32
	var cy, cz, aI, p, cA, cB, cC, aJ, cD, cE, cF, cG, cH, cI, cJ, aK int32
	var V int32
	var cK, E, c, cL, cM, F, cN, G, h, cO, aL, cP, H, cQ, I, i float64
	var W, aM, cR, j, cS, cT, aN float64
	d = 0
	b4 = m.G0
	b = b4 - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b5 != 0 {
		goto F
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l3))) = X
F:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto n
	}
	if J != 7 {
		goto G
	}
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		goto n
	}
G:
	K = base.I32_wrap_i64(J)
	if uint32(K+-1) < 2 {
		goto o
	}
	if K == 195 {
		goto o
	}
	if K != 67 {
		goto H
	}
o:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	Fn8968(m, b+624, b+544, b+528, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
I:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	Fn9188(m, b+784, b+496)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b8 != 6 {
		goto J
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	if aa == 72 {
		goto K
	}
	if base.F64_gt(E, float64(0)) == 0 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	q = base.I32_wrap_i64(aa)
	c = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = c
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ab
	aS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	Fn9189(m, b+784, b+480, b+464)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_eq(cL, float64(0)) != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aW
	if 80 < q {
		goto N
	}
	if q == 67 {
		goto p
	}
	if base.B2i32(q == 72) == 0 {
		goto q
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto r
	}
	n = base.I32_trunc_sat_f64_u(c)
O:
	if 2147483646 < uint32(n) {
		goto s
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto s
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Q = f + base.I32_trunc_sat_f64_u(cO)
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cg) <= uint32(n) {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(ch) <= uint32(n) {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+ci+n<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = k
f:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bk
Q:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
g:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = c
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	bu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bv
	Fn9933(m, b+704, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
M:
	aM = base.F64_add(c, float64(1))
	if base.F64_lt(aM, E) != 0 {
		c = aM
		goto L
	}
d:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 816
	return
K:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	cR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aH = base.I32_trunc_sat_f64_u(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aH)
	if base.F64_gt(E, float64(0)) == 0 {
		goto d
	}
	cw = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	o = U + aH
	g = cw
	j = float64(0)
R:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cx) <= uint32(g) {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cy) <= uint32(g) {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int64)(unsafe.Add(a, uint32(U+cz+g<<3)))
	if bw == 0 {
		goto h
	}
	if -1 < g {
		p = g
		goto S
	}
	if base.F64_gt(j, float64(0)) != 0 {
		goto T
	}
	aI = 0
U:
	p = aI
S:
	if 2147483646 < uint32(p) {
		goto t
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cA) <= uint32(p) {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cB) <= uint32(p) {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = *(*int64)(unsafe.Add(a, uint32(U+cC+p<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
j:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bU
W:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = j
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	Fn9933(m, b+720, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
u:
	aK = g + 1
	if aK < g {
		goto X
	}
	V = aK
Y:
	aN = base.F64_convert_i32_s(V)
	if base.F64_gt(E, aN) != 0 {
		g = V
		j = aN
		goto R
	}
	goto d
n:
	Fn10017(m, 42, 4816)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aR
	goto I
a:
	return
J:
	Fn10017(m, 42, 47720)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	goto f
q:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	Fn9290(m, b+656, b+352, b+336)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto g
Z:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto v
	}
	A = base.I32_trunc_sat_f64_u(c)
aa:
	ac = 0
	aL = float64(0)
	if base.F64_ne(c, base.F64_convert_i32_u(A)) != 0 {
		v = ac
		W = aL
		goto w
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ay = f + base.I32_trunc_sat_f64_u(cP)
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != -1 {
		aG = az
		goto ab
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	aA = b + 448
	H = float64(0)
	cm = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, uint32(aA)))
	B = aB + base.I32_trunc_sat_f64_u(cQ)
	cn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(aB+(cn-C)+-4)))
	if D < cm {
		i = H
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if -1 < aC {
		T = aC
		goto x
	}
	bd = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	t = base.I32_wrap_i64(bd)
	if 83 <= t {
		goto ac
	}
	u = 1
k:
	R = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < R {
		goto ad
	}
	if D < C {
		i = H
		goto b
	}
	I = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(u)))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto y
	}
	S = base.I32_trunc_sat_f64_s(I)
ae:
	if S < 0 {
		i = H
		goto b
	}
	T = S
x:
	i = base.F64_convert_i32_u(T)
b:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aF = base.I32_trunc_sat_f64_s(i)
af:
	aG = aF
ab:
	if uint32(aG) <= uint32(A) {
		v = ac
		W = aL
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f+cq+A)+4)))
	v = 1
	W = base.F64_convert_i32_u(cr)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	goto g
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	goto g
ag:
	if aX != 195 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 195
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(c, base.F64_convert_i32_u(L))))+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ck<<3 + 704)
	goto l
r:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ai
	}
	at = 0
aj:
	n = at
	goto O
p:
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+752))
	L = base.I32_trunc_sat_f64_u(cM)
	al = *(*int32)(unsafe.Add(a, uint32(f+L)))
	if al != -1 {
		as = al
		goto ak
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	am = b + 432
	F = float64(0)
	cb = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = *(*float64)(unsafe.Add(a, uint32(am)))
	x = an + base.I32_trunc_sat_f64_u(cN)
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = *(*int32)(unsafe.Add(a, uint32(an+(cc-y)+-4)))
	if z < cb {
		h = F
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if -1 < ao {
		P = ao
		goto A
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	r = base.I32_wrap_i64(a0)
	if 83 <= r {
		goto al
	}
	s = 1
m:
	N = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if -1 < N {
		goto am
	}
	if z < y {
		h = F
		goto c
	}
	G = base.F64_floor(base.F64_div(base.F64_convert_i32_s(z-y), base.F64_convert_i32_u(s)))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto B
	}
	O = base.I32_trunc_sat_f64_s(G)
an:
	if O < 0 {
		h = F
		goto c
	}
	P = O
A:
	h = base.F64_convert_i32_u(P)
c:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto C
	}
	ar = base.I32_trunc_sat_f64_s(h)
ao:
	as = ar
ak:
	if base.F64_lt(c, float64(0)) != 0 {
		goto D
	}
	if base.F64_ge(c, base.F64_convert_i32_s(as)) != 0 {
		goto D
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		goto ag
	}
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	Fn9290(m, b+784, b+416, b+400)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto l
N:
	if q == 81 {
		goto Z
	}
	if base.B2i32(q == 195) == 0 {
		goto q
	}
	goto p
al:
	if !(85 <= uint32(r)) {
		s = 2
		goto m
	}
	if !(87 <= uint32(r)) {
		s = 4
		goto m
	}
	if r == 90 {
		goto ap
	}
	ap = 8
aq:
	if r == 89 {
		goto ar
	}
	aq = ap
as:
	s = aq
	goto m
ap:
	ap = 4
	goto aq
ar:
	aq = 2
	goto as
B:
	cd = Fn10005(m, G)
	a = m.M
	O = cd
	goto an
am:
	if N*s+y <= z {
		P = N
		goto A
	}
	h = F
	goto c
C:
	ce = Fn10005(m, h)
	a = m.M
	ar = ce
	goto ao
ai:
	at = -1
	goto aj
s:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	Fn9290(m, b+640, b+384, b+368)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto Q
P:
	if k&4398046511104 != 0 {
		au = b + 784
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
ah:
	av = Fn10049(m, b9, 67)
	a = m.M
	aw = f + av
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(L))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(aw)+4)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(av)
	goto l
v:
	if base.F64_gt(c, float64(0)) != 0 {
		goto at
	}
	ax = 0
au:
	A = ax
	goto aa
at:
	ax = -1
	goto au
ac:
	if !(85 <= uint32(t)) {
		u = 2
		goto k
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto k
	}
	if t == 90 {
		goto av
	}
	aD = 8
aw:
	if t == 89 {
		goto ax
	}
	aE = aD
ay:
	u = aE
	goto k
av:
	aD = 4
	goto aw
ax:
	aE = 2
	goto ay
y:
	co = Fn10005(m, I)
	a = m.M
	S = co
	goto ae
ad:
	if R*u+C <= D {
		T = R
		goto x
	}
	i = H
	goto b
z:
	cp = Fn10005(m, i)
	a = m.M
	aF = cp
	goto af
i:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = j
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	bA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	bC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	Fn9189(m, b+784, b+128, b+112)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_eq(cS, float64(0)) != 0 {
		goto u
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	if w == 0 {
		goto E
	}
	if w != 7 {
		goto az
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto E
	}
az:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = j
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	bG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	Fn9290(m, b+784, b+96, b+80)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = j
	if base.I32_wrap_i64(w) != 6 {
		goto aA
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn9933(m, b+656, b+64, b+48, b+32, b+16, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto u
T:
	aI = -1
	goto U
t:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = j
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	Fn9290(m, b+688, b+240, b+224)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto W
V:
	if l&4398046511104 != 0 {
		aJ = b + 784
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
aA:
	Fn10017(m, 42, 47752)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 47824)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = 2147483647
	goto Y
}
func Fn9744(m *base.Module, l0 int32) {
	b := m.M
	var av, a, aw, ax, ay, az, e, f, aA, aB, aC, aD, aE, aF, B, g int32
	var C, t, aG, aH, aI, D, aJ, aK, aL, aM, aN, E, h, F, u, aO int32
	var aP, aQ, G, aR, aS, aT, aU, aV, H, i, I, v, aW, aX, aY, J int32
	var aZ, a0, a1, a2, a3, a4, a5, w, a6, K, r, a7, a8, a9, L, s int32
	var N, O, x, ba, bb, o, P, Q, bc, bd, be, R, S, T, U, V int32
	var bf, W, X, bg, bh, bi int32
	var c, Y, bj, bk, Z, aa, ab, ac, bl, bm, bn, y, bo, bp, bq, br int64
	var j, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, ad, ae, bI, af, bJ, bK, bL, ag, bM, bN, ah, bO, bP, k, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, ai, aj, b8, ak, b9, ca, cb, al, am, cc, cd, ce, cf, cg, ch int64
	var l, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, an, ao, cy, ap, cz, cA, cB, cC, aq, ar, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, as, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd int64
	var d, de, df, z, dg, dh, di, dj, dk, p, dl, dm, n, q, dn, do float64
	var at, A, au float64
	_, _ = aA, aB
	av = m.G0
	a = av - 3200
	m.G0 = a
	if 33030144 <= uint32(a+1136) {
		goto l
	}
	aw = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aw-(a+1136)) < 131073 {
		goto l
	}
	Fn8678(m, a+1136)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	Y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	bj = *(*int64)(unsafe.Add(b, _consts[59]))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bj
	bk = *(*int64)(unsafe.Add(b, _consts[60]))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	Fn9870(m, l0, a+784, a+768, a+752)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Z = 67
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Z
	aa = 4697795852104630272
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ab
	ac = 4697716549828476928
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ab
	Fn9644(m, a+1104, a+736, a+720)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	aA = base.B2i32(f != 72)
	aB = base.B2i32(f&-129 != 67)
	d = float64(0)
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = d
	if f != 72 {
		goto x
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	aC = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(de))))
	z = base.F64_convert_i32_u(aC)
	y = 1
y:
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = y
	if y != 1 {
		goto z
	}
	if base.F64_lt(d, z) != 0 {
		goto m
	}
A:
	m.G0 = a + 3200
	return
a:
	return
B:
	Fn10017(m, 42, 1103048)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bm
	Fn9872(m, a+3184, a+704)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	df = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	z = df
	y = bn
	goto y
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = d
	if f != 72 {
		goto C
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(d)
D:
	if 2147483646 < uint32(g) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto o
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	C = base.I32_trunc_sat_f64_u(dg)
	t = e + C
	aG = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(aG) <= uint32(g) {
		goto c
	}
	aH = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(aH) <= uint32(g) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(t)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+aI+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = j
d:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ae
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bI
	if base.I32_wrap_i64(ae) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(C)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = af
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bJ
	Fn9424(m, a+1040, a+560, g)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
F:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bL
e:
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ag
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bN
	ah = 4697649857576304640
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ag
	Fn9879(m, a+1088, a+544, a+528)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = d
	bO = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bP
	if f != 72 {
		goto G
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(d)
H:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	F = base.I32_trunc_sat_f64_u(dh)
	u = e + F
	aO = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(aO) <= uint32(h) {
		goto f
	}
	aP = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(aP) <= uint32(h) {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(u)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+aQ+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = k
g:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aj
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b8
	if base.I32_wrap_i64(aj) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(F)
	ak = 72
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ak
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b9
	Fn9424(m, a+1024, a+416, h)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
J:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cb
h:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = al
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = am
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = am
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cf
	Fn9874(m, a+3184, a+400, a+384, a+368)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = d
	if f != 72 {
		goto K
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(d)
L:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	I = base.I32_trunc_sat_f64_u(di)
	v = e + I
	aW = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(aW) <= uint32(i) {
		goto i
	}
	aX = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(aX) <= uint32(i) {
		goto i
	}
	aY = *(*int32)(unsafe.Add(b, uint32(v)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+aY+i<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = l
j:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ao
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cy
	if base.I32_wrap_i64(ao) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(I)
	ap = 72
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ap
	cz = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cz
	Fn9424(m, a+976, a+256, i)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
N:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cB
k:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if cC != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 1
	dj = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_add(dj, float64(1))
P:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cK
	Fn9877(m, a+960, a+208, a+192)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	as = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1080)))
	a5 = *(*int32)(unsafe.Add(b, uint32(a)+1032))
	if a5 != 1 {
		goto Q
	}
	w = base.I32_wrap_i64(as)
	if w == 72 {
		goto R
	}
	if w == 81 {
		goto S
	}
	if w != 0 {
		goto T
	}
	Fn10017(m, 42, 1103048)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = br
	aE = Fn10149(m, a+688, a+672)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != -1 {
		goto A
	}
	goto m
c:
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ad
	goto d
C:
	if f&-129 != 67 {
		goto U
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bz
	Fn9060(m, a+3184, a+624, a+608)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bB
	goto e
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto V
	}
	B = 0
W:
	g = B
	goto D
V:
	B = -1
	goto W
o:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bv
	Fn9878(m, a+1056, a+592, a+576)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
E:
	if j&4398046511104 != 0 {
		D = a + 3184
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
U:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bF
	Fn9878(m, a+3184, a+656, a+640)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bH
	goto e
f:
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ai
	goto g
G:
	if f&-129 != 67 {
		goto X
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bZ
	Fn9060(m, a+3184, a+480, a+464)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b1
	goto h
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Y
	}
	E = 0
Z:
	h = E
	goto H
Y:
	E = -1
	goto Z
q:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bT
	Fn9878(m, a+3184, a+448, a+432)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bV
	goto h
I:
	if k&4398046511104 != 0 {
		G = a + 3184
		*(*int64)(unsafe.Add(b, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
X:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b5
	Fn9878(m, a+3184, a+512, a+496)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b7
	goto h
i:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = an
	goto j
K:
	if f&-129 != 67 {
		goto aa
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cp
	Fn9060(m, a+3184, a+320, a+304)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cr
	goto k
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ab
	}
	H = 0
ac:
	i = H
	goto L
ab:
	H = -1
	goto ac
s:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cl
	Fn9878(m, a+992, a+288, a+272)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto k
M:
	if l&4398046511104 != 0 {
		J = a + 3184
		*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
aa:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cv
	Fn9878(m, a+3184, a+352, a+336)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cx
	goto k
O:
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aq
	ar = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ar
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ar
	Fn9558(m, a+3184, a+240, a+224)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cG
	goto P
b:
	d = base.F64_add(d, float64(1))
	goto w
Q:
	if as == 0 {
		goto B
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dd
	Fn9292(m, a+3184, a+176, a+160, a+144)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
T:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a))) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c7
	Fn9292(m, a+3184, a+32, a+16, a)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
S:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if cT != 1 {
		goto ad
	}
	dl = *(*float64)(unsafe.Add(b, uint32(a)+960))
	n = dl
ae:
	q = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto t
	}
	s = base.I32_trunc_sat_f64_u(q)
af:
	if base.F64_ne(q, base.F64_convert_i32_u(s)) != 0 {
		goto b
	}
	dn = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	N = e + base.I32_trunc_sat_f64_u(dn)
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != -1 {
		V = O
		goto ag
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cZ
	x = a + 112
	ba = 0
	bb = m.G0
	o = bb - 16
	m.G0 = o
	P = *(*int32)(unsafe.Add(b, _consts[0]))
	do = *(*float64)(unsafe.Add(b, uint32(x)))
	Q = P + base.I32_trunc_sat_f64_u(do)
	bc = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	bd = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	be = *(*int32)(unsafe.Add(b, uint32(bc-bd+P)))
	if be&2147483647 == 2147483646 {
		U = ba
		goto ah
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(o))) = c1
	R = Fn9061(m, o)
	b = m.M
	S = 0
	if S < R {
		goto ai
	}
	T = S
aj:
	U = T
ah:
	m.G0 = o + 16
	V = U
ag:
	if uint32(V) <= uint32(s) {
		goto b
	}
	bf = *(*int32)(unsafe.Add(b, uint32(N)+4))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
al:
	*(*uint8)(unsafe.Add(b, uint32(e+bf+s)+4)) = uint8(X)
	goto b
R:
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	p = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto u
	}
	r = base.I32_trunc_sat_f64_u(p)
am:
	if 2147483646 < uint32(r) {
		goto v
	}
	if base.F64_ne(p, base.F64_convert_i32_u(r)) != 0 {
		goto v
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cM
	Fn10112(m, base.I32_trunc_sat_f64_u(dk), r, a+48)
	b = m.M
	goto b
u:
	if base.F64_gt(p, float64(0)) != 0 {
		goto an
	}
	K = 0
ao:
	r = K
	goto am
an:
	K = -1
	goto ao
v:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cS
	Fn9292(m, a+3184, a+96, a+80, a+64)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
ad:
	a8 = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if a8 != 1 {
		goto ap
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = cV
aq:
	dm = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	n = dm
	goto ae
ap:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cX
	Fn9062(m, a+3184, a+128)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto aq
t:
	if base.F64_gt(q, float64(0)) != 0 {
		goto ar
	}
	L = 0
as:
	s = L
	goto af
ar:
	L = -1
	goto as
ai:
	T = R
	goto aj
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		W = 0
		goto at
	}
	at = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), at)), n)
	if base.F64_lt(A, float64(0)) != 0 {
		goto au
	}
	au = A
av:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
at:
	X = W
	goto al
au:
	au = base.F64_add(A, at)
	goto av
}
func Fn9754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, g, h, e, x, y, z, k, A, B, C, D, l int32
	var E, F int32
	var n, o, c, p, q, G, r, H, d, I, i, s, J, K, f, L int64
	var N, O, P, Q, R, S, T, U int64
	var V, W, t, X, j float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = base.I32_trunc_sat_f64_u(V)
	e = g + h
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(y) {
		goto g
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
a:
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.I32_wrap_i64(q) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn9424(m, b+176, b+96, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(B) < 3 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(C) < 3 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+D)+16))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	L = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn9944(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2240
		return
	}
c:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+z)+8))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		k = b + 144
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(h)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn9424(m, b+144, b+80, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	X = *(*float64)(unsafe.Add(a, uint32(b)+144))
	f = K
	j = X
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 144
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	W = *(*float64)(unsafe.Add(a, uint32(b)+144))
	i = I
	t = W
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = t
		goto e
	}
	goto b
j:
	i = int64(uint64(d)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, g, h, e, x, y, z, k, A, B, C, D, l int32
	var E, F int32
	var n, o, c, p, q, G, r, H, d, I, i, s, J, K, f, L int64
	var N, O, P, Q, R, S, T, U int64
	var V, W, t, X, j float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = base.I32_trunc_sat_f64_u(V)
	e = g + h
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(y) {
		goto g
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
a:
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.I32_wrap_i64(q) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn9424(m, b+176, b+96, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(B) < 3 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(C) < 3 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+D)+16))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	L = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn9945(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2240
		return
	}
c:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+z)+8))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		k = b + 144
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(h)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn9424(m, b+144, b+80, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	X = *(*float64)(unsafe.Add(a, uint32(b)+144))
	f = K
	j = X
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 144
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	W = *(*float64)(unsafe.Add(a, uint32(b)+144))
	i = I
	t = W
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = t
		goto e
	}
	goto b
j:
	i = int64(uint64(d)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn9944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, i, j, t, u, c, e, v, k, w, x, d, f int32
	var y, z, A, B, C, l, n, D, E, F, g, G, H int32
	var h, I, J, K, L, N, O, P, Q, o, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, p, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI int64
	var aJ float64
	_ = H
	q = m.G0
	b = q - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 195 {
		goto e
	}
	if i != 67 {
		goto f
	}
	j = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	c = Fn10049(m, u, 72)
	a = m.M
	e = t + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	Fn10109(m, c, j, b+288)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	Fn10109(m, c, 1, b+272)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	Fn10109(m, c, 2, b+256)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn10109(m, c, 3, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(c)
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn9754(m, l0, b+224, b+208, b+192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.G0 = b + 2528
	return
a:
	return
g:
	F = m.G0
	g = F - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	H = Fn9991(m, G, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	Fn10157(m, b+464, b+176, 1236976, 6362744)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if A == 6 {
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Fn9923(m, b+416, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto c
e:
	k = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	d = Fn10049(m, x, 72)
	a = m.M
	f = w + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	Fn10109(m, d, k, b+400)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	Fn10109(m, d, 1, b+384)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	Fn10109(m, d, 2, b+368)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	Fn10109(m, d, 3, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(d)
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn9814(m, l0, b+336, b+320, b+304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	l = base.I32_trunc_sat_f64_u(aJ)
	n = *(*int32)(unsafe.Add(a, uint32(C+l)))
	if 10033 <= uint32(n) {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	D = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[65])))
	m.T0[D].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+416, base.I64_extend_i32_u(l)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, i, j, t, u, c, e, v, k, w, x, d, f int32
	var y, z, A, B, C, l, n, D, E, F, g, G, H int32
	var h, I, J, K, L, N, O, P, Q, o, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, p, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI int64
	var aJ float64
	_ = H
	q = m.G0
	b = q - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 195 {
		goto e
	}
	if i != 67 {
		goto f
	}
	j = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	c = Fn10049(m, u, 72)
	a = m.M
	e = t + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	Fn10109(m, c, j, b+288)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	Fn10109(m, c, 1, b+272)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	Fn10109(m, c, 2, b+256)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn10109(m, c, 3, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(c)
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn9754(m, l0, b+224, b+208, b+192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.G0 = b + 2528
	return
a:
	return
g:
	F = m.G0
	g = F - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	H = Fn9991(m, G, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	Fn10157(m, b+464, b+176, 1236976, 6362672)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if A == 6 {
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Fn9923(m, b+416, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto c
e:
	k = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	d = Fn10049(m, x, 72)
	a = m.M
	f = w + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	Fn10109(m, d, k, b+400)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	Fn10109(m, d, 1, b+384)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	Fn10109(m, d, 2, b+368)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	Fn10109(m, d, 3, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(d)
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn9814(m, l0, b+336, b+320, b+304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	l = base.I32_trunc_sat_f64_u(aJ)
	n = *(*int32)(unsafe.Add(a, uint32(C+l)))
	if 10033 <= uint32(n) {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	D = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[65])))
	m.T0[D].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+416, base.I64_extend_i32_u(l)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
