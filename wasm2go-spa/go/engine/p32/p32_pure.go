package p32

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p31"
	"math"
	"unsafe"
)

func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var n, bs, b, R, k, F, G, H, S, T, U, I, s, bt, bu, bv int32
	var bw, c, bx, t, V, W, by, X, bz, Y, Z, bA, j, h, bB, aa int32
	var bC, ab, ac, bD, bE, bF, ad, bG, ae, af, bH, bI, bJ, ag, bK, ah int32
	var ai, bL, bM, bN, aj, bO, ak, al, bP, bQ, bR, am, bS, an, ao, bT int32
	var bU, bV, ap, bW, aq, ar, bX, bY, bZ, as, b0, at, au, b1, b2, b3 int32
	var av, b4, J, u, b5, aw, b6, ax, ay, b7, b8, b9, az, aA, ca, cb int32
	var aB, K, L, o, aC, cc, cd, aD, ce, aE, cf, aF, aG, g, e, f int32
	var d, aH, cg, v, ch, ci, aI, cj, aJ, aK, N, w, ck, cl, cm, cn int32
	var x, co, cp, y, aL, aM, aN, l, cq, cr, aO, cs, ct, cu, cv, cw int32
	var aP, cx, aQ, aR, cy, cz, cA, cB, aS, aT, O, z, cC, cD, cE, cF int32
	var p, cG, aU, A, aV, aW, cH, aX, cI, aY, aZ, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, a0, a1, P, a2, a3, c9, Q, da, db, dc, dd int32
	var de int32
	var i, a4, a5, df, dg, a6, dh, di, a7, dj, dk, a8, dl, dm, a9, dn int64
	var do, ba, dp, dq, bb, dr, ds, dt, du, dv, dw, dx, bc, B, dy, dz int64
	var bd, be, bf, bg, dA, bh, dB, dC, dD, dE, dF, dG, dH, dI, dJ, bi int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, q, bj, dW, dX int64
	var dY, dZ, d0, d1, bk, bl, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var r, bm, ec, ed, ee, ef, bn, bo, bp, bq, eg, eh, ei, ej, ek, el int64
	var C, em, en, D, eo, ep, E, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, br, eC, eD, eE, eF, eG float64
	_, _, _, _, _ = b9, cb, cc, c1, c3
	n = 0
	bs = m.G0
	b = bs - 912
	m.G0 = b
	R = -1
	k = n
	F = n
	G = n
	H = n
	S = n
s:
	if R == 1 {
		g = k
		e = F
		f = G
		d = H
		aH = S
		goto l
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = H
	T = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[1]))))
	I = T * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	if uint32(bt) <= uint32(s) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))) = s + U
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	bv = 37
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(s)>>4)))) = uint8(bv)
	c = s
u:
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bx+c))) = l1
	t = c + 32
	V = 0
v:
	W = 0
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	X = by + t
	*(*uint8)(unsafe.Add(a, uint32(X+-16))) = uint8(W)
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(X+-24))) = a4
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = bz + t
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(Y+-8))) = a4
	Z = V + 2
	if 10 != Z {
		t = t + 32
		V = Z
		goto v
	}
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bA+c)+4)) = 10
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	h = j + c
	et = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = et
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(a5)
	if uint32(base.I32_wrap_i64(a5)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	bB = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	if aa == bB {
		goto b
	}
	if uint32(c) < uint32(aa) {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = int32(uint32(c) >> 5)
	ac = bC + ab&134217472 + ab&224
	df = *(*int64)(unsafe.Add(a, uint32(ac)))
	dg = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if df&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dg^-1) == 0 {
		goto b
	}
w:
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(c)>>9)))) = uint8(bE)
b:
	eu = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eu
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(a6)
	if uint32(base.I32_wrap_i64(a6)) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	bF = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	if ad == bF {
		goto c
	}
	if uint32(c) < uint32(ad) {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = int32(uint32(c) >> 5)
	af = bG + ae&134217472 + ae&224
	dh = *(*int64)(unsafe.Add(a, uint32(af)))
	di = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if dh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(di^-1) == 0 {
		goto c
	}
x:
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(c)>>9)))) = uint8(bI)
c:
	ev = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = ev
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+64)) = uint8(a7)
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	bJ = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	if ag == bJ {
		goto d
	}
	if uint32(c) < uint32(ag) {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = int32(uint32(c) >> 5)
	ai = bK + ah&134217472 + ah&224
	dj = *(*int64)(unsafe.Add(a, uint32(ai)))
	dk = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if dj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dk^-1) == 0 {
		goto d
	}
y:
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(c)>>9)))) = uint8(bM)
d:
	ew = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(h)+72)) = ew
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+80)) = uint8(a8)
	if uint32(base.I32_wrap_i64(a8)) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	bN = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	if aj == bN {
		goto e
	}
	if uint32(c) < uint32(aj) {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = int32(uint32(c) >> 5)
	al = bO + ak&134217472 + ak&224
	dl = *(*int64)(unsafe.Add(a, uint32(al)))
	dm = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if dl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dm^-1) == 0 {
		goto e
	}
z:
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(c)>>9)))) = uint8(bQ)
e:
	ex = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(h)+104)) = ex
	a9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+112)) = uint8(a9)
	if uint32(base.I32_wrap_i64(a9)) < 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	bR = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	if am == bR {
		goto f
	}
	if uint32(c) < uint32(am) {
		goto A
	}
	bS = *(*int32)(unsafe.Add(a, _consts[7]))
	an = int32(uint32(c) >> 5)
	ao = bS + an&134217472 + an&224
	dn = *(*int64)(unsafe.Add(a, uint32(ao)))
	do = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if dn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(do^-1) == 0 {
		goto f
	}
A:
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(c)>>9)))) = uint8(bU)
f:
	ey = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(h)+152)) = ey
	ba = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+160)) = uint8(ba)
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	bV = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	if ap == bV {
		goto g
	}
	if uint32(c) < uint32(ap) {
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = int32(uint32(c) >> 5)
	ar = bW + aq&134217472 + aq&224
	dp = *(*int64)(unsafe.Add(a, uint32(ar)))
	dq = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	if dp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dq^-1) == 0 {
		goto g
	}
B:
	bX = *(*int32)(unsafe.Add(a, _consts[8]))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(c)>>9)))) = uint8(bY)
g:
	ez = *(*float64)(unsafe.Add(a, uint32(l10)))
	*(*float64)(unsafe.Add(a, uint32(h)+136)) = ez
	bb = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(bb)
	if uint32(base.I32_wrap_i64(bb)) < 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	bZ = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	if as == bZ {
		goto h
	}
	if uint32(c) < uint32(as) {
		goto C
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[7]))
	at = int32(uint32(c) >> 5)
	au = b0 + at&134217472 + at&224
	dr = *(*int64)(unsafe.Add(a, uint32(au)))
	ds = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if dr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ds^-1) == 0 {
		goto h
	}
C:
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>9)))) = uint8(b2)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = du
	Fn2612(m, b+864, b+504, 72672, 1345112)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if dv != 1 {
		goto D
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_eq(eA, float64(9)) != 0 {
		J = l3
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	av = b + 832
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dx
	Fn2612(m, av, b+488, 94816, 1345184)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	J = av
E:
	bc = *(*int64)(unsafe.Add(a, uint32(J)))
	B = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bc
	eB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	u = base.I32_wrap_i64(B)
	if uint32(u) < 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	b5 = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	if aw == b5 {
		goto i
	}
	if uint32(c) < uint32(aw) {
		goto F
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = int32(uint32(c) >> 5)
	ay = b6 + ax&134217472 + ax&224
	dy = *(*int64)(unsafe.Add(a, uint32(ay)))
	dz = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if dy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dz^-1) == 0 {
		goto i
	}
F:
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(c)>>9)))) = uint8(b8)
i:
	b9 = 0
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = az + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = aA
	ca = *(*int32)(unsafe.Add(a, _consts[10]))
	if az < ca {
		aE = aA
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = c
	cb = 0
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	if aB <= K {
		aC = K
		goto G
	}
	L = K
H:
	if L != 0 {
		goto I
	}
	o = 8
J:
	if o < aB {
		L = o
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = o
	aC = o
G:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	aD = Fn906(m, cd, aC*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = aD
	if aD != 0 {
		goto K
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 912
	return
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
a:
	c8 = int32(m.ExcTag)
	es = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c8 == 0 {
		goto M
	}
	m.ExcPending = 1
N:
	return
l:
	if aH != 0 {
		goto O
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	Fn2612(m, b+752, b+376, 107992, 1345256)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	ch = Fn2579(m, v+727, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	br = base.F64_convert_i32_u(ch)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = br
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eC = *(*float64)(unsafe.Add(a, uint32(l4)))
	aI = b + 784
	cj = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[1]))))
	N = aJ * 12
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	ck = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if uint32(ck) <= uint32(w) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))) = w + aK
	cl = *(*int32)(unsafe.Add(a, _consts[4]))
	cm = 7
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(w)>>4)))) = uint8(cm)
	x = w
Q:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(x)
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[5]))
	y = cp + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(cj)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aL = x + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto R
	}
	aN = aM
S:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aN
	eD = *(*float64)(unsafe.Add(a, uint32(b)+784))
	l = f + base.I32_trunc_sat_f64_u(eD)
	cq = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(dA)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = eC
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = br
	cr = 2
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cr)
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if aO != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	cs = Fn2581(m, 108104)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	dB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn1456(m, b+720, b+360, 1070288, b+344)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	dE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	Fn1682(m, b+816, b+328, b+312, b+296)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(e)+120)) = eE
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+128)) = uint8(bi)
	if uint32(base.I32_wrap_i64(bi)) < 3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	cw = 0
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	if aP == cw {
		goto k
	}
	if uint32(d) < uint32(aP) {
		goto V
	}
	cx = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = int32(uint32(d) >> 5)
	aR = cx + aQ&134217472 + aQ&224
	dK = *(*int64)(unsafe.Add(a, uint32(aR)))
	dL = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	if dK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dL^-1) == 0 {
		goto k
	}
V:
	cy = *(*int32)(unsafe.Add(a, _consts[8]))
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(d)>>9)))) = uint8(cz)
k:
	if g != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto j
t:
	bw = Fn2503(m, U, 37)
	a = m.M
	c = bw
	goto u
m:
	cf = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = cf + aE*164 + -164
	aG = b + 524
	if aG == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	g = u
	e = h
	f = j
	d = c
	aH = 0
	goto l
K:
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	aE = ce
	goto m
I:
	o = L << 1
	goto J
X:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = c4 + -1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	em = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	Fn1693(m, b+592, b+472, b+456)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	Fn1693(m, b+560, b+440, b+424)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	eq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	Fn1693(m, b+528, b+408, b+392)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto L
P:
	cn = Fn2503(m, aK, 7)
	a = m.M
	x = cn
	goto Q
R:
	aN = aL
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aO)
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	dM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dP
	Fn1531(m, b+704, b+280, 107240, b+264, 1347704, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[1]))))
	O = aS * 12
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[3])))
	if uint32(cC) <= uint32(z) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2]))) = z + aT
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	cE = 72
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(z)>>4)))) = uint8(cE)
	p = z
Z:
	cG = 0
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	A = aU + p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	aV = p + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(f+p))) = aW
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = base.F64_convert_i32_u(p)
	cH = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX == aW {
		goto o
	}
	if uint32(d) < uint32(aX) {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = int32(uint32(d) >> 5)
	aZ = cI + aY&134217472 + aY&224
	dS = *(*int64)(unsafe.Add(a, uint32(aZ)))
	dT = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if dS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dT^-1) == 0 {
		goto o
	}
aa:
	cJ = *(*int32)(unsafe.Add(a, _consts[8]))
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(d)>>9)))) = uint8(cK)
o:
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	dU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dV
	Fn2612(m, b+688, b+248, 108064, 1347776)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	if q == 0 {
		goto ab
	}
	if q != 7 {
		goto p
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(eF) != 0 {
		goto p
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	Fn2501(m, 42, 68376)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto j
Y:
	cF = Fn2503(m, aT, 72)
	a = m.M
	p = cF
	goto Z
p:
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	cN = Fn2579(m, v+729, d)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(cN)
	cP = Fn2579(m, v+730, d)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(cP)
	if base.I32_wrap_i64(q) != 32 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	dW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d1
	Fn1421(m, b+672, b+152, b+136, b+120)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	ea = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eb
	Fn2612(m, b+640, b+104, 99536, 1349720)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	if r == 0 {
		goto ae
	}
	if r != 7 {
		goto q
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(eG) != 0 {
		goto q
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	Fn2501(m, 42, 68376)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto j
ac:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	Fn2612(m, b+768, b+232, 31232, 1479536)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	Fn1689(m, b+656, b+216, b+200, b+184, b+168)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto ad
q:
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	cW = Fn2579(m, v+731, d)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(cW)
	if base.I32_wrap_i64(r) != 32 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	ec = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ef
	Fn1287(m, b+800, b+24, b+8)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
ag:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = el
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = c2 + -1
	goto n
af:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn2612(m, b+624, b+88, 42544, 1479608)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	eg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	Fn1682(m, b+800, b+72, b+56, b+40)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto ag
M:
	a0 = int32(es)
	m.G0 = b
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = b + 524
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if a3 == 0 {
		goto r
	}
	if a2 == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if c9 == a2 {
		goto ah
	}
	Q = 0
ai:
	if Q != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(b)+908))
		db = *(*int32)(unsafe.Add(a, uint32(b)+904))
		dc = *(*int32)(unsafe.Add(a, uint32(b)+900))
		dd = *(*int32)(unsafe.Add(a, uint32(b)+896))
		R = Q
		k = dd
		F = dc
		G = db
		H = da
		S = a1
		goto s
	}
	Fn20(m, P, a1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Q = a3
	goto ai
}
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, aD, aE, D, E, aF, aG, F, aH, G, aI, aJ, aK, aL, aM, H int64
	var I, J, aN, aO, aP, aQ, K, L, aR, aS, N, aT, aU, O, aV, aW int64
	var P, aX, aY, Q, l, aZ, a0, a1, a2, a3, R, a4, a5, S, a6, a7 int64
	var T, U, a8, a9, ba, bb, r, V, W, X, bc, bd, be, bf, bg, bh int64
	var Y, Z, bi, bj, aa, bk, ab, ac, bl, bm, bn, bo, bp, bq, ad, br int64
	var bs, ae, af, ag, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, j, s, bI, bJ, bK, t, bL, bM, bN, bO, bP, bQ, bR int64
	var ah, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, ai, aj, b4 int64
	var b5, b6, b7, ak, al, b8, b9, ca, cb, am, an, ao, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, ap int64
	var cp, b, u, d, v, cq, cr, cs, ct, cu, cv, cw, w, cx, cy, x int32
	var cz, cA, e, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, y, cT, cU, cV, cW, z, cX, cY, cZ, f, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, g, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, aq, dz, ar, as, A, n, dA, dB, dC, dD, o, dE, dF int32
	var p, at, au, av, h, dG, aw, dH, dI, dJ, dK, i, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9 int32
	var B, C, ax, ay, az, ea, eb, ec, ed, q, ee, ef, aA, eg, eh, ei float64
	var ej, k, aB, aC, ek, el, em, en, eo, ep, eq float64
	c = 0
	cp = m.G0
	b = cp - 1424
	m.G0 = b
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
	B = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	d = u + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	C = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = base.I64_extend_i32_u(v) & 255
	if 1 < uint32((v+-1)&255) {
		goto q
	}
	ax = float64(0)
	if base.F64_gt(C, ax)|base.F64_lt(C, ax) == 1 {
		goto i
	}
b:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 1424
	return
i:
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if D&4294967167 != 67 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(E+-1) {
		goto r
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto j
	}
	goto b
q:
	if v&255 == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aE
	cq = Fn2487(m, b+896)
	a = m.M
	if cq == 0 {
		goto b
	}
	goto i
j:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if F == 0 {
		goto k
	}
	if F != 7 {
		goto s
	}
	ea = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ea) == 0 {
		goto k
	}
s:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aH
	eb = *(*float64)(unsafe.Add(a, uint32(d)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = eb
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[12]))
	cu = Fn2579(m, ct+207, cs)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(cu)
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	Fn1694(m, b+1328, b+864, b+848, b+832)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = base.I32_wrap_i64(H)
	if w < 6 {
		goto d
	}
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ec) == 0) != 0 {
		goto d
	}
	if w|128 == 195 {
		goto d
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = I
	J = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = J
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	Fn1127(m, b+1344, b+816, b+800)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
t:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = K
	L = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	Fn1168(m, b+1312, b+784, b+768)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if x < 6 {
		goto e
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ed) == 0) != 0 {
		goto e
	}
	if x|128 == 195 {
		goto e
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aU
	O = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	Fn1127(m, b+1296, b+752, b+736)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
u:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = P
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	Q = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	Fn1168(m, b+1280, b+720, b+704)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	l = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if l&-129 != 67 {
		goto v
	}
	e = base.I32_trunc_sat_f64_u(q)
	cB = *(*int32)(unsafe.Add(a, _consts[18]))
	if cB != e {
		goto w
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = cC
w:
	cD = *(*int32)(unsafe.Add(a, _consts[20]))
	if cD != e {
		goto x
	}
	cE = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = cE
x:
	cF = *(*int32)(unsafe.Add(a, _consts[22]))
	if cF != e {
		goto y
	}
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = cG
y:
	cH = *(*int32)(unsafe.Add(a, _consts[24]))
	if cH != e {
		goto z
	}
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cI
z:
	cJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if cJ != e {
		goto A
	}
	cK = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = cK
A:
	cL = *(*int32)(unsafe.Add(a, _consts[28]))
	if cL != e {
		goto B
	}
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = cM
B:
	cN = *(*int32)(unsafe.Add(a, _consts[30]))
	if cN != e {
		goto C
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = cO
C:
	cP = *(*int32)(unsafe.Add(a, _consts[32]))
	if cP != e {
		goto D
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = cQ
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = q
l:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a3
	Fn1501(m, b+1248, b+688, b+672)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if y < 6 {
		goto c
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ef) == 0) != 0 {
		goto c
	}
	if y|128 == 195 {
		goto c
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = R
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	S = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	Fn1127(m, b+1232, b+656, b+640)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
E:
	T = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	Fn1168(m, b+1408, b+624, b+608)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	V = r & 4294967167
	if V == 67 {
		goto F
	}
	aA = float64(0)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aA
	if V != 67 {
		goto H
	}
	if (base.I32_wrap_i64(r)|128)&255 == 195 {
		goto I
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = W
	X = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = X
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	Fn1127(m, b+1408, b+592, b+576)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bf
J:
	Y = 4681887087081816064
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	Fn1168(m, b+1408, b+560, b+544)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aa
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bk
	z = base.I32_wrap_i64(aa)
	if z < 6 {
		goto f
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eg) == 0) != 0 {
		goto f
	}
	if z|128 == 195 {
		goto f
	}
	ab = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	Fn1127(m, b+1408, b+528, b+512)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bo
K:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	br = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	ae = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	Fn1168(m, b+1264, b+496, b+480)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if ag&4294967167 != 67 {
		goto L
	}
	if af&4294967167 != 67 {
		goto g
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	Fn2587(m, b+1408, b+432, b+416)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = by
m:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bG
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = B
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bH
	ej = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ej
	k = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	j = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	s = j & -129
	if s != 67 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(k)
	c0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if c0 != f {
		goto M
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = c1
M:
	c2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if c2 != f {
		goto N
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = c3
N:
	c4 = *(*int32)(unsafe.Add(a, _consts[22]))
	if c4 != f {
		goto O
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = c5
O:
	c6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if c6 != f {
		goto P
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = c7
P:
	c8 = *(*int32)(unsafe.Add(a, _consts[26]))
	if c8 != f {
		goto Q
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = c9
Q:
	da = *(*int32)(unsafe.Add(a, _consts[28]))
	if da != f {
		goto R
	}
	db = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = db
R:
	dc = *(*int32)(unsafe.Add(a, _consts[30]))
	if dc != f {
		goto S
	}
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = dd
S:
	de = *(*int32)(unsafe.Add(a, _consts[32]))
	if de != f {
		goto n
	}
	df = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = df
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	Fn1686(m, b+1408, b+400, b+384)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = t
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bL
	if 1 < uint64(t+-1) {
		goto T
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto h
	}
	goto b
r:
	if E == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aG
	cr = Fn2487(m, b+880)
	a = m.M
	if cr == 0 {
		goto b
	}
	goto j
c:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a7
	goto E
k:
	Fn2501(m, 42, 68376)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aQ
	goto t
e:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aW
	goto u
v:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	if l != 1 {
		goto l
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if aZ != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(q, ee)
	goto c
F:
	aA = float64(1)
	goto G
I:
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bh
	goto J
f:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	goto K
g:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	Fn1004(m, b+1408, b+464, b+448)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bE
	goto m
L:
	if ag != 1 {
		goto g
	}
	if af != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(eh, ei)
	goto m
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = B
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bO
	ek = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = ek
	if s != 67 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(k)
	di = *(*int32)(unsafe.Add(a, _consts[18]))
	if di != g {
		goto U
	}
	dj = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dj
U:
	dk = *(*int32)(unsafe.Add(a, _consts[20]))
	if dk != g {
		goto V
	}
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dl
V:
	dm = *(*int32)(unsafe.Add(a, _consts[22]))
	if dm != g {
		goto W
	}
	dn = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dn
W:
	do = *(*int32)(unsafe.Add(a, _consts[24]))
	if do != g {
		goto X
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dp
X:
	dq = *(*int32)(unsafe.Add(a, _consts[26]))
	if dq != g {
		goto Y
	}
	dr = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = dr
Y:
	ds = *(*int32)(unsafe.Add(a, _consts[28]))
	if ds != g {
		goto Z
	}
	dt = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = dt
Z:
	du = *(*int32)(unsafe.Add(a, _consts[30]))
	if du != g {
		goto aa
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = dv
aa:
	dw = *(*int32)(unsafe.Add(a, _consts[32]))
	if dw != g {
		goto o
	}
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = dx
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	Fn1707(m, b+1408, b+352, b+336)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(l3)))
	em = *(*float64)(unsafe.Add(a, uint32(l4)))
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = b + 1216
	dz = 3
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[1]))))
	A = ar * 12
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	if uint32(dA) <= uint32(n) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2]))) = n + as
	dB = *(*int32)(unsafe.Add(a, _consts[4]))
	dC = 7
	*(*uint8)(unsafe.Add(a, uint32(dB+int32(uint32(n)>>4)))) = uint8(dC)
	o = n
ac:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(o)
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[5]))
	p = dF + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(dz)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dE)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	at = o + 16
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto ad
	}
	av = au
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = av
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	h = u + base.I32_trunc_sat_f64_u(eo)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = en
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = em
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = el
	dG = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(dG)
	aw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	if aw != 0 {
		goto af
	}
	dH = Fn2581(m, 104080)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(dH)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	Fn1456(m, b+1408, b+320, 1067120, b+304)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
ag:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	Fn2612(m, b+1200, b+288, 97888, 1302056)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if s != 67 {
		goto p
	}
	i = base.I32_trunc_sat_f64_u(k)
	dL = *(*int32)(unsafe.Add(a, _consts[18]))
	if dL != i {
		goto ah
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dM
ah:
	dN = *(*int32)(unsafe.Add(a, _consts[20]))
	if dN != i {
		goto ai
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dO
ai:
	dP = *(*int32)(unsafe.Add(a, _consts[22]))
	if dP != i {
		goto aj
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dQ
aj:
	dR = *(*int32)(unsafe.Add(a, _consts[24]))
	if dR != i {
		goto ak
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dS
ak:
	dT = *(*int32)(unsafe.Add(a, _consts[26]))
	if dT != i {
		goto al
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = dU
al:
	dV = *(*int32)(unsafe.Add(a, _consts[28]))
	if dV != i {
		goto am
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = dW
am:
	dX = *(*int32)(unsafe.Add(a, _consts[30]))
	if dX != i {
		goto an
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = dY
an:
	dZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if dZ != i {
		goto p
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = d0
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b1
	Fn1682(m, b+944, b+272, b+256, b+240)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if d2 != 7 {
		goto b
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(ep) != 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	Fn2612(m, b+1168, b+224, 69736, 1302128)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	aj = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	Fn1682(m, l3, b+208, b+192, b+176)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	al = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	Fn283(m, b+1408, l1, b+160, b+144, b+128)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(d)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = eq
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = am
	an = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = an
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ao
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn1685(m, b+1376, b+112, b+96, b+80)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	Fn2612(m, b+1152, b+64, 88264, 1302200)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	Fn2612(m, b+1136, b+48, 97288, 1302272)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn1682(m, b+1408, b+32, b+16, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
T:
	if t == 0 {
		goto h
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bN
	dh = Fn2487(m, b+368)
	a = m.M
	if dh != 0 {
		goto b
	}
	goto h
ab:
	dD = Fn2503(m, as, 7)
	a = m.M
	o = dD
	goto ac
ad:
	av = at
	goto ae
af:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aw)
	goto ag
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, j, aC, aD, aE, aF, aG, aH, o, p, aI, aJ, aK, aL, q, r int64
	var aM, aN, s, aO, aP, t, aQ, aR, u, v, aS, aT, w, aU, aV, aW int64
	var aX, aY, aZ, x, a0, a1, y, a2, a3, a4, z, A, a5, a6, a7, a8 int64
	var B, C, D, E, a9, ba, bb, bc, F, G, H, bd, be, bf, I, bg int64
	var bh, bi, J, bj, bk, K, L, N, O, bl, bm, bn, bo, bp, bq, br int64
	var bs, P, Q, bt, bu, bv, bw, bx, by, bz, bA, R, S, T, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, U, V, bQ int64
	var bR, bS, bT, W, X, Y, bU, bV, bW, bX, bY, Z, aa, ab, ac, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ad, ae, af int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, ag, ah, ai, co, cp int64
	var cq, cr, cs, aj int64
	var ct, b, f, ak, al, k, g, cu, cv, cw, cx, d, cy, am, cz, an int32
	var cA, e, cB, ao, cC, ap, aq, cD, cE, cF, l, cG, cH, n, cI, cJ int32
	var cK, cL, cM, ar, cN, cO, cP, cQ, cR, cS, cT, as, cU, cV, at, cW int32
	var cX, cY, cZ, c0, c1, h, c2, i, au, c3, c4, av, c5, c6, c7, c8 int32
	var c9, aw, da, db, dc, dd, de, df, ax, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp int32
	var dq, dr, ds, ay, az, dt, du, dv, dw, aA, aB, dx float64
	c = 0
	ct = m.G0
	b = ct - 1616
	m.G0 = b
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
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[1]))))
	k = ak * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	if uint32(cu) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2]))) = g + al
	cv = *(*int32)(unsafe.Add(a, _consts[4]))
	cw = 37
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(g)>>4)))) = uint8(cw)
	d = g
j:
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cy+d))) = l1
	am = 0
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	an = cz + d + am
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+16)) = uint8(am)
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cA+d)+4)) = 1
	e = f + d
	dq = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dq
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto b
	}
	cB = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	if ao == cB {
		goto b
	}
	if uint32(d) < uint32(ao) {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = int32(uint32(d) >> 5)
	aq = cC + ap&134217472 + ap&224
	aC = *(*int64)(unsafe.Add(a, uint32(aq)))
	aD = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	if aC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aD^-1) == 0 {
		goto b
	}
k:
	cD = *(*int32)(unsafe.Add(a, _consts[8]))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(d)>>9)))) = uint8(cE)
b:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aH
	Fn2612(m, b+1536, b+1056, 97888, 1448936)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 6 {
		goto c
	}
	dr = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dr) == 0) != 0 {
		goto c
	}
	if l|128 == 195 {
		goto c
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	p = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o
	Fn1127(m, b+1520, b+1040, b+1024)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
l:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = q
	r = 4682397810232918016
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aN
	Fn1168(m, b+1504, b+1008, b+992)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if n < 6 {
		goto d
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ds) == 0) != 0 {
		goto d
	}
	if n|128 == 195 {
		goto d
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aP
	t = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = s
	Fn1127(m, b+1488, b+976, b+960)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
m:
	u = j & 4294967295
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = v
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aT
	w = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = v
	Fn1168(m, b+1472, b+944, b+928)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aW
	Fn1682(m, l3, b+912, b+896, b+880)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(x+-1) {
		goto n
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto f
	}
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a8
	Fn2612(m, b+1456, b+784, 69736, 1449080)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = D
	E = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a9
	Fn1682(m, b+1600, b+768, b+752, b+736)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bc
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = F
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	as = f + cT
	dv = *(*float64)(unsafe.Add(a, uint32(as)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dv
	G = int64(*(*uint8)(unsafe.Add(a, uint32(as)+800)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = H
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	Fn1685(m, b+1600, b+720, b+704, b+688)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	at = f + cV
	I = int64(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = I
	dw = *(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dw
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if I != 6 {
		goto o
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
	Fn1507(m, b+1184, b+592)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(J+-1) {
		goto p
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto e
	}
h:
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	h = Fn2481(m, c1, 72)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	i = f + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	au = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	Fn2575(m, h, au, b+480)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(h)
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bD
	Fn1138(m, b+1376, b+464, b+448, b+432)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bF
r:
	av = base.B2i32(bg != 0)
	if av == 0 {
		goto s
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bJ
	Fn1531(m, b+1600, b+416, 98336, b+400, 1449224, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bL
	if av == 0 {
		goto t
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	Fn1531(m, b+1360, b+384, 98320, b+368, 1449296, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	U = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bT
	Fn283(m, b+1600, c7, b+352, b+336, b+320)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = W
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = X
	aw = f + c9
	dx = *(*float64)(unsafe.Add(a, uint32(aw)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = dx
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Y
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn1685(m, b+1568, b+304, b+288, b+272)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bY
	Fn2612(m, b+1600, b+256, 88264, 1449368)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	Fn2612(m, b+1600, b+240, 97288, 1449440)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	Fn1682(m, b+1600, b+224, b+208, b+192)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
u:
	if u == 0 {
		goto v
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	Fn1531(m, b+1552, b+176, 73176, b+160, 1449512, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	Fn2612(m, b+1600, b+144, 82112, 1449584)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cc
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	dg = Fn2579(m, ax+811, d)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ad
	ae = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(dg)
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cf
	Fn1689(m, b+1600, b+128, b+112, b+96, b+80)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	Fn2612(m, b+1600, b+64, 82112, 1449728)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cn
	dk = Fn2579(m, ax+812, d)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ag
	ah = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(dk)
	co = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	Fn1689(m, b+1600, b+48, b+32, b+16, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
w:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 1616
	return
i:
	cx = Fn2503(m, al, 37)
	a = m.M
	d = cx
	goto j
a:
	return
c:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aL
	goto l
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aR
	goto m
v:
	Fn2501(m, 42, 67560)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2501(m, 42, 67560)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 67560)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = f + cM
	y = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+800)))
	dt = *(*float64)(unsafe.Add(a, uint32(ar)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = y
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a2
	Fn1683(m, b+1248, b+848, b+832)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if cO != 2 {
		goto x
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(du) == 1 {
		goto u
	}
x:
	if u == 0 {
		goto y
	}
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = z
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = A
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	Fn1531(m, b+1440, b+816, 98264, b+800, 1449008, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto w
n:
	if x == 0 {
		goto g
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a1
	cL = Fn2487(m, b+864)
	a = m.M
	if cL == 0 {
		goto g
	}
	goto f
y:
	Fn2501(m, 42, 67560)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	Fn2612(m, b+1328, b+672, 69336, 1480904)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	Fn1689(m, b+1392, b+656, b+640, b+624, b+608)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto r
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	Fn2612(m, b+1344, b+560, 69336, 1449152)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	Fn1689(m, b+1376, b+544, b+528, b+512, b+496)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto q
p:
	if J == 0 {
		goto h
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	cW = Fn2487(m, b+576)
	a = m.M
	if cW == 0 {
		goto h
	}
	goto e
	goto e
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, S, aW, aX, aY, aZ, a0, T, a1, a2, U, h, V, W, a3, a4 int64
	var a5, a6, a7, a8, a9, r, X, Y, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, z, bo, bp, A, Z, B, bq, br, bs, bt int64
	var bu, bv, aa, bw, bx, by, bz, bA, bB, bC, bD, ab, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ac, bT, bU, bV, ad int64
	var ae, bW, bX, bY, af, bZ, b0, ag, ah, ai, b1, b2, b3, aj, b4, b5 int64
	var ak, al, am, b6, b7, b8, b9, ca, cb, s, an, ao, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, ap, cq, cr, cs, C, ct int64
	var cu, cv, l, cw, cx, cy, cz, aq, t, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI int64
	var cJ, b, n, c, cK, cL, D, i, cM, cN, d, ar, E, cO, cP, cQ int32
	var as, cR, cS, cT, cU, cV, F, u, j, cW, cX, cY, cZ, c0, at, c1 int32
	var au, av, G, v, c2, c3, c4, c5, w, c6, c7, x, aw, ax, ay, e int32
	var az, c8, aA, c9, da, db, dc, dd, de, df, dg, dh, aB, di, dj, aC int32
	var dk, dl, aD, dm, aE, aF, dn, y, H, do, dp, dq, dr, ds, dt, aG int32
	var du, dv, dw, I, dx, dy, dz, J, dA, dB, dC, dD, K, L, N int32
	var dE, dF, dG, aH, dH, dI, dJ, dK, dL, dM, O, k, g, dN, dO, P float64
	var aI, dP, dQ, dR, dS, dT, dU, aJ, dV, aK, dW, aL, aM, dX, aN, aO float64
	var aP, o, aQ, Q, aR, dY, dZ, d0, d1, aS, d2, d3, p, aT, d4, q float64
	var aU, R, aV, d5, d6 float64
	_, _ = cW, cX
	f = 0
	cJ = m.G0
	b = cJ - 1024
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	c = n + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	dE = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = S
	aW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aW
	Fn2612(m, b+928, b+736, 70936, 1093976)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	Fn1693(m, b+960, b+720, b+704)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	D = base.I32_wrap_i64(T)
	if D != 33 {
		goto B
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a2
	i = b + 832
	cM = 0
	cN = m.G0
	d = cN - 48
	m.G0 = d
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	dF = *(*float64)(unsafe.Add(a, uint32(b+688)))
	E = ar + base.I32_trunc_sat_f64_u(dF)
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if cO == cM {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cP != 0 {
		goto D
	}
C:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = U
d:
	W = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	as = base.I32_wrap_i64(W)
	if as == 33 {
		goto E
	}
	if as != 6 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665034322607079424
j:
	m.G0 = d + 48
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a7
	cR = Fn2593(m, b+672, 7576, 6)
	a = m.M
	aH = base.F64_convert_i32_s(cR)
G:
	if base.F64_eq(aH, float64(0)) != 0 {
		goto k
	}
	if T&4294967295 != 7 {
		goto H
	}
	dH = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(dH) == 0 {
		goto k
	}
H:
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	Fn2612(m, b+1008, b+656, 71744, 1094048)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = X
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l6))) = X
	if base.I32_wrap_i64(r) != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 0
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Y
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if ba != Y {
		goto I
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_gt(dI, float64(0)) != 0 {
		goto m
	}
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+960))
	z = bn
	O = dM
n:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l6))) = O
	F = l6
J:
	bo = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bp
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if A != 1 {
		goto K
	}
	if base.F64_ne(k, float64(1)) != 0 {
		goto L
	}
	g = float64(-1)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = g
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if B != Z {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	dN = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_add(dN, g)
N:
	dO = *(*float64)(unsafe.Add(a, uint32(c)+392))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dO
	if aa != 1 {
		goto O
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bx
P:
	P = *(*float64)(unsafe.Add(a, uint32(b)+992))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(c0)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = base.F64_add(P, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = P
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	aI = *(*float64)(unsafe.Add(a, uint32(l6)))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	at = b + 896
	c1 = 6
	au = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[1]))))
	G = au * 12
	v = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	if uint32(c2) <= uint32(v) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))) = v + av
	c3 = *(*int32)(unsafe.Add(a, _consts[4]))
	c4 = 7
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(v)>>4)))) = uint8(c4)
	w = v
R:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_u(w)
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	x = c7 + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(c1)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(c6)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aw = w + 16
	ax = 2147483647
	if uint32(aw) < uint32(ax) {
		goto S
	}
	ay = ax
T:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ay
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	e = n + base.I32_trunc_sat_f64_u(dQ)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = P
	dR = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dR
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aI
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = dP
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = -4616189618054758400
	c8 = 6
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(c8)
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	if aA != 0 {
		goto U
	}
	c9 = Fn2581(m, 71760)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(c9)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	Fn1456(m, b+1008, b+528, 1054448, b+512)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
V:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if bJ != 1 {
		goto o
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bK != 1 {
		goto o
	}
	dS = *(*float64)(unsafe.Add(a, uint32(l6)))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_gt(dS, dT) != 0 {
		goto p
	}
W:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cp
	Fn1531(m, b+1008, b+464, 71040, b+448, 1054592, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	d3 = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	cq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	Fn401(m, b+1008, b, b+432, b+416)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	p = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = p
	C = base.I64_extend_i32_u(I) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = C
	if 1 < uint32((I+-1)&255) {
		goto X
	}
	aT = float64(0)
	if base.F64_gt(p, aT)|base.F64_lt(p, aT) != 1 {
		goto e
	}
	l = C
	q = p
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	if 1 < uint64(l+-1) {
		goto Y
	}
	aU = float64(0)
	if base.F64_gt(q, aU)|base.F64_lt(q, aU) != 1 {
		goto f
	}
c:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dD == 0 {
		goto Z
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	K = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L < 6 {
		goto r
	}
	if L&2147483519 == 67 {
		goto r
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d6) != 0) != 0 {
		N = K
		goto aa
	}
r:
	N = b
aa:
	cF = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
ab:
	m.G0 = b + 1024
	return
a:
	return
B:
	aH = base.F64_convert_i32_u(base.B2i32(2 < uint32(D&-5)) & base.B2i32(D&-129 != 67))
	goto G
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = *(*int64)(unsafe.Add(a, uint32(ar+cQ)))
	if h == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = V
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = V
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
F:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665051914793123840
	goto j
E:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a5
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	dG = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dG))
	goto j
k:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l6))) = bm
	F = b + 960
	goto J
m:
	if r != 1 {
		goto s
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bf != 1 {
		goto s
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dK = *(*float64)(unsafe.Add(a, uint32(l6)))
	z = 1
	O = base.F64_add(dJ, dK)
	goto n
I:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
	cT = Fn2606(m, b+640, b+624)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != -1 {
		goto l
	}
	goto m
s:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	Fn1501(m, b+1008, b+608, b+592)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	z = bk
	O = dL
	goto n
g:
	g = float64(5000)
	goto b
t:
	if j != 1 {
		goto g
	}
	if u != 4 {
		goto g
	}
	g = float64(10000)
	goto b
ac:
	if base.F64_ne(k, float64(4)) != 0 {
		goto g
	}
	g = float64(10000)
	goto b
u:
	cX = base.B2i32(j != 1)
	if j != 1 {
		goto t
	}
	if u != 5 {
		goto t
	}
	g = float64(1.073741823e+09)
	goto b
ad:
	if base.F64_ne(k, float64(5)) != 0 {
		goto ac
	}
	g = float64(1.073741823e+09)
	goto b
v:
	if j != 1 {
		goto u
	}
	if u != 2 {
		goto u
	}
	g = float64(250)
	goto b
L:
	if base.F64_ne(k, float64(2)) != 0 {
		goto ad
	}
	g = float64(250)
	goto b
K:
	u = base.I32_trunc_sat_f64_u(k)
	j = base.I32_wrap_i64(A)
	cW = base.B2i32(j != 1)
	if j != 1 {
		goto v
	}
	if u != 1 {
		goto v
	}
	g = float64(-1)
	goto b
M:
	bq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	Fn1501(m, b+1008, b+576, b+560)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bv
	goto N
O:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bz
	Fn989(m, b+992, b+544)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto P
Q:
	c5 = Fn2503(m, av, 7)
	a = m.M
	w = c5
	goto R
S:
	ay = aw
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aA)
	goto V
p:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	Fn1531(m, b+1008, b+320, 71040, b+304, 1054520, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	dU = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	bT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	Fn401(m, b+1008, b, b+288, b+272)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+72))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aJ
	if ad != 72 {
		goto ae
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(aJ))))
	aB = 0
	aK = base.F64_convert_i32_u(dg)
af:
	if aB != 0 {
		goto w
	}
	if base.F64_ne(aK, float64(0)) != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
ag:
	aM = *(*float64)(unsafe.Add(a, uint32(c)+56))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aM
	if ah != 72 {
		goto ah
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(aM))))
	aD = 0
	aN = base.F64_convert_i32_u(dk)
ai:
	if aD != 0 {
		goto x
	}
	if base.F64_ne(aN, float64(0)) != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 0
aj:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+896))
	al = *(*int64)(unsafe.Add(a, uint32(b)+792))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+784))
	am = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if am != 1 {
		goto ak
	}
	y = base.B2i32(al == 1) & base.F64_eq(aO, aP)
h:
	o = base.F64_convert_i32_s(y)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = o
	aQ = float64(0)
	if base.F64_gt(o, aQ)|base.F64_lt(o, aQ) != 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	Q = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(H) & 255
	if 1 < uint32((H+-1)&255) {
		goto al
	}
	aR = float64(0)
	if base.F64_gt(Q, aR)|base.F64_lt(Q, aR) == 1 {
		goto z
	}
A:
	dr = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(dr)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 4607182418800017408
am:
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ce
	d0 = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d0
	if B == 1 {
		aS = aI
		goto an
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	Fn1001(m, b+1008, b+64)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aS = d1
an:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if ch == 1 {
		aG = b + 960
		goto ao
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	Fn1001(m, b+992, b+48)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aG = b + 992
ao:
	d2 = *(*float64)(unsafe.Add(a, uint32(aG)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	Fn406(m, b+896, l1, b+32, base.F64_sub(aS, d2))
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto c
o:
	bL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bO
	dc = Fn2606(m, b+496, b+480)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 1 {
		goto W
	}
	goto p
ae:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	Fn1690(m, b+1008, b+256)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aB = base.B2i32(bY != 1)
	aK = dV
	goto af
w:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = af
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn1683(m, b+800, b+240, b+224)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if dj != 7 {
		o = float64(0)
		goto y
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aC = base.I32_trunc_sat_f64_u(dW)
	if aC == 0 {
		goto ag
	}
	if aC != 0 {
		goto ap
	}
	aL = float64(1)
aq:
	o = aL
	goto y
ap:
	aL = float64(0)
	goto aq
ah:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	Fn1690(m, b+1008, b+208)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aD = base.B2i32(b3 != 1)
	aN = dX
	goto ai
x:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn1683(m, b+784, b+192, b+176)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aj
ak:
	aE = base.I32_wrap_i64(al)
	aF = base.I32_wrap_i64(am)
	if aF&-129 != 67 {
		goto ar
	}
	if aE&-129 == 67 {
		b6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
		dn = Fn2594(m, b+160, b+144)
		a = m.M
		y = dn
		goto h
	}
ar:
	if aF != aE {
		y = 0
		goto h
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aO) == base.I32_trunc_sat_f64_u(aP))
	goto h
z:
	dY = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dY
	dZ = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dZ
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	cc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	Fn1682(m, b+1008, b+112, b+96, b+80)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(dq)
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = -4616189618054758400
	goto am
al:
	if H&255 == 0 {
		goto A
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	do = Fn2487(m, b+128)
	a = m.M
	if do == 0 {
		goto A
	}
	goto z
e:
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	d4 = *(*float64)(unsafe.Add(a, uint32(c)+264))
	l = cv
	q = d4
	goto q
X:
	if I&255 == 0 {
		goto e
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	dx = Fn2487(m, b+400)
	a = m.M
	if dx != 0 {
		l = C
		q = p
		goto q
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	dz = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(dz)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4607182418800017408
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto as
	}
	aV = float64(0)
	if base.F64_gt(R, aV)|base.F64_lt(R, aV) != 1 {
		goto i
	}
	goto c
Y:
	if l == 0 {
		goto f
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cx
	dy = Fn2487(m, b+384)
	a = m.M
	if dy != 0 {
		goto c
	}
	goto f
i:
	dB = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(dB)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4607182418800017408
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = d5
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aq
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	cA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	Fn1693(m, b+1008, b+352, b+336)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto c
as:
	if J&255 == 0 {
		goto i
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	dA = Fn2487(m, b+368)
	a = m.M
	if dA != 0 {
		goto c
	}
	goto i
Z:
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
	goto ab
}
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, aY, aZ, D, a0, E, a1, a2, a3, F, a4, a5, G, a6, a7, a8 int64
	var a9, ba, H, I, bb, bc, J, K, bd, be, L, N, bf, bg, O, P int64
	var bh, bi, Q, R, bj, bk, S, T, bl, bm, U, V, bn, bo, W, X int64
	var bp, bq, Y, Z, br, bs, aa, ab, bt, bu, ac, ad, bv, bw, bx, by int64
	var u, bz, bA, bB, ae, bC, bD, bE, af, ag, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, ah, bN, bO, ai, bP, bQ, bR, bS, aj, j, ak, al, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, am, k, an, ao, b2, b3, b4, b5, b6 int64
	var ap, aq, b7, b8, b9, ca, i, ar, as, at, cb, au, av, g, cc, cd int64
	var ce, cf int64
	var cg, b, ch, v, aw, ci, cj, ck, h, f, cl, cm, cn, ax, co, cp int32
	var cq, ay, cr, cs, ct, az, cu, cv, cw, aA, cx, cy, cz, aB, cA, cB int32
	var cC, cD, aC, cE, cF, cG, cH, aD, cI, cJ, cK, aE, cL, cM, cN, aF int32
	var cO, cP, cQ, w, cR, cS, cT, cU, cV, cW, x, cX, p, n, cY, cZ int32
	var d, aG, y, c0, c1, c2, aH, c3, o, c4, c5, e, aI, z, c6, c7 int32
	var c8, aJ, aK, aL, aM, A, r, c9, da, db, l, s, aN, dc, dd, de int32
	var df, dg, dh int32
	var di, dj, aO, aP, dk, dl, aQ, aR, B, q, aS, t, aT, aU, c, aV float64
	var aW, aX, dm, dn, do, dp float64
	C = 0
	cg = m.G0
	b = cg - 1264
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = C
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aZ
	Fn2612(m, b+1232, b+816, 87856, 1167056)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = D
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a0
	if base.I32_wrap_i64(D) != 7 {
		goto k
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(di) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 1264
	return
b:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = v + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+704)))
	dj = *(*float64)(unsafe.Add(a, uint32(aw)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = E
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a3
	Fn1683(m, b+1184, b+800, b+784)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(F+-1) {
		goto t
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto i
	}
l:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = G
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a6
	if base.I32_wrap_i64(G) != 7 {
		goto m
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(dk) != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 0
	goto l
t:
	if F == 0 {
		goto i
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a5
	cj = Fn2487(m, b+768)
	a = m.M
	if cj != 0 {
		goto l
	}
	goto i
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	Fn1683(m, b+1248, b+752, b+736)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h|128 != 195 {
		c = float64(0)
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = v + base.I32_trunc_sat_f64_u(dl)
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cl + -7 {
	case 0:
		goto u
	default:
		c = float64(0)
	case 2:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 9:
		goto A
	case 11:
		goto B
	case 13:
		goto C
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	aV = float64(0)
	if base.F64_gt(c, aV)|base.F64_lt(c, aV) != 1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
c:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	Fn2612(m, b+992, b+368, 88216, 1167128)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = u
	bz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bz
	if 1 < uint64(u+-1) {
		goto E
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aR = float64(0)
	w = base.F64_gt(aQ, aR) | base.F64_lt(aQ, aR) ^ 1
n:
	ae = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	B = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = B
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bC
	q = float64(0)
	if base.F64_gt(B, q)|base.F64_lt(B, q) != 0 {
		goto F
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	Fn2612(m, b+992, b+336, 68448, 1167200)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	cS = Fn2593(m, b+320, 82976, 6)
	a = m.M
	if cS != 0 {
		t = q
		goto j
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	cT = Fn2593(m, b+304, 30872, 5)
	a = m.M
	if cT != 0 {
		t = q
		goto j
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	cU = Fn2593(m, b+288, 89432, 6)
	a = m.M
	if cU != 0 {
		t = q
		goto j
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	cV = Fn2593(m, b+272, 93288, 8)
	a = m.M
	if cV != 0 {
		goto G
	}
	aS = float64(1)
H:
	t = aS
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = t
F:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(ah+-1) {
		goto I
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aU = float64(0)
	x = base.F64_gt(aT, aU) | base.F64_lt(aT, aU) ^ 1
o:
	c = base.F64_convert_i32_u(x)
	goto a
x:
	if h != 195 {
		goto J
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aF = cM
K:
	if aF != 111 {
		c = float64(0)
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ac
	ad = 4681241673756311552
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ad
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	cO = Fn2594(m, b+720, b+704)
	a = m.M
	if cO == 0 {
		c = float64(0)
		goto a
	}
	goto c
A:
	if h != 195 {
		goto L
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aE = cJ
M:
	if aE != 111 {
		c = float64(0)
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aa
	ab = 4681240024488869888
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ab
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	cL = Fn2594(m, b+688, b+672)
	a = m.M
	if cL != 0 {
		goto c
	}
	c = float64(0)
	goto a
v:
	if h != 195 {
		goto N
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aD = cG
O:
	if aD != 111 {
		c = float64(0)
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Z = 4681238924977242112
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Z
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	cI = Fn2594(m, b+656, b+640)
	a = m.M
	if cI != 0 {
		goto c
	}
	c = float64(0)
	goto a
B:
	if h != 195 {
		goto P
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aC = cC
Q:
	if aC != 111 {
		c = float64(0)
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	V = 4681235626442358784
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	cE = Fn2594(m, b+624, b+608)
	a = m.M
	if cE != 0 {
		goto c
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	X = 4681237275709800448
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = X
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	cF = Fn2594(m, b+592, b+576)
	a = m.M
	if cF != 0 {
		goto c
	}
	c = float64(0)
	goto a
w:
	if h != 195 {
		goto R
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aB = cy
S:
	if aB != 111 {
		c = float64(0)
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	R = 4681233427419103232
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = R
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	cA = Fn2594(m, b+560, b+544)
	a = m.M
	if cA != 0 {
		goto c
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	T = 4681234526930731008
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = T
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	cB = Fn2594(m, b+528, b+512)
	a = m.M
	if cB != 0 {
		goto c
	}
	c = float64(0)
	goto a
C:
	if h != 195 {
		goto T
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aA = cv
U:
	if aA != 111 {
		c = float64(0)
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	P = 4681231778151661568
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	cx = Fn2594(m, b+496, b+480)
	a = m.M
	if cx != 0 {
		goto c
	}
	c = float64(0)
	goto a
y:
	if h != 195 {
		goto V
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	az = cs
W:
	if az != 111 {
		c = float64(0)
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	N = 4681230128884219904
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	cu = Fn2594(m, b+464, b+448)
	a = m.M
	if cu != 0 {
		goto c
	}
	c = float64(0)
	goto a
z:
	if h != 195 {
		goto X
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ay = cp
Y:
	if ay != 111 {
		c = float64(0)
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = J
	K = 4681228479616778240
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = K
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	cr = Fn2594(m, b+432, b+416)
	a = m.M
	if cr != 0 {
		goto c
	}
	c = float64(0)
	goto a
u:
	if h != 195 {
		goto Z
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ax = cm
aa:
	if ax != 111 {
		c = float64(0)
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = H
	I = 4681098737244700672
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = I
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	co = Fn2594(m, b+400, b+384)
	a = m.M
	if co != 0 {
		goto c
	}
	c = float64(0)
	goto a
Z:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ax = cn
	goto aa
X:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ay = cq
	goto Y
V:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	az = ct
	goto W
T:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aA = cw
	goto U
R:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aB = cz
	goto S
P:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aC = cD
	goto Q
N:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aD = cH
	goto O
L:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aE = cK
	goto M
J:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aF = cN
	goto K
E:
	if base.B2i32(u == 0) != 0 {
		w = 1
		goto n
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	cQ = Fn2487(m, b+352)
	a = m.M
	w = base.B2i32(cQ == 0)
	goto n
G:
	aS = float64(0)
	goto H
I:
	if base.B2i32(ah == 0) != 0 {
		x = 1
		goto o
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	cW = Fn2487(m, b+256)
	a = m.M
	x = base.B2i32(cW == 0)
	goto o
D:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(ai+-1) {
		goto ab
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto p
	}
e:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto h
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if p == 6 {
		goto e
	}
	if p != 33 {
		goto ac
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	n = b + 976
	cY = 0
	cZ = m.G0
	d = cZ - 48
	m.G0 = d
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	dm = *(*float64)(unsafe.Add(a, uint32(b+224)))
	y = aG + base.I32_trunc_sat_f64_u(dm)
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c0 == cY {
		goto ad
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if c1 != 0 {
		goto ae
	}
ad:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
f:
	al = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	bT = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bT
	aH = base.I32_wrap_i64(al)
	if aH == 33 {
		goto af
	}
	if aH != 6 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
q:
	m.G0 = d + 48
	bW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	c3 = Fn2593(m, b+208, 7560, 8)
	a = m.M
	if c3 != 0 {
		goto e
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b1
	o = b + 1200
	c4 = 0
	c5 = m.G0
	e = c5 - 48
	m.G0 = e
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	do = *(*float64)(unsafe.Add(a, uint32(b+192)))
	z = aI + base.I32_trunc_sat_f64_u(do)
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if c6 == c4 {
		goto ah
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if c7 != 0 {
		goto ai
	}
ah:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
g:
	ao = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b2
	aJ = base.I32_wrap_i64(ao)
	if aJ == 33 {
		goto aj
	}
	if aJ != 6 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665034322607079424
r:
	m.G0 = e + 48
d:
	aK = 72
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[1]))))
	A = aL * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	if uint32(c9) <= uint32(r) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2]))) = r + aM
	da = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(r)>>4)))) = uint8(aK)
	l = r
am:
	s = v + l
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l + 16
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	ap = 4642331606516760576
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn2574(m, l, aN, b+176)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	Fn2575(m, l, 1, b+160)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	Fn2575(m, l, 2, b+144)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i
	ar = 4642331606516760576
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	Fn776(m, b+992, b+128, b+112, b+96, b+80)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = av
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	Fn984(m, b+880, b+64, b+48, b+32, b+16)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	Fn2499(m, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if ai == 0 {
		goto e
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	cX = Fn2487(m, b+240)
	a = m.M
	if cX == 0 {
		goto e
	}
	goto p
ac:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b6
	switch p {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3, 4:
		goto s
	case 5:
		goto aq
	default:
	}
	if p == 67 {
		goto ar
	}
	if p != 195 {
		goto s
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4642648265865560064
	goto d
ae:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(aG+c2)))
	if j == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn2482(m, d+32, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
ag:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto q
af:
	bU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bV
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	dn = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dn))
	goto q
ai:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(aI+c8)))
	if k == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = an
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = an
		goto g
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
		goto g
	}
	if k&4398046511104 != 0 {
		Fn2482(m, e+32, k)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
ak:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665051914793123840
	goto r
aj:
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b4
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	dp = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dp))
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4665051914793123840
	goto d
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4679407688361181184
	goto d
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4657900691166068736
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4679406588849553408
	goto d
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4658340495817179136
	goto d
al:
	db = Fn2503(m, aM, aK)
	a = m.M
	l = db
	goto am
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var d, C, o, e, p, aG, aH, aI, aJ, aK, aL, O, aM, aN, aO, aP int64
	var aQ, aR, P, Q, R, S, x, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, T, a4, a5, a6, a7, a8, a9, ba, U, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, D, bs, bt int64
	var bu, bv, bw, bx, by, bz, V, W, X, Y, y, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, E, bK, bL, q, bM, bN, Z, aa, bO, bP, bQ int64
	var bR, bS, bT, ab, bU, bV, ac, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, ad, b9, ca, cb, cc, cd, ce, cf, cg, ch, ae, ci int64
	var cj, ck, cl, af, cm, z, cn, co, cp, cq, cr, cs, v, ct, cu, r int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, F, cF, ag, cG, cH, g int64
	var h, k, cI, cJ, ah, ai, aj, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var ak, al, cS, f, s, c, cT, cU, cV, cW, cX, am, an, ao, G, ap float64
	var aq, t, u, cY, cZ, ar, c0, c1, c2, as, c3, c4, c5, at, au, H float64
	var av, w, aw, ax, ay, i, j, l, az, aA, aB, c6 float64
	var c7, b, c8, c9, da, I, n, db, dc, dd, aC, de, df, dg, dh, di int32
	var dj, dk, dl, A, dm, B, aD, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, J, dC, dD, aE, dE, dF, dG, dH, dI, dJ int32
	var dK, aF, dL, dM, dN, dO, dP, dQ, dR, dS, K, L, N int32
	_ = c9
	d = 0
	ak = float64(0)
	c7 = m.G0
	b = c7 - 1312
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	al = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	c8 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c8 != 7 {
		goto p
	}
	cS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cS) == 0 {
		ai = d
		aj = C
		aA = ak
		aB = al
		goto q
	}
p:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[12]))
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	n = I + l2
	db = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	o = d
	e = C
	f = ak
	s = al
	c = float64(0)
	p = 0
g:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aH
	Fn2612(m, b+1296, b+1008, 87784, 1335536)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if aI != 1 {
		goto h
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_ne(cT, float64(5)) != 0 {
		goto h
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aK
	Fn2612(m, b+1296, b+992, 87856, 1335608)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aL
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = cU
	cV = *(*float64)(unsafe.Add(a, uint32(l8)))
	aC = base.I32_trunc_sat_f64_u(cV)
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if O != 7 {
		goto r
	}
	if aC == 0 {
		goto s
	}
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aN
	Fn2612(m, b+1280, b+976, 103904, 1335680)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aR
	Fn1693(m, b+1296, b+960, b+944)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	P = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Q
	Fn1510(m, b+1264, b+928, -1907177079)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = S
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aT
	Fn1682(m, b+1264, b+912, b+896, b+880)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aZ
	Fn461(m, b+1184, b+864, b+848, b+832)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if O != 72 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I+aC)+12))
	if dj == 0 {
		goto u
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a3
	Fn2612(m, b+1296, b+752, 68512, 1336904)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cW
	T = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	Fn1682(m, b+1168, b+736, b+720, b+704)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
i:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = br
	Fn2612(m, b+1296, b+640, 82616, 1336976)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = D
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cX
	if 1 < uint64(D+-1) {
		goto v
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto d
	}
	q = e
	t = f
	u = c
c:
	dA = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+3632)) = uint8(dA)
	*(*int64)(unsafe.Add(a, uint32(n)+3624)) = 4607182418800017408
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3664)))
	if dB != 1 {
		goto j
	}
	cY = *(*float64)(unsafe.Add(a, uint32(n)+3656))
	if base.F64_ne(cY, float64(0)) != 0 {
		goto j
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bN
k:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	Fn462(m, b+1296, b+320, b+304, b+288)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(n)+3656))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = c1
	if ad != 1 {
		goto w
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ca
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	as = base.F64_add(c2, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = as
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+3664)) = uint8(dH)
	*(*float64)(unsafe.Add(a, uint32(n)+3656)) = as
	g = o
	h = q
	i = t
	j = s
	l = u
	k = p
b:
	cI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	Fn2612(m, b+1296, b+32, 87808, 1338560)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ah
	*(*float64)(unsafe.Add(a, uint32(l5))) = az
	if base.I32_wrap_i64(ah) != 7 {
		o = g
		e = h
		f = i
		s = j
		c = l
		p = k
		goto g
	}
	if base.I32_trunc_sat_f64_u(az) != 0 {
		o = g
		e = h
		f = i
		s = j
		c = l
		p = k
		goto g
	}
	ai = g
	aj = h
	aA = i
	aB = j
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aB
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dS == 0 {
		goto y
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	K = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L < 6 {
		goto l
	}
	if L&2147483519 == 67 {
		goto l
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c6) != 0) != 0 {
		N = K
		goto z
	}
l:
	N = b
z:
	cO = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
A:
	m.G0 = b + 1312
	return
a:
	return
h:
	cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	Fn2612(m, b+1296, b+256, 87784, 1338272)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if cf != 1 {
		goto m
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_ne(c3, float64(22)) != 0 {
		goto m
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	Fn2612(m, b+1296, b+240, 87936, 1338344)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ae
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ci
	if base.I32_wrap_i64(ae) != 7 {
		g = o
		h = e
		i = f
		j = s
		l = c
		k = p
		goto b
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.I32_trunc_sat_f64_u(c4) != 0 {
		g = o
		h = e
		i = f
		j = s
		l = c
		k = p
		goto b
	}
m:
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	Fn2612(m, b+1296, b+224, 87784, 1338416)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cl
	af = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aF = base.B2i32(af == 1) & base.F64_eq(c5, float64(30))
	at = base.F64_convert_i32_u(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = at
	if aF != 1 {
		H = at
		goto B
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cm
	z = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = z
	au = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = au
	if 2 <= uint64(z+-1) {
		goto C
	}
	H = au
B:
	av = float64(0)
	if base.F64_gt(H, av)|base.F64_lt(H, av) != 1 {
		goto e
	}
	g = o
	h = e
	i = f
	j = s
	l = c
	k = p
	goto b
d:
	aq = float64(1)
	q = 2
	t = aq
	u = aq
	goto c
s:
	ao = float64(0)
	if base.F64_gt(c, ao)|base.F64_lt(c, ao) != 0 {
		q = e
		t = f
		u = c
		goto c
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	Fn2612(m, b+1280, b+608, 103904, 1335680)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	Fn1693(m, b+1296, b+592, b+576)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	V = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	Fn1510(m, b+1264, b+560, -1907177079)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Y
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	Fn1682(m, b+1264, b+544, b+528, b+512)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	Fn461(m, b+1168, b+496, b+480, b+464)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	Fn2612(m, b+1152, b+448, 82616, 1337048)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	E = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = G
	if 1 < uint64(E+-1) {
		goto D
	}
	ap = float64(0)
	if base.F64_gt(G, ap)|base.F64_lt(G, ap) == 1 {
		goto d
	}
	q = e
	t = f
	u = c
	goto c
t:
	bg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bj
	Fn2612(m, b+1120, b+816, 68512, 1478888)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l8)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bm
	Fn1682(m, b+1296, b+800, b+784, b+768)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto i
u:
	A = Fn2481(m, db, 72)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	B = I + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	Fn2575(m, A, aD, b+688)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(A)
	bb = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l8)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	Fn1136(m, b+1296, b+672, b+656)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bf
	goto i
v:
	if D == 0 {
		q = e
		t = f
		u = c
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bt
	ds = Fn2487(m, b+624)
	a = m.M
	if ds != 0 {
		goto d
	}
	q = e
	t = f
	u = c
	goto c
D:
	if E == 0 {
		q = e
		t = f
		u = c
		goto c
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bL
	dz = Fn2487(m, b+432)
	a = m.M
	if dz == 0 {
		q = e
		t = f
		u = c
		goto c
	}
	goto d
j:
	J = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if J < 6 {
		goto f
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cZ) == 0) != 0 {
		goto f
	}
	if J|128 == 195 {
		goto f
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Z
	aa = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aa
	bO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	Fn1127(m, b+1296, b+416, b+400)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bR
E:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	ac = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	Fn1168(m, b+1136, b+384, b+368)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3664)))
	ar = *(*float64)(unsafe.Add(a, uint32(n)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(aE) & 255
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if bW != 1 {
		goto n
	}
	if aE&255 != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(ar, c0)
	goto k
f:
	bS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bT
	goto E
n:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	Fn1501(m, b+1296, b+352, b+336)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b2
	goto k
w:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cc
	Fn989(m, b+1280, b+272)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto x
e:
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	Fn2612(m, b+1296, b+192, 87840, 1338488)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cs
	if p == 6 {
		v = o
		w = s
		goto F
	}
	dN = Fn2579(m, da+579, l2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	v = 6
	w = base.F64_convert_i32_u(dN)
F:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = r
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	cx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	Fn460(m, b+1296, b+176, l2, b+160, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = F
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cF
	if 1 < uint64(F+-1) {
		goto G
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto o
	}
	g = v
	h = e
	i = f
	j = w
	l = c
	k = 6
	goto b
C:
	if z == 0 {
		goto e
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	dL = Fn2487(m, b+208)
	a = m.M
	if dL != 0 {
		g = o
		h = e
		i = f
		j = s
		l = c
		k = p
		goto b
	}
	goto e
o:
	ay = float64(1)
	g = v
	h = 2
	i = ay
	j = w
	l = ay
	k = 6
	goto b
G:
	ag = 6
	if F == 0 {
		g = v
		h = e
		i = f
		j = w
		l = c
		k = ag
		goto b
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	dQ = Fn2487(m, b+48)
	a = m.M
	if dQ == 0 {
		g = v
		h = e
		i = f
		j = w
		l = c
		k = ag
		goto b
	}
	goto o
y:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	goto A
}
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, f, aa, q, z, ab, ac, A, g, ad, r, B, ae, af, s, ag int64
	var ah, C, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, d, D, E, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, F, G, e, H, I, J, aO, K, L, c, aP int64
	var aQ int64
	var aR, b, k, t, h, aS, aT, aU, N, aV, aW, aX, aY, O, aZ, a0 int32
	var a1, a2, a3, a4, i, a5, j, P, a6, a7, Q, a8, a9, ba, u, v int32
	var w, R, S, T, x, o, bb, bc, bd, l, p, U, be, bf, bg, bh int32
	var bi, bj, V, bk, W, bl, X, bm, y, Y, Z, bn, bo, bp, bq float64
	n = 0
	aR = m.G0
	b = aR - 720
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	bi = *(*float64)(unsafe.Add(a, uint32(l6)))
	t = base.I32_trunc_sat_f64_u(bi)
	h = k + t
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aS) < 3 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aT) < 3 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+aU)+16))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
f:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aW) < 3 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aX) < 3 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+aY)+16))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	s = 1
	y = base.F64_reinterpret_i64(g)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = y
n:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(C+-1) {
		goto o
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l5)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto h
	}
c:
	R = 72
	S = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[1]))))
	x = S * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	if uint32(bb) <= uint32(o) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))) = o + T
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(o)>>4)))) = uint8(R)
	l = o
q:
	p = k + l
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l + 16
	U = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	F = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn2574(m, l, U, b+144)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	H = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	Fn599(m, b+672, b+128, b+112, b+96, b+80)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = L
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	Fn984(m, b+544, b+64, b+48, b+32, b+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn2499(m, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
	goto n
i:
	if base.I32_wrap_i64(A) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto e
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(t)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	Fn1583(m, b+672, b+416, 2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(b)+680)))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+672))
	A = ac
	W = bk
	goto i
l:
	if f&4398046511104 == 0 {
		goto r
	}
	N = b + 672
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+680)))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	q = aa
	V = bj
s:
	if base.I32_wrap_i64(q) != 0 {
		A = q
		W = V
		goto i
	}
	goto d
r:
	q = int64(uint64(f)>>43) & 255
	V = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto s
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(t)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	ae = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	Fn1583(m, b+672, b+400, 2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+680))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+672))
	s = af
	y = bm
	goto g
m:
	if g&4398046511104 == 0 {
		goto t
	}
	O = b + 672
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+680))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+672))
	r = ad
	X = bl
u:
	if base.I32_wrap_i64(r) != 0 {
		s = r
		y = X
		goto g
	}
	goto b
t:
	r = int64(uint64(g)>>43) & 255
	X = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto u
h:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	Fn2612(m, b+688, b+368, 72672, 1094696)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if am != 1 {
		goto v
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(bn, float64(1)) != 0 {
		goto j
	}
v:
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	Fn2612(m, b+672, b+352, 72672, 1094768)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if ap != 1 {
		goto w
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(bo, float64(9)) != 0 {
		goto j
	}
w:
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	Fn2612(m, b+672, b+336, 72672, 1094840)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if as != 1 {
		goto c
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(bp, float64(11)) != 0 {
		goto c
	}
j:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	i = Fn2481(m, a4, 72)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = k + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	Fn2575(m, i, P, b+320)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	Fn2575(m, i, 1, b+304)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Q = 3
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = -2190227162529792
	ax = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn2575(m, i, Q, b+288)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 4
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn601(m, b+672, l1, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ba == 0 {
		goto x
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	u = b + 176
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto k
	}
	if v&2147483519 == 67 {
		goto k
	}
	bq = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bq) != 0) != 0 {
		w = u
		goto y
	}
k:
	w = b + 160
y:
	aK = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
z:
	m.G0 = b + 720
	return
o:
	if C == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	a0 = Fn2487(m, b+384)
	a = m.M
	if a0 == 0 {
		goto c
	}
	goto h
x:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto z
p:
	bd = Fn2503(m, T, R)
	a = m.M
	l = bd
	goto q
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, ax, b, e, k, ay, l, q, az, B, C, D, aA, aB, aC, aD int32
	var E, n, aE, o, r, aF, F, G, H, aG, aH, g, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, s, I, h, J, t, aQ, aR, aS, K, aT, aU, aV int32
	var aW, aX, L, N, aY, aZ, O, P, a0, a1, a2, a3, u, a4, Q, p int32
	var a5, a6, a7, v, a8, a9, ba, bb int32
	var c, bc, bd, be, bf, w, R, bg, bh, bi, bj, S, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, T, U, bu, bv, bw, bx, by, V, d, W int64
	var bz, bA, bB, bC, bD, bE, bF, X, bG, bH, bI, x, bJ, bK, bL, bM int64
	var i, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, Y, Z, b3, aa, b4, b5, b6, ab, ac, ad, ae, b7, b8, b9, ca int64
	var cb, cc, af, ag, cd, ce, cf, cg, ch, ci, cj, ck, ah, ai, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, aj, ak, al, cX, cY, cZ, c0, c1, am int64
	var c2, c3, c4, an, ao, c5, c6, c7, y, f, ap, c8, z, aq, ar, as float64
	var at, au, av, j, aw float64
	A = 0
	c = 0
	ax = m.G0
	b = ax - 1168
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	c2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bc == 7 {
		goto s
	}
	k = A
t:
	if k == 0 {
		l = A
		goto u
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = ay
u:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	B = e + az
	C = q & 65535
	D = C << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bd
	c3 = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = c3
v:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	R = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	if base.I32_wrap_i64(w) != 7 {
		goto w
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(c4) == 0 {
		goto c
	}
w:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bj
	Fn1686(m, b+928, b+768, b+752)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(S+-1) {
		goto x
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto h
	}
c:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == 0 {
		goto y
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
z:
	m.G0 = b + 1168
	return
s:
	k = base.I32_trunc_sat_f64_u(c2)
	goto t
g:
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bf
	Fn1525(m, b+1152, b+784, 91928, 1291472)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto v
	}
a:
	return
h:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bp
	Fn1701(m, b+1152, b+720, b+704)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bq == 7 {
		goto A
	}
	n = E
B:
	if n == 0 {
		o = E
		goto C
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = aE
C:
	if o == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[44])))
	if int32(uint32(r)>>16) != o {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	F = e + aF
	G = r & 65535
	H = G << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = br
	c6 = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = c6
D:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	Fn2612(m, b+1104, b+672, 87840, 1291616)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bv
	g = e + l1
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	c7 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c7
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	aJ = Fn2579(m, aI+136, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aJ)
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	Fn778(m, b+1152, b+656, l1, b+640, b+624, b+608, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	y = base.F64_convert_i32_u(l1)
	f = float64(0)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = f
	X = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	ap = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ap
	if X != 72 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ap))))
	x = 1
	z = base.F64_convert_i32_u(aM)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = x
	if x != 1 {
		goto G
	}
	if base.F64_lt(f, z) != 0 {
		goto k
	}
H:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	aw = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(v)
	if v == 72 {
		goto I
	}
	if v == 0 {
		goto J
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	Fn1531(m, b+1152, b+416, 304, b+400, 1292120, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto c
x:
	if S == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bl
	aC = Fn2487(m, b+736)
	a = m.M
	if aC == 0 {
		goto c
	}
	goto h
A:
	n = base.I32_trunc_sat_f64_u(c5)
	goto B
i:
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	Fn1525(m, b+1152, b+688, 98544, 1291544)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto D
E:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	Fn1690(m, b+1152, b+512)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	x = bI
	z = c8
	goto F
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = f
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = base.I64_extend_i32_u(s)
	if s != 72 {
		goto K
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(f)
L:
	if 2147483646 < uint32(h) {
		goto m
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto m
	}
	J = base.I32_trunc_sat_f64_u(aq)
	t = e + J
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aQ) <= uint32(h) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aR) <= uint32(h) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aS+h<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b3
	if base.I32_wrap_i64(Z) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(J)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	Fn1583(m, b+976, b+288, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
N:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b6
f:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn2612(m, b+1072, b+272, 91960, 1291832)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ar = *(*float64)(unsafe.Add(a, uint32(l3)))
	as = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if ae != 1 {
		goto O
	}
	if ad != 1 {
		goto b
	}
	if base.F64_ne(as, ar) != 0 {
		goto b
	}
n:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	Fn2612(m, b+1056, b+224, 91984, 1291904)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	au = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if ag != 1 {
		goto P
	}
	if af != 1 {
		goto b
	}
	if base.F64_ne(au, at) != 0 {
		goto b
	}
o:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	Fn2612(m, b+1152, b+176, 92096, 1291976)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ah
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	Fn2612(m, b+960, b+160, 92000, 1292048)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	Fn1682(m, b+1152, b+144, b+128, b+112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cu
	f = base.F64_add(f, float64(1))
	goto j
G:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bM
	aO = Fn2606(m, b+496, b+480)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != -1 {
		goto H
	}
	goto k
d:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Y
	goto e
K:
	if s&127 != 67 {
		goto Q
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
	Fn1086(m, b+1152, b+352, b+336)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bW
	goto f
l:
	if base.F64_gt(f, float64(0)) != 0 {
		goto R
	}
	I = 0
S:
	h = I
	goto L
R:
	I = -1
	goto S
m:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	Fn1683(m, b+992, b+320, b+304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
M:
	if i&4398046511104 != 0 {
		K = b + 1152
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
Q:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	Fn1683(m, b+1152, b+384, b+368)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b2
	goto f
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	av = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = y
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = base.I64_extend_i32_u(u)
	j = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_add(j, float64(1))
	if u == 72 {
		goto T
	}
	if u != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = y
	Fn2501(m, 42, 67560)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	L = base.I32_wrap_i64(ad)
	N = base.I32_wrap_i64(ae)
	if N&-129 != 67 {
		goto V
	}
	if L&-129 == 67 {
		goto W
	}
V:
	if N != L {
		goto b
	}
	if base.I32_trunc_sat_f64_u(as) == base.I32_trunc_sat_f64_u(ar) {
		goto n
	}
	goto b
W:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	aY = Fn2594(m, b+256, b+240)
	a = m.M
	if aY == 0 {
		goto b
	}
	goto n
P:
	O = base.I32_wrap_i64(af)
	P = base.I32_wrap_i64(ag)
	if P&-129 != 67 {
		goto X
	}
	if O&-129 == 67 {
		goto Y
	}
X:
	if P != O {
		goto b
	}
	if base.I32_trunc_sat_f64_u(au) != base.I32_trunc_sat_f64_u(at) {
		goto b
	}
	goto o
Y:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cg
	a0 = Fn2594(m, b+208, b+192)
	a = m.M
	if a0 == 0 {
		goto b
	}
	goto o
p:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cS
	f = base.F64_add(f, float64(1))
	goto j
U:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	Fn1126(m, b+1152, b+32, b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cQ
	goto p
T:
	if base.F64_gt(j, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto q
	}
	p = base.I32_trunc_sat_f64_u(j)
Z:
	if 2147483646 < uint32(p) {
		goto r
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto r
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cy
	Fn2578(m, base.I32_trunc_sat_f64_u(av), p, b+48)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cA
aa:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cI
	goto p
q:
	if base.F64_gt(j, float64(0)) != 0 {
		goto ab
	}
	Q = 0
ac:
	p = Q
	goto Z
ab:
	Q = -1
	goto ac
r:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	Fn1126(m, b+944, b+96, b+80, b+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto aa
J:
	Fn2501(m, 42, 67560)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aw))
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aj
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ak
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cZ
	Fn1084(m, b+1152, b+464, b+448, b+432)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
y:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto z
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, C, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, D, l, d, E, aJ, aK, F, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, p, q, n, G, a2, a3 int64
	var a4, a5, a6, a7, H, a8, a9, I, J, ba, bb, K, L, bc, bd, be int64
	var bf, r, bg, bh, bi, N, bj, bk, O, s, bl, t, bm, bn, P, g int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, Q, bz, bA, bB, bC int64
	var R, S, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, T, e, U, bV, bW, bX, bY, o, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, f, h, cg int64
	var ch, ci, cj, u, v, ck, cl, V, W, cm, cn, X int64
	var co, a, cp, i, w, cq, cr, cs, Y, ct, cu, Z, aa, ab, cv, x int32
	var cw, cx, cy, cz, cA, cB, cC, ac, ad, ae, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, af, ag, ah, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc int32
	var y, z, dd, de, j, ai, A, aj, df, dg, dh, di, k, ak, B, al float64
	var dj, dk, am, dl, an, ao, ap, aq, ar, as, dm float64
	_, _ = c1, c8
	c = 0
	co = m.G0
	a = co - 1328
	m.G0 = a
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
	cp = *(*int32)(unsafe.Add(b, _consts[5]))
	i = cp + l2
	y = *(*float64)(unsafe.Add(b, uint32(i)+3736))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(i)+3744)))
	C = base.I64_extend_i32_u(w)
	z = base.F64_convert_i32_u(l2)
	if w != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = y
m:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ay
	Fn2612(m, a+1312, a+880, 92552, 1339568)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
d:
	dd = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	az = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if az != 1 {
		goto n
	}
	if base.F64_eq(dd, float64(0)) != 0 {
		goto c
	}
n:
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 37
	de = *(*float64)(unsafe.Add(b, uint32(i)+3736))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = de
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+3744)))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = base.I64_extend_i32_u(Y)
	aA = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aB
	Fn2612(m, a+1216, a+864, 88008, 1339640)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if aC == 1 {
		Z = a + 1216
		goto o
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aE
	Fn1001(m, a+1312, a+848)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Z = a + 1312
o:
	j = *(*float64)(unsafe.Add(b, uint32(Z)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
q:
	if ab&18874368 == 0 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aG
	Fn2612(m, a+1200, a+832, 87840, 1339712)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(l5))) = aI
	x = *(*int32)(unsafe.Add(b, _consts[12]))
	D = 0
	l = D
	d = D
r:
	E = int64(*(*uint32)(unsafe.Add(b, uint32(l5)+8)))
	if E != 7 {
		goto s
	}
	df = *(*float64)(unsafe.Add(b, uint32(l5)))
	if base.I32_trunc_sat_f64_u(df) == 0 {
		goto c
	}
s:
	aJ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aK
	Fn2612(m, a+1312, a+816, 87784, 1339784)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = F
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aL
	if F != 1 {
		goto e
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.F64_ne(dg, float64(22)) != 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aN
	Fn2612(m, a+1312, a+800, 87936, 1339856)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(b, uint32(a)+1320))
	if cy != 7 {
		u = l
		v = d
		goto f
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	if base.I32_trunc_sat_f64_u(dh) != 0 {
		u = l
		v = d
		goto f
	}
e:
	aO = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aP
	Fn2612(m, a+1312, a+784, 87784, 1339928)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if aQ != 1 {
		f = d
		goto b
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	if base.F64_ne(di, float64(30)) != 0 {
		f = d
		goto b
	}
	if E != 9 {
		goto t
	}
	aR = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aS
	Fn1099(m, a+1168, a+752)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
u:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if aX == 1 {
		ac = a + 1168
		goto v
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aZ
	Fn1001(m, a+1312, a+736)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ac = a + 1312
v:
	k = *(*float64)(unsafe.Add(b, uint32(ac)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
x:
	if ae&18874368 == 0 {
		f = d
		goto b
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a1
	Fn2612(m, a+1312, a+720, 87976, 1340072)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = p
	Fn2612(m, a+1312, a+704, 320, 1340144)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = n
	G = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = G
	if n == 0 {
		f = d
		goto b
	}
	if n != 7 {
		goto y
	}
	dj = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if base.I32_trunc_sat_f64_u(dj) == 0 {
		f = d
		goto b
	}
y:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a3
	cF = Fn2593(m, a+688, 98520, 4)
	b = m.M
	if cF != 0 {
		f = d
		goto b
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a7
	Fn1680(m, a+1120, a+672, a+656)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	H = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1128)))
	cH = base.B2i32(H != 0)
	if H != 0 {
		goto z
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	if base.I32_trunc_sat_f64_u(dk) == 0 {
		f = d
		goto b
	}
z:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a9
	Fn2612(m, a+1312, a+640, 30496, 1340216)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = I
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bb
	Fn2612(m, a+1072, a+624, 107552, 1340288)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = L
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bd
	Fn414(m, a+1296, l2, a+608)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bf
	Fn414(m, a+1312, l2, a+592)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if r == 0 {
		goto A
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	if r != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto g
	}
A:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bh
	af = Fn2593(m, a+560, 98520, 4)
	b = m.M
	dl = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	if af != 0 {
		goto B
	}
	an = dl
C:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if af != 0 {
		goto D
	}
	N = bi
E:
	ap = an
	s = N
F:
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bl
	ah = Fn2593(m, a+544, 98440, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 2
	if ah != 0 {
		goto G
	}
	aq = float64(1)
H:
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = aq
	if ah != 0 {
		o = d
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = 7
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = z
	cM = 1
	*(*uint8)(unsafe.Add(b, uint32(i)+3664)) = uint8(cM)
	*(*int64)(unsafe.Add(b, uint32(i)+3656)) = t
	bm = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bn
	Fn2612(m, a+1312, a+528, 87840, 1338632)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn2579(m, x+579, l2)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(cO)
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = P
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = by
	Fn460(m, a+1008, a+512, l2, a+496, a+480, a+464, a+448, a+432, a+416, a+400)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if 1 < uint64(Q+-1) {
		goto I
	}
	ar = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto i
	}
j:
	bR = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bS
	Fn2612(m, a+1312, a+240, 87840, 1340648)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bU
	if base.I32_wrap_i64(d) == 6 {
		T = d
		goto J
	}
	c1 = Fn2579(m, x+580, l2)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	T = 6
J:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
	U = 2
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = U
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	Fn851(m, a+1088, a+224, l2, a+208, a+192, a+176, a+160)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	o = T
h:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b2
	Fn1701(m, a+1312, a+144, a+128)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	switch Y + -11 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cc
	Fn2612(m, a+1312, a+80, 92552, 1340720)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ce
k:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if cf != 1 {
		f = o
		goto b
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	if base.F64_eq(dm, float64(0)) != 0 {
		goto c
	}
	f = o
b:
	if l == 6 {
		goto M
	}
	c8 = Fn2579(m, x+583, l2)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
M:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	ci = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cj
	Fn854(m, a+1312, a+64, l2, a+48, a+32, a+16)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	u = 6
	v = f
f:
	ck = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cl
	Fn2612(m, a+1312, a, 87808, 1340792)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = W
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = V
	*(*int64)(unsafe.Add(b, uint32(l5))) = W
	l = u
	d = v
	goto r
c:
	dc = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if dc == 0 {
		goto N
	}
	cm = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cn
O:
	m.G0 = a + 1328
	return
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 37
	switch w + -11 {
	case 0:
	case 1:
		goto P
	default:
		goto m
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aw
	Fn1549(m, a+1312, a+912)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
P:
	at = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = au
	Fn1398(m, a+1312, a+896)
	b = m.M
	cq = m.ExcPending
	if cq == 0 {
		goto d
	}
a:
	return
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aa = 0
		goto Q
	}
	ai = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ai)), j)
	if base.F64_lt(A, float64(0)) != 0 {
		goto R
	}
	aj = A
S:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
Q:
	ab = aa
	goto q
R:
	aj = base.F64_add(A, ai)
	goto S
t:
	aT = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aU
	Fn2612(m, a+1312, a+768, 32800, 1340000)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aW
	goto u
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ad = 0
		goto T
	}
	ak = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), ak)), k)
	if base.F64_lt(B, float64(0)) != 0 {
		goto U
	}
	al = B
V:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
T:
	ae = ad
	goto x
U:
	al = base.F64_add(B, ak)
	goto V
g:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bk
	ag = Fn2593(m, a+576, 98520, 4)
	b = m.M
	if ag != 0 {
		goto W
	}
	ao = am
X:
	if ag != 0 {
		goto Y
	}
	O = r
Z:
	ap = ao
	s = O
	goto F
B:
	an = float64(0)
	goto C
D:
	N = 7
	goto E
W:
	ao = float64(0)
	goto X
Y:
	O = 7
	goto Z
G:
	aq = float64(0)
	goto H
i:
	bB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bC
	Fn2612(m, a+1312, a+368, 87856, 1340360)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = R
	if cH == 0 {
		goto aa
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bG
	Fn1531(m, a+1312, a+352, 88296, a+336, 1340432, 1)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if cU == 0 {
		goto ab
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bK
	Fn1531(m, a+1312, a+320, 88296, a+304, 1340504, 1)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bM
	Fn2612(m, a+1056, a+288, 107912, 1340576)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bQ
	Fn791(m, a+1088, l2, a+272, a+256)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	o = d
	goto h
I:
	if Q == 0 {
		goto j
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bA
	cR = Fn2487(m, a+384)
	b = m.M
	if cR == 0 {
		goto j
	}
	goto i
ab:
	Fn2501(m, 42, 67560)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2501(m, 42, 67560)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b8
	Fn1549(m, a+1312, a+112)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ca
	goto k
L:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b4
	Fn1398(m, a+1312, a+96)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = b6
	goto k
N:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(b, uint32(l0))) = X
	goto O
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, aR, aS, F, G, H, I, s, d, r, f, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, v, w, a2, a3, a4, a5, x, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, t, bf, bg, bh, bi, J, bj, bk, K, L, N, bl int64
	var bm, bn, bo, y, O, bp, bq, P, Q, R, br, bs, bt, S, u, bu int64
	var bv, bw, T, U, V, W, bx, by, bz, bA, bB, z, bC, bD, bE, X int64
	var bF, bG, bH, Y, l, bI, bJ, bK, bL, bM, bN, bO, bP, Z, aa, ab int64
	var ac, bQ, bR, bS, bT, bU, bV, ad, ae, i, af, bW, bX, bY, bZ, b0 int64
	var b1, ag, ah, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, o, A, cj, ck, ai, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, g, j, k, cv, cw, aj, B, ak, cx, cy, al int64
	var cz, b, cA, cB, am, an, n, cC, cD, cE, cF, cG, cH, cI, cJ, ao int32
	var ap, cK, cL, aq, cM, cN, cO, cP, cQ, cR, cS, cT, ar, as, at, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, au, av, aw, c7 int32
	var c8, c9, da, db, dc, dd int32
	var ax, ay, e, de, df, dg, az, dh, aA, aB, aC, aD, aE, aF, di, dj float64
	var dk, dl, dm, aG, p, aH, C, aI, aJ, q, aK, D, aL, E, aM, aN float64
	var aO, h, aP, aQ float64
	_ = cB
	c = 0
	cz = m.G0
	b = cz - 1248
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
	Fn2612(m, b+1232, b+864, 87840, 1352528)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	F = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(l5))) = ax
	G = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	H = F & 4294967295
	if H != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		ak = G
		aQ = ay
		goto m
	}
l:
	cB = 0
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	n = an + l2
	I = 0
	s = H
	d = G
	e = ay
	r = I
	f = I
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aU
	Fn2612(m, b+1232, b+848, 87784, 1352600)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if aV != 1 {
		goto f
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_ne(de, float64(30)) != 0 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aX
	Fn2612(m, b+1168, b+832, 87976, 1352672)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a1
	Fn2612(m, b+1232, b+816, 87856, 1352744)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = v
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	Fn785(m, b+1136, l2, b+800, b+784)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a5
	Fn2612(m, b+1232, b+768, 30496, 1352816)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = x
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a8
	df = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	Fn2612(m, b+1232, b+752, 98528, 1352888)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ba
	Fn414(m, b+1232, l2, b+736)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = be
	Fn414(m, b+1232, l2, b+720)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = t
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bf
	if t == 0 {
		goto n
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if t != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(az) != 0 {
		goto g
	}
n:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bh
	ao = Fn2593(m, b+688, 98520, 4)
	a = m.M
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if ao != 0 {
		goto o
	}
	aA = dh
p:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if ao != 0 {
		goto q
	}
	J = bi
r:
	aC = aA
	L = J
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aC
	N = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(N+-1) {
		goto t
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l6)))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto h
	}
i:
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	Fn2612(m, b+1232, b+464, 87936, 1353536)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	if s == 0 {
		goto u
	}
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ac
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn1531(m, b+1232, b+448, 87936, b+432, 1353608, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
v:
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	Fn2612(m, b+1232, b+416, 87840, 1353680)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(l2)
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+3664)) = uint8(c0)
	*(*int64)(unsafe.Add(a, uint32(n)+3656)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	if r == 6 {
		goto w
	}
	c1 = Fn2579(m, am+589, l2)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(c1)
w:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	Fn463(m, b+1232, b+400, l2, b+384, b+368, b+352, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b7
	if s != 9 {
		goto x
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	Fn1099(m, b+1232, b+224)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cb
y:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if cg == 1 {
		au = b + 1168
		goto z
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ci
	Fn1001(m, b+1232, b+208)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	au = b + 1232
z:
	q = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
B:
	o = 6
	if aw&4 == 0 {
		g = d
		h = e
		j = o
		k = f
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = E
	if 1 < uint64(A+-1) {
		goto C
	}
	aM = float64(0)
	if base.F64_gt(E, aM)|base.F64_lt(E, aM) == 1 {
		goto j
	}
	g = d
	h = e
	j = o
	k = f
b:
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn2612(m, b+1232, b, 87808, 1356704)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l5))) = aP
	B = aj & 4294967295
	if B != 7 {
		s = B
		d = g
		e = h
		r = j
		f = k
		goto e
	}
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		s = B
		d = g
		e = h
		r = j
		f = k
		goto e
	}
	ak = g
	aQ = h
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aQ
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dc == 0 {
		goto D
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
E:
	m.G0 = b + 1248
	return
a:
	return
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e
	Fn2501(m, 42, 67560)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	Fn2612(m, b+1232, b+112, 88008, 1356632)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = X
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bF
	if X == 1 {
		ar = b + 1168
		goto F
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	Fn1001(m, b+1232, b+96)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ar = b + 1232
F:
	p = *(*float64)(unsafe.Add(a, uint32(ar)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
H:
	if at&33554432 == 0 {
		g = d
		h = e
		j = r
		k = f
		goto b
	}
	if f == 6 {
		Y = d
		aJ = e
		goto I
	}
	cU = Fn2579(m, am+590, l2)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Y = 6
	aJ = base.F64_convert_i32_u(cU)
I:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = l
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	Fn860(m, b+1232, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	g = Y
	h = aJ
	j = r
	k = 6
	goto b
g:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bk
	ap = Fn2593(m, b+704, 98520, 4)
	a = m.M
	if ap != 0 {
		goto J
	}
	aB = az
K:
	if ap != 0 {
		goto L
	}
	K = t
M:
	aC = aB
	L = K
	goto s
o:
	aA = float64(0)
	goto p
q:
	J = 7
	goto r
J:
	aB = float64(0)
	goto K
L:
	K = 7
	goto M
h:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bo
	Fn2612(m, b+1232, b+656, 88312, 1352960)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = y
	O = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aq = base.I32_wrap_i64(y)
	if aq == 72 {
		goto N
	}
	if aq != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(aF) != 0 {
		goto k
	}
	aG = float64(0)
	z = 7
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = z
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bC
	goto v
t:
	if N == 0 {
		goto i
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bm
	cK = Fn2487(m, b+672)
	a = m.M
	if cK == 0 {
		goto i
	}
	goto h
c:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aG = dm
	z = bB
	goto O
k:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	Fn2612(m, b+1232, b+528, 68896, 1479680)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dk
	V = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	dl = *(*float64)(unsafe.Add(a, uint32(n)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	W = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3872)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	by = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	bA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	Fn1682(m, b+1232, b+512, b+496, b+480)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto c
N:
	cM = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(aF))+12))
	if cM == 0 {
		goto P
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bq
	Fn2612(m, b+1088, b+640, 68896, 1353032)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	di = *(*float64)(unsafe.Add(a, uint32(n)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = di
	R = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3872)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	br = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	Fn1682(m, b+1232, b+624, b+608, b+592)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto c
P:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3872)))
	dj = *(*float64)(unsafe.Add(a, uint32(n)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = u
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	Fn1226(m, b+1232, b+576, b+560, b+544)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto c
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		as = 0
		goto Q
	}
	aH = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aH)), p)
	if base.F64_lt(C, float64(0)) != 0 {
		goto R
	}
	aI = C
S:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
Q:
	at = as
	goto H
R:
	aI = base.F64_add(C, aH)
	goto S
x:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	Fn2612(m, b+1232, b+240, 32800, 1356488)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cf
	goto y
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		av = 0
		goto T
	}
	aK = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), aK)), q)
	if base.F64_lt(D, float64(0)) != 0 {
		goto U
	}
	aL = D
V:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
T:
	aw = av
	goto B
U:
	aL = base.F64_add(D, aK)
	goto V
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(ai+-1) {
		goto W
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l6)))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto d
	}
	g = d
	h = e
	j = o
	k = f
	goto b
C:
	if A == 0 {
		g = d
		h = e
		j = o
		k = f
		goto b
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	c7 = Fn2487(m, b+192)
	a = m.M
	if c7 == 0 {
		g = d
		h = e
		j = o
		k = f
		goto b
	}
	goto j
d:
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	Fn2612(m, b+1072, b+160, 108592, 1356560)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	Fn791(m, b+1232, l2, b+144, b+128)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	g = d
	h = e
	j = o
	k = f
	goto b
W:
	if ai == 0 {
		goto d
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	c8 = Fn2487(m, b+176)
	a = m.M
	if c8 != 0 {
		g = d
		h = e
		j = o
		k = f
		goto b
	}
	goto d
D:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto E
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, as, at, au, av, aw, ax, ay, az, aA, aB, D, aC, aD, aE, aF int64
	var aG, E, aH, aI, aJ, aK, F, aL, aM, aN, G, H, aO, aP, aQ, aR int64
	var aS, aT, I, J, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var K, L, t, u, bm, bn, bo, bp, v, bq, br, bs, bt, bu, N, O int64
	var bv, bw, P, Q, g, bx, w, R, by, bz, n, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, f, bR, bS, bT int64
	var bU, S, bV, bW, bX, k, bY, bZ, T, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, x, b8, b9, U, V, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var W, X, Y, Z, y, ck, cl, cm, cn, co, aa int64
	var cp, a, z, ab, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, l, cP, cQ int32
	var cR, A, ac, ad, h, ae, B, cS, cT, cU, af, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, ag, db, dc, dd, de int32
	var df int32
	var d, dg, ah, ai, dh, aj, ak, j, di, dj, al, dk, o, dl, i, am float64
	var p, an, q, r, ao, C, s, ap, e, aq, ar float64
	c = 0
	cp = m.G0
	a = cp - 1168
	m.G0 = a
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
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	as = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = at
	z = *(*int32)(unsafe.Add(b, _consts[5]))
	ab = z + l1
	d = float64(0)
k:
	au = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = av
	Fn2612(m, a+1104, a+928, 97008, 1185128)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aB
	Fn2612(m, a+1152, a+912, 91768, 1185200)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = dg
	D = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = D
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(b, uint32(l2)))
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aD
	Fn1682(m, a+1152, a+896, a+880, a+864)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(E+-1) {
		goto t
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto l
	}
	e = d
b:
	y = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = y
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ck
	if 1 < uint64(y+-1) {
		goto u
	}
	aq = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		d = e
		goto k
	}
e:
	cn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = co
	Fn625(m, a+1152, l1, a)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
v:
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(b, uint32(l0))) = aa
	m.G0 = a + 1168
	return
a:
	return
l:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aK
	Fn2612(m, a+1152, a+832, 72672, 1185272)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = F
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aL
	if F != 1 {
		e = d
		goto b
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.F64_ne(dh, float64(8)) != 0 {
		e = d
		goto b
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aN
	Fn2612(m, a+1152, a+816, 73896, 1185344)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = G
	cw = Fn2593(m, a+800, 94040, 2)
	b = m.M
	if cw != 0 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aP
	cx = Fn2593(m, a+784, 94048, 2)
	b = m.M
	if cx == 0 {
		goto x
	}
w:
	if base.F64_ne(d, float64(0)) != 0 {
		goto y
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aT
	Fn2612(m, a+1072, a+768, 91768, 1185416)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = I
	aU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aV = *(*int64)(unsafe.Add(b, uint32(l2)))
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aU
	Fn1682(m, a+1152, a+752, a+736, a+720)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aZ
	Fn625(m, a+1152, l1, a+704)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto v
t:
	if E == 0 {
		e = d
		goto b
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aI
	ct = Fn2487(m, a+848)
	b = m.M
	if ct == 0 {
		e = d
		goto b
	}
	goto l
x:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = a1
	cB = Fn2593(m, a+688, 68368, 1)
	b = m.M
	if cB != 0 {
		goto c
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a3
	cC = Fn2593(m, a+672, 94016, 2)
	b = m.M
	if cC != 0 {
		goto c
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a5
	cD = Fn2593(m, a+656, 94024, 2)
	b = m.M
	if cD != 0 {
		goto c
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a7
	cE = Fn2593(m, a+640, 94008, 2)
	b = m.M
	if cE != 0 {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a9
	cF = Fn2593(m, a+624, 94032, 1)
	b = m.M
	if cF == 0 {
		goto z
	}
c:
	e = base.F64_add(d, float64(1))
	goto b
y:
	e = base.F64_add(d, float64(-1))
	goto b
z:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bb
	cG = Fn2593(m, a+608, 88256, 4)
	b = m.M
	if cG == 0 {
		goto A
	}
	bc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bd
	Fn2612(m, a+1088, a+592, 94816, 1188944)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bf
	Fn2612(m, a+1072, a+576, 97168, 1189016)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bh
	Fn875(m, a+1152, l1, a+560)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e = d
	goto b
A:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bj
	cK = Fn2593(m, a+544, 88264, 4)
	b = m.M
	if cK == 0 {
		goto B
	}
	bk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bl
	Fn2612(m, a+1152, a+528, 94816, 1189088)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = K
	Fn2612(m, a+1152, a+512, 88264, 1189160)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = t
	Fn875(m, a+1152, l1, a+496)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bn
	Fn2612(m, a+1152, a+480, 93304, 1189232)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bp
	l = a + 1088
f:
	v = *(*int64)(unsafe.Add(b, uint32(l)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = v
	bq = *(*int64)(unsafe.Add(b, uint32(l)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bq
	if 1 < uint64(v+-1) {
		goto C
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto m
	}
	e = d
	goto b
B:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ch
	ag = Fn2593(m, a+80, 88272, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_s(ag)
	if ag == 0 {
		e = d
		goto b
	}
	ci = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cj
	Fn2612(m, a+1152, a+64, 94816, 1189592)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = W
	Fn2612(m, a+1152, a+48, 88272, 1189664)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Fn875(m, a+1152, l1, a+32)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e = d
	goto b
m:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bu
	Fn2612(m, a+1152, a+448, 97008, 1189304)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = N
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bw
	Fn2612(m, a+1152, a+432, 94288, 1189376)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = P
	A = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+784)))
	j = *(*float64)(unsafe.Add(b, uint32(ab)+776))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = base.I64_extend_i32_u(A) & 255
	ac = *(*int32)(unsafe.Add(b, uint32(a)+1048))
	if ac != 72 {
		goto D
	}
	if A&255 != 1 {
		goto g
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(j)
E:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(j, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	ae = base.I32_trunc_sat_f64_u(di)
	B = z + ae
	cS = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(cS) <= uint32(h) {
		goto d
	}
	cT = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(cT) <= uint32(h) {
		goto d
	}
	cU = *(*int32)(unsafe.Add(b, uint32(B)+4))
	g = *(*int64)(unsafe.Add(b, uint32(z+cU+h<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto F
	}
	n = 1
	o = base.F64_reinterpret_i64(g)
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = o
	f = n
	i = o
G:
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = f
	if 1 < uint64(f+-1) {
		goto H
	}
	am = float64(0)
	if base.F64_gt(i, am)|base.F64_lt(i, am) != 1 {
		goto h
	}
	S = f
	p = i
I:
	an = float64(0)
	if base.F64_gt(p, an)|base.F64_lt(p, an) != 1 {
		goto q
	}
	k = S
	q = p
J:
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = k
	if uint64(k+-1) <= 1 {
		T = k
		r = q
		goto r
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bZ
	c3 = Fn2487(m, a+256)
	b = m.M
	if c3 == 0 {
		goto s
	}
	x = k
	C = q
K:
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = x
	if uint64(x+-1) <= 1 {
		s = C
		goto i
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b9
	c8 = Fn2487(m, a+224)
	b = m.M
	if c8 != 0 {
		l = a + 1024
		goto f
	}
L:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	Fn2612(m, a+976, a+144, 91768, 1189520)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cf
	Fn1682(m, a+1152, a+128, a+112, a+96)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	l = a + 1024
	goto f
C:
	if v == 0 {
		e = d
		goto b
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bs
	cP = Fn2487(m, a+464)
	b = m.M
	if cP == 0 {
		e = d
		goto b
	}
	goto m
j:
	dl = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	f = bQ
	i = dl
	goto G
g:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bN
	Fn1683(m, a+1152, a+384, a+368)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bP
	goto j
D:
	if ac&-129 != 67 {
		goto g
	}
	if A&255 != 1 {
		goto g
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bH
	Fn1086(m, a+1152, a+416, a+400)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bJ
	goto j
n:
	if base.F64_gt(j, float64(0)) != 0 {
		goto M
	}
	ad = 0
N:
	h = ad
	goto E
M:
	ad = -1
	goto N
o:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bD
	Fn1683(m, a+1056, a+352, a+336)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto j
d:
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(ae)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = R
	by = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = by
	Fn1583(m, a+1152, a+320, h)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	n = bz
	o = dk
	goto p
F:
	if g&4398046511104 == 0 {
		goto O
	}
	af = a + 1152
	*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	dj = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	w = bx
	al = dj
P:
	if base.I32_wrap_i64(w) != 0 {
		n = w
		o = al
		goto p
	}
	goto d
O:
	w = int64(uint64(g)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto P
i:
	ap = float64(0)
	if base.F64_gt(s, ap)|base.F64_lt(s, ap) == 1 {
		l = a + 1024
		goto f
	}
	goto L
s:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b1
	c4 = Fn2593(m, a+208, 97224, 4)
	b = m.M
	if c4 != 0 {
		goto Q
	}
	s = float64(0)
	goto i
r:
	ao = float64(0)
	if base.F64_gt(r, ao)|base.F64_lt(r, ao) == 1 {
		x = T
		C = r
		goto K
	}
	goto s
q:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bX
	c2 = Fn2593(m, a+240, 97208, 5)
	b = m.M
	T = 2
	r = base.F64_convert_i32_s(c2)
	goto r
R:
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bV
	c1 = Fn2487(m, a+288)
	b = m.M
	if c1 != 0 {
		k = f
		q = i
		goto J
	}
	goto q
h:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bU
	c0 = Fn2593(m, a+272, 97192, 6)
	b = m.M
	S = 2
	p = base.F64_convert_i32_s(c0)
	goto I
H:
	if f == 0 {
		goto h
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bS
	cZ = Fn2487(m, a+304)
	b = m.M
	if cZ != 0 {
		goto R
	}
	goto h
Q:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b3
	Fn2612(m, a+992, a+192, 88160, 1189448)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b5
	Fn1699(m, a+944, a+176)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = b7
	c7 = Fn2593(m, a+160, 88200, 10)
	b = m.M
	s = base.F64_convert_i32_s(c7)
	goto i
u:
	if y == 0 {
		goto e
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cm
	de = Fn2487(m, a+16)
	b = m.M
	if de != 0 {
		d = e
		goto k
	}
	goto e
	goto e
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, aL, b, K, c, g, h, i, L, aM, aN, aO, aP, N, aQ, aR int32
	var aS, aT, aU, O, P, B, w, aV, aW, aX, aY, e, aZ, Q, x, R int32
	var a0, f, a1, l, a2, a3, a4, a5, a6, a7, a8, y, a9, z, S, ba int32
	var bb, bc, T, U, V, bd, be, W, C, D, v, X, bf, bg, Y, bh int32
	var Z, bi, aa, ab, n, o, j, k, ac, bj, ad, bk, ae, E, bl, bm int32
	var bn, af, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ag, ah int32
	var F, ai, aj, bA, G, bB, bC, bD, bE, bF int32
	var d, H, bG, ak, bH, bI, bJ, bK, bL, bM, al, r, am, an, ao, s int64
	var ap, aq, bN, bO, bP, bQ, ar, as, bR, bS, bT, bU, at, au, bV, bW int64
	var bX, bY, bZ, b0, b1, av, b2, b3, b4, b5, b6, b7, aw, ax, b8, b9 int64
	var ay, ca, cb, cc, cd, ce, cf, cg, az, ch, ci, cj, aA, ck, cl, cm int64
	var cn, co, I, aB, p, cp, cq, cr, cs, q, J, ct, cu, aC, cv, cw int64
	var aD, cx, cy, cz, aE, aF, A, cA, cB, aG, aH, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, aI, aJ, cK, cL, cM, aK int64
	var cN, cO, cP, t, cQ, cR, cS, cT float64
	_, _, _, _, _ = bc, be, bf, bo, bw
	u = 0
	aL = m.G0
	b = aL - 1280
	m.G0 = b
	K = -1
	c = u
	g = u
	h = u
	i = u
	L = u
m:
	if K == 1 {
		n = c
		o = g
		j = h
		k = i
		ac = L
		goto e
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = H
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bG
	if H == 1 {
		goto n
	}
	if base.I32_wrap_i64(H) == 1 {
		goto f
	}
o:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if ak == 1 {
		goto p
	}
	if base.I32_wrap_i64(ak) == 1 {
		goto g
	}
q:
	N = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = N
	if aQ == N {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = am
	an = 4678164690465980416
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = an
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ao
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	Fn1374(m, b+848, b+536, b+520, b+504)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ap
	aq = 4679001418814717952
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	bP = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	Fn1142(m, b+1152, b+488, b+472, b+456, 1512546099)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ar
	as = 4679002518326345728
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	bT = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	Fn1142(m, b+1120, b+440, b+424, b+408, -1892672149)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = at
	au = 4679003617837973504
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	bX = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	Fn1142(m, b+1088, b+392, b+376, b+360, -1535856657)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, _consts[56])) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, _consts[57])) = b0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	O = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[1]))))
	B = O * 12
	w = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if uint32(aV) <= uint32(w) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))) = w + P
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = 72
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(w)>>4)))) = uint8(aX)
	e = w
t:
	aZ = 0
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Q + e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	R = e + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, Q+R, int32(0), int32(32))
	a0 = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f+e))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(e)
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	l = b + 1032
	t = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = t
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = av
	if b1 != av {
		goto v
	}
	if base.F64_lt(t, cP) != 0 {
		goto h
	}
w:
	bc = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = T + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = U
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = I
	V = b + 952
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	if T < bd {
		Z = U
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	be = 0
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	if W <= C {
		X = C
		goto x
	}
	D = C
y:
	if D != 0 {
		goto z
	}
	v = 8
A:
	if v < W {
		D = v
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = v
	X = v
x:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = Fn906(m, bg, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = Y
	if Y != 0 {
		goto B
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 1280
	return
b:
	goto C
a:
	bz = int32(m.ExcTag)
	cM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bz == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	return
e:
	if ac != 0 {
		goto F
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aB
	bj = *(*int32)(unsafe.Add(a, _consts[58]))
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = base.I32_trunc_sat_f64_u(cS)
	if uint32(bj) <= uint32(ad) {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, _consts[59]))
	p = *(*int64)(unsafe.Add(a, uint32(bk+ad<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p
k:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cq
j:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cs
	E = j + k
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if bl == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bm == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = *(*int64)(unsafe.Add(a, uint32(j+bn)))
	if q == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(q) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
d:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cw
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if br != 0 {
		goto I
	}
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	cx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cx
	Fn1583(m, b+1024, b+152, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
I:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cz
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aE
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = k
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn1232(m, b+744, b+136, b+120, b+104)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = k
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn1543(m, b+992, b+88, b+72, b+56)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = k
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cH
	Fn914(m, b+696, b+40)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bx + -1
	cI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
J:
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aI
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	Fn915(m, b+640, b+24, b+8)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	Fn951(m, b+928)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
n:
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_ne(cN, float64(-2)) != 0 {
		goto o
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	bH = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	Fn2612(m, b+1056, b+616, 65024, 1051560)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	Fn1693(m, b+912, b+600, b+584)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	Fn910(m, b+864, b+568, b+552)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
p:
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_ne(cO, float64(-1)) != 0 {
		goto q
	}
	goto g
s:
	aY = Fn2503(m, P, 72)
	a = m.M
	e = aY
	goto t
h:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b7
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	a4 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cQ))+12))
	if a4 == 0 {
		goto K
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	Fn2612(m, b+1008, b+312, 64064, 1051632)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b9
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	ca = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	Fn916(m, b+960, b+296)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	Fn1682(m, b+1056, b+280, b+264, b+248)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
L:
	t = base.F64_add(t, float64(1))
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b5
	a2 = Fn2606(m, b+344, b+328)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != -1 {
		goto w
	}
	goto h
K:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	Fn916(m, b+1008, b+232)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	y = Fn2481(m, a1, 72)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	z = f + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	S = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	Fn2575(m, y, S, b+216)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(y)
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	Fn1136(m, b+832, b+200, b+184)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = co
	goto L
i:
	bi = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = bi + Z*164 + -164
	ab = b + 636
	if ab == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	n = V
	o = l
	j = f
	k = e
	ac = 0
	goto e
B:
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = bh
	goto i
z:
	v = D << 1
	goto A
M:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	goto d
F:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bp + -1
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	cT = *(*float64)(unsafe.Add(a, uint32(b)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cT
	*(*int64)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = k
	ct = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cu
	Fn953(m, b+672, b+168)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto J
G:
	if p&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1268)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1264)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1272)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1276)) = k
		ae = b + 1248
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
H:
	if q&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1268)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1264)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1272)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1276)) = k
		af = b + 776
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto d
D:
	ag = int32(cM)
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	F = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = b + 636
	aj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aj == 0 {
		goto l
	}
	if ai == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if bA == ai {
		goto N
	}
	G = 0
O:
	if G != 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(b)+1276))
		bC = *(*int32)(unsafe.Add(a, uint32(b)+1272))
		bD = *(*int32)(unsafe.Add(a, uint32(b)+1268))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+1264))
		K = G
		c = bE
		g = bD
		h = bC
		i = bB
		L = ah
		goto m
	}
	Fn20(m, F, ah)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	G = aj
	goto O
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, P, Q, bn, bo, R, bp, bq, S, T, br, bs, bt, bu, bv, bw int64
	var U, V, bx, by, W, X, bz, Y, Z, bA, bB, bC, bD, i, bE, bF int64
	var j, aa, ab, bG, bH, bI, ac, k, ad, bJ, bK, bL, bM, ae, bN, bO int64
	var bP, af, l, ag, ah, bQ, bR, bS, bT, n, ai, aj, bU, bV, bW, bX int64
	var ak, al, bY, bZ, b0, b1, b2, b3, am, an, b4, b5, b6, b7, ao, b8 int64
	var b9, ap, aq, ar, as, o, at, au, av, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, aw, ax, ck, cl, cm, cn, co, cp, ay, az, cq, cr, cs int64
	var ct, aA, cu, cv, aB, aC, aD, aE, p, aF, aG, aH, cw, cx, cy, cz int64
	var cA, cB, aI, cC, cD, aJ, aK, cE, cF, cG, cH, cI, cJ int64
	var cK, b, aL, aM, z, u, cL, cM, cN, cO, q, cP, aN, v, aO, aP int32
	var aQ, A, w, cQ, cR, cS, cT, r, cU, aR, x, aS, cV, f, cW, aT int32
	var aU, aV, d, y, aW, aX, aY, cX, aZ, a0, cY, a1, a2, cZ, c0, c1 int32
	var a3, c2, c3, B, c4, c5, c6, C, c7, c8, a4, c9, da, db, dc, D int32
	var a5, dd, de, df, dg, E, g, a6, dh, di, a7, dj, F, dk, dl, dm int32
	var a8, dn, do, dp, e, a9, G, dq, dr, ds, dt, du, s, h, t, ba int32
	var H, dv, dw, dx, bb, dy, bc, I, dz, dA, dB, bd, dC, dD, dE, dF int32
	var dG, J, dH, dI, dJ, be, dK, dL, dM, dN, K, dO, dP, dQ, bf, dR int32
	var dS, dT, dU, dV, dW, dX, L, bg, dY int32
	var N, O, bh, dZ, d0, d1, bi, d2, d3, bj, bk, d4, d5, d6, bl, bm float64
	var d7, d8 float64
	_, _ = do, dt
	c = 0
	cK = m.G0
	b = cK - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if P == c {
		goto H
	}
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[1]))))
	z = aL * 12
	u = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if uint32(cL) <= uint32(u) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = u + aM
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	cN = 72
	*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(u)>>4)))) = uint8(cN)
	q = u
J:
	cP = 0
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	v = aN + q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	aO = q + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, aN+aO, int32(0), int32(32))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[1]))))
	A = aP * 12
	w = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	if uint32(cQ) <= uint32(w) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2]))) = w + aQ
	cR = *(*int32)(unsafe.Add(a, _consts[4]))
	cS = 72
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(w)>>4)))) = uint8(cS)
	r = w
L:
	cU = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	x = aR + r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	aS = r + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, aR+aS, int32(0), int32(32))
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	f = Fn2481(m, cV, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if -1 < q {
		aV = q
		goto M
	}
	N = base.F64_convert_i32_u(q)
	if base.F64_lt(N, float64(0)) != 0 {
		goto N
	}
	aT = 2147483647
O:
	if base.F64_ne(N, N) != 0 {
		goto P
	}
	aU = aT
Q:
	aV = aU
M:
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	y = d + f
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if -1 < r {
		aY = r
		goto R
	}
	O = base.F64_convert_i32_u(r)
	if base.F64_lt(O, float64(0)) != 0 {
		goto S
	}
	aW = 2147483647
T:
	if base.F64_ne(O, O) != 0 {
		goto U
	}
	aX = aW
V:
	aY = aX
R:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aY
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 12
	bh = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bh
	if f == 0 {
		goto b
	}
	cX = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if aZ == cX {
		goto b
	}
	a0 = int32(uint32(f) >> 4)
	if uint32(f) < uint32(aZ) {
		goto W
	}
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	a1 = int32(uint32(f) >> 5)
	a2 = cY + a1&134217472 + a1&224
	bn = *(*int64)(unsafe.Add(a, uint32(a2)))
	bo = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if bn&(int64(1)<<(uint(base.I64_extend_i32_u(a0))%64))&(bo^-1) == 0 {
		goto X
	}
W:
	cZ = *(*int32)(unsafe.Add(a, _consts[8]))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(f)>>9)))) = uint8(c0)
X:
	c1 = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+a0))))
	if a3 == 12 {
		goto b
	}
	if a3 == 246 {
		goto b
	}
	c2 = 12
	c3 = *(*int32)(unsafe.Add(a, _consts[64]))
	B = int32(uint32(f) >> 13)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+B))))
	switch c4 + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
b:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if R == 0 {
		goto d
	}
	if R != 7 {
		goto aa
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dZ) == 0 {
		goto d
	}
aa:
	if P != 6 {
		goto ab
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(d0) == 57600 {
		goto e
	}
ab:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	S = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	Fn1139(m, b+960, b+608, b+592, 132808088)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if D&-129 == 67 {
		goto e
	}
	if D < 6 {
		goto e
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a5 = 0
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d1) != a5) == a5 {
		goto e
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	Fn1148(m, b+928, b+576, b+560)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
e:
	U = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	bx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	Fn1121(m, b+960, b+544, b+528)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if base.I32_wrap_i64(W) != 6 {
		goto ac
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+960))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Y
	Z = X & 4294967295
	if Z == 72 {
		goto ad
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	Fn1512(m, b+896, b+512)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	Fn2582(m, b+496)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
ad:
	d2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	E = d + base.I32_trunc_sat_f64_u(d2)
	g = 0
x:
	if Z != 72 {
		goto ae
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a6 <= g {
		goto i
	}
	if uint32(a6) <= uint32(g) {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(dh) <= uint32(g) {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+di+g<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i
k:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bO
	s = g + 1
l:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bP
	af = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = af
	h = base.I32_wrap_i64(af)
	if h&-129 == 67 {
		goto m
	}
	if h < 6 {
		goto m
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	t = base.I32_trunc_sat_f64_u(d6)
	if base.B2i32(h == 7)&base.B2i32(t == 0) != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(bi) != 58304 {
		goto ag
	}
	ba = h + -67
	switch ba {
	case 0:
		goto y
	case 1, 2, 3, 4:
		goto ah
	case 5:
		goto ai
	default:
	}
	if h == 195 {
		goto y
	}
ah:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn1121(m, b+960, b+208, b+192)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bT
aj:
	co = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cp
	switch ba {
	case 0:
		goto z
	case 1, 2, 3, 4:
		goto ak
	case 5:
		goto A
	default:
	}
	if h == 195 {
		goto z
	}
ak:
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	cq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	Fn1121(m, b+960, b+144, b+128)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ct
B:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dR != 12 {
		goto al
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	Fn987(m, b+960, b+112, b+96, b+80)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	g = s
	goto x
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 12
	*(*float64)(unsafe.Add(a, uint32(l0))) = bh
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aI+-1) {
		goto am
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto n
	}
c:
	m.G0 = b + 976
	return
H:
	Fn2501(m, 42, 7592)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cO = Fn2503(m, aM, 72)
	a = m.M
	q = cO
	goto J
K:
	cT = Fn2503(m, aQ, 72)
	a = m.M
	r = cT
	goto L
a:
	return
N:
	aT = -2147483648
	goto O
P:
	aU = 0
	goto Q
S:
	aW = -2147483648
	goto T
U:
	aX = 0
	goto V
C:
	db = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(f)>>4)))) = uint8(c2)
	goto b
Z:
	if f&8191 != 0 {
		goto b
	}
	goto C
Y:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[65]))
	C = c6 + B*12
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if c7&8 == c5 {
		a4 = B
		goto an
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a4 = c8
an:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	da = base.I32_rem_u_s(f-a4<<13, c9)
	if da == 0 {
		goto C
	}
	goto b
ac:
	Fn2501(m, 42, 7632)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2501(m, 42, 7704)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ae
	goto k
i:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bI != 0 {
		goto ao
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(d4) == 0 {
		goto d
	}
ao:
	do = 0
	dp = m.G0
	e = dp - 16
	m.G0 = e
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	d5 = *(*float64)(unsafe.Add(a, _consts[66]))
	G = a9 + base.I32_trunc_sat_f64_u(d5)
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(dq) < 5 {
		goto ap
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 4 < uint32(dr) {
		goto aq
	}
ap:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
f:
	dt = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[67])) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[66])) = bK
	m.G0 = e + 16
	bL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	Fn983(m, b+960, b+448)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto d
ae:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	Fn1088(m, b+864, b+480)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	F = d + base.I32_trunc_sat_f64_u(d3)
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(dk) < 3 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(dl) <= 2 {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+dm)+16))
	if j == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(j) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
p:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ab+-1) {
		goto as
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		s = g
		goto l
	}
	goto i
af:
	if i&4398046511104 != 0 {
		a7 = b + 960
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
o:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	goto p
ar:
	if j&4398046511104 != 0 {
		a8 = b + 752
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto p
as:
	if ab == 0 {
		s = g
		goto l
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bH
	dn = Fn2487(m, b+464)
	a = m.M
	if dn == 0 {
		s = g
		goto l
	}
	goto i
aq:
	ds = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k = *(*int64)(unsafe.Add(a, uint32(a9+ds)+32))
	if k == 0 {
		ad = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
		*(*int64)(unsafe.Add(a, uint32(e))) = ad
		goto f
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = k
		goto f
	}
	if k&4398046511104 != 0 {
		Fn2482(m, e, k)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
A:
	K = d + t
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(dO) < 2 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(dP) <= 1 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dQ)+8))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p
r:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aG
	goto B
g:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aD
	goto A
s:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aC
	goto g
y:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ax
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	Fn1086(m, b+960, b+240, b+224)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cn
	goto aj
t:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	Fn1689(m, b+960, b+304, b+288, b+272, b+256)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cj
	g = s
	goto x
D:
	J = d + t
	dH = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(dH) < 2 {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(dI) <= 1 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+dJ)+8))
	if o == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(o) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = o
v:
	au = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	goto t
h:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ar
	goto D
w:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aq
	goto h
E:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	switch bc {
	case 0:
		goto F
	case 1, 2, 3, 4:
		goto av
	case 5:
		goto D
	default:
	}
	if h == 195 {
		goto F
	}
av:
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = an
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	Fn1121(m, b+960, b+336, b+320)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b7
	goto t
G:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	bY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	Fn1086(m, b+960, b+432, b+416)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b1
	goto E
m:
	Fn2501(m, 42, 7672)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bi
	bc = h + -67
	switch bc {
	case 0:
		goto G
	case 1, 2, 3, 4:
		goto aw
	case 5:
		goto ax
	default:
	}
	if h == 195 {
		goto G
	}
aw:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	bU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	Fn1121(m, b+960, b+400, b+384)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bX
	goto E
ai:
	H = d + t
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if dv == 0 {
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dw == 0 {
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+dx)))
	if l == 0 {
		goto s
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
		goto g
	}
	if l&4398046511104 != 0 {
		bb = b + 960
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
ax:
	I = d + t
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if dz == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if dA == 0 {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dB)))
	if n == 0 {
		goto w
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
		goto h
	}
	if n&4398046511104 != 0 {
		bd = b + 960
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
F:
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	Fn1086(m, b+800, b+368, b+352)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto t
u:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = at
	goto v
au:
	if o&4398046511104 != 0 {
		be = b + 960
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto v
z:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	cu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cv
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn1086(m, b+832, b+176, b+160)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto B
q:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aF
	goto r
at:
	if p&4398046511104 != 0 {
		bf = b + 960
		*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto r
n:
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(d7) == 57600 {
		goto c
	}
	aJ = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn1139(m, b+960, b+48, b+32, 132808088)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if L&-129 == 67 {
		goto c
	}
	if L < 6 {
		goto c
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bg = 0
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(d8) != bg) == bg {
		goto c
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	Fn1148(m, b+928, b+16, b)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto c
am:
	if aI == 0 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	dW = Fn2487(m, b+64)
	a = m.M
	if dW == 0 {
		goto c
	}
	goto n
	goto n
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, a4, g, fa, fb, fc, fd, fe, ci, ff, fg, fh, cj, ck, fi, fj int64
	var cl, fk, fl, cm, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, cn, fw int64
	var fx, co, a5, fy, fz, cp, cq, a6, cr, a7, cs, ct, ad, cu, cv, cw int64
	var fA, fB, fC, cx, a8, fD, fE, cy, cz, a9, cA, ba, cB, cC, ae, cD int64
	var cE, cF, fF, cG, cH, cI, fG, cJ, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, cK, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, cL, bb, f1 int64
	var f2, cM, cN, bc, cO, bd, cP, cQ, af, cR, cS, cT, f3, f4, f5, cU int64
	var be, f6, f7, cV, cW, bf, cX, bg, cY, cZ, ag, c0, c1, c2, f8, c3 int64
	var n, c4, f9, ga, gb, gc, gd, c5, ge, gf, gg, gh, c6, bh, gi, gj int64
	var c7, c8, bi, c9, bj, da, db, ah, dc, dd, de, gk, gl, gm, df, bk int64
	var gn, gp, dg, dh, bl, di, bm, dj, dk, ai, dl, dm, dn, gq, do, o int64
	var dp, gr, gs, gt, gu, gv, dq, gw, gx, gy, gz, L int64
	var gA, b, bn, gB, dr, gC, gD, gE, ds, dt, gF, du, aj, gG, ak, al int32
	var dv, N, dw, dx, O, bo, gH, bp, bq, gI, dy, dz, gJ, gK, gL, gM int32
	var c, br, bs, dA, dB, gN, dC, am, gO, an, ao, dD, P, dE, dF, Q int32
	var bt, gP, bu, bv, gQ, dG, f, dH, dI, bw, dJ, dK, bx, by, ap, dL int32
	var aq, ar, dM, gR, dN, dO, bz, as, gS, gT, gU, gV, h, dP, dQ, at int32
	var dR, dS, dT, au, gW, w, R, gX, gY, gZ, bA, g0, av, bB, x, g1 int32
	var g2, g3, g4, g5, bC, g6, g7, g8, g9, dU, aw, bD, y, ha, hb, hc int32
	var hd, he, z, S, hf, hg, hh, bE, hi, ax, bF, A, hj, hk, hl, hm int32
	var hn, bG, ho, hp, hq, hr, T, dV, ay, bH, az, dW, B, hs, bI, ht int32
	var dX, dY, aA, hu, hv, dZ, d0, hw, d1, aB, hx, aC, aD, d2, U, d3 int32
	var d4, V, bJ, hy, bK, bL, hz, d5, bM, hA, bN, aE, C, d6, d7, hB int32
	var D, W, hC, hD, hE, bO, hF, d8, bP, aF, hG, hH, d9, hI, hJ, hK int32
	var hL, ea, eb, bQ, aG, hM, hN, hO, ec, hP, E, X, hQ, hR, hS, bR int32
	var hT, ed, bS, aH, hU, hV, ee, hW, hX, hY, hZ, F, ef, eg, bT, p int32
	var Y, eh, q, Z, h0, h1, h2, ei, h3, ej, bU, aI, ek, el, h4, h5 int32
	var em, en, eo, h6, G, aa, h7, h8, h9, bV, ia, ep, bW, aJ, ib, ic int32
	var eq, id, ie, ig, ih, er, es, bX, aK, ii, ij, ik, et, il, H, ab int32
	var im, in, io, bY, ip, eu, bZ, aL, iq, ir, ev, is, it, iu, iv, I int32
	var ew, ex, ey, b0, b1, ez, aM, r, s, b2, eA, b3, aN, aO, aP, iw int32
	var eB, ix, eC, iy, iz, b4, b5, b6, b7, eD, iA, eE, eF, t, u, iB int32
	var iC, iD, eG, iE, eH, b8, v, iF, eI, eJ, b9, ca, eK, aQ, aR, aS int32
	var iG, eL, iH, eM, iI, iJ, cb, cc, cd, ce, eN, iK, eO, eP, eQ, eR int32
	var iL, eS, aT, iM, aU, i, eT, iN, J, cf, eU, eV, aV, eW, eX, d float64
	var eY, iO, aW, iP, aX, j, k, K, cg, eZ, aY, e0, ch, iQ, aZ, iR float64
	var a0, l, e1, a1, e2, e3, e4, e5, a2, iS, e6, e7, e8, a3, iT, iU float64
	var e9, ac float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gY, g6, g9, hg, ho, hr, hD, hI, hL, hR, hW, hZ, h8, id, ih, in
	_, _ = is, iv
	e = 0
	gA = m.G0
	b = gA - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == e {
		goto u
	}
	if a4 != 7 {
		goto Z
	}
	iL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		goto u
	}
Z:
	bn = base.I32_wrap_i64(a4)
	if uint32(bn+-1) < 2 {
		goto v
	}
	if bn == 195 {
		goto v
	}
	if bn != 67 {
		goto aa
	}
v:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	fa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fb
	Fn1365(m, b+480, b+320, b+304, b+288)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
ab:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fe
	ci = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ci
	eS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	dr = base.I32_wrap_i64(ci)
	if dr != 72 {
		goto ac
	}
	gC = *(*int32)(unsafe.Add(a, _consts[5]))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+base.I32_trunc_sat_f64_u(eS))))
	d = base.F64_convert_i32_u(gD)
b:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4674786990745452544
	gL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gL == 0 {
		goto ad
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fm&4294967167 != 67 {
		goto ae
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
af:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fs
ad:
	eY = float64(0)
	if base.F64_eq(d, eY) != 0 {
		L = cm
		ac = eY
		goto c
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto ag
	}
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	iO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	br = base.I32_trunc_sat_f64_u(iO)
	bs = c + br
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dA != -1 {
		f = dA
		goto ah
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fu
	dB = b + 192
	aW = float64(0)
	gN = 0
	dC = *(*int32)(unsafe.Add(a, _consts[5]))
	iP = *(*float64)(unsafe.Add(a, uint32(dB)))
	am = dC + base.I32_trunc_sat_f64_u(iP)
	gO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(dC+(gO-an)+-4)))
	if ao < gN {
		j = aW
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if -1 < dD {
		bv = dD
		goto w
	}
	fv = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	P = base.I32_wrap_i64(fv)
	if 83 <= P {
		goto ai
	}
	Q = 1
j:
	bt = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if -1 < bt {
		goto aj
	}
	if ao < an {
		j = aW
		goto d
	}
	aX = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ao-an), base.F64_convert_i32_u(Q)))
	if base.F64_gt(aX, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(aX, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bu = base.I32_trunc_sat_f64_s(aX)
ak:
	if bu < 0 {
		j = aW
		goto d
	}
	bv = bu
w:
	j = base.F64_convert_i32_u(bv)
d:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto y
	}
	dG = base.I32_trunc_sat_f64_s(j)
al:
	f = dG
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	if base.F64_gt(d, float64(1)) != 0 {
		goto am
	}
	k = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto z
	}
	bw = base.I32_trunc_sat_f64_s(k)
ao:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto A
	}
	bx = base.I32_trunc_sat_f64_s(d)
ap:
	by = 0
	if by < bx {
		goto aq
	}
	ap = by
ar:
	dL = 4
	if dL < ap {
		goto as
	}
	aq = dL
at:
	if 16777217 <= ap {
		goto au
	}
	ar = aq << 3
	dM = ar + 16
	if uint32(dM) < 8193 {
		goto av
	}
	gR = Fn2503(m, dM, 72)
	a = m.M
	h = gR
B:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[5]))
	at = dQ + h
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dR = h + 16
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(at))) = by
	if ar == dP {
		goto aw
	}
	base.MemoryFill(m, dQ+dR, int32(0), ar)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	K = base.F64_mul(d, float64(4))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto C
	}
	au = base.I32_trunc_sat_f64_s(K)
ax:
	if uint32(au) < 8193 {
		goto ay
	}
	gW = m.G0
	w = gW - 32
	m.G0 = w
	R = au
D:
	gX = *(*int32)(unsafe.Add(a, _consts[6]))
	if gX != 0 {
		goto az
	}
	Fn2505(m)
	a = m.M
	goto D
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 528
	return
aA:
	em = C << 1
	en = em + 6
	if uint32(en) < 8193 {
		goto aB
	}
	eo = 67
	h6 = m.G0
	G = h6 - 32
	m.G0 = G
	aa = en
E:
	h7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if h7 != 0 {
		goto aC
	}
	Fn2505(m)
	a = m.M
	goto E
u:
	Fn2501(m, 42, 5200)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fd
	goto ab
a:
	return
ac:
	if 11 < uint32(dr+-80) {
		goto aD
	}
	gE = *(*int32)(unsafe.Add(a, _consts[5]))
	ds = *(*int32)(unsafe.Add(a, uint32(gE+base.I32_trunc_sat_f64_u(eS))))
	if ds != -1 {
		dz = ds
		goto aE
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fg
	dt = b + 224
	aT = float64(0)
	gF = 0
	du = *(*int32)(unsafe.Add(a, _consts[5]))
	iM = *(*float64)(unsafe.Add(a, uint32(dt)))
	aj = du + base.I32_trunc_sat_f64_u(iM)
	gG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = *(*int32)(unsafe.Add(a, uint32(du+(gG-ak)+-4)))
	if al < gF {
		i = aT
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if -1 < dv {
		bq = dv
		goto F
	}
	fh = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	N = base.I32_wrap_i64(fh)
	if 83 <= N {
		goto aF
	}
	O = 1
k:
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if -1 < bo {
		goto aG
	}
	if al < ak {
		i = aT
		goto e
	}
	aU = base.F64_floor(base.F64_div(base.F64_convert_i32_s(al-ak), base.F64_convert_i32_u(O)))
	if base.F64_gt(aU, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aU, float64(2.147483648e+09)) == 0 {
		goto G
	}
	bp = base.I32_trunc_sat_f64_s(aU)
aH:
	if bp < 0 {
		i = aT
		goto e
	}
	bq = bp
F:
	i = base.F64_convert_i32_u(bq)
e:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto H
	}
	dy = base.I32_trunc_sat_f64_s(i)
aI:
	dz = dy
aE:
	d = base.F64_convert_i32_s(dz)
	goto b
aD:
	cj = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	fi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	Fn1121(m, b+512, b+272, b+256)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = eT
	if base.I32_wrap_i64(cl) == 1 {
		J = eT
		goto aJ
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fl
	Fn989(m, b+512, b+240)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = iN
aJ:
	cf = float64(0)
	if base.F64_gt(J, cf)|base.F64_lt(J, cf) != 1 {
		d = cf
		goto b
	}
	if base.F64_eq(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aV = J
		goto aK
	}
	eU = float64(0)
	eV = base.F64_trunc(J)
	if base.F64_eq(eV, eU) != 0 {
		d = eU
		goto b
	}
	aV = eV
aK:
	eW = float64(0)
	if base.F64_le(aV, eW) != 0 {
		d = eW
		goto b
	}
	eX = float64(9.007199254740991e+15)
	if base.F64_gt(aV, eX) != 0 {
		d = eX
		goto b
	}
	d = aV
	goto b
aF:
	if !(85 <= uint32(N)) {
		O = 2
		goto k
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto k
	}
	if N == 90 {
		goto aL
	}
	dw = 8
aM:
	if N == 89 {
		goto aN
	}
	dx = dw
aO:
	O = dx
	goto k
aL:
	dw = 4
	goto aM
aN:
	dx = 2
	goto aO
G:
	gH = Fn2490(m, aU)
	a = m.M
	bp = gH
	goto aH
aG:
	if bo*O+ak <= al {
		bq = bo
		goto F
	}
	i = aT
	goto e
H:
	gI = Fn2490(m, i)
	a = m.M
	dy = gI
	goto aI
ae:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	Fn982(m, b+512, b+208)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto af
ag:
	Fn2501(m, 45, 33144)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if !(85 <= uint32(P)) {
		Q = 2
		goto j
	}
	if !(87 <= uint32(P)) {
		Q = 4
		goto j
	}
	if P == 90 {
		goto aP
	}
	dE = 8
aQ:
	if P == 89 {
		goto aR
	}
	dF = dE
aS:
	Q = dF
	goto j
aP:
	dE = 4
	goto aQ
aR:
	dF = 2
	goto aS
x:
	gP = Fn2490(m, aX)
	a = m.M
	bu = gP
	goto ak
aj:
	if bt*Q+an <= ao {
		bv = bt
		goto w
	}
	j = aW
	goto d
y:
	gQ = Fn2490(m, j)
	a = m.M
	dG = gQ
	goto al
am:
	k = base.F64_mul(base.F64_add(d, float64(-1)), base.F64_convert_i32_s(f))
	goto an
z:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aT
	}
	dH = 2147483647
aU:
	if base.F64_ne(k, k) != 0 {
		goto aV
	}
	dI = dH
aW:
	bw = dI
	goto ao
aT:
	dH = -2147483648
	goto aU
aV:
	dI = 0
	goto aW
A:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aX
	}
	dJ = 2147483647
aY:
	if base.F64_ne(d, d) != 0 {
		goto aZ
	}
	dK = dJ
a0:
	bx = dK
	goto ap
aX:
	dJ = -2147483648
	goto aY
aZ:
	dK = 0
	goto a0
aq:
	ap = bx
	goto ar
as:
	aq = ap
	goto at
au:
	Fn2571(m, base.I64_extend_i32_u(aq))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+23)>>3))+uint32(_consts[68]))))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1)+uint32(_consts[1]))))
	bz = dN * 12
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[2])))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	if !(uint32(gS) <= uint32(as)) {
		*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[2]))) = as + dO
		gT = *(*int32)(unsafe.Add(a, _consts[4]))
		gU = 72
		*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(as)>>4)))) = uint8(gU)
		h = as
		goto B
	}
	gV = Fn2503(m, dO, 72)
	a = m.M
	h = gV
	goto B
C:
	if base.F64_lt(K, float64(0)) != 0 {
		goto a1
	}
	dS = 2147483647
a2:
	if base.F64_ne(K, K) != 0 {
		goto a3
	}
	dT = dS
a4:
	au = dT
	goto ax
a1:
	dS = -2147483648
	goto a2
a3:
	dT = 0
	goto a4
f:
	if cn == 195 {
		goto a5
	}
	cg = float64(0)
a6:
	dV = 2147483647
	if uint32(T) < uint32(dV) {
		goto a7
	}
	ay = dV
a8:
	if base.F64_gt(d, float64(0)) == 0 {
		e3 = cg
		C = bw
		goto a9
	}
	bH = 0
	eZ = float64(0)
	aY = cg
	az = bw
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = eZ
	cG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	fG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fG
	dW = bH + 1
	if dW < bH {
		goto bb
	}
	B = dW
bc:
	Fn1124(m, b+512, b+176, b+160)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bI = base.I32_wrap_i64(cJ)
	if bI != 0 {
		goto bd
	}
	bN = 0
	a1 = aY
	aE = az
I:
	*(*int32)(unsafe.Add(a, uint32(c+ay+B<<2+-4))) = bN
	e2 = base.F64_convert_i32_s(B)
	if base.F64_gt(d, e2) != 0 {
		bH = B
		eZ = e2
		aY = a1
		az = aE
		goto ba
	}
	e3 = a1
	C = aE
a9:
	if base.F64_eq(e3, float64(0)) != 0 {
		goto aA
	}
	d6 = C + 6
	if uint32(d6) < 8193 {
		goto be
	}
	d7 = 195
	hB = m.G0
	D = hB - 32
	m.G0 = D
	W = d6
J:
	hC = *(*int32)(unsafe.Add(a, _consts[6]))
	if hC != 0 {
		goto bf
	}
	Fn2505(m)
	a = m.M
	goto J
ay:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[68]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[1]))))
	bD = dU * 12
	y = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2])))
	ha = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3])))
	if uint32(ha) <= uint32(y) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2]))) = y + aw
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[4]))
	hd = 254
	*(*uint8)(unsafe.Add(a, uint32(hc+int32(uint32(y)>>4)))) = uint8(hd)
	if aw == hb {
		T = y
		goto f
	}
	base.MemoryFill(m, c+y, int32(0), aw)
	T = y
	goto f
bh:
	T = bC
	goto f
bi:
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = g7
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	fA = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fA) >> 20)
	g8 = *(*int32)(unsafe.Add(a, _consts[71]))
	g9 = Fn2475(m, g8, 16784746, w)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = w + 32
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2]))) = x + av
	g2 = *(*int32)(unsafe.Add(a, _consts[4]))
	g3 = -2
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(x)>>4)))) = uint8(g3)
	if av == 0 {
		bC = x
		goto l
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, g5+x, g4, av)
	bC = x
	goto l
az:
	gY = 0
	fw = *(*int64)(unsafe.Add(a, _consts[72]))
	fx = *(*int64)(unsafe.Add(a, _consts[73]))
	co = fw + fx
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	fy = *(*int64)(unsafe.Add(a, _consts[75]))
	if fy < 51 {
		a7 = a5
		goto bk
	}
	fz = *(*int64)(unsafe.Add(a, _consts[76]))
	cp = fz << 1
	cq = 134217728
	if cp < cq {
		goto bl
	}
	a6 = cq
bm:
	if a5 < a6 {
		goto bn
	}
	cr = a5
bo:
	a7 = cr
bk:
	cs = 134217728
	ct = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	if uint64(ct) < uint64(cs) {
		goto bp
	}
	ad = 0
bq:
	cu = 1048576
	if uint64(cu) < uint64(ad) {
		goto br
	}
	cv = cu
bs:
	if uint64(ad) < uint64(a7) {
		goto bt
	}
	cw = a7
bu:
	if co < cw {
		goto bv
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn2524(m, co)
	a = m.M
bv:
	if uint32(R) < 8193 {
		goto bw
	}
	gZ = Fn2525(m, R, 0)
	a = m.M
	bC = gZ
	goto l
bl:
	a6 = cp
	goto bm
bn:
	cr = a6
	goto bo
bp:
	ad = int64(uint64(cs-ct) >> 2)
	goto bq
br:
	cv = ad
	goto bs
bt:
	cw = cv
	goto bu
bw:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[68]))))
	g0 = Fn2523(m, bA)
	a = m.M
	if g0 == 0 {
		goto bi
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[1]))))
	bB = bA * 12
	x = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	if uint32(g1) <= uint32(x) {
		R = av
		goto D
	}
	goto bj
bg:
	he = m.G0
	z = he - 32
	m.G0 = z
	S = aw
K:
	hf = *(*int32)(unsafe.Add(a, _consts[6]))
	if hf != 0 {
		goto bx
	}
	Fn2505(m)
	a = m.M
	goto K
by:
	T = bG
	goto f
bz:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	fF = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fF) >> 20)
	hq = *(*int32)(unsafe.Add(a, _consts[71]))
	hr = Fn2475(m, hq, 16784746, z)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = z + 32
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[2]))) = A + ax
	hk = *(*int32)(unsafe.Add(a, _consts[4]))
	hl = -2
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(A)>>4)))) = uint8(hl)
	if ax == 0 {
		bG = A
		goto m
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, hn+A, hm, ax)
	bG = A
	goto m
bx:
	hg = 0
	fB = *(*int64)(unsafe.Add(a, _consts[72]))
	fC = *(*int64)(unsafe.Add(a, _consts[73]))
	cx = fB + fC
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	fD = *(*int64)(unsafe.Add(a, _consts[75]))
	if fD < 51 {
		ba = a8
		goto bB
	}
	fE = *(*int64)(unsafe.Add(a, _consts[76]))
	cy = fE << 1
	cz = 134217728
	if cy < cz {
		goto bC
	}
	a9 = cz
bD:
	if a8 < a9 {
		goto bE
	}
	cA = a8
bF:
	ba = cA
bB:
	cB = 134217728
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	if uint64(cC) < uint64(cB) {
		goto bG
	}
	ae = 0
bH:
	cD = 1048576
	if uint64(cD) < uint64(ae) {
		goto bI
	}
	cE = cD
bJ:
	if uint64(ae) < uint64(ba) {
		goto bK
	}
	cF = ba
bL:
	if cx < cF {
		goto bM
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn2524(m, cx)
	a = m.M
bM:
	if uint32(S) < 8193 {
		goto bN
	}
	hh = Fn2525(m, S, 0)
	a = m.M
	bG = hh
	goto m
bC:
	a9 = cy
	goto bD
bE:
	cA = a9
	goto bF
bG:
	ae = int64(uint64(cB-cC) >> 2)
	goto bH
bI:
	cE = ae
	goto bJ
bK:
	cF = cE
	goto bL
bN:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[68]))))
	hi = Fn2523(m, bE)
	a = m.M
	if hi == 0 {
		goto bz
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[1]))))
	bF = bE * 12
	A = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[2])))
	hj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[3])))
	if uint32(hj) <= uint32(A) {
		S = ax
		goto K
	}
	goto bA
a5:
	cg = float64(1)
	goto a6
a7:
	ay = T
	goto a8
bb:
	B = 2147483647
	goto bc
bd:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(base.I32_trunc_sat_f64_u(e0) != 0)|base.B2i32(bI != 7) == 0 {
		bN = 0
		a1 = aY
		aE = az
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e0
	if bI&-129 != 67 {
		goto bO
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fI
bP:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fM
	dX = B + -1
	ch = base.F64_convert_i32_s(dX)
	if 0 < B {
		aA = dX
		goto bQ
	}
	if base.F64_gt(ch, float64(0)) != 0 {
		goto bR
	}
	dY = 0
bS:
	aA = dY
bQ:
	if 2147483646 < uint32(aA) {
		goto L
	}
	if base.F64_ne(ch, base.F64_convert_i32_u(aA)) != 0 {
		goto L
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fO
	Fn2578(m, h, aA, b+80)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
bT:
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iQ))))
	if dZ != -1 {
		bM = dZ
		goto bU
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fX
	d0 = b + 64
	aZ = float64(0)
	hw = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[5]))
	iR = *(*float64)(unsafe.Add(a, uint32(d0)))
	aB = d1 + base.I32_trunc_sat_f64_u(iR)
	hx = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d1+(hx-aC)+-4)))
	if aD < hw {
		l = aZ
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if -1 < d2 {
		bL = d2
		goto M
	}
	fY = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	U = base.I32_wrap_i64(fY)
	if 83 <= U {
		goto bV
	}
	V = 1
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if -1 < bJ {
		goto bW
	}
	if aD < aC {
		l = aZ
		goto g
	}
	a0 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aD-aC), base.F64_convert_i32_u(V)))
	if base.F64_gt(a0, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(a0, float64(2.147483648e+09)) == 0 {
		goto N
	}
	bK = base.I32_trunc_sat_f64_s(a0)
bX:
	if bK < 0 {
		l = aZ
		goto g
	}
	bL = bK
M:
	l = base.F64_convert_i32_u(bL)
g:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto O
	}
	d5 = base.I32_trunc_sat_f64_s(l)
bY:
	bM = d5
bU:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if hA == 195 {
		goto bZ
	}
	e1 = float64(0)
b0:
	bN = bM
	a1 = e1
	aE = bM + az
	goto I
bO:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fK
	Fn982(m, b+496, b+144)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto bP
bR:
	dY = -1
	goto bS
L:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ch
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cK
	fR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	fT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fV
	Fn1126(m, b+432, b+128, b+112, b+96)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bT
bV:
	if !(85 <= uint32(U)) {
		V = 2
		goto n
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto n
	}
	if U == 90 {
		goto b1
	}
	d3 = 8
b2:
	if U == 89 {
		goto b3
	}
	d4 = d3
b4:
	V = d4
	goto n
b1:
	d3 = 4
	goto b2
b3:
	d4 = 2
	goto b4
N:
	hy = Fn2490(m, a0)
	a = m.M
	bK = hy
	goto bX
bW:
	if bJ*V+aC <= aD {
		bL = bJ
		goto M
	}
	l = aZ
	goto g
O:
	hz = Fn2490(m, l)
	a = m.M
	d5 = hz
	goto bY
bZ:
	e1 = aY
	goto b0
o:
	*(*int32)(unsafe.Add(a, uint32(c+F))) = C
	e4 = float64(0)
	e5 = base.F64_convert_i32_u(F)
	c3 = 195
	if base.F64_gt(d, e4) == 0 {
		L = c3
		ac = e5
		goto c
	}
	ef = 2147483647
	if uint32(F) < uint32(ef) {
		goto b5
	}
	eg = ef
b6:
	bT = c + h
	p = 0
	a2 = e4
	Y = eg
b7:
	if p < 1 {
		goto b8
	}
	if f == 0 {
		goto b9
	}
	base.MemoryCopy(m, c+Y+4, bs+4, f)
b9:
	q = p
	Z = Y + f
P:
	if 2147483646 < uint32(q) {
		goto Q
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(q)) != 0 {
		goto Q
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(h0) <= uint32(q) {
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(h1) <= uint32(q) {
		goto p
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+h2+q<<3)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
q:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gf
cb:
	ej = p + 1
	if ej < p {
		goto cc
	}
	bU = ej
cd:
	aI = *(*int32)(unsafe.Add(a, uint32(c+ay+p<<2)))
	if aI == 0 {
		el = Z
		goto ce
	}
	if aI == 0 {
		goto cf
	}
	ek = 4
	iS = *(*float64)(unsafe.Add(a, uint32(b)+432))
	base.MemoryCopy(m, c+Z+ek, c+base.I32_trunc_sat_f64_u(iS)+ek, aI)
cf:
	el = aI + Z
ce:
	e6 = base.F64_convert_i32_s(bU)
	if base.F64_gt(d, e6) != 0 {
		p = bU
		a2 = e6
		Y = el
		goto b7
	}
	L = c3
	ac = e5
	goto c
be:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+13)>>3))+uint32(_consts[68]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea<<1)+uint32(_consts[1]))))
	bQ = ea * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[2])))
	hM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	if uint32(hM) <= uint32(aG) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[2]))) = aG + eb
	hN = *(*int32)(unsafe.Add(a, _consts[4]))
	hO = 195
	*(*uint8)(unsafe.Add(a, uint32(hN+int32(uint32(aG)>>4)))) = uint8(hO)
	F = aG
	goto o
ch:
	F = d9
	goto o
ci:
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hJ
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	f3 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(f3) >> 20)
	hK = *(*int32)(unsafe.Add(a, _consts[71]))
	hL = Fn2475(m, hK, 16784746, D)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = D + 32
	goto ch
cj:
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[2]))) = aF + d8
	hH = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(hH+int32(uint32(aF)>>4)))) = uint8(d7)
	d9 = aF
	goto R
bf:
	hD = 0
	fZ = *(*int64)(unsafe.Add(a, _consts[72]))
	f0 = *(*int64)(unsafe.Add(a, _consts[73]))
	cL = fZ + f0
	bb = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	f1 = *(*int64)(unsafe.Add(a, _consts[75]))
	if f1 < 51 {
		bd = bb
		goto ck
	}
	f2 = *(*int64)(unsafe.Add(a, _consts[76]))
	cM = f2 << 1
	cN = 134217728
	if cM < cN {
		goto cl
	}
	bc = cN
cm:
	if bb < bc {
		goto cn
	}
	cO = bb
co:
	bd = cO
ck:
	cP = 134217728
	cQ = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	if uint64(cQ) < uint64(cP) {
		goto cp
	}
	af = 0
cq:
	cR = 1048576
	if uint64(cR) < uint64(af) {
		goto cr
	}
	cS = cR
cs:
	if uint64(af) < uint64(bd) {
		goto ct
	}
	cT = bd
cu:
	if cL < cT {
		goto cv
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn2524(m, cL)
	a = m.M
cv:
	if uint32(W) < 8193 {
		goto cw
	}
	hE = Fn2525(m, W, d7)
	a = m.M
	d9 = hE
	goto R
cl:
	bc = cM
	goto cm
cn:
	cO = bc
	goto co
cp:
	af = int64(uint64(cP-cQ) >> 2)
	goto cq
cr:
	cS = af
	goto cs
ct:
	cT = cS
	goto cu
cw:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[68]))))
	hF = Fn2523(m, bO)
	a = m.M
	if hF == 0 {
		goto ci
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[1]))))
	bP = bO * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[2])))
	hG = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3])))
	if uint32(hG) <= uint32(aF) {
		W = d8
		goto J
	}
	goto cj
cg:
	ec = 195
	hP = m.G0
	E = hP - 32
	m.G0 = E
	X = eb
S:
	hQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if hQ != 0 {
		goto cx
	}
	Fn2505(m)
	a = m.M
	goto S
cy:
	F = ee
	goto o
cz:
	hW = 0
	hX = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = hX
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	f8 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(f8) >> 20)
	hY = *(*int32)(unsafe.Add(a, _consts[71]))
	hZ = Fn2475(m, hY, 16784746, E)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = E + 32
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[2]))) = aH + ed
	hV = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(hV+int32(uint32(aH)>>4)))) = uint8(ec)
	ee = aH
	goto T
cx:
	hR = 0
	f4 = *(*int64)(unsafe.Add(a, _consts[72]))
	f5 = *(*int64)(unsafe.Add(a, _consts[73]))
	cU = f4 + f5
	be = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	f6 = *(*int64)(unsafe.Add(a, _consts[75]))
	if f6 < 51 {
		bg = be
		goto cB
	}
	f7 = *(*int64)(unsafe.Add(a, _consts[76]))
	cV = f7 << 1
	cW = 134217728
	if cV < cW {
		goto cC
	}
	bf = cW
cD:
	if be < bf {
		goto cE
	}
	cX = be
cF:
	bg = cX
cB:
	cY = 134217728
	cZ = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	if uint64(cZ) < uint64(cY) {
		goto cG
	}
	ag = 0
cH:
	c0 = 1048576
	if uint64(c0) < uint64(ag) {
		goto cI
	}
	c1 = c0
cJ:
	if uint64(ag) < uint64(bg) {
		goto cK
	}
	c2 = bg
cL:
	if cU < c2 {
		goto cM
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn2524(m, cU)
	a = m.M
cM:
	if uint32(X) < 8193 {
		goto cN
	}
	hS = Fn2525(m, X, ec)
	a = m.M
	ee = hS
	goto T
cC:
	bf = cV
	goto cD
cE:
	cX = bf
	goto cF
cG:
	ag = int64(uint64(cY-cZ) >> 2)
	goto cH
cI:
	c1 = ag
	goto cJ
cK:
	c2 = c1
	goto cL
cN:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[68]))))
	hT = Fn2523(m, bR)
	a = m.M
	if hT == 0 {
		goto cz
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[1]))))
	bS = bR * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[2])))
	hU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[3])))
	if uint32(hU) <= uint32(aH) {
		X = ed
		goto S
	}
	goto cA
b5:
	eg = F
	goto b6
b8:
	if -1 < p {
		q = 0
		Z = Y
		goto P
	}
	if base.F64_gt(a2, float64(0)) != 0 {
		goto cO
	}
	eh = 0
cP:
	q = eh
	Z = Y
	goto P
cO:
	eh = -1
	goto cP
p:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c5
	goto q
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a2
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c4
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	gb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	Fn1121(m, b+512, b+16, b)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gd
	goto cb
ca:
	if n&4398046511104 != 0 {
		ei = b + 512
		*(*int64)(unsafe.Add(a, uint32(ei)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ei))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
cc:
	bU = 2147483647
	goto cd
r:
	*(*int32)(unsafe.Add(a, uint32(c+I))) = C
	e7 = float64(0)
	e8 = base.F64_convert_i32_u(I)
	do = 67
	if base.F64_gt(d, e7) == 0 {
		L = do
		ac = e8
		goto c
	}
	ew = 2147483647
	if uint32(I) < uint32(ew) {
		goto cQ
	}
	ex = ew
cR:
	ey = f & 3
	b0 = c + h
	b1 = f << 1
	ez = 4
	aM = c + ez
	a3 = e7
	r = 0
	s = ex
cS:
	if r < 1 {
		goto cT
	}
	if cn != 195 {
		goto cU
	}
	if f < 1 {
		goto h
	}
	if uint32(f) < 4 {
		b5 = 0
		goto cV
	}
	b2 = s
	eA = 0
	b3 = br
cW:
	aN = c + b2
	aO = 4
	aP = c + b3
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aO))))
	*(*uint16)(unsafe.Add(a, uint32(aN+aO))) = uint16(iw)
	eB = 6
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aP+5))))
	*(*uint16)(unsafe.Add(a, uint32(aN+eB))) = uint16(ix)
	eC = 8
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aP+eB))))
	*(*uint16)(unsafe.Add(a, uint32(aN+eC))) = uint16(iy)
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(aP+7))))
	*(*uint16)(unsafe.Add(a, uint32(aN+10))) = uint16(iz)
	b4 = eA + aO
	if f&2147483644 != b4 {
		b2 = b2 + eC
		eA = b4
		b3 = b3 + aO
		goto cW
	}
	if ey == 0 {
		goto h
	}
	b5 = b4
cV:
	b6 = aM + br + b5
	b7 = aM + (s + b5<<1)
	eD = ey
cX:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(iA)
	eE = eD + -1
	if eE != 0 {
		b6 = b6 + 1
		b7 = b7 + 2
		eD = eE
		goto cX
	}
h:
	t = r
	u = s + b1
U:
	if 2147483646 < uint32(t) {
		goto V
	}
	if base.F64_ne(a3, base.F64_convert_i32_u(t)) != 0 {
		goto V
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(iB) <= uint32(t) {
		goto s
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(iC) <= uint32(t) {
		goto s
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+iD+t<<3)))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
t:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gx
cZ:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gz
	eH = r + 1
	if eH < r {
		goto c0
	}
	b8 = eH
c1:
	v = *(*int32)(unsafe.Add(a, uint32(c+ay+r<<2)))
	if v == 0 {
		eR = u
		goto c2
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if iF != 195 {
		goto c3
	}
	if v < 1 {
		goto i
	}
	eI = v & 3
	iT = *(*float64)(unsafe.Add(a, uint32(b)+384))
	eJ = base.I32_trunc_sat_f64_u(iT)
	if uint32(v) < 4 {
		cc = 0
		goto c4
	}
	b9 = eJ
	ca = u
	eK = 0
c5:
	aQ = c + ca
	aR = 4
	aS = c + b9
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+aR))) = uint16(iG)
	eL = 6
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aS+5))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+eL))) = uint16(iH)
	eM = 8
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aS+eL))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+eM))) = uint16(iI)
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aS+7))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+10))) = uint16(iJ)
	cb = eK + aR
	if v&2147483644 != cb {
		b9 = b9 + aR
		ca = ca + eM
		eK = cb
		goto c5
	}
	if eI == 0 {
		goto i
	}
	cc = cb
c4:
	cd = aM + (cc + eJ)
	ce = aM + (u + cc<<1)
	eN = eI
c6:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(iK)
	eO = eN + -1
	if eO != 0 {
		cd = cd + 1
		ce = ce + 2
		eN = eO
		goto c6
	}
i:
	eR = v<<1 + u
c2:
	e9 = base.F64_convert_i32_s(b8)
	if base.F64_gt(d, e9) != 0 {
		a3 = e9
		r = b8
		s = eR
		goto cS
	}
	L = do
	ac = e8
	goto c
aB:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(em+13)>>3))+uint32(_consts[68]))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[1]))))
	bX = er * 12
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2])))
	ii = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	if uint32(ii) <= uint32(aK) {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2]))) = aK + es
	ij = *(*int32)(unsafe.Add(a, _consts[4]))
	ik = 67
	*(*uint8)(unsafe.Add(a, uint32(ij+int32(uint32(aK)>>4)))) = uint8(ik)
	I = aK
	goto r
c8:
	I = eq
	goto r
c9:
	id = 0
	ie = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = ie
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	gk = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(gk) >> 20)
	ig = *(*int32)(unsafe.Add(a, _consts[71]))
	ih = Fn2475(m, ig, 16784746, G)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = G + 32
	goto c8
da:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[2]))) = aJ + ep
	ic = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(ic+int32(uint32(aJ)>>4)))) = uint8(eo)
	eq = aJ
	goto W
aC:
	h8 = 0
	gg = *(*int64)(unsafe.Add(a, _consts[72]))
	gh = *(*int64)(unsafe.Add(a, _consts[73]))
	c6 = gg + gh
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	gi = *(*int64)(unsafe.Add(a, _consts[75]))
	if gi < 51 {
		bj = bh
		goto db
	}
	gj = *(*int64)(unsafe.Add(a, _consts[76]))
	c7 = gj << 1
	c8 = 134217728
	if c7 < c8 {
		goto dc
	}
	bi = c8
dd:
	if bh < bi {
		goto de
	}
	c9 = bh
df:
	bj = c9
db:
	da = 134217728
	db = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	if uint64(db) < uint64(da) {
		goto dg
	}
	ah = 0
dh:
	dc = 1048576
	if uint64(dc) < uint64(ah) {
		goto di
	}
	dd = dc
dj:
	if uint64(ah) < uint64(bj) {
		goto dk
	}
	de = bj
dl:
	if c6 < de {
		goto dm
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn2524(m, c6)
	a = m.M
dm:
	if uint32(aa) < 8193 {
		goto dn
	}
	h9 = Fn2525(m, aa, eo)
	a = m.M
	eq = h9
	goto W
dc:
	bi = c7
	goto dd
de:
	c9 = bi
	goto df
dg:
	ah = int64(uint64(da-db) >> 2)
	goto dh
di:
	dd = ah
	goto dj
dk:
	de = dd
	goto dl
dn:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[68]))))
	ia = Fn2523(m, bV)
	a = m.M
	if ia == 0 {
		goto c9
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[1]))))
	bW = bV * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[2])))
	ib = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[3])))
	if uint32(ib) <= uint32(aJ) {
		aa = ep
		goto E
	}
	goto da
c7:
	et = 67
	il = m.G0
	H = il - 32
	m.G0 = H
	ab = es
X:
	im = *(*int32)(unsafe.Add(a, _consts[6]))
	if im != 0 {
		goto do
	}
	Fn2505(m)
	a = m.M
	goto X
dp:
	I = ev
	goto r
dq:
	is = 0
	it = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = it
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	gq = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(gq) >> 20)
	iu = *(*int32)(unsafe.Add(a, _consts[71]))
	iv = Fn2475(m, iu, 16784746, H)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = H + 32
	goto dp
dr:
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[2]))) = aL + eu
	ir = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*uint8)(unsafe.Add(a, uint32(ir+int32(uint32(aL)>>4)))) = uint8(et)
	ev = aL
	goto Y
do:
	in = 0
	gl = *(*int64)(unsafe.Add(a, _consts[72]))
	gm = *(*int64)(unsafe.Add(a, _consts[73]))
	df = gl + gm
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	gn = *(*int64)(unsafe.Add(a, _consts[75]))
	if gn < 51 {
		bm = bk
		goto ds
	}
	gp = *(*int64)(unsafe.Add(a, _consts[76]))
	dg = gp << 1
	dh = 134217728
	if dg < dh {
		goto dt
	}
	bl = dh
du:
	if bk < bl {
		goto dv
	}
	di = bk
dw:
	bm = di
ds:
	dj = 134217728
	dk = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	if uint64(dk) < uint64(dj) {
		goto dx
	}
	ai = 0
dy:
	dl = 1048576
	if uint64(dl) < uint64(ai) {
		goto dz
	}
	dm = dl
dA:
	if uint64(ai) < uint64(bm) {
		goto dB
	}
	dn = bm
dC:
	if df < dn {
		goto dD
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn2524(m, df)
	a = m.M
dD:
	if uint32(ab) < 8193 {
		goto dE
	}
	io = Fn2525(m, ab, et)
	a = m.M
	ev = io
	goto Y
dt:
	bl = dg
	goto du
dv:
	di = bl
	goto dw
dx:
	ai = int64(uint64(dj-dk) >> 2)
	goto dy
dz:
	dm = ai
	goto dA
dB:
	dn = dm
	goto dC
dE:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[68]))))
	ip = Fn2523(m, bY)
	a = m.M
	if ip == 0 {
		goto dq
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[1]))))
	bZ = bY * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[2])))
	iq = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	if uint32(iq) <= uint32(aL) {
		ab = eu
		goto X
	}
	goto dr
cQ:
	ex = I
	goto cR
cT:
	if -1 < r {
		t = 0
		u = s
		goto U
	}
	if base.F64_gt(a3, float64(0)) != 0 {
		goto dF
	}
	eF = 0
dG:
	t = eF
	u = s
	goto U
cU:
	if b1 == 0 {
		goto h
	}
	base.MemoryCopy(m, c+s+4, bs+ez, b1)
	goto h
dF:
	eF = -1
	goto dG
s:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	goto t
V:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a3
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	gr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dp
	gt = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gt
	Fn1121(m, b+512, b+48, b+32)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gv
	goto cZ
cY:
	if o&4398046511104 != 0 {
		eG = b + 512
		*(*int64)(unsafe.Add(a, uint32(eG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
c0:
	b8 = 2147483647
	goto c1
c3:
	eP = v << 1
	if eP == 0 {
		goto i
	}
	eQ = 4
	iU = *(*float64)(unsafe.Add(a, uint32(b)+384))
	base.MemoryCopy(m, c+u+eQ, c+base.I32_trunc_sat_f64_u(iU)+eQ, eP)
	goto i
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aj, b8, b9, ca, cb, cc, cd, h, ak, n, al, am, an, Z, o, ce int64
	var t, ao, ap, cf, cg, ch, ci, cj, aq, F, ar, ck, cl, cm, cn, u int64
	var G, as, H, co, cp, cq, at, p, au, av, aw, ax, ay, cr, cs, az int64
	var aA, aB, aC, ct, cu, cv, cw, aD, q, aE, cx, cy, aF, aG, cz, cA int64
	var cB, cC, cD, aH, I, aI, cE, cF, cG, cH, aJ, cI, cJ, cK, cL, aK int64
	var cM, cN, cO, cP, aL, aM, cQ, cR, cS, cT, cU, aN, J, aO, cV, cW int64
	var cX, cY, aP, r, aQ, aR, aS, aT, aU, cZ, c0, c1, c2, aV, aW, c3 int64
	var c4, c5, c6, c7, aX, K, aY, c8, c9, da, db, aZ int64
	var dc, b, dd, de, v, w, A, df, dg, a0, dh, B, di, dj, a1, dk int32
	var dl, dm, dn, do, c, a2, x, dp, dq, dr, a3, a4, a5, L, ds, dt int32
	var du, dv, dw, a6, dx, dy, a7, a8, aa, N, dz, dA, dB, dC, C, dD int32
	var a9, O, ba, dE, bb, bc, ab, P, dF, dG, dH, dI, d, dJ, Q, bd int32
	var be, dK, bf, dL, bg, bh, dM, i, dN, bi, dO, bj, bk, dP, dQ, bl int32
	var dR, dS, bm, dT, bn, bo, dU, dV, dW, dX, dY, ac, dZ, d0, d1, bp int32
	var d2, d3, d4, d5, d6, D, bq, br, ad, R, d7, d8, d9, ea, e, eb int32
	var S, bs, bt, ec, bu, ed, bv, bw, ee, j, ef, eg, bx, eh, by, bz int32
	var ei, ej, bA, ek, el, bB, em, bC, bD, en, eo, ep, bE, eq, er, bF int32
	var bG, ae, T, es, et, eu, ev, f, ew, U, bH, bI, ex, bJ, ey, bK int32
	var bL, ez, k, eA, bM, eB, bN, bO, eC, eD, bP, eE, eF, bQ, eG, bR int32
	var bS, eH, eI, eJ, eK, eL, eM, eN, eO, eP, af, eQ, eR, eS, bT, bU int32
	var bV, ag, V, eT, eU, eV, eW, g, eX, W, bW, bX, eY, bY, eZ, bZ int32
	var b0, e0, l, e1, b1, e2, b2, b3, e3, e4, b4, e5, e6, b5, e7, b6 int32
	var b7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var X, fn, ah, fo, y, ai, E, fp, z, s, Y, fq, fr float64
	_ = ef
	aj = 0
	dc = m.G0
	b = dc - 928
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dd != 6 {
		goto r
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cd
	Fn1682(m, b+912, b+672, b+656, b+640)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+920))
	X = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if l7 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	fn = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = v + base.I32_trunc_sat_f64_u(fn)
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(A) < 2 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 1 < uint32(df) {
		goto u
	}
t:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ak
	B = A
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = am
	ah = float64(0)
	Z = 0
	if uint32(B) < 3 {
		t = Z
		y = ah
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(di) < 3 {
		t = Z
		y = ah
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = *(*int64)(unsafe.Add(a, uint32(v+dj)+16))
	if o == 0 {
		t = Z
		y = ah
		goto b
	}
	if 18444492273895866367 < uint64(o) {
		goto v
	}
	t = 1
	y = base.F64_reinterpret_i64(o)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	ao = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	Fn1121(m, b+912, b+112, b+96)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dl != 6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))) = 2
	*(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[78]))) = 4506417125916672
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	Fn2575(m, 1049216, 0, b+80)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	Fn2575(m, 1049216, 1, b+64)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78]))) = 2
	aq = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aq
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	ck = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn2446(m, b+784, b+48, b+32, b+16, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
h:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	m.G0 = b + 928
	return
x:
	Fn2501(m, 42, 38128)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2501(m, 42, 38128)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2501(m, 42, 38128)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2501(m, 42, 38128)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 39456)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	ai = float64(0)
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*float64)(unsafe.Add(a, uint32(l5)))
	a2 = base.I32_trunc_sat_f64_u(E)
	x = c + a2
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(dp) < 2 {
		z = ai
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(dq) < 2 {
		z = ai
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+dr)+8))
	if u == 0 {
		z = ai
		goto c
	}
	if 18444492273895866367 < uint64(u) {
		goto A
	}
	z = base.F64_reinterpret_i64(u)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	a4 = base.I32_trunc_sat_f64_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(a4)
	s = base.F64_convert_i32_s(l6)
	if -1 < l6 {
		L = l6
		goto B
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto C
	}
	a5 = 0
D:
	L = a5
B:
	if 2147483646 < uint32(L) {
		goto m
	}
	if base.F64_ne(s, base.F64_convert_i32_u(L)) != 0 {
		goto m
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	Fn2578(m, a4, L, b+576)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
E:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if du == 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if dv != 0 {
		goto G
	}
F:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = at
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	Fn2604(m, b+800, b+560, b+544)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cs
	Fn2578(m, a2, 0, b+528)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[1]))))
	aa = a7 * 12
	N = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	dz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	if uint32(dz) <= uint32(N) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2]))) = N + a8
	dA = *(*int32)(unsafe.Add(a, _consts[4]))
	dB = 72
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(N)>>4)))) = uint8(dB)
	C = N
I:
	dD = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	O = a9 + C
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	ba = C + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, a9+ba, int32(0), int32(32))
	az = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	Fn2578(m, C, 0, b+512)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Y = base.F64_convert_i32_u(C)
	switch l7 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	fr = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = c + base.I32_trunc_sat_f64_u(fr)
	eQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(eQ) < 2 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if 1 < uint32(eR) {
		goto M
	}
L:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aP
f:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aR
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[1]))))
	ag = bU * 12
	V = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	eT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	if uint32(eT) <= uint32(V) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2]))) = V + bV
	eU = *(*int32)(unsafe.Add(a, _consts[4]))
	eV = 37
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(V)>>4)))) = uint8(eV)
	g = V
O:
	eX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(eX+g))) = 0
	W = g + 32
	bW = 0
P:
	bX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[5]))
	bY = eY + W
	*(*uint8)(unsafe.Add(a, uint32(bY+-16))) = uint8(bX)
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(bY+-24))) = aU
	eZ = *(*int32)(unsafe.Add(a, _consts[5]))
	bZ = eZ + W
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(bZ+-8))) = aU
	b0 = bW + 2
	if 4 != b0 {
		W = W + 32
		bW = b0
		goto P
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e0+g)+4)) = 4
	l = c + g
	*(*uint8)(unsafe.Add(a, uint32(l)+48)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = E
	if uint32(base.I32_wrap_i64(aT)) < 3 {
		goto i
	}
	e1 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b1 == e1 {
		goto i
	}
	if uint32(g) < uint32(b1) {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[7]))
	b2 = int32(uint32(g) >> 5)
	b3 = e2 + b2&134217472 + b2&224
	cZ = *(*int64)(unsafe.Add(a, uint32(b3)))
	c0 = *(*int64)(unsafe.Add(a, uint32(b3)+16))
	if cZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(c0^-1) == 0 {
		goto i
	}
Q:
	e3 = *(*int32)(unsafe.Add(a, _consts[8]))
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(g)>>9)))) = uint8(e4)
i:
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+64)) = uint8(b4)
	*(*float64)(unsafe.Add(a, uint32(l)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4613937818241073152
	e5 = 72
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(e5)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = Y
	e6 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b5 == e6 {
		goto n
	}
	if uint32(g) < uint32(b5) {
		goto R
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[7]))
	b6 = int32(uint32(g) >> 5)
	b7 = e7 + b6&134217472 + b6&224
	c1 = *(*int64)(unsafe.Add(a, uint32(b7)))
	c2 = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if c1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(c2^-1) == 0 {
		goto n
	}
R:
	e8 = *(*int32)(unsafe.Add(a, _consts[8]))
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e8+int32(uint32(g)>>9)))) = uint8(e9)
n:
	fa = *(*int32)(unsafe.Add(a, _consts[79]))
	fb = Fn2579(m, fa+9, g)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = X
	aV = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(fb)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aW
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	Fn1121(m, b+912, b+240, b+224)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if fe != 6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 4506417125916672
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	Fn2575(m, 1049216, 0, b+208)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	Fn2575(m, 1049216, 1, b+192)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 2
	aX = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn2446(m, b+688, b+176, b+160, b+144, b+128)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto h
u:
	dg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = *(*int64)(unsafe.Add(a, uint32(v+dg)+8))
	if n == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = al
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
		B = A
		goto d
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = n
		B = A
		goto d
	}
	if n&4398046511104 != 0 {
		a0 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		dh = *(*int32)(unsafe.Add(a, uint32(w)))
		B = dh
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	B = A
	goto d
v:
	if o&4398046511104 != 0 {
		a1 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		ce = *(*int64)(unsafe.Add(a, uint32(b)+920))
		fo = *(*float64)(unsafe.Add(a, uint32(b)+912))
		t = ce
		y = fo
		goto b
	}
	t = int64(uint64(o)>>43) & 255
	y = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto b
A:
	if u&4398046511104 != 0 {
		a3 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		fp = *(*float64)(unsafe.Add(a, uint32(b)+912))
		z = fp
		goto c
	}
	z = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto c
C:
	a5 = -1
	goto D
m:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = s
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	cq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	Fn1126(m, b+912, b+624, b+608, b+592)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto E
G:
	dw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+dw)))
	if p == 0 {
		au = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = au
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = au
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		a6 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
H:
	dC = Fn2503(m, a8, 72)
	a = m.M
	C = dC
	goto I
K:
	D = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[1]))))
	ad = bq * 12
	R = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	if uint32(d7) <= uint32(R) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2]))) = R + br
	d8 = *(*int32)(unsafe.Add(a, _consts[4]))
	d9 = 37
	*(*uint8)(unsafe.Add(a, uint32(d8+int32(uint32(R)>>4)))) = uint8(d9)
	e = R
T:
	eb = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(eb+e))) = 0
	S = e + 32
	bs = 0
U:
	bt = 0
	ec = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = ec + S
	*(*uint8)(unsafe.Add(a, uint32(bu+-16))) = uint8(bt)
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(bu+-24))) = aJ
	ed = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = ed + S
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(bv+-8))) = aJ
	bw = bs + 2
	if 4 != bw {
		S = S + 32
		bs = bw
		goto U
	}
	ee = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ee+e)+4)) = 4
	j = c + e
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = E
	ef = base.B2i32(uint32(D) < 3)
	if uint32(D) < 3 {
		goto j
	}
	eg = 0
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	if bx == eg {
		goto j
	}
	if uint32(e) < uint32(bx) {
		goto V
	}
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	by = int32(uint32(e) >> 5)
	bz = eh + by&134217472 + by&224
	cI = *(*int64)(unsafe.Add(a, uint32(bz)))
	cJ = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	if cI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(cJ^-1) == 0 {
		goto j
	}
V:
	ei = *(*int32)(unsafe.Add(a, _consts[8]))
	ej = 1
	*(*uint8)(unsafe.Add(a, uint32(ei+int32(uint32(e)>>9)))) = uint8(ej)
j:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+64)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	ek = 72
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ek)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = Y
	el = 0
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	if bB == el {
		goto o
	}
	if uint32(e) < uint32(bB) {
		goto W
	}
	em = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = int32(uint32(e) >> 5)
	bD = em + bC&134217472 + bC&224
	cK = *(*int64)(unsafe.Add(a, uint32(bD)))
	cL = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if cK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(cL^-1) == 0 {
		goto o
	}
W:
	en = *(*int32)(unsafe.Add(a, _consts[8]))
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(e)>>9)))) = uint8(eo)
o:
	ep = *(*int32)(unsafe.Add(a, _consts[79]))
	bE = ep + 9
	eq = Fn2579(m, bE, e)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(eq)
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[1]))))
	ae = bF * 12
	T = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	es = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	if uint32(es) <= uint32(T) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2]))) = T + bG
	et = *(*int32)(unsafe.Add(a, _consts[4]))
	eu = 37
	*(*uint8)(unsafe.Add(a, uint32(et+int32(uint32(T)>>4)))) = uint8(eu)
	f = T
Y:
	ew = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ew+f))) = 0
	U = f + 32
	bH = 0
Z:
	bI = 0
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	bJ = ex + U
	*(*uint8)(unsafe.Add(a, uint32(bJ+-16))) = uint8(bI)
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(bJ+-24))) = aK
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = ey + U
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(bK+-8))) = aK
	bL = bH + 2
	if 4 != bL {
		U = U + 32
		bH = bL
		goto Z
	}
	ez = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ez+f)+4)) = 4
	k = c + f
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = E
	if uint32(D) < 3 {
		goto k
	}
	eA = 0
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	if bM == eA {
		goto k
	}
	if uint32(f) < uint32(bM) {
		goto aa
	}
	eB = *(*int32)(unsafe.Add(a, _consts[7]))
	bN = int32(uint32(f) >> 5)
	bO = eB + bN&134217472 + bN&224
	cM = *(*int64)(unsafe.Add(a, uint32(bO)))
	cN = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	if cM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(cN^-1) == 0 {
		goto k
	}
aa:
	eC = *(*int32)(unsafe.Add(a, _consts[8]))
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(eC+int32(uint32(f)>>9)))) = uint8(eD)
k:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+64)) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4611686018427387904
	eE = 72
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(eE)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = Y
	eF = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if bQ == eF {
		goto p
	}
	if uint32(f) < uint32(bQ) {
		goto ab
	}
	eG = *(*int32)(unsafe.Add(a, _consts[7]))
	bR = int32(uint32(f) >> 5)
	bS = eG + bR&134217472 + bR&224
	cO = *(*int64)(unsafe.Add(a, uint32(bS)))
	cP = *(*int64)(unsafe.Add(a, uint32(bS)+16))
	if cO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(cP^-1) == 0 {
		goto p
	}
ab:
	eH = *(*int32)(unsafe.Add(a, _consts[8]))
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(eH+int32(uint32(f)>>9)))) = uint8(eI)
p:
	eJ = Fn2579(m, bE, f)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(eJ)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = X
	aL = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	Fn1121(m, b+912, b+496, b+480)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if eM != 6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 4506417125916672
	cR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cS
	Fn2575(m, 1049216, 0, b+464)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	Fn2575(m, 1049216, 1, b+448)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 2
	aN = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aN
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	cV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	Fn2446(m, b+832, b+432, b+416, b+400, b+384)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto h
J:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[1]))))
	ab = bb * 12
	P = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	dF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	if uint32(dF) <= uint32(P) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2]))) = P + bc
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	dH = 37
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(P)>>4)))) = uint8(dH)
	d = P
ad:
	dJ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dJ+d))) = 0
	Q = d + 32
	bd = 0
ae:
	be = 0
	dK = *(*int32)(unsafe.Add(a, _consts[5]))
	bf = dK + Q
	*(*uint8)(unsafe.Add(a, uint32(bf+-16))) = uint8(be)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(bf+-24))) = aC
	dL = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = dL + Q
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(bg+-8))) = aC
	bh = bd + 2
	if 4 != bh {
		Q = Q + 32
		bd = bh
		goto ae
	}
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dM+d)+4)) = 4
	i = c + d
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = E
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto l
	}
	dN = 0
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	if bi == dN {
		goto l
	}
	if uint32(d) < uint32(bi) {
		goto af
	}
	dO = *(*int32)(unsafe.Add(a, _consts[7]))
	bj = int32(uint32(d) >> 5)
	bk = dO + bj&134217472 + bj&224
	ct = *(*int64)(unsafe.Add(a, uint32(bk)))
	cu = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ct&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cu^-1) == 0 {
		goto l
	}
af:
	dP = *(*int32)(unsafe.Add(a, _consts[8]))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(d)>>9)))) = uint8(dQ)
l:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+64)) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = s
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	dR = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dR)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = Y
	dS = 0
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	if bm == dS {
		goto q
	}
	if uint32(d) < uint32(bm) {
		goto ag
	}
	dT = *(*int32)(unsafe.Add(a, _consts[7]))
	bn = int32(uint32(d) >> 5)
	bo = dT + bn&134217472 + bn&224
	cv = *(*int64)(unsafe.Add(a, uint32(bo)))
	cw = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	if cv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cw^-1) == 0 {
		goto q
	}
ag:
	dU = *(*int32)(unsafe.Add(a, _consts[8]))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(dU+int32(uint32(d)>>9)))) = uint8(dV)
q:
	dW = *(*int32)(unsafe.Add(a, _consts[79]))
	dX = Fn2579(m, dW+9, d)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(dX)
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = c + base.I32_trunc_sat_f64_u(fq)
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(dZ) < 3 {
		goto ah
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 2 < uint32(d0) {
		goto ai
	}
ah:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aD
g:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	aF = 4674314200745508864
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aG
	cz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	Fn1121(m, b+912, b+368, b+352)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if d3 != 6 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 4506417125916672
	cA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	Fn2575(m, 1049216, 0, b+336)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cD
	Fn2575(m, 1049216, 1, b+320)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 2
	aH = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aH
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	cE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	Fn2446(m, b+832, b+304, b+288, b+272, b+256)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto h
ac:
	dI = Fn2503(m, bc, 37)
	a = m.M
	d = dI
	goto ad
ai:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+d1)+16))
	if q == 0 {
		aE = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = aE
		goto g
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = q
		goto g
	}
	if q&4398046511104 != 0 {
		bp = b + 912
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
S:
	ea = Fn2503(m, br, 37)
	a = m.M
	e = ea
	goto T
X:
	ev = Fn2503(m, bG, 37)
	a = m.M
	f = ev
	goto Y
M:
	eS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+eS)+8))
	if r == 0 {
		aQ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = aQ
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
		goto f
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = r
		goto f
	}
	if r&4398046511104 != 0 {
		bT = b + 912
		*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto f
N:
	eW = Fn2503(m, bV, 37)
	a = m.M
	g = eW
	goto O
}
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, et, b, bi, bj, bk, bl, B, h, i, C, bm, ai, bn, bo, K int32
	var aj, L, bp, eu, ev, bq, N, br, ak, ew, e, bs, bt, bu, D, al int32
	var O, P, bv, bw, am, an, bx, f, by, ao, bz, bA, bB, bC, d, bD int32
	var Q, R, bE, bF, S, bG, bH, k, bI, bJ, ap, bK, bL, bM, E, bN int32
	var bO, bP, bQ, bR, ex, bS, bT, aq, T, ar, as, bU, bV, F, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, at, au, b5, b6, b7, b8, b9, av, ca int32
	var ey, G, r, cb, cc, v, cd, ce, cf, ez, eA, eB, eC, aw, cg, ch int32
	var ci, cj, ck, ax, cl, cm, eD, cn, co, cp, ay, cq, cr, cs, ct, eE int32
	var az, cu, aA, eF, aB, aC, cv, U, eG, V, W, cw, cx, aD, aE, cy int32
	var l, cz, cA, aF, cB, cC, cD, cE, cF, cG, c, n, aG, cH, aH, eH int32
	var X, Y, Z, cI, eI, eJ, cJ, aa, ab, aI, ac, cK, cL, cM, aJ, t int32
	var cN, ad, aK, cO, ae, cP, cQ, cR, cS, aL, cT, cU, cV, cW, cX, aM int32
	var w, cY, cZ, c0, c1, c2, x, aN, c3, c4, aO, c5, c6, c7, c8, aP int32
	var c9, da, db, dc, dd, aQ, y, de, df, dg, dh, di, aR, z, dj, dk int32
	var dl, dm, H, dn, do, aS, dp, dq int32
	var dr, ds, dt, du, dv, dw, eK, eL, eM, eN, aT, dx, eO, eP, dy, dz float64
	var dA, dB, dC, aU, aV, dD, dE, dF, eQ, dG, dH, eR, aW, aX, dI, eS float64
	var o, aY, s, dJ, A, dK, dL, g, dM, eT, eU, eV, eW, aZ, dN, eX float64
	var eY, dO, a0, j, u, dP, a1, dQ, dR, dS, eZ, e0, e1, e2, e3, e4 float64
	var e5, e6, a2, dT, dU, e7, e8, dV, a3, dW, e9, dX, a4, dY, fa, fb float64
	var fc, fd, dZ, I, d0, fe, a5, d1, ff, fg, fh, fi, a6, d2, d3, fj float64
	var d4, af, d5, d6, fk, d7, a7, d8, fl, fm, fn, fo, d9, ag, ea, a8 float64
	var a9, eb, ba, ec, bb, ed, ee, bc, bd, fp, be, ef, bf, eg, fq, eh float64
	var J, ei, fr, fs float64
	var ej, p, bg, ek, el, em, en, q, bh, eo, ep, eq, er, es int64
	ah = 0
	et = m.G0
	b = et - 560
	m.G0 = b
	bi = l2 + -3
	bj = 24
	bk = base.I32_div_s(base.I32_extend16_s(bi), bj)
	bl = base.I32_extend16_s(int32(uint32(base.I32_extend16_s(bi-bk*bj))>>15) + bk)
	if ah < bl {
		goto r
	}
	B = ah
s:
	h = B*-24 + l2
	i = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[80])))
	C = l3 + -1
	bm = i + C
	if bm < 0 {
		goto i
	}
	ai = B - C
	if bm == 0 {
		br = ah
		ak = ai
		goto t
	}
	bn = i + l3
	bo = 2
	K = b + 80
	aj = 0
	L = B<<(uint(bo)%32) - l3<<(uint(bo)%32) + 16991472
u:
	dr = float64(0)
	bp = ai + aj
	if bp <= -1 {
		ds = dr
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	ds = base.F64_convert_i32_s(eu)
v:
	*(*float64)(unsafe.Add(a, uint32(K))) = ds
	if bp < -1 {
		dt = dr
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(L)))
	dt = base.F64_convert_i32_s(ev)
w:
	bq = 8
	*(*float64)(unsafe.Add(a, uint32(K+bq))) = dt
	N = aj + 2
	if bn&-2 != N {
		K = K + 16
		aj = N
		L = L + bq
		goto u
	}
	if bn&1 == 0 {
		goto i
	}
	br = N
	ak = ai + N
t:
	if 0 <= ak {
		goto x
	}
	du = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b+80+br<<3))) = du
i:
	e = h + -24
	bs = 0
	if bs < i {
		goto z
	}
	bt = bs
A:
	bu = 0
	D = bu
	al = l3<<3 + (b + 80) + -16
B:
	dv = float64(0)
	if C != 0 {
		goto C
	}
	an = 0
	dx = dv
D:
	bx = 3
	eO = *(*float64)(unsafe.Add(a, uint32(l0+an<<(uint(bx)%32))))
	eP = *(*float64)(unsafe.Add(a, uint32(b+80+(D+C-an)<<(uint(bx)%32))))
	dy = base.F64_add(dx, base.F64_mul(eO, eP))
E:
	*(*float64)(unsafe.Add(a, uint32(b+400+D<<3))) = dy
	if base.B2i32(D == bt) == 0 {
		D = D + 1
		al = al + 8
		goto B
	}
	f = 24 - h
	by = -998 - h
	if f < by {
		goto F
	}
	ao = by
G:
	ej = 1
	if h < -1051 {
		goto H
	}
	dz = base.F64_reinterpret_i64(int64(uint64(int64(base.Ui64(int64(4503599627370496))>>(uint(base.I64_extend_i32_u(ao+-1))%64))+ej)>>(uint(ej)%64)) & (base.I64_extend_i32_u(base.B2i32(ao == 53)) ^ -1))
I:
	if -999 < h {
		goto J
	}
	dA = dz
K:
	if 1047 < h {
		goto L
	}
	dB = base.F64_reinterpret_i64(base.I64_extend_i32_u(e)<<52 + 4607182418800017408)
M:
	if h < 24 {
		goto N
	}
	dC = dB
O:
	if e == 1 {
		goto P
	}
	bz = 4194303
Q:
	bA = 48 - h
	bB = b + -4
	bC = 2
	d = i
R:
	bD = d << 3
	aU = *(*float64)(unsafe.Add(a, uint32(b+400+bD)))
	if d == 0 {
		o = aU
		goto j
	}
	if d != 1 {
		goto S
	}
	bG = d
	bH = 0
	aX = aU
T:
	dI = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aX, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(b+bH<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(aX, base.F64_mul(dI, float64(-1.6777216e+07))))
	eS = *(*float64)(unsafe.Add(a, uint32(b+400+bG<<3+-8)))
	o = base.F64_add(eS, dI)
j:
	if base.F64_ne(o, o) != 0 {
		aY = o
		goto e
	}
	p = base.I64_reinterpret_f64(o)
	if 9218868437227405312 <= uint64(p&9223372036854775807) {
		aY = o
		goto e
	}
	bg = p & int64(-9223372036854775807-1)
	ek = p << 1
	el = int64(uint64(ek) >> 53)
	if el == 0 {
		goto U
	}
	k = base.I32_wrap_i64(el)
V:
	if e < 0 {
		goto W
	}
	if e <= 2046-k {
		goto X
	}
	s = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), o)
a:
	dJ = base.F64_add(s, base.F64_mul(base.F64_floor(base.F64_mul(s, float64(0.125))), float64(-8)))
	E = base.I32_trunc_sat_f64_s(dJ)
	A = base.F64_sub(dJ, base.F64_convert_i32_s(E))
	bN = base.B2i32(24 < h)
	if bN == 0 {
		goto Y
	}
	bO = b + d<<2 + -4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bA) % 32)
	bR = bP - bQ<<(uint(bA)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	aq = bQ + E
	T = bR >> (uint(47-h) % 32)
Z:
	if T < 1 {
		g = A
		G = aq
		r = T
		goto c
	}
	ar = aq + 1
	as = T
aa:
	bU = 0
	if d == 1 {
		b5 = bU
		b6 = bU
		goto ab
	}
	bV = 0
	F = b
	bW = bV
	bX = bV
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if bW == 0 {
		goto ad
	}
	bZ = 16777215
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ - bY
	b0 = 0
af:
	b1 = F + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b0 != 0 {
		goto ag
	}
	b3 = 16777215
ah:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - b2
	b4 = 0
	at = 1
ai:
	au = bX + 2
	if d&-2 != au {
		F = F + 8
		bW = at
		bX = au
		goto ac
	}
	if d&1 == 0 {
		av = b4
		goto k
	}
	b5 = at
	b6 = au
ab:
	b7 = b + b6<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b5 == 0 {
		goto aj
	}
	b9 = 16777215
ak:
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - b8
	av = 0
k:
	if bN == 0 {
		goto al
	}
	ca = b + d<<2 + -4
	ey = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ey & bz
al:
	if as != 2 {
		g = A
		G = ar
		r = as
		goto c
	}
	dK = base.F64_sub(float64(1), A)
	if av != 0 {
		goto am
	}
	dL = base.F64_sub(dK, dC)
an:
	g = dL
	G = ar
	r = 2
c:
	if base.F64_ne(g, float64(0)) != 0 {
		goto ao
	}
	if d <= i {
		goto l
	}
	cb = d - i
	cc = cb & 3
	if 4294967292 < uint32(i-d) {
		cj = 0
		ck = d
		goto ap
	}
	v = b + -16 + d<<2
	cd = 0
	ce = cb & -4
	cf = d
aq:
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	eA = *(*int32)(unsafe.Add(a, uint32(v+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(v+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aw = ez | (eA | (eB | (eC | cd)))
	cg = -4
	ch = cf + cg
	ci = ce + cg
	if ci != 0 {
		v = v + -16
		cd = aw
		ce = ci
		cf = ch
		goto aq
	}
	if cc == 0 {
		cp = aw
		goto ar
	}
	cj = aw
	ck = ch
ap:
	ax = bB + ck<<2
	cl = cj
	cm = cc
as:
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	cn = eD | cl
	co = cm + -1
	if co != 0 {
		ax = ax + -4
		cl = cn
		cm = co
		goto as
	}
	cp = cn
ar:
	if cp == 0 {
		goto l
	}
	ay = b + d<<2 + -4
	cq = d
	cr = e
at:
	cs = cq + -1
	ct = cr + -24
	eE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if eE == 0 {
		ay = ay + -4
		cq = cs
		cr = ct
		goto at
	}
	c = cs
	n = ct
m:
	if n < 0 {
		goto au
	}
	if uint32(n) <= 1023 {
		goto av
	}
	u = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	if c < 0 {
		goto aw
	}
	if c&1 == 0 {
		goto ax
	}
	X = c
	dP = u
ay:
	if c == 0 {
		goto az
	}
	Y = X<<3 + (b + 400) + -8
	Z = X<<2 + b + -4
	cI = X + 1
	a1 = dP
aA:
	dQ = float64(5.960464477539063e-08)
	dR = base.F64_mul(a1, dQ)
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_mul(dR, base.F64_convert_i32_s(eI))
	eJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*float64)(unsafe.Add(a, uint32(Y+8))) = base.F64_mul(a1, base.F64_convert_i32_s(eJ))
	cJ = cI + -2
	if cJ != 0 {
		Y = Y + -16
		Z = Z + -8
		cI = cJ
		a1 = base.F64_mul(dR, dQ)
		goto aA
	}
az:
	aa = c
	ab = b + 400 + c<<3
aB:
	aI = c - aa
	if i < aI {
		goto aC
	}
	ac = aI
aD:
	if 0 <= ac {
		goto aE
	}
	a3 = float64(0)
n:
	*(*float64)(unsafe.Add(a, uint32(b+240+aI<<3))) = a3
	if 0 < aa {
		aa = aa + -1
		ab = ab + -8
		goto aB
	}
aw:
	switch l4 {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto aG
	}
	if 0 <= c {
		goto aH
	}
	ag = float64(0)
o:
	if r != 0 {
		goto aI
	}
	ea = ag
aJ:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ea
f:
	m.G0 = b + 560
	return G & 7
r:
	B = bl
	goto s
x:
	ew = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[81])))
	du = base.F64_convert_i32_s(ew)
	goto y
z:
	bt = i
	goto A
C:
	O = al
	P = l0
	bv = 0
	dw = dv
aK:
	eK = *(*float64)(unsafe.Add(a, uint32(P)))
	bw = 8
	eL = *(*float64)(unsafe.Add(a, uint32(O+bw)))
	eM = *(*float64)(unsafe.Add(a, uint32(P+bw)))
	eN = *(*float64)(unsafe.Add(a, uint32(O)))
	aT = base.F64_add(base.F64_add(dw, base.F64_mul(eK, eL)), base.F64_mul(eM, eN))
	am = bv + -2
	if bu-l3&-2 != am {
		O = O + -16
		P = P + 16
		bv = am
		dw = aT
		goto aK
	}
	if l3&1 == 0 {
		dy = aT
		goto E
	}
	an = 0 - am
	dx = aT
	goto D
F:
	ao = f
	goto G
H:
	dz = float64(0)
	goto I
J:
	dA = base.F64_reinterpret_i64(4607182418800017408 - base.I64_extend_i32_u(f)<<52)
	goto K
L:
	dB = math.Float64frombits(uint64(0x7ff0000000000000))
	goto M
N:
	dC = dA
	goto O
P:
	bz = 8388607
	goto Q
ao:
	if base.F64_ne(g, g) != 0 {
		a0 = g
		goto g
	}
	q = base.I64_reinterpret_f64(g)
	if 9218868437227405312 <= uint64(q&9223372036854775807) {
		a0 = g
		goto g
	}
	bh = q & int64(-9223372036854775807-1)
	eo = q << 1
	ep = int64(uint64(eo) >> 53)
	if ep == 0 {
		goto aL
	}
	l = base.I32_wrap_i64(ep)
aM:
	if f < 0 {
		goto aN
	}
	if f <= 2046-l {
		goto aO
	}
	j = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), g)
b:
	if base.F64_ge(j, float64(1.6777216e+07)) == 0 {
		goto aP
	}
	cE = d + 1
	cF = 2
	cG = base.I32_trunc_sat_f64_s(base.F64_mul(j, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(b+cE<<(uint(cF)%32)))) = cG
	*(*int32)(unsafe.Add(a, uint32(b+d<<(uint(cF)%32)))) = base.I32_trunc_sat_f64_s(base.F64_add(j, base.F64_mul(base.F64_convert_i32_s(cG), float64(-1.6777216e+07))))
	c = cE
	n = h
	goto m
S:
	Q = b + 384 + bD
	R = b
	bE = 0
	aV = aU
aQ:
	dD = float64(5.960464477539063e-08)
	dE = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aV, dD)))
	dF = float64(1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(R))) = base.I32_trunc_sat_f64_s(base.F64_sub(aV, base.F64_mul(dE, dF)))
	bF = 8
	eQ = *(*float64)(unsafe.Add(a, uint32(Q+bF)))
	dG = base.F64_add(eQ, dE)
	dH = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dG, dD)))
	*(*int32)(unsafe.Add(a, uint32(R+4))) = base.I32_trunc_sat_f64_s(base.F64_sub(dG, base.F64_mul(dH, dF)))
	eR = *(*float64)(unsafe.Add(a, uint32(Q)))
	aW = base.F64_add(eR, dH)
	S = bE + 2
	if d&-2 != S {
		Q = Q + -16
		R = R + bF
		bE = S
		aV = aW
		goto aQ
	}
	if d&1 == 0 {
		o = aW
		goto j
	}
	bG = d - S
	bH = S
	aX = aW
	goto T
aR:
	s = base.F64_reinterpret_i64(p - base.I64_extend_i32_u(ap)<<52)
	goto a
e:
	s = aY
	goto a
U:
	k = 11 - base.I32_wrap_i64(base.I64_clz(ek))
	goto V
W:
	bJ = 0
	ap = bJ - e
	if bJ-k < e {
		goto aR
	}
	if -52-k <= e {
		goto aS
	}
	s = base.F64_reinterpret_i64(bg)
	goto a
X:
	bI = k + e
	if !(0 < bI) {
		s = base.F64_reinterpret_i64(p<<(uint(base.I64_extend_i32_u(e))%64) | bg)
		goto a
	}
	if !(0 < k) {
		s = base.F64_reinterpret_i64(p<<(uint(base.I64_extend_i32_u(1-k))%64)&4503599627370495 | base.I64_extend_i32_u(bI)<<52 | bg)
		goto a
	}
	s = base.F64_reinterpret_i64(base.I64_extend_i32_u(e)<<52 + p)
	goto a
aS:
	if 0 < k {
		goto aT
	}
	em = 0
aU:
	bK = 1 - (e + k)
	if ap < bK {
		goto aV
	}
	bL = bK
aW:
	bM = bL + -1
	en = 1
	aY = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(em|p&4503599627370495)>>(uint(base.I64_extend_i32_u(bM))%64))+en)>>(uint(en)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(p) == base.I64_extend_i32_u(bM&63)))^-1)), o)
	goto e
aT:
	em = 4503599627370496
	goto aU
aV:
	bL = ap
	goto aW
Y:
	if e == 0 {
		ex = *(*int32)(unsafe.Add(a, uint32(b+d<<2+-4)))
		aq = E
		T = ex >> 23
		goto Z
	}
	bS = 0
	if base.F64_ge(A, float64(0.5)) == bS {
		g = A
		G = E
		r = bS
		goto c
	}
	bT = E + 1
	if d != 0 {
		ar = bT
		as = 2
		goto aa
	}
	g = base.F64_sub(float64(1), A)
	G = bT
	r = 2
	goto c
ad:
	if bY != 0 {
		bZ = 16777216
		goto ae
	}
	b0 = 1
	goto af
aX:
	b4 = 1
	at = 0
	goto ai
ag:
	if b2 == 0 {
		goto aX
	}
	b3 = 16777216
	goto ah
aY:
	av = 1
	goto k
aj:
	if b8 == 0 {
		goto aY
	}
	b9 = 16777216
	goto ak
am:
	dL = dK
	goto an
l:
	az = bB + i<<(uint(bC)%32)
	cu = d
aZ:
	aA = cu + 1
	eF = *(*int32)(unsafe.Add(a, uint32(az)))
	if eF == 0 {
		az = az + -4
		cu = aA
		goto aZ
	}
	aB = d
	aC = b + 72 + (l3+d)<<3
a0:
	cv = aB + l3
	U = aB + 1
	eG = *(*int32)(unsafe.Add(a, uint32(B<<(uint(bC)%32)+16991464+U<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+80+cv<<3))) = base.F64_convert_i32_s(eG)
	if C != 0 {
		goto a1
	}
	aE = 0
	dN = float64(0)
a2:
	cy = 3
	eX = *(*float64)(unsafe.Add(a, uint32(l0+aE<<(uint(cy)%32))))
	eY = *(*float64)(unsafe.Add(a, uint32(b+80+(cv-aE)<<(uint(cy)%32))))
	dO = base.F64_add(dN, base.F64_mul(eX, eY))
a3:
	*(*float64)(unsafe.Add(a, uint32(b+400+U<<3))) = dO
	if uint32(U) < uint32(aA) {
		aB = U
		aC = aC + 8
		goto a0
	}
	d = aA
	goto R
a1:
	V = aC
	W = l0
	cw = 0
	dM = float64(0)
a4:
	eT = *(*float64)(unsafe.Add(a, uint32(W)))
	cx = 8
	eU = *(*float64)(unsafe.Add(a, uint32(V+cx)))
	eV = *(*float64)(unsafe.Add(a, uint32(W+cx)))
	eW = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = base.F64_add(base.F64_add(dM, base.F64_mul(eT, eU)), base.F64_mul(eV, eW))
	aD = cw + -2
	if 0-l3&-2 != aD {
		V = V + -16
		W = W + 16
		cw = aD
		dM = aZ
		goto a4
	}
	if l3&1 == 0 {
		dO = aZ
		goto a3
	}
	aE = 0 - aD
	dN = aZ
	goto a2
aP:
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = base.I32_trunc_sat_f64_s(j)
	c = d
	n = e
	goto m
a5:
	j = base.F64_reinterpret_i64(q - base.I64_extend_i32_u(aF)<<52)
	goto b
g:
	j = a0
	goto b
aL:
	l = 11 - base.I32_wrap_i64(base.I64_clz(eo))
	goto aM
aN:
	cA = 0
	aF = cA - f
	if cA-l < f {
		goto a5
	}
	if -52-l <= f {
		goto a6
	}
	j = base.F64_reinterpret_i64(bh)
	goto b
aO:
	cz = l + f
	if !(0 < cz) {
		j = base.F64_reinterpret_i64(q<<(uint(base.I64_extend_i32_u(f))%64) | bh)
		goto b
	}
	if !(0 < l) {
		j = base.F64_reinterpret_i64(q<<(uint(base.I64_extend_i32_u(1-l))%64)&4503599627370495 | base.I64_extend_i32_u(cz)<<52 | bh)
		goto b
	}
	j = base.F64_reinterpret_i64(base.I64_extend_i32_u(f)<<52 + q)
	goto b
a6:
	if 0 < l {
		goto a7
	}
	eq = 0
a8:
	cB = 1 - (f + l)
	if aF < cB {
		goto a9
	}
	cC = cB
ba:
	cD = cC + -1
	er = 1
	a0 = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(eq|q&4503599627370495)>>(uint(base.I64_extend_i32_u(cD))%64))+er)>>(uint(er)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(q) == base.I64_extend_i32_u(cD&63)))^-1)), g)
	goto g
a7:
	eq = 4503599627370496
	goto a8
a9:
	cC = aF
	goto ba
au:
	aG = 0 - n
	if 4294966273 < uint32(n) {
		goto bb
	}
	if 4294966221 <= uint32(n) {
		goto bc
	}
	u = float64(0)
	goto d
av:
	u = base.F64_reinterpret_i64(base.I64_extend_i32_u(n)<<52 + 4607182418800017408)
	goto d
bc:
	cH = -1022 - n
	if aG < cH {
		goto bd
	}
	aH = cH
be:
	es = 1
	u = base.F64_reinterpret_i64(int64(uint64(int64(base.Ui64(int64(4503599627370496))>>(uint(base.I64_extend_i32_u(aH+-1))%64))+es)>>(uint(es)%64)) & (base.I64_extend_i32_u(base.B2i32(aH == 53)) ^ -1))
	goto d
bb:
	u = base.F64_reinterpret_i64(4607182418800017408 - base.I64_extend_i32_u(aG)<<52)
	goto d
bd:
	aH = aG
	goto be
ax:
	eH = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+400+c<<3))) = base.F64_mul(u, base.F64_convert_i32_s(eH))
	X = c + -1
	dP = base.F64_mul(u, float64(5.960464477539063e-08))
	goto ay
aE:
	cK = ac + 1
	cL = 3
	cM = cK & cL
	if uint32(cL) <= uint32(ac) {
		goto bf
	}
	cO = 0
	dT = float64(0)
bg:
	ae = cO << 3
	cP = cM
	dU = dT
bh:
	e7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[82])))
	e8 = *(*float64)(unsafe.Add(a, uint32(ab+ae)))
	dV = base.F64_add(dU, base.F64_mul(e7, e8))
	cQ = cP + -1
	if cQ != 0 {
		ae = ae + 8
		cP = cQ
		dU = dV
		goto bh
	}
	a3 = dV
	goto n
aC:
	ac = i
	goto aD
bf:
	aJ = 0
	t = aJ
	cN = aJ
	dS = float64(0)
bi:
	eZ = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	ad = ab + t
	e0 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e1 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	e2 = *(*float64)(unsafe.Add(a, uint32(ad+8)))
	e3 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	e4 = *(*float64)(unsafe.Add(a, uint32(ad+16)))
	e5 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[85])))
	e6 = *(*float64)(unsafe.Add(a, uint32(ad+24)))
	a2 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dS, base.F64_mul(eZ, e0)), base.F64_mul(e1, e2)), base.F64_mul(e3, e4)), base.F64_mul(e5, e6))
	aK = cN + -4
	if aJ-cK&-4 != aK {
		t = t + 32
		cN = aK
		dS = a2
		goto bi
	}
	if cM == 0 {
		a3 = a2
		goto n
	}
	cO = 0 - aK
	dT = a2
	goto bg
aG:
	a8 = float64(0)
	if c < 1 {
		J = a8
		goto h
	}
	dg = b + 240 + c<<3
	a9 = *(*float64)(unsafe.Add(a, uint32(dg)))
	if c&1 != 0 {
		goto bj
	}
	aR = c
	ec = a9
bk:
	if c == 1 {
		J = a8
		goto h
	}
	z = aR<<3 + (b + 240) + -16
	dj = aR + 2
	bb = ec
bl:
	ed = *(*float64)(unsafe.Add(a, uint32(z)))
	dk = z + 8
	ee = *(*float64)(unsafe.Add(a, uint32(dk)))
	bc = base.F64_add(ee, bb)
	bd = base.F64_add(ed, bc)
	*(*float64)(unsafe.Add(a, uint32(z))) = bd
	*(*float64)(unsafe.Add(a, uint32(z+16))) = base.F64_add(bb, base.F64_sub(ee, bc))
	*(*float64)(unsafe.Add(a, uint32(dk))) = base.F64_add(bc, base.F64_sub(ed, bd))
	dl = dj + -2
	if 2 < dl {
		z = z + -16
		dj = dl
		bb = bd
		goto bl
	}
	if c == 1 {
		J = a8
		goto h
	}
	dm = b + 240 + c<<3
	fp = *(*float64)(unsafe.Add(a, uint32(dm)))
	H = dm + -8
	dn = c + 1
	be = fp
bm:
	ef = *(*float64)(unsafe.Add(a, uint32(H)))
	bf = base.F64_add(ef, be)
	*(*float64)(unsafe.Add(a, uint32(H))) = bf
	*(*float64)(unsafe.Add(a, uint32(H+8))) = base.F64_add(be, base.F64_sub(ef, bf))
	do = dn + -1
	if 2 < uint32(do) {
		H = H + -8
		dn = do
		be = bf
		goto bm
	}
	aS = b + 240 + c<<3
	dp = c + 1
	eg = float64(0)
bn:
	fq = *(*float64)(unsafe.Add(a, uint32(aS)))
	eh = base.F64_add(eg, fq)
	dq = dp + -1
	if 2 < uint32(dq) {
		aS = aS + -8
		dp = dq
		eg = eh
		goto bn
	}
	J = eh
h:
	ei = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if r != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ei
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = J
	fr = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fr
	goto f
aF:
	if 0 <= c {
		goto bp
	}
	I = float64(0)
p:
	if r != 0 {
		goto bq
	}
	d0 = I
br:
	*(*float64)(unsafe.Add(a, uint32(l1))) = d0
	fe = *(*float64)(unsafe.Add(a, uint32(b)+240))
	a5 = base.F64_sub(fe, I)
	c0 = 1
	if c < c0 {
		af = a5
		goto q
	}
	c1 = 3
	c2 = c & c1
	if uint32(c+-1) < uint32(c1) {
		c4 = c0
		d2 = a5
		goto bs
	}
	x = b + 272
	aN = 0
	d1 = a5
bt:
	ff = *(*float64)(unsafe.Add(a, uint32(x+-24)))
	fg = *(*float64)(unsafe.Add(a, uint32(x+-16)))
	fh = *(*float64)(unsafe.Add(a, uint32(x+-8)))
	fi = *(*float64)(unsafe.Add(a, uint32(x)))
	a6 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d1, ff), fg), fh), fi)
	c3 = aN + 4
	if c&2147483644 != c3 {
		x = x + 32
		aN = c3
		d1 = a6
		goto bt
	}
	if c2 == 0 {
		af = a6
		goto q
	}
	c4 = aN + 5
	d2 = a6
bs:
	aO = b + 240 + c4<<3
	c5 = c2
	d3 = d2
bu:
	fj = *(*float64)(unsafe.Add(a, uint32(aO)))
	d4 = base.F64_add(d3, fj)
	c6 = c5 + -1
	if c6 != 0 {
		aO = aO + 8
		c5 = c6
		d3 = d4
		goto bu
	}
	af = d4
q:
	if r != 0 {
		goto bv
	}
	d5 = af
bw:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = d5
	goto f
bp:
	cR = 3
	if c&cR != cR {
		goto bx
	}
	aM = c
	a4 = float64(0)
by:
	if uint32(c) < 3 {
		I = a4
		goto p
	}
	w = aM<<3 + (b + 240) + -24
	cY = aM + 1
	dY = a4
bz:
	fa = *(*float64)(unsafe.Add(a, uint32(w+24)))
	fb = *(*float64)(unsafe.Add(a, uint32(w+16)))
	fc = *(*float64)(unsafe.Add(a, uint32(w+8)))
	fd = *(*float64)(unsafe.Add(a, uint32(w)))
	dZ = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dY, fa), fb), fc), fd)
	cZ = cY + -4
	if cZ != 0 {
		w = w + -32
		cY = cZ
		dY = dZ
		goto bz
	}
	I = dZ
	goto p
bx:
	cS = 3
	aL = b + 240 + c<<(uint(cS)%32)
	cT = c
	cU = (c + 1) & cS
	dW = float64(0)
bA:
	cV = -1
	cW = cT + cV
	e9 = *(*float64)(unsafe.Add(a, uint32(aL)))
	dX = base.F64_add(dW, e9)
	cX = cU + cV
	if cX != 0 {
		aL = aL + -8
		cT = cW
		cU = cX
		dW = dX
		goto bA
	}
	aM = cW
	a4 = dX
	goto by
bq:
	d0 = base.F64_neg(I)
	goto br
bv:
	d5 = base.F64_neg(af)
	goto bw
aH:
	c7 = 3
	if c&c7 != c7 {
		goto bB
	}
	aQ = c
	a7 = float64(0)
bC:
	if uint32(c) < 3 {
		ag = a7
		goto o
	}
	y = aQ<<3 + (b + 240) + -24
	de = aQ + 1
	d8 = a7
bD:
	fl = *(*float64)(unsafe.Add(a, uint32(y+24)))
	fm = *(*float64)(unsafe.Add(a, uint32(y+16)))
	fn = *(*float64)(unsafe.Add(a, uint32(y+8)))
	fo = *(*float64)(unsafe.Add(a, uint32(y)))
	d9 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d8, fl), fm), fn), fo)
	df = de + -4
	if df != 0 {
		y = y + -32
		de = df
		d8 = d9
		goto bD
	}
	ag = d9
	goto o
bB:
	c8 = 3
	aP = b + 240 + c<<(uint(c8)%32)
	c9 = c
	da = (c + 1) & c8
	d6 = float64(0)
bE:
	db = -1
	dc = c9 + db
	fk = *(*float64)(unsafe.Add(a, uint32(aP)))
	d7 = base.F64_add(d6, fk)
	dd = da + db
	if dd != 0 {
		aP = aP + -8
		c9 = dc
		da = dd
		d6 = d7
		goto bE
	}
	aQ = dc
	a7 = d7
	goto bC
aI:
	ea = base.F64_neg(ag)
	goto aJ
bj:
	dh = c + -1
	di = b + 240 + dh<<3
	eb = *(*float64)(unsafe.Add(a, uint32(di)))
	ba = base.F64_add(eb, a9)
	*(*float64)(unsafe.Add(a, uint32(di))) = ba
	*(*float64)(unsafe.Add(a, uint32(dg))) = base.F64_add(a9, base.F64_sub(eb, ba))
	aR = dh
	ec = ba
	goto bk
bo:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ei)
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(J)
	fs = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fs)
	goto f
}
