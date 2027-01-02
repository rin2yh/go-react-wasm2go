package p87

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p86"
	"unsafe"
)

func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aT, b, aU, aV, B, aW, I, n, o, aX, J, aY, aZ, a0, p, q int32
	var K, a1, L, C, r, a2, N, a3, a4, d, h, a5, a6, O, D, P int32
	var g, a7, Q, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, R, S, T int32
	var i, s, bi, e, U, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, V, bz, W, bA, bB, X, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, j, t, bN, f, Y, bO, bP, bQ, bR, bS int32
	var bT, u, bU, Z, aa, ab, bV, bW, bX, bY, bZ, b0 int32
	var c, ac, b1, b2, b3, b4, ad, b5, b6, b7, b8, b9, ae, ca, cb, cc int64
	var af, cd, ce, cf, cg, ch, ci, E, cj, ck, cl, ag, cm, cn, co, ah int64
	var ai, cp, cq, cr, aj, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var ak, cD, cE, cF, cG, cH, al, am, cI, cJ, cK, cL, cM, an, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, ao, ap, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, aq, c7, c8, k, ar, c9, da, l, db, dc, v, dd int64
	var de, df, w, dg, as, at, dh, di, dj, dk, dl, dm, x, dn, do, dp int64
	var dq, dr, ds, dt, du, au, dv, dw, av, aw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, y, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, ax, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, ay, az, aA, aB, d9, F, aC, aD, ea, eb, aE, ec, ed, ee int64
	var aF, ef, eg, eh, ei, z, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu int64
	var aG, aH, ev, ew, ex, aI, ey, ez, aJ, eA, eB, eC, aK, aL, eD, aM float64
	var aN, eE, G, eF, H, eG, aO, aP, eH, aQ, aR, A, eI, aS, eJ, eK float64
	_ = bw
	aT = m.G0
	b = aT - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aU-(b+1568)) < 131073 {
		goto c
	}
	Fn8678(m, b+1568)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	B = Fn10114(m, l1, 1)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ac+-1) {
		goto y
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l4)))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto d
	}
e:
	L = 2
	Fn9120(m, b+1536, L)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	r = C + base.I32_trunc_sat_f64_u(ew)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a2)
	N = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	if N != 0 {
		goto z
	}
	a3 = Fn10115(m, 742824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(a3)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = af
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cf
	Fn9394(m, b+1296, b+992, 2490144, b+976)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
A:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	d = C
B:
	ci = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = d + B
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ci
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = E
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto C
	}
	Fn10056(m, B)
	a = m.M
C:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ck
	Fn10157(m, b+1296, b+960, 721928, 5518824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ag
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = co
	Fn10157(m, b+1296, b+944, 455464, 5518896)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ah
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cq
	O = 0
	D = 2
	P = Fn10106(m, O, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+P))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 72
	aI = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aI
	Fn9120(m, b+1440, D)
	a = m.M
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	g = d + base.I32_trunc_sat_f64_u(ey)
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ez
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cr)
	a7 = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(a7)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aI
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if Q != 0 {
		goto D
	}
	a8 = Fn10115(m, 742848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(a8)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cu
	Fn9394(m, b+1296, b+928, 2490216, b+912)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
E:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(l0)))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cx
	Fn9876(m, b+1504, b+896, b+880, b+864, b+848)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if bb != 33 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	if bc != 0 {
		aJ = float64(87832)
		goto G
	}
	bd = Fn9365(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aJ = base.F64_convert_i32_u(bd)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aJ
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ak
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cF
	Fn9164(m, b+1296, b+816, b+800)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
H:
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_eq(eA, float64(0)) != 0 {
		goto I
	}
	al = 37
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = al
	S = *(*int32)(unsafe.Add(a, uint32(d+R)))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(S)
	T = d + S
	am = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))))
	eB = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	i = b + 1216
	s = b + 128
	bi = m.G0
	e = bi - 48
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if U == 6 {
		goto J
	}
	if U != 33 {
		goto K
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cK
	Fn8721(m, e+32, e+16)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cM
	Fn8779(m, i, e)
	a = m.M
f:
	m.G0 = e + 48
	an = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(an+-1) {
		goto L
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto g
	}
h:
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
d:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b4
	I = 2
	Fn9120(m, b+1520, I)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	o = n + base.I32_trunc_sat_f64_u(ev)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 0
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aX)
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if J != 0 {
		goto M
	}
	aY = Fn10115(m, 742800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(aY)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ad
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b7
	Fn9394(m, b+1296, b+1072, 2490072, b+1056)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
N:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	p = Fn10049(m, a0, 72)
	a = m.M
	q = n + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b9
	Fn10109(m, p, K, b+1040)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(p)
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ca
	Fn9309(m, l0, b+1024, b+1008)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = n
	goto B
y:
	if ac == 0 {
		goto e
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b2
	aW = Fn10003(m, b+1088)
	a = m.M
	if aW == 0 {
		goto e
	}
	goto d
M:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(J)
	goto N
z:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(N)
	goto A
D:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Q)
	goto E
F:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cH
	bg = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn9034(m, b+1296, b+832, 32, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto H
I:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c0
	Fn10157(m, b+1296, b+784, 710344, 5519040)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bs != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	eD = *(*float64)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(eD))))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bt)
P:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(aq+-1) {
		goto Q
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto i
	}
j:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = es
	Fn10157(m, b+1296, b+144, 3152, 5519544)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	m.G0 = b + 3616
	return
J:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	eC = *(*float64)(unsafe.Add(a, uint32(s)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(eC))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(bl)>>4) & 1)
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto f
g:
	Fn9120(m, b+1488, 2)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	Fn10157(m, b+1472, b+96, 376, 5518968)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	Fn9306(m, b+1296, b+80, b+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = -2251799813685248
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9895(m, b+1200, b+48, b+32, b+16, 0, b+1192)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	Fn10015(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if an == 0 {
		goto h
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	bm = Fn10003(m, b+112)
	a = m.M
	if bm == 0 {
		goto h
	}
	goto g
O:
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c4
	Fn9872(m, b+1296, b+768)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c6
	goto P
i:
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bw = base.B2i32(k == 0)
	if k == 0 {
		goto R
	}
	if k != 7 {
		goto k
	}
	eE = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(eE) != 0 {
		goto k
	}
R:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ar
l:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	V = d + by
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	eF = *(*float64)(unsafe.Add(a, uint32(V)+8))
	v = dc
	H = eF
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = v
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = df
	Fn10157(m, b+1456, b+720, 710344, 5519184)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = w
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dg
	if w == 0 {
		goto n
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	W = base.I32_trunc_sat_f64_u(eG)
	if w != 7 {
		goto S
	}
	if W == 0 {
		goto n
	}
S:
	bA = *(*int32)(unsafe.Add(a, _consts[11]))
	bB = Fn10113(m, bA+5984, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bB)
	X = base.I32_wrap_i64(w)
	if X == 81 {
		goto T
	}
	if X != 72 {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+W)+12))
	if bC == 0 {
		goto V
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	Fn10157(m, b+1344, b+560, 97256, 5519256)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dm
	Fn9870(m, b+1376, b+544, b+528, b+512)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
W:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ds
o:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	j = b + 1128
	t = b + 384
	bN = m.G0
	f = bN - 48
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Y == 6 {
		goto X
	}
	if Y != 33 {
		goto Y
	}
	dT = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dU
	Fn8721(m, f+32, f+16)
	a = m.M
	dV = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = dW
	Fn8779(m, j, f)
	a = m.M
p:
	m.G0 = f + 48
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	if 1 < uint64(ax+-1) {
		goto Z
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1128))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto q
	}
r:
	Fn10017(m, 42, 243456)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if aq == 0 {
		goto j
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c8
	bv = Fn10003(m, b+752)
	a = m.M
	if bv == 0 {
		goto j
	}
	goto i
k:
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = da
	Fn10157(m, b+1488, b+736, 742880, 5519112)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = l
	db = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = db
	if l == 0 {
		goto l
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if l != 7 {
		v = l
		H = G
		goto m
	}
	if base.I32_trunc_sat_f64_u(G) != 0 {
		v = l
		H = G
		goto m
	}
	goto l
s:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dQ
	goto o
b:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	Fn9106(m, b+1376, b+608, b+592, b+576)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto s
n:
	Fn10017(m, 42, 97192)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dE
	Fn10157(m, b+1328, b+448, 97256, 6293760)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dK
	Fn9870(m, b+1392, b+432, b+416, b+400)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto o
T:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	Fn8778(m, b+1160, b+704)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	if 1 < uint64(au+-1) {
		goto aa
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1160))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto t
	}
	goto b
V:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = x
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	Fn8733(m, b+1376, b+496, b+480, b+464)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto W
t:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	Fn10157(m, b+1344, b+672, 97256, 5519328)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dC
	Fn9870(m, b+1376, b+656, b+640, b+624)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto s
aa:
	if au == 0 {
		goto b
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dw
	bG = Fn10003(m, b+688)
	a = m.M
	if bG == 0 {
		goto b
	}
	goto t
X:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = *(*float64)(unsafe.Add(a, uint32(t)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+base.I32_trunc_sat_f64_u(eH))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(bQ)>>4) & 1)
	goto p
Y:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto p
q:
	Fn9120(m, b+1296, 4)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d2
	Fn10157(m, b+1360, b+352, 376, 5519400)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	Fn9306(m, b+1296, b+336, b+320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d8
	u = b + 304
	ay = *(*int64)(unsafe.Add(a, uint32(u)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto u
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto ab
	}
	aA = *(*int64)(unsafe.Add(a, uint32(u)))
	if 18444492273895866367 < uint64(aA) {
		goto ac
	}
	aB = aA
ad:
	F = aB
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	Fn9895(m, b+1424, b+288, b+272, b+256, 1, b+1120)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aE
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(aa)
	ab = d + aa
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[12]))))
	eJ = *(*float64)(unsafe.Add(a, uint32(ab)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ee
	if k == 0 {
		goto ae
	}
	if k != 7 {
		goto w
	}
	eK = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(eK) != 0 {
		goto w
	}
ae:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aF
af:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = z
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	el = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eo
	Fn9876(m, b+1296, b+224, b+208, b+192, b+176)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eq
	Fn10015(m, b+160)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if ax == 0 {
		goto r
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dY
	bR = Fn10003(m, b+368)
	a = m.M
	if bR == 0 {
		goto r
	}
	goto q
x:
	F = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aS)) | -2251799813685248
	goto v
u:
	eI = *(*float64)(unsafe.Add(a, uint32(u)))
	aS = eI
	goto x
ab:
	A = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_ge(A, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		aS = A
		goto x
	}
ag:
	d9 = Fn9997(m, A)
	a = m.M
	F = d9
	goto v
ac:
	aB = 9221120237041090560
	goto ad
w:
	ef = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eg
	Fn10157(m, b+1408, b+240, 129200, 5519472)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ei
	goto af
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c9, b, da, db, Y, d, x, dc, y, J, dd, Z, aa, ab, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var ac, p, dw, ad, dx, dy, dz, dA, ae, h, af, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, ag, dK, K, ah, t, dL, dM, ai, dN, dO, aj, u int32
	var ak, dP, dQ, dR, al, z, dS, A, L, dT, am, an, ao, dU, dV, dW int32
	var ap, B, dX, C, N, dY, aq, ar, as, dZ, d0, d1, at, au, d2, d3 int32
	var d4, d5, d6, av, i, aw, d7, d8, d9, D, E, ax, ea, eb, ec, ay int32
	var g, ed, az, ee, ef, eg, eh, ei, aA, j, aB, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, aC, q, eF, aD, eG, eH, eI, eJ, aE, k, aF, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, aG, r int32
	var e2, aH, e3, e4, e5, e6, e7, aI, e, e8, aJ, e9, fa, fb, fc, aK int32
	var l, aL, fd, fe, ff, fg, fh, fi, fj, fk, aM, fl, fm, fn, fo, fp int32
	var fq, fr, fs, aN, O, ft, fu, w, P, fv, fw, aO, s, fx, fy, aP int32
	var fz, fA, aQ, v, aR, fB, fC, fD, fE, fF, fG, fH, aS, n, aT, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, aU, f, fQ, aV, fR, fS, fT, fU, fV int32
	var fW, fX, aW, o, aX, fY, fZ int32
	var c, f0, f1, f2, f3, aY, aZ, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, a0, a1, ge, gf, a2, gg, gh, gi, Q, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, a3, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, a4, gY, gZ, g0, g1, g2, g3, g4, a5, a6, a7, a8, g5 int64
	var g6, g7, g8, R, g9, a9, ha, hb, hc, ba, bb, hd, he, hf, hg, hh int64
	var bc, bd, hi, hj, hk, be, bf, hl, hm, hn, ho, hp, hq, bg, hr, hs int64
	var ht, hu, hv, hw, bh, bi, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, bj, bk, hL, hM, bl, bm, hN, hO, hP, hQ, hR, hS int64
	var hT, hU, bn, bo, bp, hV, hW, hX, bq, br, hY, hZ, h0, h1, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, bs, ic, id, ie, ig, ih, F, ii int64
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, bt, iv, iw, ix int64
	var iy, iz, bu, bv, iA, iB, iC, iD, bw, bx, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, by, iM, iN, iO, iP, iQ, iR, iS, iT, iU, bz, iV, iW, bA int64
	var bB, iX, iY, iZ, i0, bC, bD, i1, i2, S, T, bE, bF, i3, i4, i5 int64
	var i6, i7, i8, i9, ja, jb, jc, bG, bH, bI, bJ, jd, je, bK, bL, jf int64
	var jg, bM, bN, bO, bP, jh, ji, bQ, jj, jk, jl, jm, jn, jo, jp, bR int64
	var bS, jq, jr, js, jt, ju, jv, bT, bU, jw, jx, jy, jz, jA, jB, bV int64
	var jC, jD, jE, jF, jG, jH, jI, bW, bX, jJ, jK, jL, jM, bY, bZ, jN int64
	var jO, U, V, b0, b1, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, b2 int64
	var b3, b4, b5, jZ, j0, b6, b7, j1, j2, b8, b9, ca, cb, j3, j4, cc int64
	var j5, j6, j7, j8, j9, ka, kb, cd, ce, cf, G, cg, kc, kd, ke, kf int64
	var ch, ci, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, cj, kq, kr, ks int64
	var kt, ku, ck, cl, kv, kw, kx, ky, kz, kA, cm, cn, kB, kC, kD, kE int64
	var kF, kG, co, kH, kI, kJ, kK, kL, kM, kN, kO, kP, cp, kQ, kR, cq int64
	var cr, kS, kT, cs, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int64
	var k6, k7, k8, k9, la, lb, lc, W, ct, ld, le, lf, lg, lh, li, lj int64
	var lk, ll, lm, ln, lo, lp, lq, lr, cu, ls, lt, lu, lv, lw, cv, cw int64
	var lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, cx, cy, lK int64
	var lL, cz, cA, lM, lN, cB, cC, lO, lP, cD, cE, lQ, lR, lS, lT, lU int64
	var lV, cF, lW, lX, lY, lZ, l5, l6, l7, cG, cH, l8, l9, ma, mb, cI int64
	var cJ, cK, H, cL, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn int64
	var mo, mp, cM, mq, mr, ms, mt, mu, cN, cO, mv, mw, cP, cQ, mx, my int64
	var mz, mA, mB, mC, mD, mE, cR, cS, mF, mG, mH, mI, cT, mJ, mK, mL int64
	var mM, mN int64
	var mO, mP, mQ, cU, cV, cW, cX, mR, mS, mT, mU, mV, mW, mX, cY, cZ float64
	var c0, mY, mZ, c1, m0, m1, m2, m3, m4, I, m5, m6, m7, m8, m9, na float64
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, c2, c3, c4, nk, nl, nm, nn float64
	var no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD float64
	var nE, nF, nG, nH, c5, c6, c7, nI, X, c8, nJ, nK, nL, nM, nN, nO float64
	var nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0 float64
	c9 = m.G0
	b = c9 - 5856
	m.G0 = b
	if 33030144 <= uint32(b+3792) {
		goto f
	}
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(da-(b+3792)) < 131073 {
		goto f
	}
	Fn8678(m, b+3792)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	Y = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	mO = *(*float64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f0 == 7 {
		goto r
	}
	x = Y
s:
	if x == 0 {
		y = Y
		goto t
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(d+x)+6)))
	y = dc
t:
	if y == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+y<<2&28)+uint32(_consts[16])))
	if int32(uint32(J)>>16) != y {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d+x)+12))
	Z = d + dd
	aa = J & 65535
	ab = aa << 3
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = f1
	mP = *(*float64)(unsafe.Add(a, uint32(Z+ab+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = mP
u:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aY
	Fn10157(m, b+3744, b+2768, 874088, 5981856)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f5
	Fn10157(m, b+3728, b+2752, 622128, 5981928)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = f9
	Fn9900(m, b+3776, b+2736, b+2720)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gb
	Fn10157(m, b+3760, b+2704, 622144, 5982000)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = gd
	Fn10157(m, b+5840, b+2688, 139696, 5982072)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a0
	dk = Fn10129(m, b+2672, 598360, 6)
	a = m.M
	if dk == 0 {
		goto v
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gf
	Fn10157(m, b+5840, b+2656, 622176, 5982144)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = a2
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = gg
	if base.I32_wrap_i64(a2) != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	dm = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mQ))))
	cU = base.F64_convert_i32_u(dm)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = cU
	cW = cU
x:
	if base.F64_eq(cW, float64(0)) != 0 {
		goto h
	}
i:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kN
	Fn10157(m, b+3712, b+2624, 622176, 5982936)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+3720))
	if fg != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	nH = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	fh = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nH))))
	c5 = base.F64_convert_i32_u(fh)
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = c5
	c7 = c5
z:
	if base.F64_eq(c7, float64(1)) != 0 {
		goto j
	}
k:
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = l7
	Fn10157(m, b+3680, b+2592, 622176, 5984088)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cG
	cH = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cG
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = l9
	Fn9940(m, b+3392, b+2576, b+2560)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = mb
	Fn10157(m, b+5840, b+2544, 622176, 5984160)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = cJ
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cK
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = H
	cL = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cI
	Fn9874(m, b+3664, b+2528, b+2512, b+2496)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = md
	Fn10157(m, b+3648, b+2480, 111736, 5984232)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = mh
	Fn10157(m, b+3616, b+2464, 3152, 5984304)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ml
	aU = 5
	Fn9120(m, b+3568, aU)
	a = m.M
	nR = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	f = d + base.I32_trunc_sat_f64_u(nR)
	fQ = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(fQ)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681756794953924608
	nS = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = nS
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(mm)
	nT = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = nT
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(mn)
	nU = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = nU
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(mo)
	nV = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = nV
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(mp)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if aV != 0 {
		goto A
	}
	fR = Fn10115(m, 879432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(fR)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cM
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ms
	Fn9394(m, b+5840, b+2448, 2593464, b+2432)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
B:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mu
	Fn10157(m, b+5840, b+2416, 111736, 5984376)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cN
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = mw
	Fn10157(m, b+5840, b+2400, 622144, 5984448)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cP
	Fn10157(m, b+3632, b+2384, 97168, 5984520)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = mC
	Fn10157(m, b+3584, b+2368, 622144, 5984592)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mE
	Fn10157(m, b+5840, b+2352, 111736, 5984664)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cR
	aW = 4
	Fn9120(m, b+3536, aW)
	a = m.M
	nW = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	o = d + base.I32_trunc_sat_f64_u(nW)
	nX = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = nX
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(mF)
	nY = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = nY
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(mG)
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = nZ
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(mH)
	n0 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(o)+48)) = n0
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*uint8)(unsafe.Add(a, uint32(o)+19)) = uint8(mI)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if aX != 0 {
		goto C
	}
	fY = Fn10115(m, 879488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(fY)
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cT
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = mL
	Fn9394(m, b+5840, b+2336, 2593536, b+2320)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
D:
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mN
b:
	m.G0 = b + 5856
	return
a:
	return
r:
	x = base.I32_trunc_sat_f64_u(mO)
	goto s
g:
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = f3
	Fn9162(m, b+5840, b+2784, 873328, 5981784)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto u
v:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = g4
	Fn10157(m, b+5840, b+1568, 622144, 5984736)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a5
	Fn10157(m, b+5840, b+1552, 139696, 5984808)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a7
	dF = Fn10129(m, b+1536, 215840, 4)
	a = m.M
	if dF == 0 {
		goto E
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g6
	Fn10157(m, b+3696, b+1520, 622176, 5984880)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+3704))
	if dH != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	mX = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	dI = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mX))))
	cY = base.F64_convert_i32_u(dI)
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = cY
	c0 = cY
G:
	if base.F64_eq(c0, float64(0)) != 0 {
		goto l
	}
m:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iS
	Fn10157(m, b+3680, b+1488, 622176, 5985024)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if em != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 1
	nj = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	en = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nj))))
	c2 = base.F64_convert_i32_u(en)
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = c2
	c4 = c2
I:
	if base.F64_eq(c4, float64(1)) != 0 {
		goto n
	}
o:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jI
	Fn10157(m, b+3648, b+1456, 622176, 5986176)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bW
	bX = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bW
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jK
	Fn9940(m, b+3328, b+1440, b+1424)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jM
	Fn10157(m, b+5840, b+1408, 594632, 5986248)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bY
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jO
	Fn10157(m, b+5840, b+1392, 3152, 5986320)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = U
	Fn10157(m, b+5840, b+1376, 139696, 5986392)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b0
	eR = Fn10129(m, b+1360, 595240, 10)
	a = m.M
	if eR == 0 {
		goto d
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jQ
	Fn10157(m, b+3632, b+1344, 594632, 5986464)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jS
	Fn10157(m, b+3616, b+1328, 594416, 5986536)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jU
	Fn10157(m, b+3600, b+1312, 183536, 5986608)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jW
	Fn10157(m, b+3584, b+1296, 368, 5986680)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+3592))
	if eW != 7 {
		goto d
	}
	nt = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.I32_trunc_sat_f64_u(nt) != 0 {
		goto d
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jY
	Fn10157(m, b+5840, b+1280, 594632, 5986752)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b2
	Fn10157(m, b+5840, b+1264, 594416, 5986824)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = b4
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j0
	Fn10157(m, b+5840, b+1248, 3152, 5986896)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = b6
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j2
	Fn10157(m, b+5840, b+1232, 3152, 5986968)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b8
	Fn10157(m, b+5840, b+1216, 128032, 5987040)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = ca
	aG = 3
	Fn9120(m, b+3552, aG)
	a = m.M
	nu = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	r = d + base.I32_trunc_sat_f64_u(nu)
	e2 = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(e2)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4693353069214171136
	nv = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = nv
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(j3)
	nw = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = nw
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(j4)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if aH != 0 {
		goto J
	}
	e3 = Fn10115(m, 879776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(e3)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cc
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j7
	Fn9394(m, b+5840, b+1200, 2593896, b+1184)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
K:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = j9
d:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kb
	Fn10157(m, b+5840, b+1168, 622176, 5987112)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ce
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cf
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = G
	cg = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cd
	Fn9874(m, b+5840, b+1152, b+1136, b+1120)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kf
	Fn10157(m, b+5840, b+1104, 111736, 5987184)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ch
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = kj
	aI = 5
	Fn9120(m, b+5840, aI)
	a = m.M
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kl
	nx = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	e = d + base.I32_trunc_sat_f64_u(nx)
	e8 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(e8)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681756794953924608
	ny = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ny
	km = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(km)
	nz = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = nz
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(kn)
	nA = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = nA
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ko)
	nB = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = nB
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(kp)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if aJ != 0 {
		goto L
	}
	e9 = Fn10115(m, 879816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(e9)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cj
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ks
	Fn9394(m, b+5840, b+1088, 2593968, b+1072)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
M:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ku
	Fn10157(m, b+5840, b+1056, 111736, 5987256)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ck
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kA
	Fn10157(m, b+5840, b+1040, 111736, 5987328)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cm
	aK = 4
	Fn9120(m, b+5840, aK)
	a = m.M
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kC
	nC = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	l = d + base.I32_trunc_sat_f64_u(nC)
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = nD
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(kD)
	nE = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = nE
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(kE)
	nF = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = nF
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(kF)
	nG = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(l)+48)) = nG
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(kG)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if aL != 0 {
		goto N
	}
	fd = Fn10115(m, 879872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(fd)
	co = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = co
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = kJ
	Fn9394(m, b+5840, b+1024, 2594040, b+1008)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
O:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kL
	goto b
h:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gl
	Fn10157(m, b+3712, b+1792, 111736, 5982216)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gq
	Fn10157(m, b+3680, b+1776, 622144, 5982288)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gs
	Fn10157(m, b+3664, b+1760, 97168, 5982360)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gw
	Fn10157(m, b+3632, b+1744, 622144, 5982432)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gy
	Fn10157(m, b+3616, b+1728, 97168, 5982504)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gC
	Fn10157(m, b+3584, b+1712, 622144, 5982576)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gE
	Fn10157(m, b+3568, b+1696, 97168, 5982648)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gG
	Fn10157(m, b+3552, b+1680, 128032, 5982720)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gI
	ac = 3
	Fn9120(m, b+3520, ac)
	a = m.M
	cX = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	p = d + base.I32_trunc_sat_f64_u(cX)
	dw = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dw)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4693353069214171136
	mR = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = mR
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(gJ)
	mS = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(p)+40)) = mS
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(gK)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if ad != 0 {
		goto P
	}
	dx = Fn10115(m, 879128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(dx)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a3
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gN
	Fn9394(m, b+5840, b+1664, 2593104, b+1648)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
Q:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	Fn10157(m, b+3504, b+1632, 622144, 5982792)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gS
	Fn10157(m, b+3488, b+1616, 111736, 5982864)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = gU
	ae = 4
	Fn9120(m, b+3456, ae)
	a = m.M
	mT = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	h = d + base.I32_trunc_sat_f64_u(mT)
	mU = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = mU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(gV)
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = mV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = cX
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(gW)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(gQ)
	mW = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = mW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(gX)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if af != 0 {
		goto R
	}
	dB = Fn10115(m, 879168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(dB)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a4
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g0
	Fn9394(m, b+5840, b+1600, 2593176, b+1584)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
S:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2
	goto b
T:
	if base.I32_wrap_i64(Q) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(cV) != 0 {
		goto i
	}
	goto h
w:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gi
	Fn9872(m, b+5840, b+2640)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = Q
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = gj
	cV = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	if Q != 1 {
		goto T
	}
	cW = cV
	goto x
P:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ad)
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(af)
	goto S
E:
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hs
	al = 0
	m1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ht == 7 {
		goto U
	}
	z = al
V:
	if z == 0 {
		A = al
		goto W
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(d+z)+6)))
	A = dS
W:
	if A == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+A<<2&28)+uint32(_consts[24])))
	if int32(uint32(L)>>16) != A {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d+z)+12))
	am = d + dT
	an = L & 65535
	ao = an << 3
	hu = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = hu
	m2 = *(*float64)(unsafe.Add(a, uint32(am+ao+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = m2
X:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bh
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hy
	Fn10157(m, b+3648, b+464, 622144, 5987472)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hB
	Fn9870(m, b+3280, b+448, b+432, b+416)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hG
	ap = 0
	m3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hH == 7 {
		goto Y
	}
	B = ap
Z:
	if B == 0 {
		C = ap
		goto aa
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(d+B)+6)))
	C = dX
aa:
	if C == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+C<<2&28)+uint32(_consts[25])))
	if int32(uint32(N)>>16) != C {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d+B)+12))
	aq = d + dY
	ar = N & 65535
	as = ar << 3
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = hI
	m4 = *(*float64)(unsafe.Add(a, uint32(aq+as+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = m4
ab:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bj
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hM
	Fn10157(m, b+5840, b+384, 598376, 5987616)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bm
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hP
	hR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hS
	Fn9876(m, b+3264, b+368, b+352, b+336, b+320)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	at = 0
	au = Fn10106(m, at, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+au))) = at
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hU
	Fn10157(m, b+5840, b+304, 622176, 5987688)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	I = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = I
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bo
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hV
	Fn9212(m, b+5840, b+288, b+272)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hX
	Fn10157(m, b+5840, b+256, 111736, 5987760)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bq
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hY
	Fn10157(m, b+3632, b+240, 594416, 5987832)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h5
	Fn10157(m, b+3600, b+224, 3152, 5987904)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = h7
	av = 4
	Fn9120(m, b+3568, av)
	a = m.M
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	i = d + base.I32_trunc_sat_f64_u(m5)
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = m6
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h8)
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = m7
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(h9)
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = m8
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ia)
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = m9
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(ib)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if aw != 0 {
		goto ac
	}
	d7 = Fn10115(m, 879920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(d7)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ie
	Fn9394(m, b+5840, b+208, 2594112, b+192)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
ad:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	D = Fn10049(m, d9, 72)
	a = m.M
	E = d + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + 16
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ih
	Fn10109(m, D, ax, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(D)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ij
	Fn9301(m, b+5840, b+160, b+144)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = I
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = il
	Fn10157(m, b+3536, b+128, 111736, 5987976)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ip
	Fn10157(m, b+5840, b+112, 3152, 5988048)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	na = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	ir = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = is
	ay = 5
	Fn9120(m, b+3472, ay)
	a = m.M
	nb = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	g = d + base.I32_trunc_sat_f64_u(nb)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681756794953924608
	ed = 18627
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ed)
	nc = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = nc
	it = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = na
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(iq)
	nd = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = nd
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(iu)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if az != 0 {
		goto ae
	}
	ee = Fn10115(m, 879968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(ee)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ix
	Fn9394(m, b+5840, b+96, 2594184, b+80)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
af:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iz
	Fn10157(m, b+5840, b+64, 598376, 5988120)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bu
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iD
	Fn10157(m, b+5840, b+48, 594416, 5988192)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bw
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iF
	Fn10157(m, b+3616, b+32, 111736, 5988264)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = iH
	aA = 4
	Fn9120(m, b+3584, aA)
	a = m.M
	ne = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	j = d + base.I32_trunc_sat_f64_u(ne)
	nf = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = nf
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(iI)
	ng = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ng
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(iJ)
	nh = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = nh
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(iK)
	ni = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = ni
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(iL)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if aB != 0 {
		goto ag
	}
	ej = Fn10115(m, 880024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(ej)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b))) = iO
	Fn9394(m, b+5840, b+16, 2594256, b)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
ah:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iQ
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(l1)
	ag = d + l1
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+1120)))
	mY = *(*float64)(unsafe.Add(a, uint32(ag)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ha
	Fn10157(m, b+3648, b+640, 487464, 5984952)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hc
	K = Fn10106(m, 0, 2)
	a = m.M
	ah = 3
	Fn9120(m, b+3616, ah)
	a = m.M
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	t = d + base.I32_trunc_sat_f64_u(mZ)
	dL = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(dL)
	dM = 1799
	*(*uint16)(unsafe.Add(a, uint32(t)+17)) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4688354277037441024
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = ba
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if ai != 0 {
		goto ai
	}
	dN = Fn10115(m, 879600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(dN)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hf
	Fn9394(m, b+5840, b+624, 2593608, b+608)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aj:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hh
	Fn10112(m, K, 0, b+592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+K))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 72
	c1 = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = c1
	aj = 4
	Fn9120(m, b+3584, aj)
	a = m.M
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	u = d + base.I32_trunc_sat_f64_u(m0)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 122161091
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4695802368803995648
	*(*float64)(unsafe.Add(a, uint32(u)+40)) = c1
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = bc
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if ak != 0 {
		goto ak
	}
	dP = Fn10115(m, 879640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(dP)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hk
	Fn9394(m, b+5840, b+576, 2593680, b+560)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
al:
	be = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = be
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bf
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hq
	Fn9876(m, b+5840, b+544, b+528, b+512, b+496)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b
am:
	if base.I32_wrap_i64(R) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(cZ) != 0 {
		goto m
	}
	goto l
F:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g8
	Fn9872(m, b+5840, b+1504)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = R
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = g9
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if R != 1 {
		goto am
	}
	c0 = cZ
	goto G
ai:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ai)
	goto aj
ak:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(ak)
	goto al
U:
	z = base.I32_trunc_sat_f64_u(m1)
	goto V
p:
	hv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hw
	Fn9162(m, b+5840, b+480, 878184, 5987400)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto X
Y:
	B = base.I32_trunc_sat_f64_u(m3)
	goto Z
q:
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hK
	Fn9162(m, b+5840, b+400, 875072, 5987544)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aw)
	goto ad
ae:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(az)
	goto af
ag:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aB)
	goto ah
n:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iW
	Fn10157(m, b+3648, b+992, 622176, 5985096)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bA
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iY
	Fn9878(m, b+3376, b+976, b+960)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i0
	Fn10157(m, b+5840, b+944, 594632, 5985168)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bC
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i2
	Fn10157(m, b+5840, b+928, 3152, 5985240)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	Fn10157(m, b+5840, b+912, 139696, 5985312)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bE
	eu = Fn10129(m, b+896, 595240, 10)
	a = m.M
	if eu == 0 {
		goto e
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i4
	Fn10157(m, b+3632, b+880, 594632, 5985384)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i6
	Fn10157(m, b+3616, b+864, 594416, 5985456)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i8
	Fn10157(m, b+3600, b+848, 183536, 5985528)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ja
	Fn10157(m, b+3584, b+832, 368, 5985600)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+3592))
	if ez != 7 {
		goto e
	}
	nk = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.I32_trunc_sat_f64_u(nk) != 0 {
		goto e
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jc
	Fn10157(m, b+5840, b+816, 594632, 5985672)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bG
	Fn10157(m, b+5840, b+800, 594416, 5985744)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bI
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = je
	Fn10157(m, b+5840, b+784, 3152, 5985816)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bK
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jg
	Fn10157(m, b+5840, b+768, 3152, 5985888)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	Fn10157(m, b+5840, b+752, 128032, 5985960)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bO
	aC = 3
	Fn9120(m, b+3552, aC)
	a = m.M
	nl = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	q = d + base.I32_trunc_sat_f64_u(nl)
	eF = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(eF)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4693353069214171136
	nm = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = nm
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(jh)
	nn = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(q)+40)) = nn
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(ji)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if aD != 0 {
		goto an
	}
	eG = Fn10115(m, 879688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(eG)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jl
	Fn9394(m, b+5840, b+736, 2593752, b+720)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
ao:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jn
e:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jp
	Fn10157(m, b+5840, b+704, 111736, 5986032)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bR
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jv
	Fn10157(m, b+5840, b+688, 111736, 5986104)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bT
	aE = 4
	Fn9120(m, b+5840, aE)
	a = m.M
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = jx
	no = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	k = d + base.I32_trunc_sat_f64_u(no)
	np = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = np
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(jy)
	nq = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = nq
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(jz)
	nr = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = nr
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(jA)
	ns = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = ns
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(jB)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if aF != 0 {
		goto ap
	}
	eK = Fn10115(m, 879728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(eK)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jE
	Fn9394(m, b+5840, b+672, 2593824, b+656)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
aq:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	goto b
ar:
	if base.I32_wrap_i64(bz) != 1 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(c3) != 1 {
		goto o
	}
	goto n
H:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iU
	Fn9872(m, b+3664, b+1472)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if bz != 1 {
		goto ar
	}
	c4 = c3
	goto I
an:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aD)
	goto ao
ap:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aF)
	goto aq
J:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(aH)
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aJ)
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aL)
	goto O
j:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kR
	Fn10157(m, b+3680, b+2304, 622176, 5983008)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cq
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cq
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kT
	Fn9878(m, b+3440, b+2288, b+2272)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(l1)
	aM = d + l1
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+1120)))
	nI = *(*float64)(unsafe.Add(a, uint32(aM)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cs
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kU
	Fn10157(m, b+3648, b+2256, 487464, 5983080)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kY
	Fn10157(m, b+3616, b+2240, 594632, 5983152)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = k0
	Fn10157(m, b+3600, b+2224, 183536, 5983224)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = k2
	Fn10157(m, b+3584, b+2208, 111736, 5983296)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = k6
	Fn10157(m, b+3552, b+2192, 622144, 5983368)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k8
	Fn10157(m, b+3536, b+2176, 97168, 5983440)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = la
	Fn10157(m, b+3520, b+2160, 183536, 5983512)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lc
	Fn10157(m, b+5840, b+2144, 111736, 5983584)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = X
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if ct != 1 {
		goto as
	}
	w = base.B2i32(W == 1) & base.F64_eq(c8, X)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_s(w)
	P = Fn10106(m, 0, 2)
	a = m.M
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lm
	Fn10157(m, b+3488, b+2064, 594632, 5983656)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lo
	Fn10157(m, b+3472, b+2048, 128032, 5983728)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = lq
	aO = 3
	Fn9120(m, b+3424, aO)
	a = m.M
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	s = d + base.I32_trunc_sat_f64_u(nJ)
	fx = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(fx)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4688354277037441024
	nK = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = nK
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(lr)
	fy = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+18)) = uint8(fy)
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if aP != 0 {
		goto at
	}
	fz = Fn10115(m, 879296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(fz)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cu
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lu
	Fn9394(m, b+5840, b+2032, 2593248, b+2016)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
au:
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lw
	Fn10112(m, P, 0, b+2000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+P))) = 1
	aQ = 4
	Fn9120(m, b+3408, aQ)
	a = m.M
	nL = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	v = d + base.I32_trunc_sat_f64_u(nL)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 122161091
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = cv
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4695799620024926208
	*(*float64)(unsafe.Add(a, uint32(v)+40)) = base.F64_convert_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = cv
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if aR != 0 {
		goto av
	}
	fB = Fn10115(m, 879336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(fB)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lz
	Fn9394(m, b+5840, b+1984, 2593320, b+1968)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
aw:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lH
	Fn9876(m, b+5840, b+1952, b+1936, b+1920, b+1904)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lJ
	Fn10157(m, b+5840, b+1888, 111736, 5983800)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cx
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lL
	Fn10157(m, b+5840, b+1872, 594632, 5983872)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cz
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lN
	Fn10157(m, b+5840, b+1856, 3152, 5983944)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cB
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lP
	Fn10157(m, b+5840, b+1840, 111736, 5984016)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cD
	aS = 4
	Fn9120(m, b+5840, aS)
	a = m.M
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lR
	nM = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	n = d + base.I32_trunc_sat_f64_u(nM)
	nN = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = nN
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(lS)
	nO = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = nO
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(lT)
	nP = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = nP
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(lU)
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(n)+48)) = nQ
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(lV)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if aT != 0 {
		goto ax
	}
	fI = Fn10115(m, 879384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(fI)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cF
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lY
	Fn9394(m, b+5840, b+1824, 2593392, b+1808)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
ay:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l5
	goto b
az:
	if base.I32_wrap_i64(cp) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(c6) != 1 {
		goto k
	}
	goto j
y:
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kP
	Fn9872(m, b+3696, b+2608)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if cp != 1 {
		goto az
	}
	c7 = c6
	goto z
as:
	aN = base.I32_wrap_i64(W)
	O = base.I32_wrap_i64(ct)
	if O&-129 != 67 {
		goto aA
	}
	if aN&-129 == 67 {
		ld = *(*int64)(unsafe.Add(a, uint32(b)+3592))
		*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ld
		le = *(*int64)(unsafe.Add(a, uint32(b)+3584))
		*(*int64)(unsafe.Add(a, uint32(b)+2096)) = le
		lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lf
		lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lg
		ft = Fn10130(m, b+2096, b+2080)
		a = m.M
		w = ft
		goto c
	}
aA:
	if O != aN {
		w = 0
		goto c
	}
	if O == 4 {
		lh = *(*int64)(unsafe.Add(a, uint32(b)+3592))
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lh
		li = *(*int64)(unsafe.Add(a, uint32(b)+3584))
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = li
		lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lj
		lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lk
		fu = Fn10146(m, b+2128, b+2112)
		a = m.M
		w = base.B2i32(fu == 0)
		goto c
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(c8) == base.I32_trunc_sat_f64_u(X))
	goto c
at:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aP)
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aR)
	goto aw
ax:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aT)
	goto ay
A:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aV)
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aX)
	goto D
}
func Fn3150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cB, b, cC, cD, s, f, e, cE, cF, g, d, cG, cH, cI, H, cJ int32
	var cK, cL, cM, cN, cO, cP, I, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var J, K, cZ, c0, c1, L, A, c2, c3, c4, c5, N, c6, c7, c8, O int32
	var P, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, Q int32
	var dn, do, dp, R, dq, dr, ds, S, dt, du, dv, dw, dx, dy, dz, dA int32
	var T, dB, dC, dD, dE, dF, dG, dH, dI, U, dJ, dK, V, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, W int32
	var ej, ek, X, el, em, en, eo, ep, eq, er, es, et, eu, ev, Y, ew int32
	var ex, Z, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, B, eN, aa, ab, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, ac, e8, e9, ad, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var c, ae, af, fE, fF, fG, fH, ag, fI, fJ, ah, fK, fL, fM, fN, ai int64
	var aj, fO, fP, fQ, fR, fS, fT, fU, fV, ak, fW, fX, fY, fZ, al, f0 int64
	var f1, am, an, ao, f2, f3, i, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, ap, gg, gh, aq, ar, gi, gj, as, at, gk, gl, au, av int64
	var gm, gn, aw, ax, gp, gq, ay, gr, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, az, aA, gB, gC, gD, gE, j, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, aB, gR, gS, aC, aD, gT, gU, aE, aF, gV, gW, aG int64
	var aH, aI, gX, gY, gZ, g0, k, g1, g2, g3, g4, g5, g6, g7, g8, aJ int64
	var aK, g9, ha, aL, aM, aN, hb, hc, hd, he, l, hf, hg, hh, hi, hj int64
	var hk, hl, hm, aO, aP, hn, ho, aQ, aR, aS, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, aT, aU, hD, hE, hF, hG, aV, hH int64
	var hI, aW, hJ, hK, aX, aY, hL, hM, aZ, hN, hO, a0, a1, a2, hP, hQ int64
	var hR, hS, n, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int64
	var h6, h7, h8, a3, a4, h9, ia, ib, ic, o, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, a5, a6, iw, ix int64
	var iy, iz, p, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, C, iK, iL int64
	var iM, a7, a8, iN, iO, iP, iQ, q, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, i3, i4, a9, i5, i6, ba, bb, bc, i7, i8, D, bd int64
	var be, bf, bg, i9, ja, jb, jc, t, jd, je, jf, jg, jh, ji, jj, jk int64
	var bh, jl, jm, bi, bj, bk, bl, jn, jo, jp, jq, bm, bn, jr, js, jt int64
	var ju, jv, jw, bo, jx, jy, bp, bq, br, jz, jA, E, bs, bt, bu, bv int64
	var jB, jC, jD, jE, u, jF, jG, jH, jI, jJ, jK, jL, jM, bw, jN, jO int64
	var bx, by, bz, bA, jP, jQ, jR, jS, bB, bC, jT, jU, jV, jW, jX, jY int64
	var bD, jZ, j0, bE, j1, j2, j3, j4, j5, j6, j7, j8, bF, j9, ka, bG int64
	var bH, kb, kc, kd, ke, kf, kg, bI, kh, ki, kj, kk, kl, km, bJ, kn int64
	var ko, kp, kq, kr, ks, kt, ku, kv, v, bK, bL, kw, kx, ky, kz, h int64
	var bM, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, bN, kM, kN int64
	var bO, bP, bQ, kO, kP, kQ, kR, kS, kT, kU, kV, bR, kW, kX, r, kY int64
	var kZ, k0, k1, k2, k3, k4, k5, k6, k7, F, k8, k9, la, bS, bT, lb int64
	var lc, G, bU, bV, ld, le, lf, lg, lh, li, w, lj, lk, ll, lm, ln int64
	var lo, lp, lq, bW, lr, ls, bX, bY, lt, lu, lv, lw, lx, ly, lz, lA int64
	var lB, lC, lD, lE, lF, lG, x, lH, lI, lJ, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, lV, lW, bZ, b0, lX, lY, b1, lZ, l8, l9, ma int64
	var mb, mc, b2, b3, md, me, mf, mg, mh, mi, mj, mk, b4, b5, ml, mm int64
	var b6, b7, mn, mo, y, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz int64
	var mA, z, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, b8, mN int64
	var mO, b9, ca, cb, mP, mQ, cc, cd, mR, mS int64
	var mT, mU, mV, ce, cf, cg, ch, mW, ci, cj, ck, mX, cl, cm, mY, cn float64
	var co, cp, cq, cr, cs, mZ, ct, cu, cv, cw, m0, cx, cy, cz, cA float64
	_, _, _, _, _, _, _ = cT, dh, dw, dE, dZ, eT, e3
	cB = m.G0
	b = cB - 7824
	m.G0 = b
	if 33030144 <= uint32(b+5776) {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(cC-(b+5776)) < 131073 {
		goto t
	}
	Fn8678(m, b+5776)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = c
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l2, 2)
	a = m.M
	e = s + f
	mT = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = mT
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto M
	}
	Fn10056(m, f)
	a = m.M
M:
	mU = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = mU
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto N
	}
	Fn10056(m, f)
	a = m.M
N:
	fE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = fF
	Fn10157(m, b+5760, b+4288, 214592, 4605072)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = fH
	Fn10157(m, b+5744, b+4272, 97528, 4605144)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if g|128 != 195 {
		goto c
	}
	mV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	d = s + base.I32_trunc_sat_f64_u(mV)
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cG + -10 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto V
	case 9:
		goto W
	case 11:
		goto X
	case 13:
		goto Y
	case 15:
		goto Z
	}
c:
	fD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fD == 0 {
		goto aa
	}
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = cc
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	mR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mS
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 7824
	return
a:
	return
d:
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fC == 0 {
		goto ab
	}
	ca = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ca
	cb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	mP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mQ
	Fn10004(m, l0, b+432, b+416)
	a = m.M
	goto b
ac:
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = b8
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mO
	b9 = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b8
	fB = Fn10130(m, b+528, b+512)
	a = m.M
	if fB == 0 {
		goto c
	}
	goto d
h:
	fA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fA == 0 {
		goto ad
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mK
	Fn10004(m, l0, b+1776, b+1760)
	a = m.M
	goto b
u:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = mG
	goto h
i:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = z
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = z
	Fn9051(m, b+5632, b+2000, b+1984, b+1968)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto u
j:
	fy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fy == 0 {
		goto ae
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = my
	Fn10004(m, l0, b+3072, b+3056)
	a = m.M
	goto b
v:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = mu
	goto j
k:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = y
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = y
	Fn9051(m, b+5632, b+3296, b+3280, b+3264)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto v
l:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = lW
	Fn10157(m, b+4912, b+3680, 104176, 4606224)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bZ
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = lY
	Fn9881(m, b+4560, b+3664, b+3648)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	if 1 < uint64(b1+-1) {
		goto af
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto w
	}
m:
	fw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fw == 0 {
		goto ag
	}
	b6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = b6
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = b6
	mn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = mo
	Fn10004(m, l0, b+3488, b+3472)
	a = m.M
	goto b
e:
	fn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fn == 0 {
		goto ah
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lS
	Fn10004(m, l0, b+816, b+800)
	a = m.M
	goto b
n:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lO
	goto e
x:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = lM
	goto n
o:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = x
	Fn9051(m, b+5584, b+1040, b+1024, b+1008)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto x
y:
	Fn10017(m, 42, 97192)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 97192)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 97192)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if K == 66 {
		goto ac
	}
	goto c
aj:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = bN
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = kN
	bO = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bN
	eX = Fn10130(m, b+1408, b+1392)
	a = m.M
	if eX == 0 {
		goto c
	}
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = bP
	bQ = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = bQ
	kO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bP
	Fn9900(m, b+5520, b+1376, b+1360)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kR
	Fn10157(m, b+5712, b+1344, 101728, 4606872)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kV
	Fn9881(m, b+5696, b+1328, b+1312)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if 1 < uint64(bR+-1) {
		goto ak
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto B
	}
p:
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = F
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = k8
	if 1 < uint64(F+-1) {
		goto al
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto C
	}
	goto e
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 37
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_convert_i32_u(aa)
	ab = s + aa
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[98]))))
	mZ = *(*float64)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bJ
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = kn
	Fn10157(m, b+5616, b+4064, 6328, 4606728)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = kr
	Fn10157(m, b+5584, b+4048, 101728, 4606800)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = kv
	Fn9881(m, b+5536, b+4032, b+4016)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = v
	bK = 4693507756756303872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = bL
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = kz
	Fn9876(m, b+4912, b+4000, b+3984, b+3968, b+3952)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[11]))
	eT = Fn10113(m, eS+7504, f)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = h
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = h
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = h
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = h
	kC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = h
	Fn3150(m, b+5680, b+3936, eU, b+3920, b+3904, b+3888, b+3872, b+3856)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eW == 0 {
		goto an
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = kJ
	Fn10004(m, l0, b+3840, b+3824)
	a = m.M
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = base.F64_convert_i32_u(B)
	eN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eN == 0 {
		goto ao
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = kk
	Fn10004(m, l0, b+4096, b+4080)
	a = m.M
	goto b
ap:
	if base.I32_wrap_i64(bI) != 1 {
		B = 0
		goto q
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(cr) == 0)
	goto q
D:
	B = base.F64_eq(cs, float64(0))
	goto q
aq:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = kg
	Fn9872(m, b+5616, b+4112)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if bI != 1 {
		goto ap
	}
	cs = cr
	goto D
ar:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = bD
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = j0
	bE = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bD
	eH = Fn10130(m, b+3808, b+3792)
	a = m.M
	if eH == 0 {
		goto c
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = j2
as:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = j4
	Fn10157(m, b+5712, b+3776, 105616, 4606152)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = j8
	Fn9881(m, b+4592, b+3760, b+3744)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if 1 < uint64(bF+-1) {
		goto at
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto E
	}
	goto l
au:
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = bo
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jy
	bp = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bo
	eu = Fn10130(m, b+3456, b+3440)
	a = m.M
	if eu == 0 {
		goto c
	}
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = bq
	br = 4683712826139738112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = br
	jz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bq
	Fn9900(m, b+5712, b+3424, b+3408)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if E == 0 {
		goto z
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	Y = base.I32_trunc_sat_f64_u(mY)
	if E != 7 {
		goto av
	}
	if Y == 0 {
		goto z
	}
av:
	ew = *(*int32)(unsafe.Add(a, _consts[11]))
	ex = Fn10113(m, ew+7506, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(ex)
	Z = base.I32_wrap_i64(E)
	if Z == 81 {
		goto aw
	}
	if Z != 72 {
		goto ax
	}
	ey = *(*int32)(unsafe.Add(a, uint32(s+Y)+12))
	if ey == 0 {
		goto ay
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bs
	Fn10157(m, b+5600, b+3248, 269488, 4606008)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bu
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = jE
	Fn9870(m, b+5632, b+3232, b+3216, b+3200)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
az:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = jK
	goto j
aA:
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = a9
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = i6
	ba = 4681450031209775104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a9
	eh = Fn10130(m, b+2160, b+2144)
	a = m.M
	if eh == 0 {
		goto c
	}
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = bb
	bc = 4683735366128107520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = bc
	i7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bb
	Fn9900(m, b+5712, b+2128, b+2112)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if D == 0 {
		goto A
	}
	mX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	W = base.I32_trunc_sat_f64_u(mX)
	if D != 7 {
		goto aB
	}
	if W == 0 {
		goto A
	}
aB:
	ej = *(*int32)(unsafe.Add(a, _consts[11]))
	ek = Fn10113(m, ej+7505, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_u(ek)
	X = base.I32_wrap_i64(D)
	if X == 81 {
		goto aC
	}
	if X != 72 {
		goto aD
	}
	el = *(*int32)(unsafe.Add(a, uint32(s+W)+12))
	if el == 0 {
		goto aE
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bd
	Fn10157(m, b+5600, b+1952, 269488, 4605576)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bf
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = jc
	Fn9870(m, b+5632, b+1936, b+1920, b+1904)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
aF:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ji
	goto h
f:
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = C
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = iK
	if 1 < uint64(C+-1) {
		goto aG
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto F
	}
r:
	eg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eg == 0 {
		goto aH
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i2
	Fn10004(m, l0, b+2592, b+2576)
	a = m.M
	goto b
G:
	a5 = 4683465985779302400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = a6
	iw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a6
	Fn9900(m, b+5616, b+2864, b+2848)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = p
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = p
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = p
	iC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iH
	Fn3150(m, b+4912, b+2832, ea, b+2816, b+2800, b+2784, b+2768, b+2752)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = iJ
	goto f
aI:
	if aO == 0 {
		goto f
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iv
	d8 = Fn10003(m, b+2880)
	a = m.M
	if d8 == 0 {
		goto f
	}
	goto G
g:
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 0 {
		goto aJ
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ir
	Fn10004(m, l0, b+2256, b+2240)
	a = m.M
	goto b
H:
	a3 = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = a4
	h9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a4
	Fn9900(m, b+5616, b+2384, b+2368)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = o
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = o
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = o
	ig = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = il
	Fn3150(m, b+4912, b+2352, d5, b+2336, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = in
	goto g
aK:
	if aJ == 0 {
		goto g
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = h8
	d3 = Fn10003(m, b+2400)
	a = m.M
	if d3 == 0 {
		goto g
	}
	goto H
s:
	a1 = 4683840094610653184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = a2
	hP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a2
	Fn9900(m, b+5696, b+752, b+736)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, _consts[11]))
	dZ = Fn10113(m, dY+7504, f)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = n
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	hV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h0
	Fn3150(m, b+5680, b+720, d0, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d2 == 0 {
		goto aL
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h4
	Fn10004(m, l0, b+624, b+608)
	a = m.M
	goto b
aM:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = aZ
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hO
	a0 = 4681752946663227392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aZ
	dW = Fn10130(m, b+784, b+768)
	a = m.M
	if dW == 0 {
		goto c
	}
	goto s
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dV == 0 {
		goto aO
	}
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = aX
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aX
	hL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hM
	Fn10004(m, l0, b+1472, b+1456)
	a = m.M
	goto b
aP:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hK
	goto b
aQ:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = aV
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hI
	aW = 4681763941779505152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	dU = Fn10130(m, b+464, b+448)
	a = m.M
	if dU == 0 {
		goto c
	}
	goto d
aR:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hG
	goto b
aS:
	if ak == 0 {
		goto aT
	}
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = aT
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	hD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hE
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
aU:
	hB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hC
	goto b
Y:
	if g != 195 {
		goto aV
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	V = dJ
aW:
	if V != 65 {
		goto c
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = aP
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = ho
	aQ = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aP
	dL = Fn10130(m, b+4256, b+4240)
	a = m.M
	if dL == 0 {
		goto c
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = aR
	aS = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aS
	hp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aR
	Fn9900(m, b+5552, b+4224, b+4208)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = hs
	Fn10157(m, b+5712, b+4192, 214592, 4606440)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = hu
	Fn10157(m, b+5696, b+4176, 97528, 4606512)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = hw
	dP = Fn10129(m, b+4160, 98232, 14)
	a = m.M
	if dP == 0 {
		goto am
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = hy
	Fn10157(m, b+5680, b+4144, 214592, 4606584)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = hA
	Fn10157(m, b+5632, b+4128, 127048, 4606656)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if dS != 72 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 1
	mW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	dT = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(mW))))
	ci = base.F64_convert_i32_u(dT)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ci
	cs = ci
	goto D
T:
	if g != 195 {
		goto aX
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	U = dH
aY:
	switch U&65535 + -77 {
	case 0:
		goto ar
	default:
		goto c
	case 2:
		goto au
	}
X:
	if g != 195 {
		goto aZ
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	T = dz
a0:
	if T != 67 {
		goto c
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = aK
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ha
	aL = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aK
	dB = Fn10130(m, b+3040, b+3024)
	a = m.M
	if dB == 0 {
		goto c
	}
	aM = 4681413747326058496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = aN
	hb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aN
	Fn9900(m, b+5696, b+3008, b+2992)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[11]))
	dE = Fn10113(m, dD+7504, f)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = l
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = l
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = l
	hh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hm
	Fn3150(m, b+5680, b+2976, dF, b+2960, b+2944, b+2928, b+2912, b+2896)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if 1 < uint64(aO+-1) {
		goto aI
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto G
	}
	goto f
U:
	if g != 195 {
		goto a1
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	S = dr
a2:
	if S != 76 {
		goto c
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = aF
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gW
	aG = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aF
	dt = Fn10130(m, b+2560, b+2544)
	a = m.M
	if dt == 0 {
		goto c
	}
	aH = 4683474781872324608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = aI
	gX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aI
	Fn9900(m, b+5696, b+2528, b+2512)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	dw = Fn10113(m, dv+7504, f)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = k
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = k
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g8
	Fn3150(m, b+5680, b+2496, dx, b+2480, b+2464, b+2448, b+2432, b+2416)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if 1 < uint64(aJ+-1) {
		goto aK
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto H
	}
	goto g
V:
	if g != 195 {
		goto a3
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	R = do
a4:
	if R != 84 {
		goto c
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = aD
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gU
	aE = 4681758444221366272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aD
	dq = Fn10130(m, b+2224, b+2208)
	a = m.M
	if dq != 0 {
		goto s
	}
	goto c
W:
	if g != 195 {
		goto a5
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Q = dl
a6:
	if Q != 84 {
		goto c
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = aB
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gS
	aC = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aB
	dn = Fn10130(m, b+2192, b+2176)
	a = m.M
	if dn != 0 {
		goto s
	}
	goto c
S:
	if g != 195 {
		goto a7
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	O = c7
a8:
	P = O & 65535
	if P == 65 {
		goto aA
	}
	if P != 85 {
		goto c
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ax
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gq
	ay = 4681728207651602432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ax
	c9 = Fn10130(m, b+1744, b+1728)
	a = m.M
	if c9 == 0 {
		goto c
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gs
	Fn10157(m, b+5712, b+1712, 214592, 4605360)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gu
	Fn10157(m, b+5696, b+1696, 131160, 4605432)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gw
	dc = Fn10129(m, b+1680, 127800, 1)
	a = m.M
	if dc != 0 {
		goto I
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gy
	dd = Fn10129(m, b+1664, 6352, 1)
	a = m.M
	if dd != 0 {
		goto I
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gA
	de = Fn10129(m, b+1648, 6344, 1)
	a = m.M
	if de == 0 {
		goto aN
	}
I:
	az = 4684092157651320832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = aA
	gB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aA
	Fn9900(m, b+5632, b+1632, b+1616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[11]))
	dh = Fn10113(m, dg+7504, f)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = j
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = j
	gH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gM
	Fn3150(m, b+5616, b+1600, di, b+1584, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dk == 0 {
		goto aP
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gQ
	Fn10004(m, l0, b+1504, b+1488)
	a = m.M
	goto b
P:
	if g != 195 {
		goto a9
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	N = c4
ba:
	if N != 78 {
		goto c
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = av
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gn
	aw = 4681767240314388480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = av
	c6 = Fn10130(m, b+1440, b+1424)
	a = m.M
	if c6 != 0 {
		goto d
	}
	goto c
R:
	if g != 195 {
		goto bb
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	L = c0
bc:
	A = L & 65535
	switch A + -66 {
	case 0:
		goto bd
	case 1:
		goto aj
	default:
	}
	if A == 84 {
		goto aM
	}
	if A != 78 {
		goto c
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = ar
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gj
	as = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	c2 = Fn10130(m, b+560, b+544)
	a = m.M
	if c2 != 0 {
		goto d
	}
	goto c
Q:
	if g != 195 {
		goto be
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = cX
bf:
	K = J & 65535
	switch K + -82 {
	case 0:
		goto aQ
	case 1:
		goto bg
	default:
		goto ai
	}
Z:
	if g != 195 {
		goto bh
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cO
bi:
	if I != 84 {
		goto c
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = al
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f1
	am = 4681786481767874560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	cQ = Fn10130(m, b+400, b+384)
	a = m.M
	if cQ == 0 {
		goto c
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = an
	ao = 4683840094610653184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = ao
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	Fn9900(m, b+5664, b+368, b+352)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[11]))
	cT = Fn10113(m, cS+7504, f)
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = i
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gb
	Fn3150(m, b+5712, b+336, cU, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cW == 0 {
		goto aR
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gf
	Fn10004(m, l0, b+240, b+224)
	a = m.M
	goto b
O:
	if g != 195 {
		goto bj
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = cH
bk:
	if H != 73 {
		goto c
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = ag
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fJ
	ah = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	cJ = Fn10130(m, b+208, b+192)
	a = m.M
	if cJ == 0 {
		goto c
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fN
	Fn10157(m, b+5696, b+176, 593288, 4605216)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fR
	Fn9870(m, b+5728, b+160, b+144, b+128)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fT
	Fn10157(m, b+5712, b+112, 139696, 4605288)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fV
	cN = Fn10129(m, b+96, 102208, 10)
	a = m.M
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if cN == 0 {
		goto aS
	}
	if ak == 0 {
		goto aU
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fZ
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
bj:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cI
	goto bk
bh:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = cP
	goto bi
be:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = cY
	goto bf
bg:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = ap
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gh
	aq = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	cZ = Fn10130(m, b+496, b+480)
	a = m.M
	if cZ != 0 {
		goto d
	}
	goto c
bb:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	L = c1
	goto bc
bd:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = at
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gl
	au = 4681517101419069440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	c3 = Fn10130(m, b+592, b+576)
	a = m.M
	if c3 != 0 {
		goto d
	}
	goto c
a9:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	N = c5
	goto ba
a7:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	O = c8
	goto a8
a5:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Q = dm
	goto a6
a3:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	R = dp
	goto a4
a1:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	S = ds
	goto a2
aZ:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	T = dA
	goto a0
aX:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	U = dI
	goto aY
aV:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	V = dK
	goto aW
aT:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aL:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h6
	goto b
aJ:
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = it
	goto b
F:
	a7 = 4683467635046744064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = a8
	iN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a8
	Fn9900(m, b+5600, b+2720, b+2704)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = q
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = q
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = q
	iT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	iU = *(*int64)(unsafe.Add(a, uint32(l5)))
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iT
	iX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iY
	Fn3150(m, b+5632, b+2688, ee, b+2672, b+2656, b+2640, b+2624, b+2608)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto r
aG:
	if C == 0 {
		goto r
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iM
	ec = Fn10003(m, b+2736)
	a = m.M
	if ec == 0 {
		goto r
	}
	goto F
aH:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i4
	goto b
aD:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bm
	Fn10157(m, b+5536, b+1840, 269488, 6264888)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = jw
	Fn9870(m, b+5680, b+1824, b+1808, b+1792)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto h
aC:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jk
	Fn8778(m, b+4688, b+2096)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	if 1 < uint64(bh+-1) {
		goto bl
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto J
	}
	goto i
aE:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = t
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = t
	Fn9187(m, b+5632, b+1888, b+1872, b+1856)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aF
J:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bi
	Fn10157(m, b+5600, b+2064, 269488, 4605648)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bk
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jq
	Fn9870(m, b+5632, b+2048, b+2032, b+2016)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto u
bl:
	if bh == 0 {
		goto i
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jm
	ep = Fn10003(m, b+2080)
	a = m.M
	if ep == 0 {
		goto i
	}
	goto J
ax:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bB
	Fn10157(m, b+5536, b+3136, 269488, 6264960)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jY
	Fn9870(m, b+5680, b+3120, b+3104, b+3088)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto j
aw:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jM
	Fn8778(m, b+4624, b+3392)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	if 1 < uint64(bw+-1) {
		goto bm
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto K
	}
	goto k
ay:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = u
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = u
	Fn9187(m, b+5632, b+3184, b+3168, b+3152)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto az
K:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bx
	Fn10157(m, b+5600, b+3360, 269488, 4606080)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bz
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jS
	Fn9870(m, b+5632, b+3344, b+3328, b+3312)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto v
bm:
	if bw == 0 {
		goto k
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = jO
	eC = Fn10003(m, b+3376)
	a = m.M
	if eC == 0 {
		goto k
	}
	goto K
E:
	bG = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = bH
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bH
	Fn9900(m, b+4912, b+3712, b+3696)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ke
	goto as
at:
	if bF == 0 {
		goto l
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ka
	eK = Fn10003(m, b+3728)
	a = m.M
	if eK == 0 {
		goto l
	}
	goto E
ao:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = km
	goto b
an:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kL
	goto b
B:
	e2 = *(*int32)(unsafe.Add(a, _consts[11]))
	e3 = Fn10113(m, e2+7504, f)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = r
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = r
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = r
	k0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = k5
	Fn3150(m, b+4912, b+1280, e4, b+1264, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = k7
	goto p
ak:
	if bR == 0 {
		goto p
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kX
	e1 = Fn10003(m, b+1296)
	a = m.M
	if e1 == 0 {
		goto p
	}
	goto B
C:
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = bS
	bT = 4683291163430486016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = bT
	lb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bS
	Fn9900(m, b+5632, b+1168, b+1152)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if G == 0 {
		goto y
	}
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	ac = base.I32_trunc_sat_f64_u(m0)
	if G != 7 {
		goto bn
	}
	if ac == 0 {
		goto y
	}
bn:
	e8 = *(*int32)(unsafe.Add(a, _consts[11]))
	e9 = Fn10113(m, e8+7507, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(e9)
	ad = base.I32_wrap_i64(G)
	if ad == 81 {
		goto bo
	}
	if ad != 72 {
		goto bp
	}
	fa = *(*int32)(unsafe.Add(a, uint32(s+ac)+12))
	if fa == 0 {
		goto bq
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bU
	Fn10157(m, b+5504, b+992, 269488, 4607016)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = li
	Fn9870(m, b+5584, b+976, b+960, b+944)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
br:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = lo
	goto n
al:
	if F == 0 {
		goto e
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = la
	e6 = Fn10003(m, b+1184)
	a = m.M
	if e6 == 0 {
		goto e
	}
	goto C
bp:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lA
	Fn10157(m, b+5488, b+880, 269488, 6265032)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lG
	Fn9870(m, b+5600, b+864, b+848, b+832)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto n
bo:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lq
	Fn8778(m, b+4336, b+1136)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	if 1 < uint64(bW+-1) {
		goto bs
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto L
	}
	goto o
bq:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = w
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	Fn9187(m, b+5584, b+928, b+912, b+896)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto br
L:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bX
	Fn10157(m, b+5504, b+1104, 269488, 4607088)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ly
	Fn9870(m, b+5584, b+1088, b+1072, b+1056)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto x
bs:
	if bW == 0 {
		goto o
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ls
	fe = Fn10003(m, b+1120)
	a = m.M
	if fe == 0 {
		goto o
	}
	goto L
ah:
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lU
	goto b
w:
	l9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = mc
	Fn10157(m, b+5680, b+3616, 593288, 4606296)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = b3
	md = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	me = *(*int64)(unsafe.Add(a, uint32(l5)))
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = md
	Fn9870(m, b+5616, b+3600, b+3584, b+3568)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = mi
	Fn10157(m, b+5600, b+3552, 139696, 4606368)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mk
	fu = Fn10129(m, b+3536, 102208, 10)
	a = m.M
	if fu != 0 {
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fv == 0 {
		goto bt
	}
	b4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = b4
	b5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = b4
	ml = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = mm
	Fn10004(m, l0, b+3520, b+3504)
	a = m.M
	goto b
af:
	if b1 == 0 {
		goto m
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lZ
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = l8
	fq = Fn10003(m, b+3632)
	a = m.M
	if fq == 0 {
		goto m
	}
	goto w
bt:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ae:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mA
	goto b
ad:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mM
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eH, b, eI, eJ, d, f, eK, eL, eM, eN, eO, eP, eQ, a0, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, aq, a1, i, a2, ar, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, as, fc, a3, R, fd, fe, ff, a4 int32
	var S, a5, a6, at, fg, fh, y, a7, a8, fi, fj, fk, a9, ba, bb, bc int32
	var bd, fl, be, bf, fm, fn, fo, fp, fq, au, fr, bg, T, fs, ft, bh int32
	var U, bi, bj, av, fu, fv, z, bk, bl, fw, fx, fy, bm, bn, bo, bp int32
	var bq, fz, br, bs, fA, fB, fC, fD, fE, aw, fF, bt, V, fG, fH, bu int32
	var W, bv, bw, ax, fI, fJ, A, bx, by, fK, fL, fM, bz, bA, bB, bC int32
	var bD, fN, bE, bF, fO, fP, fQ, fR, fS, fT, fU, fV, bG, bH, ay, fW int32
	var fX, bI, az, e, bJ, fY, fZ, f0, aA, f1, f2, f3, bK, bL, f4, f5 int32
	var bM, aB, bN, bO, aC, X, f6, f7, f8, f9, r, bP, ga, Y, bQ, bR int32
	var aD, gb, gc, gd, ge, gf, gg, bS, aE, gh, aF, gi, bT, Z, gj, gk int32
	var gl, bU, aa, bV, bW, aG, gm, gn, B, bX, bY, gp, gq, gr, bZ, b0 int32
	var b1, b2, b3, gs, b4, b5, gt, gu, gv, gw, g, C, gx, gy, gz, ab int32
	var gA, gB, b6, gC, gD, gE, ac, gF, gG, b7, gH, gI, ad, ae, b8, gJ int32
	var gK, gL, gM, gN, gO, gP, b9, s, gQ, ca, gR, gS, gT, cb, t, gU int32
	var cc, gV, gW, af, ag, cd, gX, gY, gZ, aH, g0, ce, ah, g1, g2, g3 int32
	var cf, ai, cg, ch, aI, g4, g5, D, ci, cj, g6, g7, g8, ck, cl, cm int32
	var cn, co, g9, cp, cq, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, cr, aJ, aK, j, hu, hv, cs int32
	var hw, hx, ct, h, hy, hz, cu, hA, hB, hC int32
	var c, cv, hD, cw, hE, hF, hG, hH, hI, aj, hJ, hK, cx, cy, cz, cA int64
	var hL, aL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, ak, hW, hX, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, aM, h6, h7, h8, h9, ia, ib, cB, ic int64
	var cC, id, ie, ig, ih, cD, ii, ij, ik, il, aN, im, in, io, cE, cF int64
	var cG, ip, iq, ir, is, it, iu, k, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, cH, cI, iM, cJ, iN, iO, iP int64
	var cK, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int64
	var jl, jm, jn, jo, jp, jq, cL, cM, cN, jr, js, cO, aO, aP, cP, cQ int64
	var jt, ju, jv, jw, jx, jy, jz, jA, cR, cS, jB, jC, jD, jE, cT, jF int64
	var jG, jH, jI, cU, jJ, jK, cV, cW, jL, jM, jN, jO, cX, cY, jP, jQ int64
	var cZ, aQ, aR, c0, c1, jR, jS, jT, jU, jV, jW, jX, jY, c2, c3, jZ int64
	var j0, j1, j2, c4, c5, j3, j4, j5, j6, j7, j8, j9, ka, c6, c7, kb int64
	var kc, kd, ke, c8, c9, da, kf, kg, kh, ki, kj, kk, db, dc, kl, km int64
	var kn, ko, kp, dd, kq, kr, de, df, dg, ks, kt, dh, ku, di, dj, kv int64
	var kw, dk, dl, l, kx, ky, kz, kA, n, dm, dn, kB, kC, kD, kE, kF int64
	var kG, kH, kI, kJ, o, do, dp, kK, kL, kM, kN, dq, dr, kO, kP, kQ int64
	var kR, ds, dt, kS, du, kT, kU, kV, kW, kX, kY, kZ, aS, k0, dv, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, lD, lE, dw, dx, dy, dz, lF, dA, lG, lH, lI int64
	var aT, al, dB, dC, dD, dE, lJ, lK, lL, lM, dF, lN, lO, lP, lQ, lR int64
	var lS, lT, lU, lV, lW, lX, lY, lZ, dG, l4, l5, l6, l7, l8, dH, l9 int64
	var ma, mb, mc, md, dI, me, mf, mg, mh, dJ, mi, mj, mk, ml, mm, dK int64
	var dL, dM, dN, mn, mo, dO, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int64
	var mz, mA, mB, mC, mD, mE, dP, mF, mG, mH, mI, mJ, dQ, mK, mL, mM int64
	var mN, mO, dR, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1 int64
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh int64
	var ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, dS, dT, am, nu int64
	var nv, nw, nx, ny, dU, nz, dV, nA, nB, nC, nD, nE, nF, nG, aU, nH int64
	var nI, nJ, nK, nL, dW, dX, dY, nM, nN, dZ, nO, d0, d1, nP, nQ, nR int64
	var nS, nT, nU, d2, d3, d4, nV, nW, nX, nY, d5, d6, an, d7, nZ, n0 int64
	var n1, n2, n3, d8, d9, ea, ao, n4, n5, n6, n7, eb, n8, n9, oa, ob int64
	var oc, od, oe, of, ec, og, oh, oi, ed, ee, oj, ok, ol, om, on, oo int64
	var ef int64
	var u, op, oq, E, eg, or, os, eh, ei, ap, ej, ek, el, ot, ou, em float64
	var F, ov, G, ow, ox, p, H, oy, oz, en, aV, eo, ep, eq, oA, I float64
	var v, J, oB, oC, er, aW, es, oD, K, w, L, oE, oF, et, aX, eu float64
	var ev, ew, oG, oH, ex, ey, oI, oJ, oK, N, x, O, oL, oM, ez, aY float64
	var eA, eB, oN, oO, oP, oQ, oR, oS, oT, P, oU, oV, q, Q, oW, oX float64
	var eC, aZ, eD, oY, oZ, o0, eE, eF, o1, o2, o3, o4, eG, o5, o6 float64
	eH = m.G0
	b = eH - 5840
	m.G0 = b
	if 33030144 <= uint32(b+3776) {
		goto w
	}
	eI = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(eI-(b+3776)) < 131073 {
		goto w
	}
	Fn8678(m, b+3776)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
w:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[246]))))
	op = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = op
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cv
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hD
	Fn10157(m, b+5824, b+2776, 244040, 5432784)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	oq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = oq
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cw
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hI
	Fn9870(m, b+5824, b+2760, b+2744, b+2728)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = 4696665622870753280
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aj
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = hK
	eM = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto g
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto af
	}
	cz = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(cz) {
		goto ag
	}
	cA = cz
ah:
	aL = cA
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hR
	Fn9927(m, b+3760, 2, eM+8610, b+2712, 0, b+2696, b+2680, 1, b+3368)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hT
	Fn9115(m, b+3744, b+2664)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hV
	Fn10116(m, b+2648)
	a = m.M
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ak
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hX
	eP = Fn9956(m, b+2632, b+2616, 0)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP != 0 {
		goto ai
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
aj:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hZ
	Fn9957(m, b+3728, b+2600)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = h1
	eS = Fn9958(m, b+2584)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS == 0 {
		goto ak
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = h3
	Fn9477(m, b+5824, b+2568)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = h5
ak:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aM
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = eg
	if aM == 0 {
		goto y
	}
	if aM != 7 {
		goto al
	}
	if base.I32_trunc_sat_f64_u(eg) == 0 {
		goto y
	}
al:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h7
	Fn10157(m, b+3664, b+2552, 130592, 5432856)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ib
	Fn10157(m, b+3648, b+2536, 3152, 5432928)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = u
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[246]))))
	or = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = or
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cB
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ic
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	os = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	Fn10157(m, b+3600, b+2520, 710072, 5433072)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ih
	Fn6084(m, b+5824, b+2504, b+2488)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	if 1 < uint64(cD+-1) {
		goto am
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	ei = float64(0)
	if base.F64_gt(eh, ei)|base.F64_lt(eh, ei) == 1 {
		goto z
	}
b:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = am
	nu = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	hd = Fn9956(m, b+456, b+440, 0)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd == 0 {
		goto aj
	}
ai:
	nw = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if nw != 0 {
		goto an
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.I32_trunc_sat_f64_u(oY) == 0 {
		goto ao
	}
an:
	Fn10117(m)
	a = m.M
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ny
	Fn9116(m, b+5824, b+424)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = u
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[246]))))
	oZ = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dU
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nz
	Fn10157(m, b+5824, b+408, 710216, 5433216)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = o0
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dV
	nA = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nE
	Fn9870(m, b+3424, b+392, b+376, b+360)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nG
	Fn10157(m, b+5824, b+344, 710232, 5433288)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aU
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = nH
	if 1 < uint64(aU+-1) {
		goto ap
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = u
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	o2 = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d4
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nV
	Fn10157(m, b+5824, b+216, 487464, 5433720)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = nW
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = o3
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nY
	Fn10157(m, b+5824, b+200, 268376, 5438328)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d6
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d5
	Fn6105(m, b+5824, l1, b+184, b+168)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d7
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = nZ
	if d7&4294967167 != 67 {
		goto aq
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = n1
ar:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d9
	ea = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ea
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ao
	cr = b + 5824
	aJ = 3
	Fn10143(m, cr, aJ, b+2840)
	a = m.M
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = n5
	aK = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, cr, aJ)
	a = m.M
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = n7
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	j = d + base.I32_trunc_sat_f64_u(o4)
	hu = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(hu)
	hv = 1799
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(hv)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ao
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aJ)
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	if cs != 0 {
		goto as
	}
	hw = Fn10115(m, 710744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2824)) = base.F64_convert_i32_u(hw)
	eb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eb
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oa
	Fn9394(m, b+5824, b+136, 2469912, b+120)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
at:
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oc
	Fn10112(m, aK, 0, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aK))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 72
	eG = base.F64_convert_i32_u(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = eG
	ct = 4
	Fn9120(m, b+5824, ct)
	a = m.M
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = oe
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	h = d + base.I32_trunc_sat_f64_u(o5)
	hy = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(hy)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694348195956785152
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = o6
	of = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(of)
	hz = 1864
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(hz)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = eG
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	if cu != 0 {
		goto au
	}
	hA = Fn10115(m, 710784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2808)) = base.F64_convert_i32_u(hA)
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	og = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oi
	Fn9394(m, b+5824, b+88, 2469984, b+72)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
av:
	ed = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ed
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ee
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = om
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	on = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oo
	Fn9876(m, b+5824, b+56, b+40, b+24, b+8)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	*(*int64)(unsafe.Add(a, uint32(l0))) = ef
aw:
	m.G0 = b + 5840
	return
a:
	return
g:
	aL = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto x
af:
	if base.F64_ge(E, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto g
	}
ax:
	hL = Fn9997(m, E)
	a = m.M
	aL = hL
	goto x
ag:
	cA = 9221120237041090560
	goto ah
d:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(cN+-1) {
		goto ay
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	eq = float64(0)
	if base.F64_gt(ep, eq)|base.F64_lt(ep, eq) == 1 {
		goto C
	}
D:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jQ
	fD = Fn10129(m, b+1880, 568, 5)
	a = m.M
	if fD == 0 {
		goto az
	}
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3720)))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if fE != 1 {
		goto aA
	}
	aw = base.I32_wrap_i64(cZ)
	if aw == 72 {
		goto aB
	}
	if aw == 81 {
		goto aC
	}
	if aw != 0 {
		goto aD
	}
	Fn10017(m, 42, 96824)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3640)))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+3624))
	if fb != 1 {
		goto aE
	}
	as = base.I32_wrap_i64(cK)
	if as == 72 {
		goto aF
	}
	if as == 81 {
		goto aG
	}
	if as != 0 {
		goto aH
	}
	Fn10017(m, 42, 96824)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cI
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iM
	if base.I32_wrap_i64(cI) != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3320)) = base.F64_convert_i32_u(a2)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cJ
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = iN
	Fn9424(m, b+3536, b+2296, i)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
aI:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = iP
	goto e
h:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = cH
	goto f
y:
	Fn10017(m, 42, 96968)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.B2i32(cC == 0) == 0 {
		goto aJ
	}
	ap = float64(1)
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = ap
	ej = float64(0)
	if base.F64_gt(ap, ej)|base.F64_lt(ap, ej) != 0 {
		goto aL
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = il
	e0 = Fn10129(m, b+2456, 560, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_s(e0)
aL:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aN
	im = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = im
	if 1 < uint64(aN+-1) {
		goto aM
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	el = float64(0)
	if base.F64_gt(ek, el)|base.F64_lt(ek, el) == 1 {
		goto E
	}
	goto d
am:
	if cD == 0 {
		goto b
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ij
	eZ = Fn10003(m, b+2472)
	a = m.M
	if eZ == 0 {
		goto b
	}
	goto z
aJ:
	ap = base.F64_convert_i32_u(base.B2i32(cC == 7) & base.B2i32(base.I32_trunc_sat_f64_u(os) == 0))
	goto aK
E:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = u
	ot = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	*(*float64)(unsafe.Add(a, uint32(b)+3336)) = ot
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[253]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cE
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ip
	Fn8774(m, b+5824, b+2424, b+2408)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ou = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	if base.F64_eq(ou, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 37
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = it
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = u
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[253]))))
	em = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[252])))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = base.I64_extend_i32_u(aq)
	if aq != 72 {
		goto aN
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if iu != 1 {
		goto i
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto F
	}
	i = base.I32_trunc_sat_f64_u(F)
aO:
	if 2147483646 < uint32(i) {
		goto G
	}
	if base.F64_ne(F, base.F64_convert_i32_u(i)) != 0 {
		goto G
	}
	a2 = base.I32_trunc_sat_f64_u(em)
	ar = d + a2
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(e3) <= uint32(i) {
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(e4) <= uint32(i) {
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+e5+i<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = k
	goto f
aM:
	if aN == 0 {
		goto d
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = io
	e1 = Fn10003(m, b+2440)
	a = m.M
	if e1 == 0 {
		goto d
	}
	goto E
i:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iJ
	Fn9878(m, b+5824, b+2360, b+2344)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = iL
	goto e
aN:
	if aq&127 != 67 {
		goto i
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if iz != 1 {
		goto i
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iD
	Fn9060(m, b+5824, b+2392, b+2376)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = iF
	goto e
F:
	if base.F64_gt(F, float64(0)) != 0 {
		goto aQ
	}
	a1 = 0
aR:
	i = a1
	goto aO
aQ:
	a1 = -1
	goto aR
G:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iy
	Fn9878(m, b+3552, b+2328, b+2312)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto e
aP:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
aE:
	if cK == 0 {
		goto aS
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jq
	Fn9292(m, b+5824, b+2280, b+2264, b+2248)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cL
	goto b
j:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = jk
	goto b
aH:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ji
	Fn9292(m, b+3520, b+2136, b+2120, b+2104)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto j
aG:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if i2 != 1 {
		goto aT
	}
	ow = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	p = ow
aU:
	H = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto H
	}
	S = base.I32_trunc_sat_f64_u(H)
aV:
	if base.F64_ne(H, base.F64_convert_i32_u(S)) != 0 {
		goto I
	}
	oy = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	a5 = d + base.I32_trunc_sat_f64_u(oy)
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != -1 {
		bd = a6
		goto aW
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i8
	at = b + 2216
	fg = 0
	fh = m.G0
	y = fh - 16
	m.G0 = y
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	oz = *(*float64)(unsafe.Add(a, uint32(at)))
	a8 = a7 + base.I32_trunc_sat_f64_u(oz)
	fi = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(fi-fj+a7)))
	if fk&2147483647 == 2147483646 {
		bc = fg
		goto aX
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(y))) = ja
	a9 = Fn9061(m, y)
	a = m.M
	ba = 0
	if ba < a9 {
		goto aY
	}
	bb = ba
aZ:
	bc = bb
aX:
	m.G0 = y + 16
	bd = bc
aW:
	if uint32(bd) <= uint32(S) {
		goto I
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
a1:
	*(*uint8)(unsafe.Add(a, uint32(d+fl+S)+4)) = uint8(bf)
I:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = jc
	goto j
aF:
	ov = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	G = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto J
	}
	R = base.I32_trunc_sat_f64_u(G)
a2:
	if 2147483646 < uint32(R) {
		goto K
	}
	if base.F64_ne(G, base.F64_convert_i32_u(R)) != 0 {
		goto K
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iR
	Fn10112(m, base.I32_trunc_sat_f64_u(ov), R, b+2152)
	a = m.M
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iT
a3:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = i1
	goto j
J:
	if base.F64_gt(G, float64(0)) != 0 {
		goto a4
	}
	a3 = 0
a5:
	R = a3
	goto a2
a4:
	a3 = -1
	goto a5
K:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iZ
	Fn9292(m, b+3504, b+2200, b+2184, b+2168)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto a3
aT:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if fe != 1 {
		goto a6
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = i4
a7:
	ox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	p = ox
	goto aU
a6:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = i6
	Fn9062(m, b+5824, b+2232)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto a7
H:
	if base.F64_gt(H, float64(0)) != 0 {
		goto a8
	}
	a4 = 0
a9:
	S = a4
	goto aV
a8:
	a4 = -1
	goto a9
aY:
	bb = a9
	goto aZ
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		be = 0
		goto ba
	}
	en = float64(4.294967296e+09)
	aV = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), en)), p)
	if base.F64_lt(aV, float64(0)) != 0 {
		goto bb
	}
	eo = aV
bc:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eo))
ba:
	bf = be
	goto a1
bb:
	eo = base.F64_add(aV, en)
	goto bc
aS:
	Fn10017(m, 42, 96824)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3720)))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if fq != 1 {
		goto bd
	}
	au = base.I32_wrap_i64(cO)
	if au == 72 {
		goto be
	}
	if au == 81 {
		goto bf
	}
	if au != 0 {
		goto bg
	}
	Fn10017(m, 42, 96824)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if cN == 0 {
		goto D
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = js
	fp = Fn10003(m, b+2088)
	a = m.M
	if fp == 0 {
		goto D
	}
	goto C
bd:
	if cO == 0 {
		goto bh
	}
	cV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cV
	cW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cW
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cW
	Fn9292(m, b+5824, b+2072, b+2056, b+2040)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cX
	goto b
k:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jK
	goto b
bg:
	cT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cT
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = jI
	cU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cT
	Fn9292(m, b+3616, b+1928, b+1912, b+1896)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto k
bf:
	cR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cR
	cS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = cR
	Fn9062(m, b+3272, b+2024)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3272))
	J = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(J, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto L
	}
	U = base.I32_trunc_sat_f64_u(J)
bi:
	if base.F64_ne(J, base.F64_convert_i32_u(U)) != 0 {
		goto M
	}
	oB = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	bi = d + base.I32_trunc_sat_f64_u(oB)
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != -1 {
		bq = bj
		goto bj
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = jC
	av = b + 2008
	fu = 0
	fv = m.G0
	z = fv - 16
	m.G0 = z
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	oC = *(*float64)(unsafe.Add(a, uint32(av)))
	bl = bk + base.I32_trunc_sat_f64_u(oC)
	fw = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(fw-fx+bk)))
	if fy&2147483647 == 2147483646 {
		bp = fu
		goto bk
	}
	jD = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(z))) = jE
	bm = Fn9061(m, z)
	a = m.M
	bn = 0
	if bn < bm {
		goto bl
	}
	bo = bn
bm:
	bp = bo
bk:
	m.G0 = z + 16
	bq = bp
bj:
	if uint32(bq) <= uint32(U) {
		goto M
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bo:
	*(*uint8)(unsafe.Add(a, uint32(d+fz+U)+4)) = uint8(bs)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = 4607182418800017408
	goto k
be:
	oA = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	I = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto N
	}
	T = base.I32_trunc_sat_f64_u(I)
bp:
	if 2147483646 < uint32(T) {
		goto O
	}
	if base.F64_ne(I, base.F64_convert_i32_u(T)) != 0 {
		goto O
	}
	aO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aO
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aO
	Fn10112(m, base.I32_trunc_sat_f64_u(oA), T, b+1944)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aP
bq:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jA
	goto k
N:
	if base.F64_gt(I, float64(0)) != 0 {
		goto br
	}
	bg = 0
bs:
	T = bg
	goto bp
br:
	bg = -1
	goto bs
O:
	cP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cP
	cQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cQ
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cQ
	Fn9292(m, b+5824, b+1992, b+1976, b+1960)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jy
	goto bq
L:
	if base.F64_gt(J, float64(0)) != 0 {
		goto bt
	}
	bh = 0
bu:
	U = bh
	goto bi
bt:
	bh = -1
	goto bu
bl:
	bo = bm
	goto bm
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		br = 0
		goto bv
	}
	er = float64(4.294967296e+09)
	aW = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), er)), v)
	if base.F64_lt(aW, float64(0)) != 0 {
		goto bw
	}
	es = aW
bx:
	br = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(es))
bv:
	bs = br
	goto bo
bw:
	es = base.F64_add(aW, er)
	goto bx
bh:
	Fn10017(m, 42, 96824)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3720)))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if gZ != 1 {
		goto by
	}
	aH = base.I32_wrap_i64(dR)
	if aH == 72 {
		goto bz
	}
	if aH == 81 {
		goto bA
	}
	if aH != 0 {
		goto bB
	}
	Fn10017(m, 42, 96824)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn10017(m, 42, 96824)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	da = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if 1 < uint64(da+-1) {
		goto bD
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	ew = float64(0)
	if base.F64_gt(ev, ew)|base.F64_lt(ev, ew) == 1 {
		goto Q
	}
	goto b
aA:
	if cZ == 0 {
		goto bC
	}
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c6
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c7
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c7
	Fn9292(m, b+5824, b+1864, b+1848, b+1832)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c8
	goto b
l:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ka
	goto b
aD:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c4
	c5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c5
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c5
	Fn9292(m, b+5824, b+1720, b+1704, b+1688)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = j8
	goto l
aC:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c2
	c3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = c2
	Fn9062(m, b+3272, b+1816)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3272))
	L = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto R
	}
	W = base.I32_trunc_sat_f64_u(L)
bE:
	if base.F64_ne(L, base.F64_convert_i32_u(W)) != 0 {
		goto S
	}
	oE = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	bv = d + base.I32_trunc_sat_f64_u(oE)
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw != -1 {
		bD = bw
		goto bF
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = j0
	ax = b + 1800
	fI = 0
	fJ = m.G0
	A = fJ - 16
	m.G0 = A
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	oF = *(*float64)(unsafe.Add(a, uint32(ax)))
	by = bx + base.I32_trunc_sat_f64_u(oF)
	fK = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(by)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(fK-fL+bx)))
	if fM&2147483647 == 2147483646 {
		bC = fI
		goto bG
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(A))) = j2
	bz = Fn9061(m, A)
	a = m.M
	bA = 0
	if bA < bz {
		goto bH
	}
	bB = bA
bI:
	bC = bB
bG:
	m.G0 = A + 16
	bD = bC
bF:
	if uint32(bD) <= uint32(W) {
		goto S
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto bJ
	}
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
bK:
	*(*uint8)(unsafe.Add(a, uint32(d+fN+W)+4)) = uint8(bF)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = 0
	goto l
aB:
	oD = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	K = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto T
	}
	V = base.I32_trunc_sat_f64_u(K)
bL:
	if 2147483646 < uint32(V) {
		goto U
	}
	if base.F64_ne(K, base.F64_convert_i32_u(V)) != 0 {
		goto U
	}
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aQ
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aQ
	Fn10112(m, base.I32_trunc_sat_f64_u(oD), V, b+1736)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aR
bM:
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = jY
	goto l
T:
	if base.F64_gt(K, float64(0)) != 0 {
		goto bN
	}
	bt = 0
bO:
	V = bt
	goto bL
bN:
	bt = -1
	goto bO
U:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c0
	c1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c1
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c1
	Fn9292(m, b+5824, b+1784, b+1768, b+1752)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = jW
	goto bM
R:
	if base.F64_gt(L, float64(0)) != 0 {
		goto bP
	}
	bu = 0
bQ:
	W = bu
	goto bE
bP:
	bu = -1
	goto bQ
bH:
	bB = bz
	goto bI
bJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		bE = 0
		goto bR
	}
	et = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), et)), w)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto bS
	}
	eu = aX
bT:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eu))
bR:
	bF = bE
	goto bK
bS:
	eu = base.F64_add(aX, et)
	goto bT
Q:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ki
	Fn5659(m, b+3632, l1, b+1656)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kk
	Fn10157(m, b+5824, b+1640, 220952, 5433144)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = db
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = km
	Fn9881(m, b+3488, b+1624, b+1608)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ko
	fU = Fn10129(m, b+1592, 673872, 12)
	a = m.M
	if fU == 0 {
		goto P
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if kp&4294967167 != 67 {
		goto P
	}
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dd
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = kr
	de = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dd
	Fn9888(m, b+3472, b+1576, b+1560)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	bG = 0
	bH = Fn10106(m, bG, 2)
	a = m.M
	ay = d + bH
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	df = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(bH)
	dg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dg
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 72
	Fn9877(m, b+5824, b+1544, b+1528)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dh
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ku
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = di
	dj = dh & 4294967295
	if dj == 72 {
		goto bU
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kw
	Fn9115(m, b+5824, b+1512)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dk
	Fn10116(m, b+1496)
	a = m.M
bU:
	oG = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	bI = base.I32_trunc_sat_f64_u(oG)
	az = d + bI
	e = 0
c:
	if dj != 72 {
		goto bV
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if bJ <= e {
		goto m
	}
	if uint32(bJ) <= uint32(e) {
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(fY) <= uint32(e) {
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+fZ+e<<3)))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = l
o:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dz
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lF
	if base.I32_wrap_i64(dz) != 0 {
		goto bX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3128)) = base.F64_convert_i32_u(bI)
	dA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dA
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = lG
	Fn9424(m, b+5824, b+1112, e)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lI
bX:
	g = e + 1
	C = b + 3552
p:
	aT = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aT
	al = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = al
	eB = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	gx = Fn10129(m, b+1096, 127608, 1)
	a = m.M
	if gx == 0 {
		goto bY
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if gy == 0 {
		goto bZ
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = dC
	dD = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dD
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dE
	Fn9303(m, b+5824, b+1080, b+1064, -378767545)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lK
	Fn9120(m, b+5824, 2)
	a = m.M
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = lM
	oN = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	ab = d + base.I32_trunc_sat_f64_u(oN)
	gA = 195
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(gA)
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = 4694035865935020032
	gB = 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(gB)
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	if b6 != 0 {
		goto b0
	}
	gC = Fn10115(m, 710104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = base.F64_convert_i32_u(gC)
	dF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dF
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = lP
	Fn9394(m, b+5824, b+1048, 2469480, b+1032)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
b1:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = lV
	Fn9870(m, b+5824, b+1016, b+1000, b+984)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lX
	e = g
	goto c
bD:
	if da == 0 {
		goto b
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = kg
	fQ = Fn10003(m, b+1672)
	a = m.M
	if fQ == 0 {
		goto b
	}
	goto Q
n:
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = dy
	goto o
m:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if kD != 0 {
		goto b2
	}
	oI = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.I32_trunc_sat_f64_u(oI) == 0 {
		goto b3
	}
b2:
	Fn10117(m)
	a = m.M
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kF
	Fn9116(m, b+5824, b+1448)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
b3:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = kJ
	bM = 2
	aB = Fn10106(m, 0, bM)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[255]))))
	aC = bN * 12
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[257])))
	if uint32(f6) <= uint32(X) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256]))) = X + bO
	f7 = *(*int32)(unsafe.Add(a, _consts[258]))
	f8 = 72
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(X)>>4)))) = uint8(f8)
	r = X
b5:
	bP = 0
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = ga + r
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+3480))
	if bQ != 72 {
		goto b6
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	bR = base.I32_trunc_sat_f64_u(oJ)
	aD = d + bR
	gb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if gb == 0 {
		goto q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if gc == 0 {
		goto q
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+gd)))
	if o == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(o) {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = o
r:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dt
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = kS
	if base.I32_wrap_i64(dt) != 0 {
		goto b8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2968)) = base.F64_convert_i32_u(bR)
	du = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = du
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kT
	Fn9424(m, b+3568, b+1368, 0)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
b8:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kV
V:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kX
	bS = 0
	Fn10112(m, r, bS, b+1352)
	a = m.M
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = kZ
	aE = 1
	Fn10112(m, r, aE, b+1336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = base.F64_convert_i32_u(r)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aS
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = k0
	Fn10112(m, aB, bS, b+1320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aB))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(aB)
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3640)))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+3624))
	if gh != aE {
		goto b9
	}
	aF = base.I32_wrap_i64(dv)
	if aF == 72 {
		goto ca
	}
	if aF == 81 {
		goto cb
	}
	if aF != 0 {
		goto cc
	}
	Fn10017(m, 42, 96824)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ky
	Fn9207(m, b+5824, b+1480)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = kA
	oH = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	aA = d + base.I32_trunc_sat_f64_u(oH)
	f1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(f1) < 3 {
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(f2) <= 2 {
		goto s
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+f3)+16))
	if n == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(n) {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = n
t:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	if 1 < uint64(dn+-1) {
		goto ce
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+3112))
	ey = float64(0)
	if base.F64_gt(ex, ey)|base.F64_lt(ex, ey) != 1 {
		g = e
		C = b + 3504
		goto p
	}
	goto m
bW:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto o
s:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dm
	goto t
cd:
	if n&4398046511104 != 0 {
		bK = b + 3112
		*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3112)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto t
ce:
	bL = b + 3504
	if dn == 0 {
		g = e
		C = bL
		goto p
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kC
	f4 = Fn10003(m, b+1464)
	a = m.M
	if f4 == 0 {
		g = e
		C = bL
		goto p
	}
	goto m
b4:
	f9 = Fn10019(m, bO, 72)
	a = m.M
	r = f9
	goto b5
q:
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = ds
	goto r
b6:
	if bQ&-129 != 67 {
		goto cf
	}
	do = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = do
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dp
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dp
	Fn9060(m, b+5824, b+1400, b+1384)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kN
	goto V
b7:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto r
cf:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dq
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = dr
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dr
	Fn9878(m, b+5824, b+1432, b+1416)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = kR
	goto V
b9:
	if dv == 0 {
		goto cg
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lE
	Fn9292(m, b+5824, b+1304, b+1288, b+1272)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dw
	goto b
u:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ly
	goto b
cc:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lu
	Fn9292(m, b+5824, b+1160, b+1144, b+1128)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lw
	goto u
cb:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+3576))
	if gk != 1 {
		goto ch
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = lg
ci:
	x = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	O = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto W
	}
	aa = base.I32_trunc_sat_f64_u(O)
cj:
	if base.F64_ne(O, base.F64_convert_i32_u(aa)) != 0 {
		goto X
	}
	oL = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	bV = d + base.I32_trunc_sat_f64_u(oL)
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW != -1 {
		b3 = bW
		goto ck
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lk
	aG = b + 1240
	gm = 0
	gn = m.G0
	B = gn - 16
	m.G0 = B
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	oM = *(*float64)(unsafe.Add(a, uint32(aG)))
	bY = bX + base.I32_trunc_sat_f64_u(oM)
	gp = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(gp-gq+bX)))
	if gr&2147483647 == 2147483646 {
		b2 = gm
		goto cl
	}
	ll = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(B))) = lm
	bZ = Fn9061(m, B)
	a = m.M
	b0 = 0
	if b0 < bZ {
		goto cm
	}
	b1 = b0
cn:
	b2 = b1
cl:
	m.G0 = B + 16
	b3 = b2
ck:
	if uint32(b3) <= uint32(aa) {
		goto X
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto co
	}
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
cp:
	*(*uint8)(unsafe.Add(a, uint32(d+gs+aa)+4)) = uint8(b5)
X:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lo
	goto u
ca:
	oK = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	N = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	Z = base.I32_trunc_sat_f64_u(N)
cq:
	if 2147483646 < uint32(Z) {
		goto Z
	}
	if base.F64_ne(N, base.F64_convert_i32_u(Z)) != 0 {
		goto Z
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k2
	Fn10112(m, base.I32_trunc_sat_f64_u(oK), Z, b+1176)
	a = m.M
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = k4
cr:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = le
	goto u
Y:
	if base.F64_gt(N, float64(0)) != 0 {
		goto cs
	}
	bT = 0
ct:
	Z = bT
	goto cq
cs:
	bT = -1
	goto ct
Z:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = la
	Fn9292(m, b+5824, b+1224, b+1208, b+1192)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = lc
	goto cr
ch:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = li
	Fn9062(m, b+5824, b+1256)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto ci
W:
	if base.F64_gt(O, float64(0)) != 0 {
		goto cu
	}
	bU = 0
cv:
	aa = bU
	goto cj
cu:
	bU = -1
	goto cv
cm:
	b1 = bZ
	goto cn
co:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		b4 = 0
		goto cw
	}
	ez = float64(4.294967296e+09)
	aY = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), ez)), x)
	if base.F64_lt(aY, float64(0)) != 0 {
		goto cx
	}
	eA = aY
cy:
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eA))
cw:
	b5 = b4
	goto cp
cx:
	eA = base.F64_add(aY, ez)
	goto cy
cg:
	Fn10017(m, 42, 96824)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	dI = al & 4294967295
	if dI != 72 {
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	gK = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(eB))))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(gK)
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = 0
	dJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = dJ
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if mi != dJ {
		goto cB
	}
	oP = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	if base.F64_gt(oP, float64(0)) == 0 {
		e = g
		goto c
	}
cC:
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if gO == 0 {
		goto cD
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = dL
	dM = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dM
	dN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dN
	Fn9303(m, b+5824, b+840, b+824, -378767545)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mo
	b9 = 2
	Fn9120(m, b+3440, b9)
	a = m.M
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	s = d + base.I32_trunc_sat_f64_u(oQ)
	gQ = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(gQ)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(dI)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = eB
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4645181540655955968
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	if ca != 0 {
		goto cE
	}
	gR = Fn10115(m, 710152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3016)) = base.F64_convert_i32_u(gR)
	dO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dO
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = mr
	Fn9394(m, b+5824, b+808, 2469624, b+792)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
cF:
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mx
	Fn9870(m, b+5824, b+776, b+760, b+744)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mz
	e = g
	goto c
bZ:
	Fn9120(m, b+5824, 2)
	a = m.M
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = lZ
	oO = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	ac = d + base.I32_trunc_sat_f64_u(oO)
	gF = 195
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(gF)
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = 4694035865935020032
	gG = 1
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(gG)
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	if b7 != 0 {
		goto cG
	}
	gH = Fn10115(m, 710128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = base.F64_convert_i32_u(gH)
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dG
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l6
	Fn9394(m, b+5824, b+968, 2469552, b+952)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
cH:
	ad = Fn10049(m, a0, 72)
	a = m.M
	ae = d + ad
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ad + 16
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l8
	Fn10109(m, ad, b8, b+936)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3048)) = base.F64_convert_i32_u(ad)
	dH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dH
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mb
	Fn9301(m, b+5824, b+920, b+904)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = md
	e = g
	goto c
b0:
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(b6)
	goto b1
cG:
	*(*uint16)(unsafe.Add(a, uint32(ac)+6)) = uint16(b7)
	goto cH
cz:
	me = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mf
	Fn9872(m, b+5824, b+888)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = mh
	goto cA
cB:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mm
	gM = Fn10149(m, b+872, b+856)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM != 1 {
		e = g
		goto c
	}
	goto cC
cD:
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = mB
	cb = 2
	Fn9120(m, b+5824, cb)
	a = m.M
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = mD
	oR = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	t = d + base.I32_trunc_sat_f64_u(oR)
	gU = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(gU)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4645181540655955968
	oS = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = oS
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(mE)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	if cc != 0 {
		goto cI
	}
	gV = Fn10115(m, 710184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3000)) = base.F64_convert_i32_u(gV)
	dP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dP
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mH
	Fn9394(m, b+5824, b+728, 2469696, b+712)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
cJ:
	af = Fn10049(m, a0, 72)
	a = m.M
	ag = d + af
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af + 16
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mJ
	Fn10109(m, af, cd, b+696)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2984)) = base.F64_convert_i32_u(af)
	dQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mM
	Fn9301(m, b+5824, b+680, b+664)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = mO
	e = g
	goto c
cE:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ca)
	goto cF
cI:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(cc)
	goto cJ
by:
	if dR == 0 {
		goto cK
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nt
	Fn9292(m, b+5824, b+648, b+632, b+616)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dS
	goto b
v:
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = nn
	goto b
bB:
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = nj
	Fn9292(m, b+5824, b+504, b+488, b+472)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = nl
	goto v
bA:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if m3 != 1 {
		goto cL
	}
	oU = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	q = oU
cM:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	ai = base.I32_trunc_sat_f64_u(Q)
cN:
	if base.F64_ne(Q, base.F64_convert_i32_u(ai)) != 0 {
		goto ab
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	cg = d + base.I32_trunc_sat_f64_u(oW)
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch != -1 {
		co = ch
		goto cO
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = m9
	aI = b + 584
	g4 = 0
	g5 = m.G0
	D = g5 - 16
	m.G0 = D
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	oX = *(*float64)(unsafe.Add(a, uint32(aI)))
	cj = ci + base.I32_trunc_sat_f64_u(oX)
	g6 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(g6-g7+ci)))
	if g8&2147483647 == 2147483646 {
		cn = g4
		goto cP
	}
	na = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(D))) = nb
	ck = Fn9061(m, D)
	a = m.M
	cl = 0
	if cl < ck {
		goto cQ
	}
	cm = cl
cR:
	cn = cm
cP:
	m.G0 = D + 16
	co = cn
cO:
	if uint32(co) <= uint32(ai) {
		goto ab
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto cS
	}
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
cT:
	*(*uint8)(unsafe.Add(a, uint32(d+g9+ai)+4)) = uint8(cq)
ab:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = nd
	goto v
bz:
	oT = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	P = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	ah = base.I32_trunc_sat_f64_u(P)
cU:
	if 2147483646 < uint32(ah) {
		goto ad
	}
	if base.F64_ne(P, base.F64_convert_i32_u(ah)) != 0 {
		goto ad
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mQ
	Fn10112(m, base.I32_trunc_sat_f64_u(oT), ah, b+520)
	a = m.M
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = mS
cV:
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = m2
	goto v
ac:
	if base.F64_gt(P, float64(0)) != 0 {
		goto cW
	}
	ce = 0
cX:
	ah = ce
	goto cU
cW:
	ce = -1
	goto cX
ad:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mY
	Fn9292(m, b+5824, b+568, b+552, b+536)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = m0
	goto cV
cL:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+3496))
	if g2 != 1 {
		goto cY
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = m5
cZ:
	oV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	q = oV
	goto cM
cY:
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = m7
	Fn9062(m, b+5824, b+600)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto cZ
aa:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto c0
	}
	cf = 0
c1:
	ai = cf
	goto cN
c0:
	cf = -1
	goto c1
cQ:
	cm = ck
	goto cR
cS:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		cp = 0
		goto c2
	}
	eC = float64(4.294967296e+09)
	aZ = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), eC)), q)
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto c3
	}
	eD = aZ
c4:
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eD))
c2:
	cq = cp
	goto cT
c3:
	eD = base.F64_add(aZ, eC)
	goto c4
cK:
	Fn10017(m, 42, 96824)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nL
	Fn10157(m, b+5824, b+312, 433376, 5433360)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dW
	Fn10157(m, b+5824, b+296, 694712, 5433432)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	if dY == 0 {
		goto c5
	}
	if dY != 7 {
		goto ae
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	if base.I32_trunc_sat_f64_u(o1) != 0 {
		goto ae
	}
c5:
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nN
	Fn10157(m, b+5824, b+280, 433376, 5433504)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dZ
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = nO
	if base.I32_wrap_i64(dZ) == 0 {
		goto c6
	}
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d0
	d1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d1
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	Fn9166(m, b+5824, b+264, 694712, b+248, 5433576, 1)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = nS
ae:
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nU
	Fn10157(m, b+5824, b+232, 433376, 5433648)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = d3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
	goto aw
ap:
	if aU == 0 {
		goto B
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nJ
	hj = Fn10003(m, b+328)
	a = m.M
	if hj == 0 {
		goto B
	}
	goto A
c6:
	Fn10017(m, 42, 96824)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n3
	Fn9072(m, b+5824, b+152)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto ar
as:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(cs)
	goto at
au:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(cu)
	goto av
}
func Fn8198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var gn, b, gp, gq, gr, gs, gt, bv, gu, gv, gw, gx, B, C, bw, gy int32
	var gz, gA, gB, gC, gD, gE, gF, gG, k, gH, gI, gJ, bx, gK, gL, gM int32
	var gN, gO, by, gP, gQ, gR, gS, gT, gU, c, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, bz, g5, g6, az, g7, g8, g9, ha, hb, aA, hc, hd int32
	var aB, he, hf, hg, hh, hi, aC, hj, hk, aD, hl, hm, hn, bA, ho, hp int32
	var aE, hq, hr, hs, ht, hu, D, E, F, G, H, I, J, hv, aF, hw int32
	var hx, aG, hy, hz, hA, hB, hC, K, L, N, O, P, Q, hD, aH, hE int32
	var hF, aI, hG, hH, hI, hJ, hK, aJ, hL, hM, aK, hN, hO, hP, hQ, aL int32
	var hR, hS, aM, hT, hU, hV, R, S, T, U, V, W, hW, hX, aN, hY int32
	var hZ, h0 int32
	var d, h1, h2, h3, h4, bB, h5, h6, i, h7, h8, h9, ia, ib, bC, bD int64
	var ic, id, ie, ig, ih, ii, bE, ij, ik, il, im, in, io, ip, iq, ir int64
	var bF, bG, is, it, iu, iv, bH, iw, ix, iy, iz, iA, bI, bJ, bK, iB int64
	var iC, iD, iE, bL, iF, bM, j, iG, iH, iI, iJ, iK, iL, iM, iN, iO int64
	var iP, g, iQ, iR, aO, iS, iT, iU, iV, aP, iW, iX, iY, iZ, i0, bN int64
	var i1, bO, bP, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int64
	var jf, jg, X, bQ, bR, bS, bT, jh, aQ, bU, bV, bW, bX, ji, aR, bY int64
	var bZ, b0, b1, jj, aS, b2, b3, b4, jk, aT, b5, b6, b7, jl, aU, jm int64
	var jn, jo, jp, jq, jr, b8, js, jt, b9, ju, jv, ca, cb, aV, aW, jw int64
	var jx, jy, jz, jA, jB, cc, cd, ce, cf, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, o, cg, ch, jU, jV int64
	var ci, jW, jX, jY, Y, cj, ck, cl, cm, cn, jZ, aX, co, cp, cq, cr int64
	var j0, aY, cs, ct, cu, cv, j1, aZ, cw, cx, cy, j2, a0, cz, cA, cB int64
	var j3, a1, cC, cD, j4, a2, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int64
	var kf, kg, cE, kh, ki, cF, kj, kk, cG, kl, km, kn, ko, cH, cI, cJ int64
	var kp, cK, cL, kq, kr, ks, kt, ku, kv, cM, cN, kw, kx, cO, cP, ky int64
	var kz, kA, kB, kC, kD, cQ, cR, kE, kF, kG, kH, kI, kJ, cS, cT, cU int64
	var kK, cV, kL, kM, cW, kN, kO, cX, cY, kP, kQ, cZ, kR, c0, c1, kS int64
	var kT, kU, kV, kW, kX, c2, c3, kY, kZ, k0, k1, c4, k2, c5, c6, Z int64
	var c7, c8, c9, da, db, k3, a3, dc, dd, de, df, k4, a4, dg, dh, di int64
	var dj, k5, a5, dk, dl, dm, k6, a6, dn, do, dp, k7, a7, dq, dr, k8 int64
	var a8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ds, ll, lm int64
	var dt, ln, lo, du, dv, lp, lq, lr, ls, lt, dw, lu, dx, dy, lv, lw int64
	var dz, dA, aa, lx, dB, dC, dD, dE, ly, a9, lz, lA, dF, dG, dH, dI int64
	var lB, ba, lC, lD, dJ, dK, dL, dM, lE, bb, lF, lG, dN, dO, dP, dQ int64
	var lH, bc, lI, lJ, dR, dS, dT, dU, lK, bd, lL, lM, dV, dW, dX, dY int64
	var lN, be, dZ, d0, d1, d2, d3, d4, lO, bf, lP, lQ, lR, lS, lT, lU int64
	var d5, lV, lW, d6, lX, lY, d7, d8, lZ, l8, d9, l9, ma, ea, mb, mc int64
	var eb, ec, md, me, mf, ed, mg, mh, ee, mi, ef, eg, mj, mk, eh, ei int64
	var ab, ml, ej, ek, el, em, mm, bg, mn, mo, en, eo, ep, eq, mp, bh int64
	var mq, mr, er, es, et, eu, ms, bi, mt, mu, ev, ew, ex, ey, mv, bj int64
	var mw, mx, ez, eA, eB, eC, my, bk, mz, mA, eD, eE, eF, eG, mB, bl int64
	var mC, mD, mE, mF, mG, mH, eH, mI, mJ, eI, mK, mL, eJ, eK, mM, mN int64
	var eL, mO, mP, eM, mQ, mR, eN, eO, mS, mT, mU, eP, eQ, ac, mV, mW int64
	var mX, eR, mY, mZ, eS, ad, m0, m1, m2, eT, m3, eU, eV, m4, m5, m6 int64
	var m7, m8, m9, eW, eX, na, nb, eY, nc, eZ, e0, nd, ne, nf, ng, nh int64
	var ni, e1, e2, nj, nk, nl, nm, e3, ae, nn, no, np, e4, nq, e5, e6 int64
	var nr, ns, nt, nu, nv, nw, e7, e8, nx, ny, e9, nz, fa, fb, nA, nB int64
	var nC, nD, nE, nF, fc, fd, nG, nH, nI, nJ, fe, nK, ff, fg, af, nL int64
	var nM, nN, fh, fi, fj, fk, nO, bm, nP, nQ, fl, fm, fn, fo, nR, bn int64
	var nS, nT, fp, fq, fr, fs, nU, bo, nV, nW, ft, fu, fv, fw, nX, bp int64
	var nY, nZ, fx, fy, fz, fA, n0, bq, n1, n2, fB, fC, fD, fE, n3, br int64
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, fF, og, oh, fG int64
	var oi, oj, fH, fI, ok, ol, om, on, oo, fJ, fK, op, oq, or, fL int64
	var os, ot, ou, ov, fM, e, ow, ox, h, bs, fN, fO, fP, fQ, fR, fS float64
	var oy, p, q, r, s, oz, fT, fU, f, bt, bu, oA, l, t, u, v float64
	var w, oB, oC, oD, fV, fW, oE, oF, fX, oG, oH, oI, n, x, y, z float64
	var A, oJ, oK, oL, oM, oN, oO, ag, oP, fY, ah, oQ, fZ, ai, oR, f0 float64
	var aj, oS, f1, ak, oT, f2, al, oU, f3, am, oV, f4, oW, oX, oY, f5 float64
	var oZ, o0, an, o1, f6, ao, o2, f7, ap, o3, f8, aq, o4, f9, ar, o5 float64
	var ga, as, o6, gb, o7, o8, o9, gc, pa, gd, ge, pb, pc, pd, gf, pe float64
	var pf, pg, ph, pi, at, pj, gg, au, pk, gh, av, pl, gi, aw, pm, gj float64
	var ax, pn, gk, ay, po, gl, pp, pq, pr, ps, pt, gm float64
	gn = m.G0
	b = gn - 6240
	m.G0 = b
	if 33030144 <= uint32(b+4176) {
		goto J
	}
	gp = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(gp-(b+4176)) < 131073 {
		goto J
	}
	Fn8678(m, b+4176)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
J:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	h1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h4
	Fn9879(m, b+6224, b+2840, b+2824)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if bB == 1 {
		goto bq
	}
	if base.I32_wrap_i64(bB) != 1 {
		goto K
	}
br:
	h5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h6
	Fn9880(m, b+6224, b+2808)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = i
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = h7
	if base.I32_wrap_i64(i) != 72 {
		goto bs
	}
	gt = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	ot = *(*float64)(unsafe.Add(a, uint32(l6)))
	gu = *(*int32)(unsafe.Add(a, uint32(bv+base.I32_trunc_sat_f64_u(ot))+12))
	if gu == gt {
		goto bt
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ib
	Fn10157(m, b+4128, b+2728, 111680, 4536888)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bD
	ic = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ig
	Fn9870(m, b+4160, b+2712, b+2696, b+2680)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
L:
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if bH == 1 {
		bI = bH
		goto bu
	}
	iw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ix
	Fn9067(m, b+6224, b+2616)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = iz
	iA = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	bI = iA
bu:
	if base.I32_wrap_i64(bI) != 4 {
		goto bv
	}
	bJ = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bK
	Fn9085(m, b+3952, b+2600)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = iE
	Fn9070(m, b+6224, 0, b+2584, b+2568)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bL
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = iF
	ou = *(*float64)(unsafe.Add(a, uint32(l5)))
	j = bL
	e = ou
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = e
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iH
	Fn10157(m, b+4144, b+2552, 585704, 4536960)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	if iI != 1 {
		goto M
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	if iJ != 1 {
		goto M
	}
	ow = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	ox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	k = base.F64_gt(ow, ox)
bx:
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = iP
	Fn10157(m, b+6224, b+2504, 56584, 4537032)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	h = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = iR
	Fn10157(m, b+6224, b+2488, 590248, 4537104)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = bs
	if 1 < uint64(aO+-1) {
		goto by
	}
	fN = float64(0)
	bx = base.F64_gt(bs, fN) | base.F64_lt(bs, fN) ^ 1
bz:
	if (bx|k)&1 != 0 {
		goto b
	}
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iV
	Fn10157(m, b+6224, b+2456, 46656, 4537176)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aP
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = iW
	if 1 < uint64(aP+-1) {
		goto bA
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	fP = float64(0)
	if base.F64_gt(fO, fP)|base.F64_lt(fO, fP) == 1 {
		goto N
	}
b:
	gU = *(*int32)(unsafe.Add(a, _consts[0]))
	c = gU + l1
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = b8
	oz = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = oz
	if b8 != 6 {
		goto bB
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jt
	Fn8778(m, b+3840, b+2216)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if 1 < uint64(b9+-1) {
		goto bC
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	fU = float64(0)
	if base.F64_gt(fT, fU)|base.F64_lt(fT, fU) == 1 {
		goto O
	}
P:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jL
	Fn9881(m, b+6224, b+2120, b+2104)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = jN
bD:
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = jP
bE:
	f = base.F64_convert_i32_u(l1)
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = jR
	g1 = Fn10129(m, b+2088, 591248, 18)
	a = m.M
	if g1 == 0 {
		goto bF
	}
	if k == 0 {
		goto bG
	}
	fL = 195
	gm = float64(591272)
bH:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fL
	*(*float64)(unsafe.Add(a, uint32(l0))) = gm
c:
	m.G0 = b + 6240
	return
a:
	return
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693325856301383680
	goto c
bq:
	os = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	if base.F64_eq(os, float64(-1)) != 0 {
		goto br
	}
	goto K
bs:
	io = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ir
	Fn10157(m, b+4096, b+2792, 111680, 6259128)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bF
	is = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iv
	Fn9870(m, b+6224, b+2776, b+2760, b+2744)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto L
bt:
	gx = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	B = Fn10049(m, gx, 72)
	a = m.M
	C = bv + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B + 16
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ii
	Fn10109(m, B, bw, b+2664)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(B)
	ij = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ik = *(*int64)(unsafe.Add(a, uint32(l6)))
	il = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ij
	Fn9301(m, b+6224, b+2648, b+2632)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = in
	goto L
bv:
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bM
	ov = *(*float64)(unsafe.Add(a, uint32(l5)))
	fM = base.F64_add(ov, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l5))) = fM
	j = bM
	e = fM
	goto bw
M:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = iN
	gF = Fn10149(m, b+2536, b+2520)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	k = base.B2i32(gF == 1)
	goto bx
by:
	if aO == 0 {
		goto b
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iT
	gJ = Fn10003(m, b+2472)
	a = m.M
	bx = base.B2i32(gJ == 0)
	goto bz
N:
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = i0
	Fn10157(m, b+6224, b+2424, 46656, 4537248)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = bN
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 2
	bO = bN & 4294967295
	if bO == 6 {
		goto bI
	}
	fQ = float64(0)
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = fQ
	if bO != 6 {
		goto b
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(bP+-1) {
		goto bK
	}
	fR = *(*float64)(unsafe.Add(a, uint32(l7)))
	fS = float64(0)
	if base.F64_gt(fR, fS)|base.F64_lt(fR, fS) == 1 {
		goto b
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = base.F64_convert_i32_u(l1)
	gO = *(*int32)(unsafe.Add(a, _consts[0]))
	by = gO + l1
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(by)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = i4
	oy = *(*float64)(unsafe.Add(a, uint32(by)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = oy
	gP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gP != 10 {
		goto bL
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i6
	Fn9078(m, b+6224, b+2344)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = i8
bM:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = X
	p = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	bR = bQ + -1
	if 3 < uint64(bR) {
		goto g
	}
	switch base.I32_wrap_i64(bR) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto bN
	}
	bS = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bS) {
		goto bO
	}
	bT = bS
bP:
	aQ = bT
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aQ
	q = *(*float64)(unsafe.Add(a, uint32(l3)))
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bV = bU + -1
	if 3 < uint64(bV) {
		goto h
	}
	switch base.I32_wrap_i64(bV) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bQ
	}
	bW = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bW) {
		goto bR
	}
	bX = bW
bS:
	aR = bX
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aR
	r = *(*float64)(unsafe.Add(a, uint32(l4)))
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bZ = bY + -1
	if 3 < uint64(bZ) {
		goto i
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bT
	}
	b0 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(b0) {
		goto bU
	}
	b1 = b0
bV:
	aS = b1
T:
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = aS
	b2 = j + -1
	if 3 < uint64(b2) {
		goto j
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bW
	}
	b3 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(b3) {
		goto bX
	}
	b4 = b3
bY:
	aT = b4
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = aT
	s = *(*float64)(unsafe.Add(a, uint32(l6)))
	b5 = i + -1
	if 3 < uint64(b5) {
		goto k
	}
	switch base.I32_wrap_i64(b5) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bZ
	}
	b6 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(b6) {
		goto b0
	}
	b7 = b6
b1:
	aU = b7
V:
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = aU
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jr
	Fn9895(m, l0, b+2328, b+2312, b+2296, 6, b+3856)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto c
bA:
	if aP == 0 {
		goto b
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iY
	gL = Fn10003(m, b+2440)
	a = m.M
	if gL == 0 {
		goto b
	}
	goto N
bI:
	fQ = float64(1)
	goto bJ
bK:
	if bP == 0 {
		goto Q
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = i3
	gN = Fn10003(m, b+2408)
	a = m.M
	if gN != 0 {
		goto b
	}
	goto Q
bL:
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ja
	Fn10157(m, b+4112, b+2392, 46656, 6259200)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = je
	Fn9881(m, b+6224, b+2376, b+2360)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = jg
	goto bM
g:
	aQ = bQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto R
bN:
	if base.F64_ge(p, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
b2:
	jh = Fn9997(m, p)
	a = m.M
	aQ = jh
	goto R
bO:
	bT = 9221120237041090560
	goto bP
h:
	aR = bU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto S
bQ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto b3
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto h
	}
b3:
	ji = Fn9997(m, q)
	a = m.M
	aR = ji
	goto S
bR:
	bX = 9221120237041090560
	goto bS
i:
	aS = bY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto T
bT:
	if base.F64_ge(r, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto i
	}
b4:
	jj = Fn9997(m, r)
	a = m.M
	aS = jj
	goto T
bU:
	b1 = 9221120237041090560
	goto bV
j:
	aT = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto U
bW:
	if base.F64_ge(e, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto j
	}
b5:
	jk = Fn9997(m, e)
	a = m.M
	aT = jk
	goto U
bX:
	b4 = 9221120237041090560
	goto bY
k:
	aU = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto V
bZ:
	if base.F64_ge(s, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto k
	}
b6:
	jl = Fn9997(m, s)
	a = m.M
	aU = jl
	goto V
b0:
	b7 = 9221120237041090560
	goto b1
bB:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cc
	Fn10157(m, b+4064, b+2280, 96720, 6259272)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ce
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jF
	Fn9870(m, b+6224, b+2264, b+2248, b+2232)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = jH
	goto bE
O:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ca
	Fn10157(m, b+6224, b+2184, 96720, 4537320)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = aV
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aV
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jz
	Fn9870(m, b+6224, b+2168, b+2152, b+2136)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = jB
	goto bD
bC:
	if b9 == 0 {
		goto P
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jv
	gV = Fn10003(m, b+2200)
	a = m.M
	if gV == 0 {
		goto P
	}
	goto O
W:
	fJ = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = fJ
	fK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fK
	op = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fK
	Fn9233(m, b+6224, b+1896, b+1880)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	pt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	fL = or
	gm = pt
	goto bH
d:
	on = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = oo
	goto W
bF:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = kk
	Fn8191(m, b+6224, b+1864)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if 1 < uint64(cG+-1) {
		goto b7
	}
	fV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	fW = float64(0)
	if base.F64_gt(fV, fW)|base.F64_lt(fV, fW) == 1 {
		goto X
	}
Y:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lt
	hs = Fn10129(m, b+1336, 48928, 12)
	a = m.M
	if hs == 0 {
		goto b8
	}
	if k == 0 {
		goto b9
	}
	ed = 195
	f5 = float64(591616)
ca:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ed
	*(*float64)(unsafe.Add(a, uint32(l0))) = f5
	goto c
bG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = g
	if 1 < uint64(g+-1) {
		goto cb
	}
	bt = float64(0)
	if base.F64_gt(h, bt)|base.F64_lt(h, bt) != 1 {
		goto l
	}
	bu = bt
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = bu
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = o
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = cg
	ch = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cg
	Fn9233(m, b+6224, b+2056, b+2040)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = f
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	oA = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ci
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = jW
	Fn10157(m, b+4080, b+2024, 585416, 4537392)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = f
	jX = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = jY
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = Y
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	l = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = l
	cj = base.I64_extend_i32_u(bz)
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cj
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cl = ck + -1
	if 3 < uint64(cl) {
		goto m
	}
	switch base.I32_wrap_i64(cl) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto cc
	}
	cm = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cm) {
		goto cd
	}
	cn = cm
ce:
	aX = cn
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = aX
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cp = co + -1
	if 3 < uint64(cp) {
		goto n
	}
	switch base.I32_wrap_i64(cp) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto cf
	}
	cq = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(cq) {
		goto cg
	}
	cr = cq
ch:
	aY = cr
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = aY
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ct = cs + -1
	if 3 < uint64(ct) {
		goto o
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto ci
	}
	cu = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cu) {
		goto cj
	}
	cv = cu
ck:
	aZ = cv
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aZ
	cw = j + -1
	if 3 < uint64(cw) {
		goto p
	}
	switch base.I32_wrap_i64(cw) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto cl
	}
	cx = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cx) {
		goto cm
	}
	cy = cx
cn:
	a0 = cy
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = a0
	w = *(*float64)(unsafe.Add(a, uint32(l6)))
	cz = i + -1
	if 3 < uint64(cz) {
		goto q
	}
	switch base.I32_wrap_i64(cz) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto co
	}
	cA = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(cA) {
		goto cp
	}
	cB = cA
cq:
	a1 = cB
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = a1
	switch bz + -1 {
	case 0:
		goto cr
	default:
	case 3:
		goto cs
	}
ct:
	a2 = cj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
af:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = a2
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ka
	Fn9895(m, b+4016, b+2008, b+1992, b+1976, 6, b+3744)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if kb != 1 {
		goto ag
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if kc != 1 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	oB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	oC = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_add(oB, oC)
	goto d
l:
	bu = float64(591288)
	goto Z
cb:
	if g == 0 {
		goto l
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jT
	g2 = Fn10003(m, b+2072)
	a = m.M
	if g2 != 0 {
		bu = float64(0)
		goto Z
	}
	goto l
m:
	aX = ck<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto aa
cc:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cu
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto m
	}
cu:
	jZ = Fn9997(m, t)
	a = m.M
	aX = jZ
	goto aa
cd:
	cn = 9221120237041090560
	goto ce
n:
	aY = co<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto ab
cf:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cv
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto n
	}
cv:
	j0 = Fn9997(m, u)
	a = m.M
	aY = j0
	goto ab
cg:
	cr = 9221120237041090560
	goto ch
o:
	aZ = cs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto ac
ci:
	if base.F64_ge(v, float64(0)) == 0 {
		goto cw
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto o
	}
cw:
	j1 = Fn9997(m, v)
	a = m.M
	aZ = j1
	goto ac
cj:
	cv = 9221120237041090560
	goto ck
p:
	a0 = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto ad
cl:
	if base.F64_ge(e, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto p
	}
cx:
	j2 = Fn9997(m, e)
	a = m.M
	a0 = j2
	goto ad
cm:
	cy = 9221120237041090560
	goto cn
q:
	a1 = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto ae
co:
	if base.F64_ge(w, float64(0)) == 0 {
		goto cy
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto q
	}
cy:
	j3 = Fn9997(m, w)
	a = m.M
	a1 = j3
	goto ae
cp:
	cB = 9221120237041090560
	goto cq
cs:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cz
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto ct
	}
cz:
	j4 = Fn9997(m, l)
	a = m.M
	a2 = j4
	goto af
cr:
	cC = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cC) {
		goto cA
	}
	cD = cC
cB:
	a2 = cD
	goto af
cA:
	cD = 9221120237041090560
	goto cB
ag:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = kg
	Fn9558(m, b+4000, b+1960, b+1944)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4008))
	if az < 6 {
		goto d
	}
	oD = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	if base.B2i32(az == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oD) == 0) != 0 {
		goto d
	}
	if az|128 == 195 {
		goto d
	}
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cE
	kh = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ki
	cF = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cE
	Fn9293(m, b+3984, b+1928, b+1912)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto W
X:
	if k == 0 {
		goto cC
	}
	kn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ko
	Fn10157(m, b+6224, b+1496, 80, 4537464)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cH
	Fn10157(m, b+6224, b+1480, 368, 4537536)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = cJ
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = kp
	aA = base.I32_wrap_i64(cJ)
	if aA < 6 {
		goto r
	}
	oE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if base.B2i32(aA == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oE) == 0) != 0 {
		goto r
	}
	if aA|128 == 195 {
		goto r
	}
	cK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cL
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cL
	Fn9293(m, b+6224, b+1464, b+1448)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = kt
cD:
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = cM
	cN = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cM
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = kx
	Fn9233(m, b+4112, b+1432, b+1416)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if aB < 6 {
		goto s
	}
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if base.B2i32(aB == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oF) == 0) != 0 {
		goto s
	}
	if aB|128 == 195 {
		goto s
	}
	cO = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = cO
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cP
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cP
	Fn9293(m, b+6224, b+1400, b+1384)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = kB
cE:
	cQ = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cQ
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cR
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cR
	Fn9233(m, b+6224, b+1368, b+1352)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
cF:
	oM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lr
	*(*float64)(unsafe.Add(a, uint32(l0))) = oM
	goto c
b7:
	if cG == 0 {
		goto Y
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = km
	g9 = Fn10003(m, b+1848)
	a = m.M
	if g9 == 0 {
		goto Y
	}
	goto X
cC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = g
	if 1 < uint64(g+-1) {
		goto cG
	}
	fX = float64(0)
	if base.F64_gt(h, fX)|base.F64_lt(h, fX) == 1 {
		goto ah
	}
ai:
	kI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = kJ
	Fn10157(m, b+6224, b+1816, 80, 4537608)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cS
	Fn10157(m, b+6224, b+1800, 368, 4537680)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = cU
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = kK
	aC = base.I32_wrap_i64(cU)
	if aC < 6 {
		goto t
	}
	oG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if base.B2i32(aC == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oG) == 0) != 0 {
		goto t
	}
	if aC|128 == 195 {
		goto t
	}
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cV
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = kM
	cW = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cV
	Fn9293(m, b+4112, b+1784, b+1768)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
cH:
	cX = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = cX
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cY
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cY
	Fn9233(m, b+6224, b+1752, b+1736)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = cZ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = kR
	aD = base.I32_wrap_i64(cZ)
	if aD < 6 {
		goto e
	}
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if base.B2i32(aD == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oH) == 0) != 0 {
		goto e
	}
	if aD|128 == 195 {
		goto e
	}
	c0 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c1
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c1
	Fn9293(m, b+6224, b+1720, b+1704)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = kV
cI:
	c2 = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c2
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c3
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c3
	Fn9233(m, b+6224, b+1688, b+1672)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = f
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	oI = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c4
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = k2
	Fn10157(m, b+6224, b+1656, 585416, 4537752)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c6
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = Z
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = n
	c7 = base.I64_extend_i32_u(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = Z
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = c8 + -1
	if 3 < uint64(c9) {
		goto u
	}
	switch base.I32_wrap_i64(c9) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto cJ
	}
	da = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(da) {
		goto cK
	}
	db = da
cL:
	a3 = db
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = a3
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dd = dc + -1
	if 3 < uint64(dd) {
		goto v
	}
	switch base.I32_wrap_i64(dd) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto cM
	}
	de = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(de) {
		goto cN
	}
	df = de
cO:
	a4 = df
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a4
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dh = dg + -1
	if 3 < uint64(dh) {
		goto w
	}
	switch base.I32_wrap_i64(dh) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto cP
	}
	di = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(di) {
		goto cQ
	}
	dj = di
cR:
	a5 = dj
al:
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a5
	dk = j + -1
	if 3 < uint64(dk) {
		goto x
	}
	switch base.I32_wrap_i64(dk) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto cS
	}
	dl = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(dl) {
		goto cT
	}
	dm = dl
cU:
	a6 = dm
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a6
	A = *(*float64)(unsafe.Add(a, uint32(l6)))
	dn = i + -1
	if 3 < uint64(dn) {
		goto y
	}
	switch base.I32_wrap_i64(dn) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto cV
	}
	do = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(do) {
		goto cW
	}
	dp = do
cX:
	a7 = dp
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = a7
	switch bA + -1 {
	case 0:
		goto cY
	default:
	case 3:
		goto cZ
	}
c0:
	a8 = c7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = le
	Fn9895(m, b+4016, b+1640, b+1624, b+1608, 6, b+3504)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if lf != 1 {
		goto ap
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if lg != 1 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	oK = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_add(oJ, oK)
z:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = lo
c1:
	du = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = du
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dv
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dv
	Fn9233(m, b+6224, b+1528, b+1512)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto cF
r:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = kv
	goto cD
s:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = kD
	goto cE
e:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = kX
	goto cI
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 0
	goto e
cG:
	if g == 0 {
		goto ai
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = kH
	hg = Fn10003(m, b+1832)
	a = m.M
	if hg == 0 {
		goto ai
	}
	goto ah
t:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = kO
	goto cH
u:
	a3 = c8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto aj
cJ:
	if base.F64_ge(x, float64(0)) == 0 {
		goto c2
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto u
	}
c2:
	k3 = Fn9997(m, x)
	a = m.M
	a3 = k3
	goto aj
cK:
	db = 9221120237041090560
	goto cL
v:
	a4 = dc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto ak
cM:
	if base.F64_ge(y, float64(0)) == 0 {
		goto c3
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto v
	}
c3:
	k4 = Fn9997(m, y)
	a = m.M
	a4 = k4
	goto ak
cN:
	df = 9221120237041090560
	goto cO
w:
	a5 = dg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto al
cP:
	if base.F64_ge(z, float64(0)) == 0 {
		goto c4
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto w
	}
c4:
	k5 = Fn9997(m, z)
	a = m.M
	a5 = k5
	goto al
cQ:
	dj = 9221120237041090560
	goto cR
x:
	a6 = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto am
cS:
	if base.F64_ge(e, float64(0)) == 0 {
		goto c5
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto x
	}
c5:
	k6 = Fn9997(m, e)
	a = m.M
	a6 = k6
	goto am
cT:
	dm = 9221120237041090560
	goto cU
y:
	a7 = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto an
cV:
	if base.F64_ge(A, float64(0)) == 0 {
		goto c6
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto y
	}
c6:
	k7 = Fn9997(m, A)
	a = m.M
	a7 = k7
	goto an
cW:
	dp = 9221120237041090560
	goto cX
cZ:
	if base.F64_ge(n, float64(0)) == 0 {
		goto c7
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto c0
	}
c7:
	k8 = Fn9997(m, n)
	a = m.M
	a8 = k8
	goto ao
cY:
	dq = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(dq) {
		goto c8
	}
	dr = dq
c9:
	a8 = dr
	goto ao
c8:
	dr = 9221120237041090560
	goto c9
ap:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lk
	Fn9558(m, b+4000, b+1592, b+1576)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4008))
	if aE < 6 {
		goto z
	}
	oL = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oL) == 0) != 0 {
		goto z
	}
	if aE|128 == 195 {
		goto z
	}
	ds = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ds
	ll = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lm
	dt = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ds
	Fn9293(m, b+3984, b+1560, b+1544)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto c1
b8:
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mh
	hA = Fn10129(m, b+1000, 48856, 12)
	a = m.M
	if hA == 0 {
		goto da
	}
	if k == 0 {
		goto db
	}
	eP = 195
	gc = float64(591656)
dc:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	*(*float64)(unsafe.Add(a, uint32(l0))) = gc
	goto c
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = f
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	oN = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dw
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lu
	Fn10157(m, b+6224, b+1320, 585336, 4537824)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dx
	lv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lw
	Fn9934(m, b+6224, b+1304)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aa
	lx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = lx
	oO = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = oO
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dz
	D = b + 1288
	dB = *(*int64)(unsafe.Add(a, uint32(D)+8))
	dC = dB + -1
	if 3 < uint64(dC) {
		goto aq
	}
	switch base.I32_wrap_i64(dC) {
	default:
	case 1, 2:
		goto aq
	case 3:
		goto dd
	}
	dD = *(*int64)(unsafe.Add(a, uint32(D)))
	if 18444492273895866367 < uint64(dD) {
		goto de
	}
	dE = dD
df:
	a9 = dE
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = a9
	lz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = lA
	E = b + 1272
	dF = *(*int64)(unsafe.Add(a, uint32(E)+8))
	dG = dF + -1
	if 3 < uint64(dG) {
		goto as
	}
	switch base.I32_wrap_i64(dG) {
	default:
	case 1, 2:
		goto as
	case 3:
		goto dg
	}
	dH = *(*int64)(unsafe.Add(a, uint32(E)))
	if 18444492273895866367 < uint64(dH) {
		goto dh
	}
	dI = dH
di:
	ba = dI
at:
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ba
	lC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = lD
	F = b + 1256
	dJ = *(*int64)(unsafe.Add(a, uint32(F)+8))
	dK = dJ + -1
	if 3 < uint64(dK) {
		goto au
	}
	switch base.I32_wrap_i64(dK) {
	default:
	case 1, 2:
		goto au
	case 3:
		goto dj
	}
	dL = *(*int64)(unsafe.Add(a, uint32(F)))
	if 18444492273895866367 < uint64(dL) {
		goto dk
	}
	dM = dL
dl:
	bb = dM
av:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bb
	lF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = lG
	G = b + 1240
	dN = *(*int64)(unsafe.Add(a, uint32(G)+8))
	dO = dN + -1
	if 3 < uint64(dO) {
		goto aw
	}
	switch base.I32_wrap_i64(dO) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto dm
	}
	dP = *(*int64)(unsafe.Add(a, uint32(G)))
	if 18444492273895866367 < uint64(dP) {
		goto dn
	}
	dQ = dP
do:
	bc = dQ
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bc
	lI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lJ
	H = b + 1224
	dR = *(*int64)(unsafe.Add(a, uint32(H)+8))
	dS = dR + -1
	if 3 < uint64(dS) {
		goto ay
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto ay
	case 3:
		goto dp
	}
	dT = *(*int64)(unsafe.Add(a, uint32(H)))
	if 18444492273895866367 < uint64(dT) {
		goto dq
	}
	dU = dT
dr:
	bd = dU
az:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bd
	lL = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lM
	I = b + 1208
	dV = *(*int64)(unsafe.Add(a, uint32(I)+8))
	dW = dV + -1
	if 3 < uint64(dW) {
		goto aA
	}
	switch base.I32_wrap_i64(dW) {
	default:
	case 1, 2:
		goto aA
	case 3:
		goto ds
	}
	dX = *(*int64)(unsafe.Add(a, uint32(I)))
	if 18444492273895866367 < uint64(dX) {
		goto dt
	}
	dY = dX
du:
	be = dY
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = be
	dZ = 4693329429714173952
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dZ
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d0
	J = b + 1192
	d1 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	d2 = d1 + -1
	if 3 < uint64(d2) {
		goto aC
	}
	switch base.I32_wrap_i64(d2) {
	default:
	case 1, 2:
		goto aC
	case 3:
		goto dv
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18444492273895866367 < uint64(d3) {
		goto dw
	}
	d4 = d3
dx:
	bf = d4
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bf
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lU
	Fn9895(m, b+4048, b+1176, b+1160, b+1144, 7, b+3384)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4056))
	if aF < 6 {
		goto A
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oW) == 0) != 0 {
		goto A
	}
	if aF|128 == 195 {
		goto A
	}
	d5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = d5
	lV = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = lW
	d6 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d5
	Fn9293(m, b+4032, b+1128, b+1112)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
dy:
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = d7
	d8 = 4693329292275220480
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d7
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = lZ
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = l8
	Fn9233(m, b+4016, b+1096, b+1080)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4024))
	if aG < 6 {
		goto B
	}
	oX = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	if base.B2i32(aG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(oX) == 0) != 0 {
		goto B
	}
	if aG|128 == 195 {
		goto B
	}
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = d9
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ma
	ea = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d9
	Fn9293(m, b+4000, b+1064, b+1048)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
dz:
	eb = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eb
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ec
	md = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ec
	Fn9233(m, b+6224, b+1032, b+1016)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	oY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	ed = mf
	f5 = oY
	goto ca
aE:
	a9 = dB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(fY)) | -2251799813685248
	goto ar
aq:
	oP = *(*float64)(unsafe.Add(a, uint32(D)))
	fY = oP
	goto aE
dd:
	ag = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_ge(ag, float64(0)) == 0 {
		goto dA
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		fY = ag
		goto aE
	}
dA:
	ly = Fn9997(m, ag)
	a = m.M
	a9 = ly
	goto ar
de:
	dE = 9221120237041090560
	goto df
aF:
	ba = dF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(fZ)) | -2251799813685248
	goto at
as:
	oQ = *(*float64)(unsafe.Add(a, uint32(E)))
	fZ = oQ
	goto aF
dg:
	ah = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_ge(ah, float64(0)) == 0 {
		goto dB
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		fZ = ah
		goto aF
	}
dB:
	lB = Fn9997(m, ah)
	a = m.M
	ba = lB
	goto at
dh:
	dI = 9221120237041090560
	goto di
aG:
	bb = dJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f0)) | -2251799813685248
	goto av
au:
	oR = *(*float64)(unsafe.Add(a, uint32(F)))
	f0 = oR
	goto aG
dj:
	ai = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_ge(ai, float64(0)) == 0 {
		goto dC
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		f0 = ai
		goto aG
	}
dC:
	lE = Fn9997(m, ai)
	a = m.M
	bb = lE
	goto av
dk:
	dM = 9221120237041090560
	goto dl
aH:
	bc = dN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f1)) | -2251799813685248
	goto ax
aw:
	oS = *(*float64)(unsafe.Add(a, uint32(G)))
	f1 = oS
	goto aH
dm:
	aj = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_ge(aj, float64(0)) == 0 {
		goto dD
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		f1 = aj
		goto aH
	}
dD:
	lH = Fn9997(m, aj)
	a = m.M
	bc = lH
	goto ax
dn:
	dQ = 9221120237041090560
	goto do
aI:
	bd = dR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f2)) | -2251799813685248
	goto az
ay:
	oT = *(*float64)(unsafe.Add(a, uint32(H)))
	f2 = oT
	goto aI
dp:
	ak = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_ge(ak, float64(0)) == 0 {
		goto dE
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		f2 = ak
		goto aI
	}
dE:
	lK = Fn9997(m, ak)
	a = m.M
	bd = lK
	goto az
dq:
	dU = 9221120237041090560
	goto dr
aJ:
	be = dV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f3)) | -2251799813685248
	goto aB
aA:
	oU = *(*float64)(unsafe.Add(a, uint32(I)))
	f3 = oU
	goto aJ
ds:
	al = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_ge(al, float64(0)) == 0 {
		goto dF
	}
	if base.F64_lt(al, float64(4.294967296e+09)) != 0 {
		f3 = al
		goto aJ
	}
dF:
	lN = Fn9997(m, al)
	a = m.M
	be = lN
	goto aB
dt:
	dY = 9221120237041090560
	goto du
aK:
	bf = d1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f4)) | -2251799813685248
	goto aD
aC:
	oV = *(*float64)(unsafe.Add(a, uint32(J)))
	f4 = oV
	goto aK
dv:
	am = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_ge(am, float64(0)) == 0 {
		goto dG
	}
	if base.F64_lt(am, float64(4.294967296e+09)) != 0 {
		f4 = am
		goto aK
	}
dG:
	lO = Fn9997(m, am)
	a = m.M
	bf = lO
	goto aD
dw:
	d4 = 9221120237041090560
	goto dx
A:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = lY
	goto dy
B:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = mc
	goto dz
da:
	if k != 0 {
		goto C
	}
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	pa = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = pa
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ac
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mX
	Fn9870(m, b+3144, b+680, b+664, b+648)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	if 1 < uint64(eR+-1) {
		goto dH
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+3144))
	ge = float64(0)
	if base.F64_gt(gd, ge)|base.F64_lt(gd, ge) == 1 {
		goto C
	}
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = g
	if 1 < uint64(g+-1) {
		goto dI
	}
	gf = float64(0)
	if base.F64_gt(h, gf)|base.F64_lt(h, gf) == 1 {
		goto aM
	}
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = f
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	pe = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = pe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = e3
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = np
	Fn9870(m, b+6224, b+600, b+584, b+568)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = e4
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = nq
	aL = base.I32_wrap_i64(e4)
	if aL < 6 {
		goto D
	}
	pf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if base.B2i32(aL == 7)&base.B2i32(base.I32_trunc_sat_f64_u(pf) == 0) != 0 {
		goto D
	}
	if aL|128 == 195 {
		goto D
	}
	e5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e5
	e6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = e6
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e6
	Fn9293(m, b+6224, b+552, b+536)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = nu
dJ:
	e7 = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e7
	e8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e8
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ny
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e8
	Fn9233(m, b+6224, b+520, b+504)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = e9
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = nz
	aM = base.I32_wrap_i64(e9)
	if aM < 6 {
		goto f
	}
	pg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if base.B2i32(aM == 7)&base.B2i32(base.I32_trunc_sat_f64_u(pg) == 0) != 0 {
		goto f
	}
	if aM|128 == 195 {
		goto f
	}
	fa = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = fa
	fb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fb
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fb
	Fn9293(m, b+6224, b+488, b+472)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = nD
dK:
	fc = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = fc
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = fd
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fd
	Fn9233(m, b+6224, b+456, b+440)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = f
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	ph = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fe
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nK
	Fn10157(m, b+6224, b+424, 585440, 4537968)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = fg
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = af
	nL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = nL
	pi = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = af
	nM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = nN
	R = b + 408
	fh = *(*int64)(unsafe.Add(a, uint32(R)+8))
	fi = fh + -1
	if 3 < uint64(fi) {
		goto aO
	}
	switch base.I32_wrap_i64(fi) {
	default:
	case 1, 2:
		goto aO
	case 3:
		goto dL
	}
	fj = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(fj) {
		goto dM
	}
	fk = fj
dN:
	bm = fk
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bm
	nP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nQ
	S = b + 392
	fl = *(*int64)(unsafe.Add(a, uint32(S)+8))
	fm = fl + -1
	if 3 < uint64(fm) {
		goto aQ
	}
	switch base.I32_wrap_i64(fm) {
	default:
	case 1, 2:
		goto aQ
	case 3:
		goto dO
	}
	fn = *(*int64)(unsafe.Add(a, uint32(S)))
	if 18444492273895866367 < uint64(fn) {
		goto dP
	}
	fo = fn
dQ:
	bn = fo
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bn
	nS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nT
	T = b + 376
	fp = *(*int64)(unsafe.Add(a, uint32(T)+8))
	fq = fp + -1
	if 3 < uint64(fq) {
		goto aS
	}
	switch base.I32_wrap_i64(fq) {
	default:
	case 1, 2:
		goto aS
	case 3:
		goto dR
	}
	fr = *(*int64)(unsafe.Add(a, uint32(T)))
	if 18444492273895866367 < uint64(fr) {
		goto dS
	}
	fs = fr
dT:
	bo = fs
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bo
	nV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nW
	U = b + 360
	ft = *(*int64)(unsafe.Add(a, uint32(U)+8))
	fu = ft + -1
	if 3 < uint64(fu) {
		goto aU
	}
	switch base.I32_wrap_i64(fu) {
	default:
	case 1, 2:
		goto aU
	case 3:
		goto dU
	}
	fv = *(*int64)(unsafe.Add(a, uint32(U)))
	if 18444492273895866367 < uint64(fv) {
		goto dV
	}
	fw = fv
dW:
	bp = fw
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bp
	nY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nZ
	V = b + 344
	fx = *(*int64)(unsafe.Add(a, uint32(V)+8))
	fy = fx + -1
	if 3 < uint64(fy) {
		goto aW
	}
	switch base.I32_wrap_i64(fy) {
	default:
	case 1, 2:
		goto aW
	case 3:
		goto dX
	}
	fz = *(*int64)(unsafe.Add(a, uint32(V)))
	if 18444492273895866367 < uint64(fz) {
		goto dY
	}
	fA = fz
dZ:
	bq = fA
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bq
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n2
	W = b + 328
	fB = *(*int64)(unsafe.Add(a, uint32(W)+8))
	fC = fB + -1
	if 3 < uint64(fC) {
		goto aY
	}
	switch base.I32_wrap_i64(fC) {
	default:
	case 1, 2:
		goto aY
	case 3:
		goto d0
	}
	fD = *(*int64)(unsafe.Add(a, uint32(W)))
	if 18444492273895866367 < uint64(fD) {
		goto d1
	}
	fE = fD
d2:
	br = fE
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = br
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n9
	Fn9895(m, b+4016, b+312, b+296, b+280, 6, b+2888)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if oa != 1 {
		goto a0
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if ob != 1 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	pp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	pq = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_add(pp, pq)
E:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = oj
a1:
	fH = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fH
	fI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fI
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fI
	Fn9233(m, b+6224, b+200, b+184)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
d3:
	ps = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = om
	*(*float64)(unsafe.Add(a, uint32(l0))) = ps
	goto c
db:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = f
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	oZ = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ee
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mi
	Fn10157(m, b+6224, b+984, 585392, 4537896)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = ef
	mj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mk
	Fn9920(m, b+6224, b+968)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ab
	ml = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ml
	o0 = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eh
	K = b + 952
	ej = *(*int64)(unsafe.Add(a, uint32(K)+8))
	ek = ej + -1
	if 3 < uint64(ek) {
		goto a2
	}
	switch base.I32_wrap_i64(ek) {
	default:
	case 1, 2:
		goto a2
	case 3:
		goto d4
	}
	el = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18444492273895866367 < uint64(el) {
		goto d5
	}
	em = el
d6:
	bg = em
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bg
	mn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mo
	L = b + 936
	en = *(*int64)(unsafe.Add(a, uint32(L)+8))
	eo = en + -1
	if 3 < uint64(eo) {
		goto a4
	}
	switch base.I32_wrap_i64(eo) {
	default:
	case 1, 2:
		goto a4
	case 3:
		goto d7
	}
	ep = *(*int64)(unsafe.Add(a, uint32(L)))
	if 18444492273895866367 < uint64(ep) {
		goto d8
	}
	eq = ep
d9:
	bh = eq
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bh
	mq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mr
	N = b + 920
	er = *(*int64)(unsafe.Add(a, uint32(N)+8))
	es = er + -1
	if 3 < uint64(es) {
		goto a6
	}
	switch base.I32_wrap_i64(es) {
	default:
	case 1, 2:
		goto a6
	case 3:
		goto ea
	}
	et = *(*int64)(unsafe.Add(a, uint32(N)))
	if 18444492273895866367 < uint64(et) {
		goto eb
	}
	eu = et
ec:
	bi = eu
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bi
	mt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mu
	O = b + 904
	ev = *(*int64)(unsafe.Add(a, uint32(O)+8))
	ew = ev + -1
	if 3 < uint64(ew) {
		goto a8
	}
	switch base.I32_wrap_i64(ew) {
	default:
	case 1, 2:
		goto a8
	case 3:
		goto ed
	}
	ex = *(*int64)(unsafe.Add(a, uint32(O)))
	if 18444492273895866367 < uint64(ex) {
		goto ee
	}
	ey = ex
ef:
	bj = ey
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bj
	mw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mx
	P = b + 888
	ez = *(*int64)(unsafe.Add(a, uint32(P)+8))
	eA = ez + -1
	if 3 < uint64(eA) {
		goto ba
	}
	switch base.I32_wrap_i64(eA) {
	default:
	case 1, 2:
		goto ba
	case 3:
		goto eg
	}
	eB = *(*int64)(unsafe.Add(a, uint32(P)))
	if 18444492273895866367 < uint64(eB) {
		goto eh
	}
	eC = eB
ei:
	bk = eC
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bk
	mz = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mA
	Q = b + 872
	eD = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	eE = eD + -1
	if 3 < uint64(eE) {
		goto bc
	}
	switch base.I32_wrap_i64(eE) {
	default:
	case 1, 2:
		goto bc
	case 3:
		goto ej
	}
	eF = *(*int64)(unsafe.Add(a, uint32(Q)))
	if 18444492273895866367 < uint64(eF) {
		goto ek
	}
	eG = eF
el:
	bl = eG
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bl
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mH
	Fn9895(m, b+4048, b+856, b+840, b+824, 6, b+3224)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4056))
	if aH < 6 {
		goto F
	}
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+4048))
	if base.B2i32(aH == 7)&base.B2i32(base.I32_trunc_sat_f64_u(o7) == 0) != 0 {
		goto F
	}
	if aH|128 == 195 {
		goto F
	}
	eH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = mJ
	eI = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eH
	Fn9293(m, b+4032, b+808, b+792)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
em:
	eJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eJ
	eK = 4693329635872604160
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eJ
	mM = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mN
	Fn9233(m, b+4016, b+776, b+760)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4024))
	if aI < 6 {
		goto G
	}
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	if base.B2i32(aI == 7)&base.B2i32(base.I32_trunc_sat_f64_u(o8) == 0) != 0 {
		goto G
	}
	if aI|128 == 195 {
		goto G
	}
	eL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = eL
	mO = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mP
	eM = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eL
	Fn9293(m, b+4000, b+744, b+728)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
en:
	eN = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eN
	eO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eO
	mS = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eO
	Fn9233(m, b+6224, b+712, b+696)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	eP = mU
	gc = o9
	goto dc
be:
	bg = ej<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f6)) | -2251799813685248
	goto a3
a2:
	o1 = *(*float64)(unsafe.Add(a, uint32(K)))
	f6 = o1
	goto be
d4:
	an = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_ge(an, float64(0)) == 0 {
		goto eo
	}
	if base.F64_lt(an, float64(4.294967296e+09)) != 0 {
		f6 = an
		goto be
	}
eo:
	mm = Fn9997(m, an)
	a = m.M
	bg = mm
	goto a3
d5:
	em = 9221120237041090560
	goto d6
bf:
	bh = en<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f7)) | -2251799813685248
	goto a5
a4:
	o2 = *(*float64)(unsafe.Add(a, uint32(L)))
	f7 = o2
	goto bf
d7:
	ao = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_ge(ao, float64(0)) == 0 {
		goto ep
	}
	if base.F64_lt(ao, float64(4.294967296e+09)) != 0 {
		f7 = ao
		goto bf
	}
ep:
	mp = Fn9997(m, ao)
	a = m.M
	bh = mp
	goto a5
d8:
	eq = 9221120237041090560
	goto d9
bg:
	bi = er<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f8)) | -2251799813685248
	goto a7
a6:
	o3 = *(*float64)(unsafe.Add(a, uint32(N)))
	f8 = o3
	goto bg
ea:
	ap = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_ge(ap, float64(0)) == 0 {
		goto eq
	}
	if base.F64_lt(ap, float64(4.294967296e+09)) != 0 {
		f8 = ap
		goto bg
	}
eq:
	ms = Fn9997(m, ap)
	a = m.M
	bi = ms
	goto a7
eb:
	eu = 9221120237041090560
	goto ec
bh:
	bj = ev<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f9)) | -2251799813685248
	goto a9
a8:
	o4 = *(*float64)(unsafe.Add(a, uint32(O)))
	f9 = o4
	goto bh
ed:
	aq = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_ge(aq, float64(0)) == 0 {
		goto er
	}
	if base.F64_lt(aq, float64(4.294967296e+09)) != 0 {
		f9 = aq
		goto bh
	}
er:
	mv = Fn9997(m, aq)
	a = m.M
	bj = mv
	goto a9
ee:
	ey = 9221120237041090560
	goto ef
bi:
	bk = ez<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ga)) | -2251799813685248
	goto bb
ba:
	o5 = *(*float64)(unsafe.Add(a, uint32(P)))
	ga = o5
	goto bi
eg:
	ar = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.F64_ge(ar, float64(0)) == 0 {
		goto es
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) != 0 {
		ga = ar
		goto bi
	}
es:
	my = Fn9997(m, ar)
	a = m.M
	bk = my
	goto bb
eh:
	eC = 9221120237041090560
	goto ei
bj:
	bl = eD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gb)) | -2251799813685248
	goto bd
bc:
	o6 = *(*float64)(unsafe.Add(a, uint32(Q)))
	gb = o6
	goto bj
ej:
	as = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_ge(as, float64(0)) == 0 {
		goto et
	}
	if base.F64_lt(as, float64(4.294967296e+09)) != 0 {
		gb = as
		goto bj
	}
et:
	mB = Fn9997(m, as)
	a = m.M
	bl = mB
	goto bd
ek:
	eG = 9221120237041090560
	goto el
F:
	mK = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = mL
	goto em
G:
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = mR
	goto en
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = f
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	pb = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = eS
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m2
	Fn9870(m, b+6224, b+168, b+152, b+136)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = eT
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = m3
	aJ = base.I32_wrap_i64(eT)
	if aJ < 6 {
		goto H
	}
	pc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	if base.B2i32(aJ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(pc) == 0) != 0 {
		goto H
	}
	if aJ|128 == 195 {
		goto H
	}
	eU = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = eU
	eV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eV
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eV
	Fn9293(m, b+6224, b+120, b+104)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = m7
eu:
	eW = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = eW
	eX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nb
	Fn9233(m, b+6224, b+88, b+72)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = eY
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = nc
	aK = base.I32_wrap_i64(eY)
	if aK < 6 {
		goto I
	}
	pd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if base.B2i32(aK == 7)&base.B2i32(base.I32_trunc_sat_f64_u(pd) == 0) != 0 {
		goto I
	}
	if aK|128 == 195 {
		goto I
	}
	eZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eZ
	e0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = e0
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e0
	Fn9293(m, b+6224, b+56, b+40)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ng
ev:
	e1 = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = e1
	e2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = e2
	nj = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e2
	Fn9233(m, b+6224, b+24, b+8)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto d3
dH:
	if eR == 0 {
		goto aL
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mZ
	hJ = Fn10003(m, b+632)
	a = m.M
	if hJ == 0 {
		goto aL
	}
	goto C
H:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = m9
	goto eu
I:
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ni
	goto ev
f:
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = nF
	goto dK
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 0
	goto f
dI:
	if g == 0 {
		goto aN
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nm
	hP = Fn10003(m, b+616)
	a = m.M
	if hP == 0 {
		goto aN
	}
	goto aM
D:
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = nw
	goto dJ
bk:
	bm = fh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gg)) | -2251799813685248
	goto aP
aO:
	pj = *(*float64)(unsafe.Add(a, uint32(R)))
	gg = pj
	goto bk
dL:
	at = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_ge(at, float64(0)) == 0 {
		goto ew
	}
	if base.F64_lt(at, float64(4.294967296e+09)) != 0 {
		gg = at
		goto bk
	}
ew:
	nO = Fn9997(m, at)
	a = m.M
	bm = nO
	goto aP
dM:
	fk = 9221120237041090560
	goto dN
bl:
	bn = fl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gh)) | -2251799813685248
	goto aR
aQ:
	pk = *(*float64)(unsafe.Add(a, uint32(S)))
	gh = pk
	goto bl
dO:
	au = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_ge(au, float64(0)) == 0 {
		goto ex
	}
	if base.F64_lt(au, float64(4.294967296e+09)) != 0 {
		gh = au
		goto bl
	}
ex:
	nR = Fn9997(m, au)
	a = m.M
	bn = nR
	goto aR
dP:
	fo = 9221120237041090560
	goto dQ
bm:
	bo = fp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gi)) | -2251799813685248
	goto aT
aS:
	pl = *(*float64)(unsafe.Add(a, uint32(T)))
	gi = pl
	goto bm
dR:
	av = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_ge(av, float64(0)) == 0 {
		goto ey
	}
	if base.F64_lt(av, float64(4.294967296e+09)) != 0 {
		gi = av
		goto bm
	}
ey:
	nU = Fn9997(m, av)
	a = m.M
	bo = nU
	goto aT
dS:
	fs = 9221120237041090560
	goto dT
bn:
	bp = ft<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gj)) | -2251799813685248
	goto aV
aU:
	pm = *(*float64)(unsafe.Add(a, uint32(U)))
	gj = pm
	goto bn
dU:
	aw = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_ge(aw, float64(0)) == 0 {
		goto ez
	}
	if base.F64_lt(aw, float64(4.294967296e+09)) != 0 {
		gj = aw
		goto bn
	}
ez:
	nX = Fn9997(m, aw)
	a = m.M
	bp = nX
	goto aV
dV:
	fw = 9221120237041090560
	goto dW
bo:
	bq = fx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gk)) | -2251799813685248
	goto aX
aW:
	pn = *(*float64)(unsafe.Add(a, uint32(V)))
	gk = pn
	goto bo
dX:
	ax = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_ge(ax, float64(0)) == 0 {
		goto eA
	}
	if base.F64_lt(ax, float64(4.294967296e+09)) != 0 {
		gk = ax
		goto bo
	}
eA:
	n0 = Fn9997(m, ax)
	a = m.M
	bq = n0
	goto aX
dY:
	fA = 9221120237041090560
	goto dZ
bp:
	br = fB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gl)) | -2251799813685248
	goto aZ
aY:
	po = *(*float64)(unsafe.Add(a, uint32(W)))
	gl = po
	goto bp
d0:
	ay = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.F64_ge(ay, float64(0)) == 0 {
		goto eB
	}
	if base.F64_lt(ay, float64(4.294967296e+09)) != 0 {
		gl = ay
		goto bp
	}
eB:
	n3 = Fn9997(m, ay)
	a = m.M
	br = n3
	goto aZ
d1:
	fE = 9221120237041090560
	goto d2
a0:
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = of
	Fn9558(m, b+4000, b+264, b+248)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4008))
	if aN < 6 {
		goto E
	}
	pr = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	if base.B2i32(aN == 7)&base.B2i32(base.I32_trunc_sat_f64_u(pr) == 0) != 0 {
		goto E
	}
	if aN|128 == 195 {
		goto E
	}
	fF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = fF
	og = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oh
	fG = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fF
	Fn9293(m, b+3984, b+232, b+216)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	goto a1
	goto a1
}
