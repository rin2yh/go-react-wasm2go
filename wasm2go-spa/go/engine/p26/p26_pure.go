package p26

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p25"
	"unsafe"
)

func Fn245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, b8, b, aA, aB, d, h, i, aC, aD, aE, b9, ca, n, cb, w int32
	var x, aF, cc, aG, aH, cd, ce, cf, cg, aI, ch, aJ, aK, ci, cj, ck int32
	var cl, cm, aL, cn, aM, aN, co, cp, cq, cr, cs, aO, aP, ct, cu, aQ int32
	var aa, ab, J, aR, cv, cw, aS, cx, aT, cy, aU, aV, c, g, f, aW int32
	var cz, cA, cB, cC, cD, cE, cF, cG, aX, cH, aY, aZ, cI, cJ, cK, cL int32
	var cM, cN, cO, a0, cP, a1, a2, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var a3, cZ, a4, a5, c0, c1, c2, c3, c4, c5, c6, c7, a6, ac, j, a7 int32
	var ad, c8, ae, c9, da, af, k, a8, ag, db, K, z, dc, p, a9, ba int32
	var dd, T, L, A, de, q, bb, bc, df, U, dg, N, B, dh, r, bd int32
	var be, di, V, dj, dk, dl, O, C, dm, s, bf, bg, dn, W, do, P int32
	var D, dp, t, bh, bi, dq, Q, dr, R, E, ds, u, bj, bk, dt, X int32
	var du, dv, dw, dx, bl, ah, ai, bm, dy, F, G, dz, dA, bn, bo, aj int32
	var bp, bq, dB, ak, dC, dD, dE, dF, dG, dH, dI int32
	var br, o, e, dJ, bs, bt, bu, H, bv, al, bw, am, bx, dK, an, by float64
	var bz, dL, y, bA, ao, bB, dM, dN, dO, dP, ap, bC, dQ, dR, dS, dT float64
	var bD, bE, dU, dV, dW, dX, aq, Y, bF, dY, dZ, d0, d1, ar, bG, d2 float64
	var d3, d4, d5, d6, bH, d7, d8, d9, ea, Z, bI, I, bJ, as, bK, eb float64
	var l, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, ey, bL, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, bM, eN, eO, at, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, bN, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, bO, fn int64
	var fo, bP, au, bQ, fp, fq, bR, fr, fs, ft, fu, fv, av, bS, fw, fx int64
	var bT, fy, fz, fA, fB, fC, aw, fD, fE, fF, ax, bU, fG, fH, bV, fI int64
	var fJ, fK, fL, fM, fN, fO, S, fP, fQ, fR, ay, bW, fS, fT, bX, fU int64
	var fV, fW, fX, fY, bY, fZ, f0, f1, bZ, b0, f2, f3, b1, f4, f5, f6 int64
	var f7, f8, f9, ga, az, b2, gb, gc, b3, gd, ge, gf, gg, gh, b4, b5 int64
	var gi, gj, gk, gl, gm, b6, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var b7 int64
	_, _, _, _, _, _ = cs, cu, cv, cK, cM, c2
	v = 0
	b8 = m.G0
	b = b8 - 1424
	m.G0 = b
	aA = -1
	br = float64(0)
	aB = v
	d = v
	h = v
	i = v
	aC = v
	aD = v
	aE = v
H:
	if aA == 1 {
		e = br
		c = aB
		g = aC
		f = aD
		aW = aE
		goto o
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = l
	o = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = o
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ca + l1
	*(*int64)(unsafe.Add(a, uint32(n)+2136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	cb = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+2144)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = n
	w = b + 1304
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = w
	x = b + 1320
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = o
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if aF == b9 {
		goto p
	}
	if uint32(l1) < uint32(aF) {
		goto I
	}
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = int32(uint32(l1) >> 5)
	aH = cc + aG&134217472 + aG&224
	ec = *(*int64)(unsafe.Add(a, uint32(aH)))
	ed = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	if ec&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ed^-1) == 0 {
		goto p
	}
I:
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(l1)>>9)))) = uint8(ce)
p:
	cf = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+2160)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(n)+2152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = o
	cg = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if aI == cg {
		goto q
	}
	if uint32(l1) < uint32(aI) {
		goto J
	}
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = int32(uint32(l1) >> 5)
	aK = ch + aJ&134217472 + aJ&224
	ee = *(*int64)(unsafe.Add(a, uint32(aK)))
	ef = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if ee&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ef^-1) == 0 {
		goto q
	}
J:
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(l1)>>9)))) = uint8(cj)
q:
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = o
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eh
	Fn233(m, b+1104, l1, b+792)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+2496)) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(n)+2488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = o
	cm = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if aL == cm {
		goto r
	}
	if uint32(l1) < uint32(aL) {
		goto K
	}
	cn = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = int32(uint32(l1) >> 5)
	aN = cn + aM&134217472 + aM&224
	ei = *(*int64)(unsafe.Add(a, uint32(aN)))
	ej = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	if ei&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ej^-1) == 0 {
		goto r
	}
K:
	co = *(*int32)(unsafe.Add(a, _consts[3]))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(l1)>>9)))) = uint8(cp)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = o
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2480)) = uint8(cq)
	*(*int64)(unsafe.Add(a, uint32(n)+2472)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = o
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = el
	Fn2612(m, b+1312, b+776, 4488, 1359584)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = 0
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = aO + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = aP
	em = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = en
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	if aO < ct {
		aT = aP
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = o
	cu = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if aQ <= aa {
		aR = aa
		goto L
	}
	ab = aa
M:
	if ab != 0 {
		goto N
	}
	J = 8
O:
	if J < aQ {
		ab = J
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = J
	aR = J
L:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = Fn906(m, cw, aR*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = aS
	if aS != 0 {
		goto P
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 1424
	return
Q:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto c
u:
	goto Q
a:
	dA = int32(m.ExcTag)
	gx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dA == 0 {
		goto R
	}
	m.ExcPending = 1
S:
	return
o:
	if aW != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eo
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	dJ = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	er = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ep
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ey
	Fn708(m, b+1088, l1, b+664, b+648, b+632, b+616, b+600)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(bL+-1) {
		goto U
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto v
	}
w:
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = c3 + -1
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c4 != 9 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e8
	Fn1099(m, b+1040, b+472)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fa
W:
	ff = *(*int64)(unsafe.Add(a, uint32(f)))
	if ff != 1 {
		goto X
	}
	a6 = b + 1312
Y:
	H = *(*float64)(unsafe.Add(a, uint32(a6)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	j = i
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
aa:
	if a7&32768 == 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	am = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = base.I64_extend_i32_u(ad) & 255
	if 1 < uint32((ad+-1)&255) {
		goto ac
	}
	bx = float64(0)
	if base.F64_gt(am, bx)|base.F64_lt(am, bx) != 1 {
		goto d
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	F = d
	G = h
b:
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gw
	Fn244(m, b+832, l1, b+40, b+24)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto u
s:
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = cy + aT*164 + -164
	aV = b + 812
	if aV == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	e = o
	c = n
	g = w
	f = x
	aW = 0
	goto o
P:
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = cx
	goto s
N:
	J = ab << 1
	goto O
ad:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = cN + -1
	eN = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eN
	eO = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eO
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if at != 7 {
		goto ae
	}
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto af
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = bu
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	cO = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a0 == cO {
		goto e
	}
	if uint32(l1) < uint32(a0) {
		goto ag
	}
	cP = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = int32(uint32(l1) >> 5)
	a2 = cP + a1&134217472 + a1&224
	eP = *(*int64)(unsafe.Add(a, uint32(a2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if eP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eQ^-1) == 0 {
		goto e
	}
ag:
	cQ = *(*int32)(unsafe.Add(a, _consts[3]))
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(l1)>>9)))) = uint8(cR)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eS
	Fn2499(m, b+760)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto t
v:
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(cB)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eC
	Fn2612(m, b+1232, b+568, 69792, 1368872)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	eD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eG
	Fn227(m, b+1216, l1, b+552, b+536)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eK
	Fn235(m, b+1072, b+520, b+504)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = uint8(cF)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	cG = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	if aX == cG {
		goto y
	}
	if uint32(l1) < uint32(aX) {
		goto ah
	}
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = int32(uint32(l1) >> 5)
	aZ = cH + aY&134217472 + aY&224
	eL = *(*int64)(unsafe.Add(a, uint32(aZ)))
	eM = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if eL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eM^-1) == 0 {
		goto y
	}
ah:
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(l1)>>9)))) = uint8(cJ)
y:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = cL + -1
	goto c
U:
	if bL == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eA
	cA = Fn2487(m, b+584)
	a = m.M
	if cA == 0 {
		goto w
	}
	goto v
af:
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(cT)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eW
	Fn2612(m, b+1264, b+744, 69792, 1368944)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	eX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e0
	Fn227(m, b+1248, l1, b+728, b+712)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e4
	Fn235(m, b+1056, b+696, b+680)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 0
	cX = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = uint8(cX)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	cY = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a3 == cY {
		goto z
	}
	if uint32(l1) < uint32(a3) {
		goto ai
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = int32(uint32(l1) >> 5)
	a5 = cZ + a4&134217472 + a4&224
	e5 = *(*int64)(unsafe.Add(a, uint32(a5)))
	e6 = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	if e5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(e6^-1) == 0 {
		goto z
	}
ai:
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(l1)>>9)))) = uint8(c1)
z:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fc
	Fn2612(m, b+1024, b+488, 32800, 1369016)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fe
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fh
	Fn1001(m, b+1008, b+456)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a6 = b + 1008
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		ac = 0
		goto aj
	}
	bv = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), bv)), H)
	if base.F64_lt(al, float64(0)) != 0 {
		goto ak
	}
	bw = al
al:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bw))
aj:
	j = ac
	a7 = ac
	goto aa
ak:
	bw = base.F64_add(al, bv)
	goto al
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bY
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fZ
	Fn2612(m, b+1168, b+216, 69792, 1369088)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l5))) = f1
	bZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bZ
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b0
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f3
	P = b + 200
	D = b + 184
	dp = m.G0
	t = dp - 32
	m.G0 = t
	b1 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if b1 != 1 {
		goto am
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	d3 = *(*float64)(unsafe.Add(a, uint32(P)))
	d4 = *(*float64)(unsafe.Add(a, uint32(D)))
	Q = base.B2i32(f4 == 1) & base.F64_eq(d3, d4)
f:
	m.G0 = t + 32
	if Q == 0 {
		goto an
	}
	if Q != 0 {
		goto ao
	}
	bH = float64(1)
ap:
	Z = bH
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = Z
	bI = float64(0)
	if base.F64_gt(Z, bI)|base.F64_lt(Z, bI) != 1 {
		F = d
		G = k
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if du != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	Fn2501(m, 42, 67560)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto t
B:
	bG = float64(0)
	if base.F64_gt(ar, bG)|base.F64_lt(ar, bG) != 1 {
		F = d
		G = k
		goto b
	}
	goto A
g:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ay
	bW = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fT
	O = b + 248
	C = b + 232
	dm = m.G0
	s = dm - 32
	m.G0 = s
	bX = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if bX != ay {
		goto as
	}
	fU = *(*int64)(unsafe.Add(a, uint32(C)+8))
	dY = *(*float64)(unsafe.Add(a, uint32(O)))
	dZ = *(*float64)(unsafe.Add(a, uint32(C)))
	W = base.B2i32(fU == 1) & base.F64_eq(dY, dZ)
h:
	m.G0 = s + 32
	ar = base.F64_convert_i32_s(W)
	goto B
C:
	bF = float64(0)
	if base.F64_gt(Y, bF)|base.F64_lt(Y, bF) == 1 {
		ar = Y
		goto B
	}
	goto g
D:
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	S = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aq
	if uint64(S+-1) <= 1 {
		Y = aq
		goto C
	}
	if S == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fQ
	dk = Fn2487(m, b+312)
	a = m.M
	if dk == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fR
	dl = Fn2487(m, b+296)
	a = m.M
	if dl != 0 {
		goto A
	}
	F = d
	G = k
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fO
	Fn243(m, b+816, l1, b+8)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto u
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = e
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = base.I64_extend_i32_u(ae) & 255
	if 1 < uint32((ae+-1)&255) {
		goto at
	}
	by = float64(0)
	if base.F64_gt(an, by)|base.F64_lt(an, by) != 1 {
		goto i
	}
	ag = h
F:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	F = d
	G = ag
	goto b
d:
	fk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if fk != 1 {
		goto E
	}
	dK = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ne(dK, float64(1)) != 0 {
		goto E
	}
	goto x
ac:
	if ad&255 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fj
	c8 = Fn2487(m, b+440)
	a = m.M
	if c8 != 0 {
		goto x
	}
	goto d
au:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l2))) = bP
	db = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = bP
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	bQ = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bQ
	fp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fq
	K = b + 392
	z = b + 376
	dc = m.G0
	p = dc - 32
	m.G0 = p
	bR = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if bR != au {
		goto av
	}
	fr = *(*int64)(unsafe.Add(a, uint32(z)+8))
	dM = *(*float64)(unsafe.Add(a, uint32(K)))
	dN = *(*float64)(unsafe.Add(a, uint32(z)))
	T = base.B2i32(fr == 1) & base.F64_eq(dM, dN)
j:
	m.G0 = p + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	ap = base.F64_convert_i32_s(T)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ap
	bC = float64(0)
	if base.F64_gt(ap, bC)|base.F64_lt(ap, bC) != 0 {
		goto aw
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = av
	bS = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	fw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fx
	L = b + 360
	A = b + 344
	de = m.G0
	q = de - 32
	m.G0 = q
	bT = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if bT != av {
		goto ax
	}
	fy = *(*int64)(unsafe.Add(a, uint32(A)+8))
	dQ = *(*float64)(unsafe.Add(a, uint32(L)))
	dR = *(*float64)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(fy == 1) & base.F64_eq(dQ, dR)
k:
	m.G0 = q + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_s(U)
aw:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aw
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fD
	if 1 < uint64(aw+-1) {
		goto ay
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto l
	}
	goto D
i:
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bO
	bz = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bz
	if bO == 1 {
		y = bz
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fo
	Fn1001(m, b+992, b+408)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+992))
	y = dL
az:
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	k = h
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
aB:
	if a8&536870912 == 0 {
		goto au
	}
	ag = k
	goto F
at:
	if ae&255 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fm
	c9 = Fn2487(m, b+424)
	a = m.M
	if c9 != 0 {
		ag = h
		goto F
	}
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		af = 0
		goto aC
	}
	bA = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), bA)), y)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto aD
	}
	bB = ao
aE:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bB))
aC:
	k = af
	a8 = af
	goto aB
aD:
	bB = base.F64_add(ao, bA)
	goto aE
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ba = base.I32_wrap_i64(bR)
	if ba&-129 != 67 {
		goto aF
	}
	if a9&-129 == 67 {
		fs = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = fs
		ft = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = ft
		fu = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(p))) = fu
		fv = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fv
		dd = Fn2594(m, p+16, p)
		a = m.M
		T = dd
		goto j
	}
aF:
	if ba != a9 {
		T = 0
		goto j
	}
	dO = *(*float64)(unsafe.Add(a, uint32(K)))
	dP = *(*float64)(unsafe.Add(a, uint32(z)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(dO) == base.I32_trunc_sat_f64_u(dP))
	goto j
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bc = base.I32_wrap_i64(bT)
	if bc&-129 != 67 {
		goto aG
	}
	if bb&-129 == 67 {
		fz = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = fz
		fA = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(q))) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fC
		df = Fn2594(m, q+16, q)
		a = m.M
		U = df
		goto k
	}
aG:
	if bc != bb {
		U = 0
		goto k
	}
	dS = *(*float64)(unsafe.Add(a, uint32(L)))
	dT = *(*float64)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(dS) == base.I32_trunc_sat_f64_u(dT))
	goto k
l:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ax
	bU = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fH
	N = b + 280
	B = b + 264
	dh = m.G0
	r = dh - 32
	m.G0 = r
	bV = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if bV != ax {
		goto aH
	}
	fI = *(*int64)(unsafe.Add(a, uint32(B)+8))
	dU = *(*float64)(unsafe.Add(a, uint32(N)))
	dV = *(*float64)(unsafe.Add(a, uint32(B)))
	V = base.B2i32(fI == 1) & base.F64_eq(dU, dV)
m:
	m.G0 = r + 32
	Y = base.F64_convert_i32_s(V)
	goto C
ay:
	if aw == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fF
	dg = Fn2487(m, b+328)
	a = m.M
	if dg != 0 {
		goto D
	}
	goto l
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	be = base.I32_wrap_i64(bV)
	if be&-129 != 67 {
		goto aI
	}
	if bd&-129 == 67 {
		fJ = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = fJ
		fK = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = fK
		fL = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(r))) = fL
		fM = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = fM
		di = Fn2594(m, r+16, r)
		a = m.M
		V = di
		goto m
	}
aI:
	if be != bd {
		V = 0
		goto m
	}
	dW = *(*float64)(unsafe.Add(a, uint32(N)))
	dX = *(*float64)(unsafe.Add(a, uint32(B)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(dW) == base.I32_trunc_sat_f64_u(dX))
	goto m
as:
	bf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bg = base.I32_wrap_i64(bX)
	if bg&-129 != 67 {
		goto aJ
	}
	if bf&-129 == 67 {
		fV = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = fV
		fW = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = fW
		fX = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(s))) = fX
		fY = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = fY
		dn = Fn2594(m, s+16, s)
		a = m.M
		W = dn
		goto h
	}
aJ:
	if bg != bf {
		W = 0
		goto h
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(O)))
	d1 = *(*float64)(unsafe.Add(a, uint32(C)))
	W = base.B2i32(base.I32_trunc_sat_f64_u(d0) == base.I32_trunc_sat_f64_u(d1))
	goto h
am:
	bh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bi = base.I32_wrap_i64(b1)
	if bi&-129 != 67 {
		goto aK
	}
	if bh&-129 == 67 {
		f5 = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = f5
		f6 = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = f6
		f7 = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(t))) = f7
		f8 = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = f8
		dq = Fn2594(m, t+16, t)
		a = m.M
		Q = dq
		goto f
	}
aK:
	if bi != bh {
		Q = 0
		goto f
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(P)))
	d6 = *(*float64)(unsafe.Add(a, uint32(D)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(d5) == base.I32_trunc_sat_f64_u(d6))
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ga
	Fn2612(m, b+1152, b+168, 87784, 1369160)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = az
	b2 = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b2
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gc
	R = b + 152
	E = b + 136
	ds = m.G0
	u = ds - 32
	m.G0 = u
	b3 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if b3 != az {
		goto aL
	}
	gd = *(*int64)(unsafe.Add(a, uint32(E)+8))
	d7 = *(*float64)(unsafe.Add(a, uint32(R)))
	d8 = *(*float64)(unsafe.Add(a, uint32(E)))
	X = base.B2i32(gd == 1) & base.F64_eq(d7, d8)
n:
	m.G0 = u + 32
	Z = base.F64_convert_i32_s(X)
	goto aq
ao:
	bH = float64(0)
	goto ap
aL:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bk = base.I32_wrap_i64(b3)
	if bk&-129 != 67 {
		goto aM
	}
	if bj&-129 == 67 {
		ge = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(u))) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = gh
		dt = Fn2594(m, u+16, u)
		a = m.M
		X = dt
		goto n
	}
aM:
	if bk != bj {
		X = 0
		goto n
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(R)))
	ea = *(*float64)(unsafe.Add(a, uint32(E)))
	X = base.B2i32(base.I32_trunc_sat_f64_u(d9) == base.I32_trunc_sat_f64_u(ea))
	goto n
ar:
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b4
	b5 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	Fn1139(m, b+1120, b+120, b+104, -1554927784)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if gk != 1 {
		goto aN
	}
	bl = b + 1120
aO:
	I = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	ai = d
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
aQ:
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(bm | 16384)
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	Fn1531(m, b+1136, b+72, 32800, b+56, 1369232, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gs
	F = ai
	G = k
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gm
	Fn1001(m, b+848, b+88)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bl = b + 848
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1416)) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		ah = 0
		goto aR
	}
	bJ = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), bJ)), I)
	if base.F64_lt(as, float64(0)) != 0 {
		goto aS
	}
	bK = as
aT:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bK))
aR:
	ai = ah
	bm = ah
	goto aQ
aS:
	bK = base.F64_add(as, bJ)
	goto aT
R:
	bn = int32(gx)
	m.G0 = b
	bo = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = b + 812
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bq == 0 {
		goto G
	}
	if bp == 0 {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dB == bp {
		goto aU
	}
	ak = 0
aV:
	if ak != 0 {
		eb = *(*float64)(unsafe.Add(a, uint32(b)+1416))
		dC = *(*int32)(unsafe.Add(a, uint32(b)+1412))
		dD = *(*int32)(unsafe.Add(a, uint32(b)+1408))
		dE = *(*int32)(unsafe.Add(a, uint32(b)+1404))
		dF = *(*int32)(unsafe.Add(a, uint32(b)+1400))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+1396))
		dH = *(*int32)(unsafe.Add(a, uint32(b)+1392))
		aA = ak
		br = eb
		aB = dE
		d = dH
		h = dG
		i = dF
		aC = dD
		aD = dC
		aE = bo
		goto H
	}
	Fn20(m, aj, bo)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ak = bq
	goto aV
}
func Fn371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var x, b, y, z, k, l, n, A, B, o, C, p, D, E, F, G int32
	var H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, q, e, X, Y, h, Z, aa, c, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq int64
	var g, ar, as, r, at, au, s int64
	var f, t, i, u, v, j, av, w float64
	_, _, _ = D, G, K
	x = m.G0
	b = x - 400
	m.G0 = b
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	Fn2612(m, b+384, b+272, 88008, 1221848)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if S == 1 {
		k = b + 384
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	Fn1001(m, b+368, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = b + 368
h:
	f = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
j:
	if n&67108864 == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	Fn2612(m, b+368, b+240, 87840, 1221920)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+368))
	q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l5))) = v
	if base.I32_wrap_i64(q) != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
k:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	o = B + 596
	e = 0
d:
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn2612(m, b+352, b+224, 87784, 1221992)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if h != 1 {
		goto l
	}
	if base.F64_eq(j, float64(4)) != 0 {
		goto e
	}
	if base.F64_eq(j, float64(22)) != 0 {
		goto f
	}
g:
	if e == 6 {
		goto m
	}
	K = Fn2579(m, o, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn371(m, b+352, b+208, l2, b+192, b+176, b+160, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
n:
	g = 6
b:
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn2612(m, b+352, b, 87808, 1222136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+352))
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l5))) = w
	if base.I32_wrap_i64(r) != 7 {
		e = g
		goto d
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		e = g
		goto d
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P == 0 {
		goto o
	}
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
p:
	m.G0 = b + 400
	return
a:
	return
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		l = 0
		goto q
	}
	t = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), t)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto r
	}
	u = i
s:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
q:
	n = l
	goto j
r:
	u = base.F64_add(i, t)
	goto s
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn380(m, b+352, l2, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = e
	goto b
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn2612(m, b+352, b+128, 87936, 1222064)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if F != 7 {
		g = e
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(av) != 0 {
		g = e
		goto b
	}
	if e == 6 {
		goto t
	}
	G = Fn2579(m, o, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn371(m, b+352, b+112, l2, b+96, b+80, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
l:
	p = base.I32_trunc_sat_f64_u(j)
	D = base.B2i32(base.I32_wrap_i64(h) != 1)
	if base.I32_wrap_i64(h) != 1 {
		goto u
	}
	if p == 4 {
		goto e
	}
u:
	if base.I32_wrap_i64(h) != 1 {
		goto g
	}
	if p != 22 {
		goto g
	}
	goto f
o:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto p
}
func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, c, d, e int64
	var v float64
	f = m.G0
	b = f - 96
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn2612(m, b+80, b+48, 87840, 1220840)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = o
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 7 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto d
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn380(m, b+64, l1, b+32, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn2612(m, b+64, b, 87808, 1224224)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
		d = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l2))) = d
		goto b
	}
a:
	return
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 96
	return
}
func Fn380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bE, b, U, y, bF, z, bG, q, j, bH, e, V, W, bI, A, r int32
	var k, bJ, f, X, Y, bK, B, bL, s, l, bM, g, Z, aa, bN, t int32
	var bO, bP, ab, ac, bQ, bR, ad, D, E, u, ae, bS, bT, af, bU, ag int32
	var bV, ah, ai, aj, bW, bX, bY, bZ, ak, n, b0, b1, d, al, F, b2 int32
	var b3, b4, am, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, an, ao int32
	var cg, ch, ap, G, H, v, aq, ci, cj, ar, ck, as, cl, at, au, av int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, aw, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, ax, C, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, ay, az, cX, cY, aA, I, J, w int32
	var aB, cZ, c0, aC, c1, aD, c2, aE, aF, aG, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, aH, aI, K, aJ, aK, dd, L, de, df, dg int32
	var c, dh, di, o, N, aL, dj, dk, aM, dl, dm, dn, do, dp, O, aN int64
	var dq, dr, aO, ds, dt, du, dv, dw, dx, dy, aP, aQ, aR, aS, aT, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aU, dK, dL, dM, dN, P int64
	var Q, aV, dO, dP, dQ, aW, i, aX, aY, dR, dS, dT, dU, dV, aZ, a0 int64
	var p, a1, a2, a3, dW, dX, dY, dZ, a4, a5, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, a6, a7, a8, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, a9, ba, eK, eL, bb int64
	var bc, eM, eN, bd, be, eO, eP, eQ, eR, R, eS, eT, eU, eV, eW, bf int64
	var bg, eX, eY, eZ, e0, bh, bi, S, bj, bk, e1, e2, e3, e4, bl, bm int64
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bn, h, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, bo, fo, fp, bp, bq, fq, fr, fs, ft, fu, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, br, bs, fG, fH, fI, bt int64
	var x, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bu, bv, fV float64
	var fW, bw, T, bx, by, bz, bA, bB, fX, bC, bD float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bG, bP, bR, bS, cb, cf, ch, ci, co, cx, cQ, cW, cY, cZ, c6, df
	bE = m.G0
	b = bE - 1952
	m.G0 = b
	U = -1
	y = 0
H:
	switch U + -1 {
	case 0:
		aj = y
		goto o
	case 1:
		av = y
		goto p
	case 2:
		aG = y
		goto q
	default:
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = di
	Fn2612(m, b+1936, b+1144, 87784, 1220912)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	o = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if o != 1 {
		goto I
	}
	if base.F64_eq(x, float64(5)) != 0 {
		goto c
	}
	if base.F64_eq(x, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(x, float64(6)) != 0 {
		goto r
	}
	if base.F64_ne(x, float64(18)) != 0 {
		goto f
	}
J:
	cW = 0
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = ay + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = az
	cX = *(*int32)(unsafe.Add(a, _consts[5]))
	if ay < cX {
		aD = az
		goto s
	}
	cY = 0
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	if aA <= I {
		aB = I
		goto K
	}
	J = I
L:
	if J != 0 {
		goto M
	}
	w = 8
N:
	if w < aA {
		J = w
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = w
	aB = w
K:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn906(m, c0, aB*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = aC
	if aC != 0 {
		goto O
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 1952
	return
P:
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = dg + -1
	goto b
t:
	goto P
a:
	dc = int32(m.ExcTag)
	fI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dc == 0 {
		goto Q
	}
	m.ExcPending = 1
R:
	return
q:
	if aG != 0 {
		goto S
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fl
	Fn2612(m, b+1312, b+888, 87856, 1222496)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bo+-1) {
		goto T
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l3)))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto u
	}
v:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fF
	Fn2612(m, b+1888, b+824, 87856, 1224008)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bs
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = br
	Fn581(m, b+1264, b+808, b+792)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto t
g:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cS = *(*int32)(unsafe.Add(a, _consts[15]))
	cT = Fn2579(m, cS+596, l1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bn = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bn
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(cT)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fj
	Fn371(m, b+1376, b+72, l1, b+56, b+40, b+24, b+8)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
h:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = cR + -1
	goto w
i:
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eJ
	Fn2612(m, b+1568, b+344, 87856, 1221344)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a9
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eL
	Fn2612(m, b+1552, b+328, 87976, 1221416)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	Fn2612(m, b+1888, b+312, 72952, 1221488)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	switch cE {
	case 0:
		goto U
	default:
	case 7:
		goto V
	}
x:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eN
	Fn2612(m, b+1728, b+296, 67016, 1474208)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bd
	be = 4681500058988838912
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = be
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	Fn1682(m, b+1536, b+280, b+264, b+248)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = R
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eS
	if 1 < uint64(R+-1) {
		goto W
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto y
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
X:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e0
	Fn2612(m, b+1488, b+200, 72952, 1221632)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bh
	S = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if S == 0 {
		goto z
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ax = base.I32_trunc_sat_f64_u(fX)
	if S != 7 {
		goto Y
	}
	if ax == 0 {
		goto z
	}
Y:
	C = base.I32_wrap_i64(S)
	if C != 2 {
		goto Z
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 0
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if cN != 0 {
		goto ab
	}
	Fn2501(m, 42, 67560)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto g
A:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if cu != 0 {
		goto ac
	}
	Fn2501(m, 42, 67560)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto g
j:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eB
	Fn2612(m, b+1856, b+680, 87976, 1222280)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eD
	goto A
ad:
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ez
	Fn379(m, b+1168, l1, b+984, b+968)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
p:
	if av != 0 {
		goto ae
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eh
	Fn2612(m, b+1360, b+712, 87856, 1222208)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a6
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(a8+-1) {
		goto af
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l3)))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto B
	}
	goto j
r:
	cf = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = an + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = ao
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	if an < cg {
		as = ao
		goto C
	}
	ch = 0
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if ap <= G {
		aq = G
		goto ag
	}
	H = G
ah:
	if H != 0 {
		goto ai
	}
	v = 8
aj:
	if v < ap {
		H = v
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = v
	aq = v
ag:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = Fn906(m, cj, aq*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = ar
	if ar != 0 {
		goto ak
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if aj != 0 {
		goto al
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dJ
	Fn2612(m, b+1920, b+568, 87856, 1220984)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aU+-1) {
		goto am
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l3)))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto D
	}
	goto i
c:
	bP = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = ab + 1
	*(*int32)(unsafe.Add(a, _consts[4])) = ac
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if ab < bQ {
		ag = ac
		goto E
	}
	bR = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if ad <= D {
		ae = D
		goto an
	}
	E = D
ao:
	if E != 0 {
		goto ap
	}
	u = 8
aq:
	if u < ad {
		E = u
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = u
	ae = u
an:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	af = Fn906(m, bT, ae*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = af
	if af != 0 {
		goto ar
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = N
	aL = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aL
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	q = b + 1128
	j = b + 1112
	bH = m.G0
	e = bH - 32
	m.G0 = e
	aM = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aM != N {
		goto as
	}
	dl = *(*int64)(unsafe.Add(a, uint32(j)+8))
	fJ = *(*float64)(unsafe.Add(a, uint32(q)))
	fK = *(*float64)(unsafe.Add(a, uint32(j)))
	A = base.B2i32(dl == 1) & base.F64_eq(fJ, fK)
k:
	m.G0 = e + 32
	if A != 0 {
		goto at
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = O
	aN = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aN
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = O
	r = b + 1096
	k = b + 1080
	bJ = m.G0
	f = bJ - 32
	m.G0 = f
	aO = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if aO != O {
		goto au
	}
	ds = *(*int64)(unsafe.Add(a, uint32(k)+8))
	fN = *(*float64)(unsafe.Add(a, uint32(r)))
	fO = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(ds == 1) & base.F64_eq(fN, fO)
l:
	m.G0 = f + 32
	if B == 0 {
		goto ad
	}
at:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dy
	Fn2612(m, b+1216, b+1064, 87936, 1224152)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aQ
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aR
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aP
	s = b + 1048
	l = b + 1032
	bM = m.G0
	g = bM - 32
	m.G0 = g
	aT = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if aT != 1 {
		goto av
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l)+8))
	fR = *(*float64)(unsafe.Add(a, uint32(s)))
	fS = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(dz == 1) & base.F64_eq(fR, fS)
m:
	m.G0 = g + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_s(t)
	if t == 0 {
		goto b
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dH
	Fn379(m, b+1184, l1, b+1016, b+1000)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
I:
	z = base.I32_trunc_sat_f64_u(x)
	bG = base.B2i32(base.I32_wrap_i64(o) != 1)
	if base.I32_wrap_i64(o) != 1 {
		goto aw
	}
	if z == 5 {
		goto c
	}
aw:
	if base.I32_wrap_i64(o) != 1 {
		goto ax
	}
	if z == 26 {
		goto c
	}
ax:
	if base.I32_wrap_i64(o) != 1 {
		goto ay
	}
	if z == 6 {
		goto r
	}
ay:
	if base.I32_wrap_i64(o) != 1 {
		goto f
	}
	if z == 18 {
		goto J
	}
	goto f
as:
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = base.I32_wrap_i64(aM)
	if W&-129 != 67 {
		goto az
	}
	if V&-129 == 67 {
		dm = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = dm
		dn = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = dn
		do = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(e))) = do
		dp = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = dp
		bI = Fn2594(m, e+16, e)
		a = m.M
		A = bI
		goto k
	}
az:
	if W != V {
		A = 0
		goto k
	}
	fL = *(*float64)(unsafe.Add(a, uint32(q)))
	fM = *(*float64)(unsafe.Add(a, uint32(j)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(fL) == base.I32_trunc_sat_f64_u(fM))
	goto k
au:
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = base.I32_wrap_i64(aO)
	if Y&-129 != 67 {
		goto aA
	}
	if X&-129 == 67 {
		dt = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(f))) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dw
		bK = Fn2594(m, f+16, f)
		a = m.M
		B = bK
		goto l
	}
aA:
	if Y != X {
		B = 0
		goto l
	}
	fP = *(*float64)(unsafe.Add(a, uint32(r)))
	fQ = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(fP) == base.I32_trunc_sat_f64_u(fQ))
	goto l
av:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = base.I32_wrap_i64(aT)
	if aa&-129 != 67 {
		goto aB
	}
	if Z&-129 == 67 {
		dA = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(g))) = dC
		dD = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dD
		bN = Fn2594(m, g+16, g)
		a = m.M
		t = bN
		goto m
	}
aB:
	if aa != Z {
		t = 0
		goto m
	}
	fT = *(*float64)(unsafe.Add(a, uint32(s)))
	fU = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(base.I32_trunc_sat_f64_u(fT) == base.I32_trunc_sat_f64_u(fU))
	goto m
E:
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = bV + ag*164 + -164
	ai = b + 1164
	if ai == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	aj = 0
	goto o
ar:
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = bU
	goto E
ap:
	u = E << 1
	goto aq
aC:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = cc + -1
	d4 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d9
	Fn2612(m, b+1888, b+632, 4488, 1221776)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ef
	Fn711(m, b+1424, l1, b+616, b+600, b+584)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto w
D:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dN
	Fn2612(m, b+1680, b+536, 72952, 1221056)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	Fn2612(m, b+1664, b+520, 93416, 1221128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aV
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dO
	ak = base.I32_wrap_i64(aV)
	if ak != 33 {
		goto aD
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dQ
	n = b + 1648
	b0 = 0
	b1 = m.G0
	d = b1 - 48
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = *(*float64)(unsafe.Add(a, uint32(b+504)))
	F = al + base.I32_trunc_sat_f64_u(fV)
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b2 == b0 {
		goto aE
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b3 != 0 {
		goto aF
	}
aE:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aW
e:
	aY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aY
	dR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dR
	am = base.I32_wrap_i64(aY)
	if am == 33 {
		goto aG
	}
	if am != 6 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
F:
	m.G0 = d + 48
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dV
	b5 = Fn2593(m, b+488, 7560, 8)
	a = m.M
	T = base.F64_convert_i32_s(b5)
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = T
	if base.F64_eq(T, float64(0)) != 0 {
		goto aJ
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	Fn2612(m, b+1840, b+440, 93416, 1221200)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = p
	a1 = 4681500058988838912
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = p
	a2 = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = p
	a3 = 4681501708256280576
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a3
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	Fn2439(m, b+1872, b+424, b+408, b+392, b+376, b+360)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto h
am:
	if aU == 0 {
		goto i
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dL
	bX = Fn2487(m, b+552)
	a = m.M
	if bX == 0 {
		goto i
	}
	goto D
aD:
	if ak == 6 {
		goto aK
	}
	bw = float64(0)
aL:
	T = bw
	goto aI
aF:
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(al+b4)))
	if i == 0 {
		aX = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aX
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aX
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn2482(m, d+32, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
aH:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto F
aG:
	dS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dT
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	fW = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fW))
	goto F
aK:
	bw = float64(1)
	goto aL
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if b8 != 0 {
		goto aM
	}
	Fn2501(m, 42, 67560)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto g
aM:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a4
	a5 = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a5
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	Fn1531(m, b+1856, b+472, 98424, b+456, 1221272, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d3
	goto h
C:
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	at = cl + as*164 + -164
	au = b + 1164
	if au == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	av = 0
	goto p
ak:
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	as = ck
	goto C
ai:
	v = H << 1
	goto aj
aN:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = cp + -1
	ek = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ek
	el = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ep
	Fn2612(m, b+1888, b+776, 4488, 1222424)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ev
	Fn711(m, b+1328, l1, b+760, b+744, b+728)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 0
	goto A
af:
	if a8 == 0 {
		goto j
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ej
	cn = Fn2487(m, b+696)
	a = m.M
	if cn == 0 {
		goto j
	}
	goto B
ac:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eH
	Fn1531(m, b+1344, b+664, 93336, b+648, 1222352, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = cy + l1
	cz = 2
	*(*uint8)(unsafe.Add(a, uint32(aw)+912)) = uint8(cz)
	*(*int64)(unsafe.Add(a, uint32(aw)+904)) = 4607182418800017408
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = cA + -1
	goto b
U:
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		goto d
	}
	goto x
V:
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		goto d
	}
	goto x
y:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eW
	Fn2612(m, b+1504, b+216, 98424, 1221560)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bf
	goto X
W:
	if R == 0 {
		goto d
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eU
	cH = Fn2487(m, b+232)
	a = m.M
	if cH == 0 {
		goto d
	}
	goto y
Z:
	if C < 6 {
		goto n
	}
	if base.B2i32(ax == 0)&base.B2i32(C == 7) != 0 {
		goto n
	}
	if C|128 == 195 {
		goto n
	}
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bj
	bk = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bk
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	Fn1127(m, b+1856, b+184, b+168)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
aO:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bl
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e6
	Fn1168(m, b+1840, b+152, b+136)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e8
	Fn1703(m, b+1872, b+120)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto aa
n:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e4
	goto aO
ab:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fc
	Fn1531(m, b+1440, b+104, 98424, b+88, 1221704, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fe
	goto h
s:
	c2 = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = c2 + aD*164 + -164
	aF = b + 1164
	if aF == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = 0
	goto q
O:
	c1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = c1
	goto s
M:
	w = J << 1
	goto N
aP:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = c7 + -1
	fs = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fs
	ft = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fx
	Fn2612(m, b+1888, b+952, 4488, 1224080)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fD
	Fn711(m, b+1232, l1, b+936, b+920, b+904)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
u:
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bp
	Fn581(m, b+1296, b+856, b+840)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto t
T:
	if bo == 0 {
		goto v
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fp
	c4 = Fn2487(m, b+872)
	a = m.M
	if c4 == 0 {
		goto v
	}
	goto u
Q:
	aH = int32(fI)
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = b + 1164
	aK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aK == 0 {
		goto G
	}
	if aJ == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if dd == aJ {
		goto aQ
	}
	L = 0
aR:
	if L != 0 {
		goto aS
	}
	Fn20(m, K, aI)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	U = L
	y = aI
	goto H
G:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	L = aK
	goto aR
}
func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, D, bn, E, F, bo, bp, bq, br, bs, bt, bu, bv, G, bw, bx int64
	var H, by, bz, bA, bB, bC, bD, bE, bF, bG, q, bH, bI, I, bJ, bK int64
	var bL, bM, bN, J, bO, K, L, bP, bQ, bR, bS, bT, bU, N, O, bV int64
	var bW, P, bX, Q, bY, bZ, R, b0, b1, S, b2, b3, T, U, b4, V int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, W, cg, ch, X, ci int64
	var cj, Y, ck, cl, Z, cm, cn, aa, co, cp, ab, ac, cq, cr, ad, ae int64
	var cs, ct, af, ag, cu, cv, ah, ai, cw, cx, aj, ak, cy, cz, al, cA int64
	var cB, am, cC, cD, cE, an, cF, cG, cH, cI, cJ, cK, cL, cM, ao, cN int64
	var cO, cP, cQ, i, cR, cS, cT, cU, cV, ap, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, aq, c9, da, ar, as, db, dc, at, au int64
	var dd, de, av, aw, df, dg, ax, ay, dh, di, az, aA, dj, dk, aB, aC int64
	var aD, aE, aF, aG, aH, dl, dm, aI, dn, do, aJ, aK, dp, dq, aL, aM int64
	var dr, ds, dt, du, aN, dv, dw, dx, dy, aO, aP, aQ, r, s, aR, aS int64
	var dz, dA, aT, aU, dB, dC, dD, dE, aV, aW, aX, dF, dG, dH, dI, dJ int64
	var t, u, v, w, dK, dL, dM, dN, dO, dP, aY int64
	var dQ, b, h, d, dR, dS, x, dT, dU, dV, dW, dX, dY, dZ, aZ, d0 int32
	var d1, d2, y, d3, d4, z, d5, d6, d7, d8, d9, ea, A, eb, ec, ed int32
	var ee, j, e, ef, eg, eh, a0, ei, ej, ek, el, em, a1, en, eo, ep int32
	var a2, eq, er, es, et, eu, a3, ev, a4, a5, B, k, ew, ex, ey, ez int32
	var l, eA, eB, n, a6, a7, a8, g, eC, eD, a9, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, o, f, eM, eN, eO, ba, eP, eQ, eR, eS, bb, eT, eU int32
	var eV, bc, eW, eX, eY, eZ, C, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc int32
	var fd, p, fe, bd, be, bf, bg, bh, bi, ff, fg, fh, fi, fj, fk, fl float64
	var fm, fn, fo, fp, bj, bk, fq, fr, fs, ft, fu, fv, fw, bl, bm, fx float64
	c = 0
	dQ = m.G0
	b = dQ - 2192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	fd = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = D
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bn
	Fn2612(m, b+2096, b+1504, 72296, 1303424)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = E
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bt
	Fn1689(m, b+2176, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	fe = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = fe
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(x) & 255
	if 1 < uint32((x+-1)&255) {
		goto u
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto n
	}
d:
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fc == 0 {
		goto v
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
g:
	m.G0 = b + 2192
	return
a:
	return
n:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(G+-1) {
		goto w
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l4)))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto o
	}
	goto d
u:
	if x&255 == 0 {
		goto d
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bv
	dT = Fn2487(m, b+1424)
	a = m.M
	if dT == 0 {
		goto d
	}
	goto n
o:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(H+-1) {
		goto x
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l5)))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto p
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4679754584279744512
y:
	q = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = q
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bH
	if q == 0 {
		goto q
	}
	if q != 7 {
		goto z
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.I32_trunc_sat_f64_u(ff) == 0 {
		goto q
	}
z:
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bI
	fg = *(*float64)(unsafe.Add(a, uint32(d)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = fg
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[15]))
	aZ = dZ + 207
	d0 = Fn2579(m, aZ, dY)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(d0)
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bN
	Fn1694(m, b+2144, b+1344, b+1328, b+1312)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = J
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bO
	y = base.I32_wrap_i64(J)
	if y < 6 {
		goto i
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fh) == 0) != 0 {
		goto i
	}
	if y|128 == 195 {
		goto i
	}
	K = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = L
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	Fn1127(m, b+2176, b+1296, b+1280)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bS
A:
	N = 4681901930488791040
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = O
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bW
	Fn1168(m, b+2176, b+1264, b+1248)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = P
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bX
	z = base.I32_wrap_i64(P)
	if z < 6 {
		goto j
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fi) == 0) != 0 {
		goto j
	}
	if z|128 == 195 {
		goto j
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Q
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bZ
	R = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Q
	Fn1127(m, b+2080, b+1232, b+1216)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
B:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = S
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b3
	T = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = S
	Fn1168(m, b+2016, b+1200, b+1184)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if U == 0 {
		goto r
	}
	if U != 7 {
		goto C
	}
	fj = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(fj) == 0 {
		goto r
	}
C:
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b4
	fk = *(*float64)(unsafe.Add(a, uint32(d)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = fk
	d7 = Fn2579(m, aZ, 0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(d7)
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	Fn1694(m, b+2000, b+1168, b+1152, b+1136)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if ca != 1 {
		goto s
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if cb != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	fm = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_add(fl, fm)
k:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cj
D:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Y
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cl
	Z = 4681472571198144512
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Fn1168(m, b+2032, b+1056, b+1040)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cn
	j = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if j|128 != 195 {
		goto c
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	e = h + base.I32_trunc_sat_f64_u(fo)
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ef + -6 {
	case 0:
		goto E
	default:
	case 6:
		goto F
	case 7:
		goto G
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = p
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	fp = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = am
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cE
	Fn1686(m, b+1728, b+816, b+800)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(an+-1) {
		goto H
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto l
	}
	goto d
w:
	if G == 0 {
		goto d
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bx
	dU = Fn2487(m, b+1408)
	a = m.M
	if dU == 0 {
		goto d
	}
	goto o
p:
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bB
	Fn2612(m, b+2128, b+1376, 72896, 1303496)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if bC&4294967167 != 67 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bE
	Fn2612(m, b+2112, b+1360, 72896, 1303568)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bG
	goto y
x:
	if H == 0 {
		goto h
	}
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bz
	dV = Fn2487(m, b+1392)
	a = m.M
	if dV == 0 {
		goto h
	}
	goto p
r:
	Fn2501(m, 42, 68376)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 68376)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bU
	goto A
j:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b1
	goto B
s:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cf
	Fn1501(m, b+1984, b+1120, b+1104)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if A < 6 {
		goto k
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fn) == 0) != 0 {
		goto k
	}
	if A|128 == 195 {
		goto k
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = W
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ch
	X = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	Fn1127(m, b+1968, b+1088, b+1072)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto D
e:
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cB
	Fn176(m, b+1952, l1, b+832)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto c
E:
	if j != 195 {
		goto I
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a2 = eo
J:
	switch a2&65535 + -115 {
	case 0:
		goto K
	default:
		goto c
	case 4:
		goto L
	}
G:
	if j != 195 {
		goto M
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a1 = el
N:
	if a1 != 115 {
		goto c
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ag
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cv
	ah = 4681907977802743808
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ag
	en = Fn2594(m, b+960, b+944)
	a = m.M
	if en != 0 {
		goto e
	}
	goto c
F:
	if j != 195 {
		goto O
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	a0 = eg
P:
	switch a0&65535 + -97 {
	case 0:
		goto Q
	default:
		goto c
	case 15:
		goto R
	case 18:
		goto S
	}
O:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a0 = eh
	goto P
S:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ae
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ct
	af = 4681906878291116032
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ae
	ek = Fn2594(m, b+928, b+912)
	a = m.M
	if ek != 0 {
		goto e
	}
	goto c
R:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ac
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cr
	ad = 4681905778779488256
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ac
	ej = Fn2594(m, b+896, b+880)
	a = m.M
	if ej != 0 {
		goto e
	}
	goto c
Q:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aa
	co = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cp
	ab = 4681904679267860480
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	ei = Fn2594(m, b+864, b+848)
	a = m.M
	if ei != 0 {
		goto e
	}
	goto c
M:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a1 = em
	goto N
I:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a2 = ep
	goto J
K:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ak
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cz
	al = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ak
	er = Fn2594(m, b+1024, b+1008)
	a = m.M
	if er == 0 {
		goto c
	}
	goto e
L:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ai
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cx
	aj = 4681909627070185472
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	eq = Fn2594(m, b+992, b+976)
	a = m.M
	if eq != 0 {
		goto e
	}
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = p
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cH
	fq = *(*float64)(unsafe.Add(a, uint32(d)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = fq
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cJ
	a3 = b + 2176
	ev = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[23]))))
	B = a4 * 12
	k = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	ew = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	if uint32(ew) <= uint32(k) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))) = k + a5
	ex = *(*int32)(unsafe.Add(a, _consts[26]))
	ey = 7
	*(*uint8)(unsafe.Add(a, uint32(ex+int32(uint32(k)>>4)))) = uint8(ey)
	l = k
U:
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_convert_i32_u(l)
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	n = eB + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(ev)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(eA)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	a6 = l + 16
	a7 = 2147483647
	if uint32(a6) < uint32(a7) {
		goto V
	}
	a8 = a7
W:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a8
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cL
	fr = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	g = h + base.I32_trunc_sat_f64_u(fr)
	eC = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(eC)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681910726581813248
	fs = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = fs
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cM)
	eD = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(eD)
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if a9 != 0 {
		goto X
	}
	eE = Fn2581(m, 104424)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(eE)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cP
	Fn1456(m, b+2176, b+768, 1067264, b+752)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
Y:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cV
	Fn1689(m, l4, b+736, b+720, b+704, b+688)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = p
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	ft = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c0
	Fn1687(m, b+2176, b+672, b+656, b+640)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c2
	Fn2612(m, b+1936, b+624, 97888, 1303640)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c8
	Fn1682(m, b+1680, b+608, b+592, b+576)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if eL != 7 {
		goto d
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(fu) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if o|128 != 195 {
		goto b
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = h + base.I32_trunc_sat_f64_u(fv)
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	switch eM + -6 {
	case 0:
		goto Z
	default:
	case 6:
		goto aa
	case 7:
		goto ab
	}
b:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn2612(m, b+2176, b+224, 69736, 1303784)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = s
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	Fn1682(m, b+2048, b+208, b+192, b+176)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aT
	aU = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	Fn283(m, b+2176, l1, b+160, b+144, b+128)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	fx = *(*float64)(unsafe.Add(a, uint32(d)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = fx
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aV
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aW
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aX
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	Fn1685(m, b+2144, b+112, b+96, b+80)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	Fn2612(m, b+2176, b+64, 88264, 1303856)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn2612(m, b+2176, b+48, 97288, 1303928)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	Fn1682(m, b+2176, b+32, b+16, b)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto d
H:
	if an == 0 {
		goto l
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cG
	eu = Fn2487(m, b+784)
	a = m.M
	if eu != 0 {
		goto d
	}
	goto l
T:
	ez = Fn2503(m, a5, 7)
	a = m.M
	l = ez
	goto U
V:
	a8 = a6
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a9)
	goto Y
f:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn2612(m, b+2176, b+368, 97888, 1303712)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aE
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	C = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aG
	if C < 6 {
		goto m
	}
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fw) == 0) != 0 {
		goto m
	}
	if C|128 == 195 {
		goto m
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aH
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	aI = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	Fn1127(m, b+2176, b+352, b+336)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
ac:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aJ
	aK = 4681496210698141696
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dq
	Fn1168(m, b+1568, b+320, b+304)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aM
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	Fn1682(m, b+1552, b+288, b+272, b+256)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(aN+-1) {
		goto ad
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto t
	}
	goto b
ae:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aA
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dk
	aB = 4681904679267860480
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	eY = Fn2594(m, b+400, b+384)
	a = m.M
	if eY == 0 {
		goto b
	}
	goto f
Z:
	if o != 195 {
		goto af
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bc = eU
ag:
	switch bc&65535 + -115 {
	case 0:
		goto ah
	default:
		goto b
	case 4:
		goto ai
	}
ab:
	if o != 195 {
		goto aj
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bb = eR
ak:
	if bb != 115 {
		goto b
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = au
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = de
	av = 4681907977802743808
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	eT = Fn2594(m, b+496, b+480)
	a = m.M
	if eT != 0 {
		goto f
	}
	goto b
aa:
	if o != 195 {
		goto al
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ba = eN
am:
	switch ba&65535 + -97 {
	case 0:
		goto ae
	default:
		goto b
	case 15:
		goto an
	case 18:
		goto ao
	}
al:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ba = eO
	goto am
ao:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = as
	db = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dc
	at = 4681906878291116032
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	eQ = Fn2594(m, b+464, b+448)
	a = m.M
	if eQ != 0 {
		goto f
	}
	goto b
an:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aq
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = da
	ar = 4681905778779488256
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	eP = Fn2594(m, b+432, b+416)
	a = m.M
	if eP != 0 {
		goto f
	}
	goto b
aj:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	bb = eS
	goto ak
af:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	bc = eV
	goto ag
ah:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ay
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = di
	az = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	eX = Fn2594(m, b+560, b+544)
	a = m.M
	if eX == 0 {
		goto b
	}
	goto f
ai:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aw
	df = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dg
	ax = 4681909627070185472
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	eW = Fn2594(m, b+528, b+512)
	a = m.M
	if eW != 0 {
		goto f
	}
	goto b
m:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = do
	goto ac
t:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e4 == 0 {
		goto ap
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dy
	goto g
ad:
	if aN == 0 {
		goto b
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	e3 = Fn2487(m, b+240)
	a = m.M
	if e3 == 0 {
		goto b
	}
	goto t
ap:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto g
v:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto g
}
func Fn525(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cQ, cR, b, Q, ao, ap, R, B, cS, cT, cU, cV, c, cW, C, aq int32
	var ar, cX, as, cY, at, S, cZ, c0, au, c1, d, c2, av, c3, aw, ax int32
	var c4, c5, k, c6, c7, c8, c9, ay, da, az, aA, db, dc, dd, de, df int32
	var dg, aB, dh, aC, aD, di, dj, dk, dl, dm, dn, aE, do, aF, aG, dp int32
	var dq, dr, ds, T, t, dt, du, e, aH, U, dv, dw, dx, aI, dy, dz int32
	var dA, aJ, u, dB, dC, f, aK, V, dD, dE, dF, aL, dG, dH, dI, aM int32
	var dJ, aN, aO, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aP, dV int32
	var aQ, aR, dW, dX, dY, dZ, d0, aS, d1, aT, aU, d2, d3, d4, d5, d6 int32
	var d7, aV, aW, W, D, d8, d9, ea, eb, y, ec, aX, E, aY, aZ, ed int32
	var a0, ee, a1, a2, ef, eg, a3, a4, X, F, eh, ei, ej, ek, z, el int32
	var a5, G, a6, a7, em, a8, en, a9, ba, eo, ep, eq, er, es, bb, et int32
	var bc, bd, eu, ev, ew, H, ex, be, v, ey, ez, g, bf, Y, eA, eB int32
	var eC, bg, eD, eE, eF, eG, bh, eH, bi, bj, eI, eJ, eK, bk, w, eL int32
	var eM, h, bl, Z, eN, eO, eP, bm, eQ, eR, eS, eT, bn, eU, bo, bp int32
	var eV, eW, eX, eY, aa, eZ, bq, e0, br, bs, e1, e2, ab, e3, x, e4 int32
	var e5, i, bt, ac, e6, e7, e8, bu, e9, fa, fb, fc, fd, A, ad, fe int32
	var j, bv, ff, bw, ae, fg, fh, fi, fj, fk, fl, fm, bx, fn, by, bz int32
	var af, I, fo, fp, fq, fr, J, fs, ft, K, bA, bB, bC, fu, fv, fw int32
	var fx, fy, bD, fz, bE, bF, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var bG, fK, bH, bI, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var l, bJ, ag, gF, gG, gH, gI, gJ, gK, gL, gM, bK, gN, L, gO, gP int64
	var gQ, gR, gS, gT, bL, n, bM, bN, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, bO, o, bP, bQ, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var bR, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, bS, ho, bT, bU, hp int64
	var hq, bV, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, hG, N, hH, hI, bW, hJ, hK, hL, bX, p, bY, bZ, hM, hN, hO int64
	var hP, hQ, b0, hR, hS, O, b1, hT, hU, hV, hW, b2, hX, hY, hZ, b3 int64
	var q, b4, b5, h0, h1, h2, h3, h4, b6, h5, h6, P, b7, h7, h8, h9 int64
	var ia, b8, ib, ic, id, b9, ca, cb, ie, ig, cc, ih, ii, cd, r, ce int64
	var cf, ij, ik, il, im, in, io, ip, cg, iq, ir, is, ch, ci, cj, s int64
	var ck, cl, cm, cn, it, iu, iv, iw, ix, iy, co, cp, iz, iA, cq, cr int64
	var iB, iC, iD, iE, cs, iF, iG, iH, iI, ct, iJ, iK, iL, iM, iN, iO int64
	var iP, iQ, iR, iS, cu, cv, iT, iU, iV, iW, cw, cx, iX, iY, iZ, i0 int64
	var cy, cz, i1, i2, i3, i4, cA, cB, i5, i6, i7, i8, cC, cD, i9, ja int64
	var jb, jc, cE, cF, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int64
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int64
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, cG, j9 int64
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, cH int64
	var kk, kl, km, ah, kn, ko, cI, ai, kp, aj, kq, kr, ks, kt, cJ, ak float64
	var ku, kv, kw, cK, al, kx, ky, kz, kA, cL, am, cM, kB, kC, cN, cO float64
	var kD, kE, an, cP, kF float64
	cQ = 0
	l = 0
	cR = m.G0
	b = cR - 1504
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[23]))))
	R = ao * 12
	B = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	cS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	if uint32(cS) <= uint32(B) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24]))) = B + ap
	cT = *(*int32)(unsafe.Add(a, _consts[26]))
	cU = 37
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(B)>>4)))) = uint8(cU)
	c = B
H:
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cW+c))) = cQ
	C = c + 32
	aq = 0
I:
	ar = 0
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	as = cX + C
	*(*uint8)(unsafe.Add(a, uint32(as+-16))) = uint8(ar)
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(as+-24))) = bJ
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	at = cY + C
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(at+-8))) = bJ
	S = aq + 2
	if 24 != S {
		C = C + 32
		aq = S
		goto I
	}
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	au = c0 + c + S<<4
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(au)+16)) = uint8(cZ)
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c1+c)+4)) = 25
	d = Q + c
	kk = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = kk
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto h
	}
	c2 = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if av == c2 {
		goto h
	}
	if uint32(c) < uint32(av) {
		goto J
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = int32(uint32(c) >> 5)
	ax = c3 + aw&134217472 + aw&224
	gF = *(*int64)(unsafe.Add(a, uint32(ax)))
	gG = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	if gF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(gG^-1) == 0 {
		goto h
	}
J:
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c4+int32(uint32(c)>>9)))) = uint8(c5)
h:
	k = *(*int32)(unsafe.Add(a, _consts[15]))
	c6 = Fn2579(m, k+88, c)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(c8)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(c6)
	c9 = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if ay == c9 {
		goto p
	}
	if uint32(c) < uint32(ay) {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	az = int32(uint32(c) >> 5)
	aA = da + az&134217472 + az&224
	gH = *(*int64)(unsafe.Add(a, uint32(aA)))
	gI = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if gH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(gI^-1) == 0 {
		goto p
	}
K:
	db = *(*int32)(unsafe.Add(a, _consts[3]))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(c)>>9)))) = uint8(dc)
p:
	dd = Fn2579(m, k+89, c)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(df)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = base.F64_convert_i32_u(dd)
	dg = 0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB == dg {
		goto q
	}
	if uint32(c) < uint32(aB) {
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = int32(uint32(c) >> 5)
	aD = dh + aC&134217472 + aC&224
	gJ = *(*int64)(unsafe.Add(a, uint32(aD)))
	gK = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	if gJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(gK^-1) == 0 {
		goto q
	}
L:
	di = *(*int32)(unsafe.Add(a, _consts[3]))
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(c)>>9)))) = uint8(dj)
q:
	dk = Fn2579(m, k+90, c)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(dm)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = base.F64_convert_i32_u(dk)
	dn = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if aE == dn {
		goto r
	}
	if uint32(c) < uint32(aE) {
		goto M
	}
	do = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = int32(uint32(c) >> 5)
	aG = do + aF&134217472 + aF&224
	gL = *(*int64)(unsafe.Add(a, uint32(aG)))
	gM = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if gL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(gM^-1) == 0 {
		goto r
	}
M:
	dp = *(*int32)(unsafe.Add(a, _consts[3]))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(c)>>9)))) = uint8(dq)
r:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bK
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gN
	if base.I32_wrap_i64(bK) == 0 {
		goto N
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = L
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = L
	Fn1531(m, b+1472, b+1160, 70936, b+1144, 1089728, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gQ
	gR = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gR
	Fn2612(m, b+1488, b+1128, 70952, 1089800)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if T != 33 {
		goto O
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gT
	t = b + 1376
	dt = 0
	du = m.G0
	e = du - 48
	m.G0 = e
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	kl = *(*float64)(unsafe.Add(a, uint32(b+1112)))
	U = aH + base.I32_trunc_sat_f64_u(kl)
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if dv == dt {
		goto P
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if dw != 0 {
		goto Q
	}
P:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bL
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bL
b:
	bN = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bN
	gU = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gU
	aI = base.I32_wrap_i64(bN)
	if aI == 33 {
		goto R
	}
	if aI != 6 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665034322607079424
s:
	m.G0 = e + 48
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gY
	dy = Fn2593(m, b+1096, 7576, 6)
	a = m.M
	ah = base.F64_convert_i32_s(dy)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = ah
	if base.F64_eq(ah, float64(0)) != 0 {
		goto t
	}
	gZ = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gZ
	g0 = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g0
	Fn2612(m, b+1456, b+1080, 70952, 1089872)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g2
	Fn2612(m, b+1440, b+1064, 70968, 1089944)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aJ != 33 {
		goto U
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g4
	u = b + 1360
	dB = 0
	dC = m.G0
	f = dC - 48
	m.G0 = f
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	kn = *(*float64)(unsafe.Add(a, uint32(b+1048)))
	V = aK + base.I32_trunc_sat_f64_u(kn)
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if dD == dB {
		goto V
	}
	dE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dE != 0 {
		goto W
	}
V:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bO
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bO
c:
	bQ = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bQ
	g5 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g5
	aL = base.I32_wrap_i64(bQ)
	if aL == 33 {
		goto X
	}
	if aL != 6 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665034322607079424
u:
	m.G0 = f + 48
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g9
	dG = Fn2593(m, b+1032, 7560, 8)
	a = m.M
	ai = base.F64_convert_i32_s(dG)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ai
	if base.F64_eq(ai, float64(0)) != 0 {
		goto t
	}
	ha = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ha
	hb = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hb
	Fn2612(m, b+1344, b+936, 70952, 1090016)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hd
	kp = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = kp
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bR)
	if uint32(base.I32_wrap_i64(bR)) < 3 {
		goto i
	}
	dI = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if aM == dI {
		goto i
	}
	if uint32(c) < uint32(aM) {
		goto aa
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aN = int32(uint32(c) >> 5)
	aO = dJ + aN&134217472 + aN&224
	he = *(*int64)(unsafe.Add(a, uint32(aO)))
	hf = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	if he&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hf^-1) == 0 {
		goto i
	}
aa:
	dK = *(*int32)(unsafe.Add(a, _consts[3]))
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(dK+int32(uint32(c)>>9)))) = uint8(dL)
i:
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hh
	dM = Fn2579(m, k+85, c)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(dM)
	dO = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if dO == 0 {
		goto ab
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hl
	Fn1531(m, b+1424, b+920, 70936, b+904, 1090160, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
ac:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[23]))))
	W = aV * 12
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[24])))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
	if uint32(d8) <= uint32(D) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[24]))) = D + aW
	d9 = *(*int32)(unsafe.Add(a, _consts[26]))
	ea = 72
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(D)>>4)))) = uint8(ea)
	y = D
ae:
	ec = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aX + y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ec
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aY = y + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, aX+aY, int32(0), int32(32))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(Q+y))) = aZ
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(y)
	ed = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(ed)
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a0 == aZ {
		goto v
	}
	if uint32(c) < uint32(a0) {
		goto af
	}
	ee = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = int32(uint32(c) >> 5)
	a2 = ee + a1&134217472 + a1&224
	hB = *(*int64)(unsafe.Add(a, uint32(a2)))
	hC = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if hB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hC^-1) == 0 {
		goto v
	}
af:
	ef = *(*int32)(unsafe.Add(a, _consts[3]))
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(ef+int32(uint32(c)>>9)))) = uint8(eg)
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[23]))))
	X = a3 * 12
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	eh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	if uint32(eh) <= uint32(F) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24]))) = F + a4
	ei = *(*int32)(unsafe.Add(a, _consts[26]))
	ej = 72
	*(*uint8)(unsafe.Add(a, uint32(ei+int32(uint32(F)>>4)))) = uint8(ej)
	z = F
ah:
	el = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = a5 + z
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	a6 = z + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, a5+a6, int32(0), int32(32))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(Q+z))) = a7
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(z)
	em = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(em)
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a8 == a7 {
		goto w
	}
	if uint32(c) < uint32(a8) {
		goto ai
	}
	en = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = int32(uint32(c) >> 5)
	ba = en + a9&134217472 + a9&224
	hD = *(*int64)(unsafe.Add(a, uint32(ba)))
	hE = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if hD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hE^-1) == 0 {
		goto w
	}
ai:
	eo = *(*int32)(unsafe.Add(a, _consts[3]))
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(c)>>9)))) = uint8(ep)
w:
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+400)) = uint8(eq)
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 4607182418800017408
	er = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(er)
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = 0
	es = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	if bb == es {
		goto x
	}
	if uint32(c) < uint32(bb) {
		goto aj
	}
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = int32(uint32(c) >> 5)
	bd = et + bc&134217472 + bc&224
	hF = *(*int64)(unsafe.Add(a, uint32(bd)))
	hG = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if hF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hG^-1) == 0 {
		goto x
	}
aj:
	eu = *(*int32)(unsafe.Add(a, _consts[3]))
	ev = 1
	*(*uint8)(unsafe.Add(a, uint32(eu+int32(uint32(c)>>9)))) = uint8(ev)
x:
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(ew)
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = 4613937818241073152
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(H)
	N = 0
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = N
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = N
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = N
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = N
	hH = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hH
	hI = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hI
	Fn2612(m, b+1344, b+888, 70976, 1090448)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bW
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hJ
	be = base.I32_wrap_i64(bW)
	if be != 33 {
		goto ak
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hL
	v = b + 1328
	ey = 0
	ez = m.G0
	g = ez - 48
	m.G0 = g
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	ks = *(*float64)(unsafe.Add(a, uint32(b+872)))
	Y = bf + base.I32_trunc_sat_f64_u(ks)
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eA == ey {
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if eB != 0 {
		goto am
	}
al:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bX
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bX
d:
	bZ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bZ
	hM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = hM
	bg = base.I32_wrap_i64(bZ)
	if bg == 33 {
		goto an
	}
	if bg != 6 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665034322607079424
y:
	m.G0 = g + 48
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hQ
	eD = Fn2593(m, b+856, 7560, 8)
	a = m.M
	ak = base.F64_convert_i32_s(eD)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = ak
	if base.F64_ne(ak, float64(0)) != 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 7
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b0
	eE = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(eE)
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = b0
ar:
	eG = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	if bh == eG {
		goto j
	}
	if uint32(c) < uint32(bh) {
		goto as
	}
	eH = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = int32(uint32(c) >> 5)
	bj = eH + bi&134217472 + bi&224
	hT = *(*int64)(unsafe.Add(a, uint32(bj)))
	hU = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	if hT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hU^-1) == 0 {
		goto j
	}
as:
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(c)>>9)))) = uint8(eJ)
j:
	hV = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hV
	hW = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hW
	Fn2612(m, b+1344, b+824, 70992, 1090592)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b2
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hX
	bk = base.I32_wrap_i64(b2)
	if bk != 33 {
		goto at
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hZ
	w = b + 1312
	eL = 0
	eM = m.G0
	h = eM - 48
	m.G0 = h
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	kv = *(*float64)(unsafe.Add(a, uint32(b+808)))
	Z = bl + base.I32_trunc_sat_f64_u(kv)
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if eN == eL {
		goto au
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if eO != 0 {
		goto av
	}
au:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = b3
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = b3
e:
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b5
	h0 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = h0
	bm = base.I32_wrap_i64(b5)
	if bm == 33 {
		goto aw
	}
	if bm != 6 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665034322607079424
z:
	m.G0 = h + 48
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h4
	eQ = Fn2593(m, b+792, 7560, 8)
	a = m.M
	al = base.F64_convert_i32_s(eQ)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = al
	if base.F64_ne(al, float64(0)) != 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 7
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b6
	eR = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(eR)
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = b6
aA:
	eT = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	if bn == eT {
		goto k
	}
	if uint32(c) < uint32(bn) {
		goto aB
	}
	eU = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = int32(uint32(c) >> 5)
	bp = eU + bo&134217472 + bo&224
	h7 = *(*int64)(unsafe.Add(a, uint32(bp)))
	h8 = *(*int64)(unsafe.Add(a, uint32(bp)+16))
	if h7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(h8^-1) == 0 {
		goto k
	}
aB:
	eV = *(*int32)(unsafe.Add(a, _consts[3]))
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(eV+int32(uint32(c)>>9)))) = uint8(eW)
k:
	h9 = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h9
	ia = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ia
	Fn2612(m, b+1344, b+760, 71008, 1090736)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b8
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ib
	if base.I32_wrap_i64(b8) == 0 {
		goto aC
	}
	ic = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ic
	id = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = id
	Fn2612(m, b+1344, b+744, 71008, 1090808)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b9
aD:
	ky = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(cb)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = ky
	aa = base.I32_wrap_i64(cb)
	if uint32(aa) < 3 {
		goto l
	}
	eZ = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	if bq == eZ {
		goto l
	}
	if uint32(c) < uint32(bq) {
		goto aE
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[2]))
	br = int32(uint32(c) >> 5)
	bs = e0 + br&134217472 + br&224
	ie = *(*int64)(unsafe.Add(a, uint32(bs)))
	ig = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	if ie&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ig^-1) == 0 {
		goto l
	}
aE:
	e1 = *(*int32)(unsafe.Add(a, _consts[3]))
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(c)>>9)))) = uint8(e2)
l:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(ab)
	cc = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = cc
	e3 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(e3)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = 4617315517961601024
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = cc
	if aa != 33 {
		goto aF
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ii
	x = b + 1296
	e4 = 0
	e5 = m.G0
	i = e5 - 48
	m.G0 = i
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	kz = *(*float64)(unsafe.Add(a, uint32(b+728)))
	ac = bt + base.I32_trunc_sat_f64_u(kz)
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if e6 == e4 {
		goto aG
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if e7 != 0 {
		goto aH
	}
aG:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cd
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cd
f:
	cf = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cf
	ij = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ij
	bu = base.I32_wrap_i64(cf)
	if bu == 33 {
		goto aI
	}
	if bu != 6 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665034322607079424
A:
	m.G0 = i + 48
	im = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = in
	e9 = Fn2593(m, b+712, 7560, 8)
	a = m.M
	am = base.F64_convert_i32_s(e9)
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = am
	if base.F64_eq(am, float64(0)) != 0 {
		goto aL
	}
	fa = Fn2579(m, k+91, c)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	cM = base.F64_convert_i32_u(fa)
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cM
	cP = cM
aM:
	fI = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(fI)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = cP
	fJ = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	if bG == fJ {
		goto B
	}
	if uint32(c) < uint32(bG) {
		goto aN
	}
	fK = *(*int32)(unsafe.Add(a, _consts[2]))
	bH = int32(uint32(c) >> 5)
	bI = fK + bH&134217472 + bH&224
	iR = *(*int64)(unsafe.Add(a, uint32(bI)))
	iS = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	if iR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(iS^-1) == 0 {
		goto B
	}
aN:
	fL = *(*int32)(unsafe.Add(a, _consts[3]))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(fL+int32(uint32(c)>>9)))) = uint8(fM)
B:
	if ag&4294967295 == 0 {
		goto aO
	}
	cu = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cu
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cv
	iT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cv
	Fn1531(m, b+1344, b+472, 71216, b+456, 1092896, 1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iW
	cw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cw
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cx
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cx
	Fn1531(m, b+1344, b+440, 71248, b+424, 1092968, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i0
	cy = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cy
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cz
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cz
	Fn1531(m, b+1344, b+408, 71280, b+392, 1093040, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i4
	cA = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cA
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cB
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	Fn1531(m, b+1344, b+376, 71304, b+360, 1093112, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i8
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cC
	cD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cD
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	Fn1531(m, b+1344, b+344, 71336, b+328, 1093184, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jc
	cE = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cE
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cF
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cF
	Fn1531(m, b+1344, b+312, 71360, b+296, 1093256, 1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jg
	fT = Fn2579(m, k+96, 0)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(fT)
	fV = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if fV == 0 {
		goto aP
	}
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jk
	Fn1531(m, b+1344, b+280, 71400, b+264, 1093400, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jo
	fX = Fn2579(m, k+97, c)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(fX)
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if fZ == 0 {
		goto aQ
	}
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = js
	Fn1531(m, b+1344, b+248, 71432, b+232, 1093616, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jw
	f1 = Fn2579(m, k+98, c)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(f1)
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if f3 == 0 {
		goto aR
	}
	jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jA
	Fn1531(m, b+1344, b+216, 71584, b+200, 1093688, 1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jE
	f5 = Fn2579(m, k+99, c)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(f5)
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if f7 == 0 {
		goto aS
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jI
	Fn1531(m, b+1344, b+184, 71624, b+168, 1093760, 1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jM
	f9 = Fn2579(m, k+100, c)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(f9)
	gb = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gb == 0 {
		goto aT
	}
	jN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jQ
	Fn1531(m, b+1344, b+152, 71648, b+136, 1093832, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jU
	gd = Fn2579(m, k+101, c)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(gd)
	gf = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gf == 0 {
		goto aU
	}
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jY
	Fn1531(m, b+1344, b+120, 71680, b+104, 1093904, 1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j2
	gh = Fn2579(m, k+102, c)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(gh)
	gj = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gj == 0 {
		goto aV
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j6
	Fn1531(m, b+1344, b+88, 71712, b+72, 1094120, 1)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j8
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cG
	kF = *(*float64)(unsafe.Add(a, uint32(d)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = kF
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	Fn1531(m, b+1344, b+56, 71824, b+40, 1094192, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kf
	gm = Fn2579(m, k+103, c)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(gm)
	gp = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gp == 0 {
		goto aW
	}
	kg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kj
	Fn1531(m, b+1344, b+24, 71848, b+8, 1094336, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	m.G0 = b + 1504
	return
G:
	cV = Fn2503(m, ap, 37)
	a = m.M
	c = cV
	goto H
a:
	return
m:
	Fn2501(m, 42, 68104)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn2501(m, 42, 67560)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn2501(m, 42, 67560)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn2501(m, 42, 67560)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn2501(m, 42, 67560)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn2501(m, 42, 67560)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn2501(m, 42, 67560)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn2501(m, 42, 67560)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn2501(m, 42, 67560)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn2501(m, 42, 67560)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn2501(m, 42, 67560)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn2501(m, 42, 67560)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2501(m, 42, 67560)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2501(m, 42, 67560)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ah = base.F64_convert_i32_u(base.B2i32(2 < uint32(T&-5)) & base.B2i32(T&-129 != 67))
	goto T
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aH+dx)))
	if n == 0 {
		bM = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bM
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bM
		goto b
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
		goto b
	}
	if n&4398046511104 != 0 {
		Fn2482(m, e+32, n)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665051914793123840
	goto s
R:
	gV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gW
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	km = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(km))
	goto s
t:
	dQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if dQ != 0 {
		aj = float64(57568)
		goto aZ
	}
	dR = Fn1317(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aj = base.F64_convert_i32_u(dR)
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aj
	dT = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(dT)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aj
	dU = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if aP == dU {
		goto C
	}
	if uint32(c) < uint32(aP) {
		goto a0
	}
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = int32(uint32(c) >> 5)
	aR = dV + aQ&134217472 + aQ&224
	hm = *(*int64)(unsafe.Add(a, uint32(aR)))
	hn = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	if hm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hn^-1) == 0 {
		goto C
	}
a0:
	dW = *(*int32)(unsafe.Add(a, _consts[3]))
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(c)>>9)))) = uint8(dX)
C:
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bS
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ho
	Fn2612(m, b+1344, b+1016, 70968, 1090232)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bT
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hq
	Fn1693(m, b+1344, b+1000, b+984)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	kr = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = kr
	if uint32(base.I32_wrap_i64(bV)) < 3 {
		goto n
	}
	d0 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	if aS == d0 {
		goto n
	}
	if uint32(c) < uint32(aS) {
		goto a1
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = int32(uint32(c) >> 5)
	aU = d1 + aT&134217472 + aT&224
	hr = *(*int64)(unsafe.Add(a, uint32(aU)))
	hs = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	if hr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hs^-1) == 0 {
		goto n
	}
a1:
	d2 = *(*int32)(unsafe.Add(a, _consts[3]))
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d2+int32(uint32(c)>>9)))) = uint8(d3)
n:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hu
	d4 = Fn2579(m, k+86, c)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(d4)
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if d6 == 0 {
		goto aY
	}
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hy
	Fn1531(m, b+1344, b+968, 70936, b+952, 1090376, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hA
	goto ac
U:
	if aJ == 6 {
		goto a2
	}
	cI = float64(0)
a3:
	ai = cI
	goto Z
W:
	dF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aK+dF)))
	if o == 0 {
		bP = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = bP
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = bP
		goto c
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
		goto c
	}
	if o&4398046511104 != 0 {
		Fn2482(m, f+32, o)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
Y:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665051914793123840
	goto u
X:
	g6 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g7
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	ko = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ko))
	goto u
a2:
	cI = float64(1)
	goto a3
ad:
	eb = Fn2503(m, aW, 72)
	a = m.M
	y = eb
	goto ae
ag:
	ek = Fn2503(m, a4, 72)
	a = m.M
	z = ek
	goto ah
ak:
	if be == 6 {
		goto a4
	}
	cJ = float64(0)
a5:
	ak = cJ
	goto ap
am:
	eC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bf+eC)))
	if p == 0 {
		bY = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = bY
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bY
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2482(m, g+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
ao:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665051914793123840
	goto y
an:
	hN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hO
	Fn1283(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	kt = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kt))
	goto y
a4:
	cJ = float64(1)
	goto a5
aq:
	hR = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hR
	hS = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hS
	Fn2612(m, b+1344, b+840, 70976, 1090520)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = O
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = O
	ku = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = ku
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto j
	}
	goto ar
at:
	if bk == 6 {
		goto a6
	}
	cK = float64(0)
a7:
	al = cK
	goto ay
av:
	eP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(bl+eP)))
	if q == 0 {
		b4 = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = b4
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = b4
		goto e
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = q
		goto e
	}
	if q&4398046511104 != 0 {
		Fn2482(m, h+32, q)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
ax:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665051914793123840
	goto z
aw:
	h1 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = h2
	Fn1283(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	kw = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kw))
	goto z
a6:
	cK = float64(1)
	goto a7
az:
	h5 = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h5
	h6 = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h6
	Fn2612(m, b+1344, b+776, 70992, 1090664)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = P
	kx = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = kx
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto k
	}
	goto aA
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 0
	goto aD
aF:
	if aa == 6 {
		goto a8
	}
	cL = float64(0)
a9:
	am = cL
	goto aK
aH:
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r = *(*int64)(unsafe.Add(a, uint32(bt+e8)))
	if r == 0 {
		ce = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = ce
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = ce
		goto f
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = r
		goto f
	}
	if r&4398046511104 != 0 {
		Fn2482(m, i+32, r)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto f
aJ:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665051914793123840
	goto A
aI:
	ik = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = il
	Fn1283(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	kA = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kA))
	goto A
a8:
	cL = float64(1)
	goto a9
aL:
	io = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = io
	ip = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ip
	Fn2612(m, b+1344, b+696, 71128, 1092392)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cg
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iq
	if base.I32_wrap_i64(cg) == 0 {
		goto ba
	}
	ir = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ir
	is = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = is
	Fn2612(m, b+1344, b+680, 71128, 1092464)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ch
	A = b + 1280
	ad = b + 664
	fe = m.G0
	j = fe - 48
	m.G0 = j
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bv == 6 {
		goto bb
	}
	if bv != 33 {
		goto bc
	}
	ff = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	kB = *(*float64)(unsafe.Add(a, uint32(ad)))
	ae = bw + base.I32_trunc_sat_f64_u(kB)
	fg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if fg == ff {
		goto bd
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if fh != 0 {
		goto be
	}
bd:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = cj
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cj
g:
	cl = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cm
	*(*int64)(unsafe.Add(a, uint32(j))) = cm
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cl
	Fn1221(m, A, j)
	a = m.M
D:
	m.G0 = j + 48
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(cn+-1) {
		goto bf
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto E
	}
	goto m
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = an
	cP = an
	goto aM
ba:
	fG = Fn2579(m, k+93, c)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	an = base.F64_convert_i32_u(fG)
	goto F
bb:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	kC = *(*float64)(unsafe.Add(a, uint32(ad)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+base.I32_trunc_sat_f64_u(kC))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(fl)>>4) & 1)
	goto D
bc:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto D
be:
	fi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bw+fi)))
	if s == 0 {
		ck = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = ck
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = ck
		goto g
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = s
		goto g
	}
	if s&4398046511104 != 0 {
		Fn2482(m, j+32, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
E:
	bx = b + 1344
	fn = 4
	by = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by<<1)+uint32(_consts[23]))))
	af = by * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	fo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	if uint32(fo) <= uint32(I) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24]))) = I + bz
	fp = *(*int32)(unsafe.Add(a, _consts[26]))
	fq = 7
	*(*uint8)(unsafe.Add(a, uint32(fp+int32(uint32(I)>>4)))) = uint8(fq)
	J = I
bh:
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_convert_i32_u(J)
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[0]))
	K = ft + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(fn)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(fs)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bA = J + 16
	bB = 2147483647
	if uint32(bA) < uint32(bB) {
		goto bi
	}
	bC = bB
bj:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bC
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iy
	Fn2612(m, b+1344, b+632, 328, 1092536)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cp
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = co
	Fn1148(m, b+1344, b+616, b+600)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = -2251799813685248
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cr
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	Fn1718(m, b+1408, b+584, b+568, b+552, 0, b+1272)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iE
	Fn2612(m, b+1344, b+536, 71152, 1092608)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(cs)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = kD
	if uint32(base.I32_wrap_i64(cs)) < 3 {
		goto o
	}
	fy = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	if bD == fy {
		goto o
	}
	if uint32(c) < uint32(bD) {
		goto bk
	}
	fz = *(*int32)(unsafe.Add(a, _consts[2]))
	bE = int32(uint32(c) >> 5)
	bF = fz + bE&134217472 + bE&224
	iF = *(*int64)(unsafe.Add(a, uint32(bF)))
	iG = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	if iF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(iG^-1) == 0 {
		goto o
	}
bk:
	fA = *(*int32)(unsafe.Add(a, _consts[3]))
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(fA+int32(uint32(c)>>9)))) = uint8(fB)
o:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iI
	Fn2612(m, b+1344, b+520, 71168, 1092680)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ct
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iJ
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iK
	kE = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = kE
	if base.I32_wrap_i64(ct) == 0 {
		goto aX
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iO
	Fn1531(m, b+1344, b+504, 71184, b+488, 1092752, 1)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iQ
	fE = Fn2579(m, k+92, c)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	an = base.F64_convert_i32_u(fE)
	goto F
bf:
	if cn == 0 {
		goto m
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iu
	fm = Fn2487(m, b+648)
	a = m.M
	if fm == 0 {
		goto m
	}
	goto E
bg:
	fr = Fn2503(m, bz, 7)
	a = m.M
	J = fr
	goto bh
bi:
	bC = bA
	goto bj
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, z, N, n, O, P, Q, o, R, S, T, bh, bi, U, V, W int64
	var bj, bk, X, bl, bm, Y, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, Z, A, bz, bA, aa, ab, p, ac, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ad, bV int64
	var bW, ae, af, bX, bY, bZ, b0, b1, b2, ag, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, B, cd, ce, cf, cg, f, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, ah, ai, cz, aj int64
	var cA, cB, cC, cD, cE, ak, cF, g, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, al, am, cW, an, cX, cY, cZ, ao int64
	var c0, c1, h, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, ap, aq, di, ar, dj, dk, dl, as, dm, dn, do, dp, at int64
	var au, av, aw, ax, ay, dq, dr, ds, dt, du, dv, az, aA, aB, aC, C int64
	var D, dw, dx, dy, dz, E, dA, dB, dC, aD, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, aE, dN, dO, aF, aG, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, aH, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, aI, ek, el, em, en, eo, ep int64
	var eq, er, es int64
	var et, b, d, e, eu, ev, ew, aJ, ex, aK, aL, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, u, eO, eP, eQ, eR int32
	var eS, aM, i, aN, F, eT, eU, eV, aO, eW, eX, eY, eZ, G, t, e0 int32
	var aP, j, aQ, H, e1, e2, e3, aR, e4, e5, e6, e7, e8, I, aS, k int32
	var aT, J, e9, fa, fb, aU, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, v, fx, w, aV, fy int32
	var fz, fA, fB, aW, aX, K, x, fC, fD, fE, fF, q, fG, aY, y, aZ int32
	var fH, fI int32
	var a0, fJ, a1, a2, a3, a4, a5, a6, a7, fK, l, fL, fM, L, fN, r float64
	var fO, a8, a9, s, fP, ba, bb, bc, bd, fQ, fR, be, bf, fS, fT, bg float64
	_, _ = eO, e0
	c = 0
	et = m.G0
	b = et - 2048
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	if z != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(a0) != 0 {
		goto v
	}
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = N
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = n
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = n
	P = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = n
	Fn986(m, l0, b+1360, b+1344, b+1328)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Q
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = o
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = o
	S = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = o
	Fn986(m, b+2000, b+1312, b+1296, b+1280)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = fJ
	T = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto d
	}
	ew = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if aJ == ew {
		goto d
	}
	if uint32(l1) < uint32(aJ) {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = int32(uint32(l1) >> 5)
	aL = ex + aK&134217472 + aK&224
	bh = *(*int64)(unsafe.Add(a, uint32(aL)))
	bi = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	if bh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bi^-1) == 0 {
		goto d
	}
I:
	ey = *(*int32)(unsafe.Add(a, _consts[3]))
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(l1)>>9)))) = uint8(ez)
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	Fn1507(m, b+1712, b+1264)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(W+-1) {
		goto J
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto w
	}
x:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bQ
	Fn1397(m, b+2032, b+1136, b+1120, b+1104)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
c:
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bU
	Fn1686(m, b+1632, b+1088, b+1072)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(ad+-1) {
		goto K
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		goto e
	}
f:
	m.G0 = b + 2048
	return
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = z
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bx
	Fn1680(m, b+2032, b+1504, b+1488)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = Z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = A
	if 1 < uint64(A+-1) {
		goto L
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto g
	}
	goto c
a:
	return
w:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = X
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bm
	Y = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = X
	Fn1139(m, b+1984, b+1232, b+1216, 1512546099)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bu
	Fn1689(m, b+2032, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto c
J:
	if W == 0 {
		goto x
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bk
	eA = Fn2487(m, b+1248)
	a = m.M
	if eA == 0 {
		goto x
	}
	goto w
g:
	aa = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aa
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ab
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = p
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = p
	Fn986(m, b+2032, b+1456, b+1440, b+1424)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bI
	Fn1687(m, b+2032, b+1408, b+1392, b+1376)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bK
	goto c
L:
	if A == 0 {
		goto g
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bA
	eE = Fn2487(m, b+1472)
	a = m.M
	if eE != 0 {
		goto c
	}
	goto g
e:
	a7 = base.F64_convert_i32_u(l1)
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = af
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ae
	Fn1687(m, b+2032, b+1040, b+1024, b+1008)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b2
	Fn2612(m, b+2032, b+992, 97800, 1204496)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = fK
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	Fn1682(m, b+2032, b+976, b+960, b+944)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l4))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 0
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	u = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	eO = base.B2i32(u != 72)
	l = float64(0)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	if u != 72 {
		goto N
	}
	fL = *(*float64)(unsafe.Add(a, uint32(l4)))
	eP = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fL))))
	B = 1
	L = base.F64_convert_i32_u(eP)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = B
	if B != 1 {
		goto P
	}
	if base.F64_lt(l, L) == 0 {
		goto f
	}
Q:
	if u != 72 {
		goto R
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto y
	}
	i = base.I32_trunc_sat_f64_u(l)
S:
	if 2147483646 < uint32(i) {
		goto z
	}
	if base.F64_ne(l, base.F64_convert_i32_u(i)) != 0 {
		goto z
	}
	fN = *(*float64)(unsafe.Add(a, uint32(l4)))
	aN = base.I32_trunc_sat_f64_u(fN)
	F = d + aN
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(eT) <= uint32(i) {
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(eU) <= uint32(i) {
		goto h
	}
	eV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+eV+i<<3)))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ai
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cz
	if base.I32_wrap_i64(ai) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(aN)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cA
	Fn1583(m, b+2032, b+784, i)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cC
U:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cE
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cF
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+784)))
	r = *(*float64)(unsafe.Add(a, uint32(e)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = base.I64_extend_i32_u(G) & 255
	t = base.I32_wrap_i64(ak)
	e0 = base.B2i32(t != 72)
	if t != 72 {
		goto V
	}
	if G&255 != 1 {
		goto k
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto A
	}
	j = base.I32_trunc_sat_f64_u(r)
W:
	if 2147483646 < uint32(j) {
		goto B
	}
	if base.F64_ne(r, base.F64_convert_i32_u(j)) != 0 {
		goto B
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aQ = base.I32_trunc_sat_f64_u(fO)
	H = d + aQ
	e1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(e1) <= uint32(j) {
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(e2) <= uint32(j) {
		goto l
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+e3+j<<3)))
	if g == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(g) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g
m:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = am
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cW
	if base.I32_wrap_i64(am) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(aQ)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = an
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cX
	Fn1583(m, b+1936, b+672, j)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
Y:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cZ
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(ao+-1) {
		goto Z
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) != 1 {
		goto o
	}
b:
	er = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = es
	fT = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bg = base.F64_add(fT, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bg
	l = bg
	goto M
K:
	if ad == 0 {
		goto e
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bW
	eJ = Fn2487(m, b+1056)
	a = m.M
	if eJ != 0 {
		goto f
	}
	goto e
N:
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cb
	Fn1690(m, b+2032, b+928)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	fM = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	B = cc
	L = fM
	goto O
P:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cg
	eR = Fn2606(m, b+912, b+896)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != -1 {
		goto f
	}
	goto Q
h:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ah
	goto i
R:
	if u&-129 != 67 {
		goto aa
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cq
	Fn1086(m, b+2032, b+848, b+832)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cs
	goto j
y:
	if base.F64_gt(l, float64(0)) != 0 {
		goto ab
	}
	aM = 0
ac:
	i = aM
	goto S
ab:
	aM = -1
	goto ac
z:
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	Fn1683(m, b+2032, b+816, b+800)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cm
	goto j
T:
	if f&4398046511104 != 0 {
		aO = b + 2032
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
aa:
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cw
	Fn1683(m, b+2032, b+880, b+864)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cy
	goto j
l:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = al
	goto m
k:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cT
	Fn1683(m, b+2032, b+736, b+720)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cV
	goto n
V:
	if t&-129 != 67 {
		goto k
	}
	if G&255 != 1 {
		goto k
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cN
	Fn1086(m, b+2032, b+768, b+752)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cP
	goto n
A:
	if base.F64_gt(r, float64(0)) != 0 {
		goto ad
	}
	aP = 0
ae:
	j = aP
	goto W
ad:
	aP = -1
	goto ae
B:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	Fn1683(m, b+1952, b+704, b+688)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto n
X:
	if g&4398046511104 != 0 {
		aR = b + 2032
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto m
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = a7
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+688)))
	s = *(*float64)(unsafe.Add(a, uint32(e)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = base.I64_extend_i32_u(I) & 255
	if t != 72 {
		goto af
	}
	if I&255 != 1 {
		goto p
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto C
	}
	k = base.I32_trunc_sat_f64_u(s)
ag:
	if 2147483646 < uint32(k) {
		goto D
	}
	if base.F64_ne(s, base.F64_convert_i32_u(k)) != 0 {
		goto D
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aT = base.I32_trunc_sat_f64_u(fP)
	J = d + aT
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(e9) <= uint32(k) {
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(fa) <= uint32(k) {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+fb+k<<3)))
	if h == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(h) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aq
	di = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = di
	if base.I32_wrap_i64(aq) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(aT)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dj
	Fn1583(m, b+1888, b+544, k)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
ai:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dl
s:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(as+-1) {
		goto aj
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		goto t
	}
	goto b
Z:
	if ao == 0 {
		goto o
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c1
	e8 = Fn2487(m, b+656)
	a = m.M
	if e8 != 0 {
		goto b
	}
	goto o
q:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ap
	goto r
p:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = df
	Fn1683(m, b+2032, b+608, b+592)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dh
	goto s
af:
	if t&-129 != 67 {
		goto p
	}
	if I&255 != 1 {
		goto p
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c9
	Fn1086(m, b+2032, b+640, b+624)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = db
	goto s
C:
	if base.F64_gt(s, float64(0)) != 0 {
		goto ak
	}
	aS = 0
al:
	k = aS
	goto ag
ak:
	aS = -1
	goto al
D:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c5
	Fn1683(m, b+1904, b+576, b+560)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto s
ah:
	if h&4398046511104 != 0 {
		aU = b + 2032
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto r
t:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dp
	fh = Fn2593(m, b+512, 88128, 4)
	a = m.M
	if fh == 0 {
		goto am
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	Fn2612(m, b+1920, b+496, 95928, 1204568)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	av = 4680794722279620608
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dr
	Fn1682(m, b+1552, b+480, b+464, b+448)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dt
	fk = Fn2593(m, b+432, 88200, 10)
	a = m.M
	if fk != 0 {
		goto b
	}
am:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dv
	Fn2612(m, b+2032, b+416, 97824, 1204640)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	fm = Fn2593(m, b+400, 97840, 26)
	a = m.M
	if fm != 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	Fn2612(m, b+2032, b+384, 95928, 1204712)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = C
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dz
	Fn1682(m, b+2032, b+368, b+352, b+336)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = E
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dA
	if 1 < uint64(E+-1) {
		goto an
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) != 1 {
		goto u
	}
E:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aD
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE != 1 {
		goto F
	}
	if aD != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	fQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_add(fQ, fR)
ao:
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dM
	Fn1680(m, b+1856, b+272, b+256)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(aE+-1) {
		goto ap
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto G
	}
H:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[23]))))
	K = aW * 12
	x = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	fC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	if uint32(fC) <= uint32(x) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24]))) = x + aX
	fD = *(*int32)(unsafe.Add(a, _consts[26]))
	fE = 72
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(x)>>4)))) = uint8(fE)
	q = x
ar:
	fG = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aY + q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	aZ = q + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, aY+aZ, int32(0), int32(32))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	Fn2575(m, q, 0, b+48)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(q)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aI
	ek = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn1687(m, b+2032, b+32, b+16, b)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eq
	goto b
aj:
	if as == 0 {
		goto t
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dn
	fg = Fn2487(m, b+528)
	a = m.M
	if fg != 0 {
		goto b
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	goto E
an:
	if E == 0 {
		goto u
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dC
	fp = Fn2487(m, b+320)
	a = m.M
	if fp != 0 {
		goto E
	}
	goto u
F:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	Fn1501(m, b+1872, b+304, b+288)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto ao
G:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if ft != 72 {
		goto as
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	fu = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fS))+12))
	if fu == 0 {
		goto at
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn2612(m, b+1840, b+160, 68512, 1204784)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dU
	Fn1682(m, b+2032, b+144, b+128, b+112)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dW
au:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d5
av:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eh
	goto b
ap:
	if aE == 0 {
		goto H
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dO
	fs = Fn2487(m, b+240)
	a = m.M
	if fs == 0 {
		goto H
	}
	goto G
as:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn2612(m, b+1824, b+224, 68512, 1472336)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ed
	Fn1682(m, b+2032, b+208, b+192, b+176)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ef
	goto av
at:
	v = Fn2481(m, eN, 72)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	w = d + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dY
	Fn2575(m, v, aV, b+96)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(v)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	Fn1136(m, b+2032, b+80, b+64)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d3
	goto au
aq:
	fF = Fn2503(m, aX, 72)
	a = m.M
	q = fF
	goto ar
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, V, co, cp, A, cq, cr, cs, ct, aq, ar, i, as, at, au, cu int64
	var e, cv, cw, cx, cy, B, cz, cA, av, aw, j, ax, ay, az, cB, f int64
	var cC, cD, cE, cF, aA, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, aB, cY, cZ, c0, aC, aD, c1, c2, aE int64
	var c3, aF, c4, c5, aG, c6, c7, aH, aI, aJ, aK, aL, aM, c8, c9, da int64
	var db, dc, dd, de, df, aN, aO, aP, aQ, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, aR, aS, aT, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, C, aU, dH, dI, dJ, dK, dL, aV, dM int64
	var dN, aW, dO, dP, dQ, aX, dR, dS, dT, dU, dV, dW, dX, aY, dY, dZ int64
	var d0, d1, d2, aZ, d3, d4, a0, d5, d6, d7, d8, a1, a2, a3, a4, a5 int64
	var d9, W, a6, a7, a8, a9, ea, X, ba, bb, bc, bd, eb, Y, be, bf int64
	var bg, bh, ec, Z, ed, ee, ef, eg, eh, ei, ej, ek, bi, bj, el, em int64
	var bk, bl, bm, en, aa, bn, bo, bp, bq, eo, ab, br, bs, bt, bu, ep int64
	var ac, bv, bw, bx, by, eq, ad, er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, bz, bA, bB, eH, eI, eJ, eK, eL, eM int64
	var eN, bC, bD, bE, bF, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ int64
	var e0, b, h, d, D, e1, ae, e2, e3, e4, bG, bH, bI, af, E, e5 int32
	var e6, e7, r, F, bJ, e8, e9, fa, fb, fc, fd, bK, bL, bM, ag, G int32
	var fe, ff, fg, s, H, bN, fh, fi, fj, fk, fl, bO, bP, fm, fn, fo int32
	var bQ, fp, bR, bS, ah, I, fq, fr, fs, ft, J, fu, fv, K, bT, bU int32
	var bV, n, fw, bW, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, o int32
	var fI, L, bX, fJ, fK, fL, fM, bY, bZ, ai, N, fN, fO, fP, fQ, p int32
	var fR, b0, O, b1, fS, fT, fU, fV, b2, b3, b4, fW, b5, fX, b6, b7 int32
	var aj, P, fY, fZ, f0, f1, Q, f2, f3, R, b8, b9, ca, S, f4, f5 int32
	var cb, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, k, gp, T, cc, gq, gr, gs, gt, gu, gv, gw, ak, al int32
	var am int32
	var g, t, an, cd, gx, gy, ce, gz, l, cf, ao, cg, U, ch, gA, gB float64
	var gC, gD, gE, ci, cj, q, ck, ap, cl, gF, gG, cm, cn, u, v, w float64
	var x, y, z, gH float64
	c = 0
	e0 = m.G0
	b = e0 - 2384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	g = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = g
	V = base.I64_extend_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = V
	Fn631(m, b+2320, l1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = t
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	an = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(ae) & 255
	if 1 < uint32((ae+-1)&255) {
		goto y
	}
	cd = float64(0)
	if base.F64_gt(an, cd)|base.F64_lt(an, cd) == 1 {
		goto i
	}
j:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = B
	cz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = B
	Fn1693(m, l6, b+1248, b+1232)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2400)))
	if fd != 7 {
		goto k
	}
	gy = *(*float64)(unsafe.Add(a, uint32(d)+2392))
	if base.I32_trunc_sat_f64_u(gy) != 0 {
		goto k
	}
	bK = 72
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<1)+uint32(_consts[23]))))
	ag = bL * 12
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	fe = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	if uint32(fe) <= uint32(G) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24]))) = G + bM
	ff = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(G)>>4)))) = uint8(bK)
	s = G
A:
	H = h + s
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = s + 16
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	av = 4644847289121112064
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn2574(m, s, bN, b+144)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = j
	ax = 4644847289121112064
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = j
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(s)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	Fn776(m, b+2288, b+128, b+112, b+96, b+80)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	Fn984(m, b+1888, b+64, b+48, b+32, b+16)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	Fn2499(m, b)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if fn == 0 {
		goto B
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cR
	Fn1531(m, b+2336, b+1152, 87936, b+1136, 1264760, 1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cV
	bQ = b + 2288
	fp = 2
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[23]))))
	ah = bR * 12
	I = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	fq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[25])))
	if uint32(fq) <= uint32(I) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24]))) = I + bS
	fr = *(*int32)(unsafe.Add(a, _consts[26]))
	fs = 7
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(I)>>4)))) = uint8(fs)
	J = I
D:
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bQ))) = base.F64_convert_i32_u(J)
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[0]))
	K = fv + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(fp)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(fu)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bT = J + 16
	bU = 2147483647
	if uint32(bT) < uint32(bU) {
		goto E
	}
	bV = bU
F:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bV
	gA = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	n = h + base.I32_trunc_sat_f64_u(gA)
	gB = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = gB
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cW)
	gC = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = gC
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cX)
	fw = 2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(fw)
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	if bW != 0 {
		goto G
	}
	fx = Fn2581(m, 100088)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(fx)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c0
	Fn1456(m, b+2368, b+1120, 1064168, b+1104)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
H:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aD
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aC
	Fn1531(m, b+2368, b+1088, 88816, b+1072, 1264832, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = t
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3248)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c3
	gD = *(*float64)(unsafe.Add(a, uint32(d)+3240))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = gD
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = t
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aF
	gE = *(*float64)(unsafe.Add(a, uint32(d)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = gE
	if aF != 6 {
		goto I
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c5
	Fn1507(m, b+1808, b+944)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(aG+-1) {
		goto J
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto l
	}
m:
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	o = Fn2481(m, fH, 72)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	L = h + o
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o + 16
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dr
	Fn2575(m, o, bX, b+800)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dt
	Fn2575(m, o, 1, b+784)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dv
	Fn2575(m, o, 2, b+768)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(o)
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aS
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aT
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aR
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dy
	Fn1138(m, b+2368, b+752, b+736, b+720)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dA
K:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dC
L:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dE
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[23]))))
	ai = bY * 12
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	fN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[25])))
	if uint32(fN) <= uint32(N) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24]))) = N + bZ
	fO = *(*int32)(unsafe.Add(a, _consts[26]))
	fP = 72
	*(*uint8)(unsafe.Add(a, uint32(fO+int32(uint32(N)>>4)))) = uint8(fP)
	p = N
N:
	fR = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = b0 + p
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	b1 = p + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, b0+b1, int32(0), int32(32))
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dG
	Fn2575(m, p, 0, b+704)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+p))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(p)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aU
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aU
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dL
	Fn1689(m, b+2368, b+688, b+672, b+656, b+640)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if D == 0 {
		goto O
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aV
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dN
	aW = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	Fn1139(m, b+2176, b+624, b+608, -1554927784)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if dO == 1 {
		b2 = b + 2176
		goto P
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dQ
	Fn1001(m, b+1680, b+592)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b2 = b + 1680
P:
	q = *(*float64)(unsafe.Add(a, uint32(b2)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(b4 | 2048)
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aX
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dT
	Fn1531(m, b+2368, b+576, 32800, b+560, 1265120, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dV
	b5 = b + 2368
	fX = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[23]))))
	aj = b6 * 12
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	fY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	if uint32(fY) <= uint32(P) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24]))) = P + b7
	fZ = *(*int32)(unsafe.Add(a, _consts[26]))
	f0 = 7
	*(*uint8)(unsafe.Add(a, uint32(fZ+int32(uint32(P)>>4)))) = uint8(f0)
	Q = P
T:
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b5))) = base.F64_convert_i32_u(Q)
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	R = f3 + Q
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(fX)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(f2)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 65536
	b8 = Q + 16
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto U
	}
	ca = b9
V:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ca
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dX
	gF = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	S = h + base.I32_trunc_sat_f64_u(gF)
	f4 = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(f4)
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = 0
	f5 = 1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(f5)
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if cb != 0 {
		goto W
	}
	f6 = Fn2581(m, 100120)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(f6)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d0
	Fn1456(m, b+2368, b+544, 1064240, b+528)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d2
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = t
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3056)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aZ
	gG = *(*float64)(unsafe.Add(a, uint32(d)+3048))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = gG
	if aZ != 6 {
		goto Y
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d4
	Fn1507(m, b+1648, b+448)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(a0+-1) {
		goto Z
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto n
	}
o:
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	k = Fn2481(m, gn, 72)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	T = h + k
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = k + 16
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eA
	Fn2575(m, k, cc, b+352)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eC
	Fn2575(m, k, 1, b+336)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eE
	Fn2575(m, k, 2, b+320)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eG
	Fn2575(m, k, 3, b+304)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 4
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+1560)) = base.F64_convert_i32_u(k)
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bA
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eJ
	Fn1138(m, b+2368, b+288, b+272, b+256)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eL
aa:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eN
ab:
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bC
	bD = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bE
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	Fn634(m, b+2368, l1, b+240, b+224, b+208, b+192)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gw == 0 {
		goto ac
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eV
	ak = b + 176
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al < 6 {
		goto p
	}
	if al&2147483519 == 67 {
		goto p
	}
	gH = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.B2i32(al != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gH) != 0) != 0 {
		am = ak
		goto ad
	}
p:
	am = b + 160
ad:
	eW = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eX
ae:
	m.G0 = b + 2384
	return
i:
	e3 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if e3 != 0 {
		goto af
	}
	gx = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(gx) == 0 {
		goto ag
	}
af:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = A
	cq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = A
	Fn1693(m, b+2368, b+1440, b+1424)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ct
	goto b
y:
	if ae&255 == 0 {
		goto j
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cp
	e2 = Fn2487(m, b+1456)
	a = m.M
	if e2 == 0 {
		goto j
	}
	goto i
ag:
	bG = 72
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<1)+uint32(_consts[23]))))
	af = bH * 12
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	e5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	if uint32(e5) <= uint32(E) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24]))) = E + bI
	e6 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(e6+int32(uint32(E)>>4)))) = uint8(bG)
	r = E
ai:
	F = h + r
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = r + 16
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	aq = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aq
	Fn2574(m, r, bJ, b+1408)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = i
	as = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = i
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(r)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = au
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cu
	Fn776(m, b+2304, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cw
	Fn984(m, b+2064, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cy
	Fn2499(m, b+1264)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	e7 = Fn2503(m, bI, bG)
	a = m.M
	r = e7
	goto ai
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = t
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aA
	ce = *(*float64)(unsafe.Add(a, uint32(d)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ce
	if aA == 1 {
		l = ce
		goto aj
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cH
	Fn1001(m, b+2368, b+1216)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	l = gz
aj:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	if bP&127 != 0 {
		goto am
	}
	U = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = U
	ch = float64(0)
	if base.F64_gt(U, ch)|base.F64_lt(U, ch) != 0 {
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cN
	Fn635(m, b+2368, l1, b+1200, b+1184, b+1168)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto b
z:
	fg = Fn2503(m, bM, bK)
	a = m.M
	s = fg
	goto A
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bO = 0
		goto ao
	}
	cf = float64(4.294967296e+09)
	ao = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cf)), l)
	if base.F64_lt(ao, float64(0)) != 0 {
		goto ap
	}
	cg = ao
aq:
	bO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
ao:
	bP = bO
	goto al
ap:
	cg = base.F64_add(ao, cf)
	goto aq
am:
	U = float64(1)
	goto an
B:
	Fn2501(m, 42, 67560)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ft = Fn2503(m, bS, 7)
	a = m.M
	J = ft
	goto D
E:
	bV = bT
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bW)
	goto H
I:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aN
	Fn2612(m, b+2160, b+1056, 69336, 1475648)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aP
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dp
	Fn2440(m, b+2240, b+1040, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto L
l:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aH
	Fn2612(m, b+2192, b+912, 69336, 1265048)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aJ
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = df
	Fn2440(m, b+2224, b+896, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto K
J:
	if aG == 0 {
		goto m
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c7
	fB = Fn2487(m, b+928)
	a = m.M
	if fB == 0 {
		goto m
	}
	goto l
M:
	fQ = Fn2503(m, bZ, 72)
	a = m.M
	p = fQ
	goto N
O:
	Fn2501(m, 42, 67560)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		b3 = 0
		goto ar
	}
	ck = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ck)), q)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto as
	}
	cl = ap
at:
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
ar:
	b4 = b3
	goto R
as:
	cl = base.F64_add(ap, ck)
	goto at
S:
	f1 = Fn2503(m, b7, 7)
	a = m.M
	Q = f1
	goto T
U:
	ca = b8
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(S)+6)) = uint16(cb)
	goto X
Y:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	Fn2612(m, b+2368, b+512, 69336, 1475720)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = em
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = -2190227162529792
	switch D + -1 {
	case 0:
		goto au
	default:
	case 3:
		goto av
	}
aw:
	aa = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aa
	x = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	bo = bn + -1
	if 3 < uint64(bo) {
		goto c
	}
	switch base.I32_wrap_i64(bo) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ax
	}
	bp = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(bp) {
		goto ay
	}
	bq = bp
az:
	ab = bq
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ab
	y = *(*float64)(unsafe.Add(a, uint32(l6)))
	br = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bs = br + -1
	if 3 < uint64(bs) {
		goto d
	}
	switch base.I32_wrap_i64(bs) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aA
	}
	bt = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(bt) {
		goto aB
	}
	bu = bt
aC:
	ac = bu
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ac
	z = *(*float64)(unsafe.Add(a, uint32(l5)))
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bw = bv + -1
	if 3 < uint64(bw) {
		goto e
	}
	switch base.I32_wrap_i64(bw) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aD
	}
	bx = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(bx) {
		goto aE
	}
	by = bx
aF:
	ad = by
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ad
	er = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ew
	Fn1718(m, b+2368, b+496, b+480, b+464, 5, b+1504)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ey
	goto ab
n:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d8
	Fn2612(m, b+2368, b+416, 69336, 1265336)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a1
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = -2190227162529792
	switch D + -1 {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	}
aI:
	W = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = W
	u = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	a7 = a6 + -1
	if 3 < uint64(a7) {
		goto f
	}
	switch base.I32_wrap_i64(a7) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aJ
	}
	a8 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(a8) {
		goto aK
	}
	a9 = a8
aL:
	X = a9
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = X
	v = *(*float64)(unsafe.Add(a, uint32(l6)))
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bb = ba + -1
	if 3 < uint64(bb) {
		goto g
	}
	switch base.I32_wrap_i64(bb) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aM
	}
	bc = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(bc) {
		goto aN
	}
	bd = bc
aO:
	Y = bd
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Y
	w = *(*float64)(unsafe.Add(a, uint32(l5)))
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bf = be + -1
	if 3 < uint64(bf) {
		goto h
	}
	switch base.I32_wrap_i64(bf) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aP
	}
	bg = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(bg) {
		goto aQ
	}
	bh = bg
aR:
	Z = bh
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Z
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ei
	Fn1718(m, b+2368, b+400, b+384, b+368, 5, b+1592)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ek
	goto aa
Z:
	if a0 == 0 {
		goto o
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d6
	f9 = Fn2487(m, b+432)
	a = m.M
	if f9 == 0 {
		goto o
	}
	goto n
aH:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto aI
	}
aS:
	d9 = Fn2603(m, g)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	W = d9
	goto u
aG:
	a4 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a4) {
		goto aT
	}
	a5 = a4
aU:
	W = a5
	goto u
aT:
	a5 = 9221120237041090560
	goto aU
f:
	X = a6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto v
aJ:
	if base.F64_ge(u, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto f
	}
aV:
	ea = Fn2603(m, u)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	X = ea
	goto v
aK:
	a9 = 9221120237041090560
	goto aL
g:
	Y = ba<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto w
aM:
	if base.F64_ge(v, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto g
	}
aW:
	eb = Fn2603(m, v)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	Y = eb
	goto w
aN:
	bd = 9221120237041090560
	goto aO
h:
	Z = be<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto x
aP:
	if base.F64_ge(w, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto h
	}
aX:
	ec = Fn2603(m, w)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	Z = ec
	goto x
aQ:
	bh = 9221120237041090560
	goto aR
av:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto aw
	}
aY:
	en = Fn2603(m, g)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	aa = en
	goto q
au:
	bl = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bl) {
		goto aZ
	}
	bm = bl
a0:
	aa = bm
	goto q
aZ:
	bm = 9221120237041090560
	goto a0
c:
	ab = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto r
ax:
	if base.F64_ge(x, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto c
	}
a1:
	eo = Fn2603(m, x)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ab = eo
	goto r
ay:
	bq = 9221120237041090560
	goto az
d:
	ac = br<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto s
aA:
	if base.F64_ge(y, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto d
	}
a2:
	ep = Fn2603(m, y)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ac = ep
	goto s
aB:
	bu = 9221120237041090560
	goto aC
e:
	ad = bv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto t
aD:
	if base.F64_ge(z, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto e
	}
a3:
	eq = Fn2603(m, z)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	ad = eq
	goto t
aE:
	by = 9221120237041090560
	goto aF
ac:
	eY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eZ
	goto ae
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, cy, cz, ag, ah, cA, cB, cC, cD, cE, cF, cG, cH, ai, cI, cJ int64
	var F, cK, cL, cM, aj, cN, cO, cP, cQ, cR, cS, ak, cT, cU, cV, cW int64
	var cX, cY, al, cZ, c0, am, an, c1, ao, ap, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, G, aq, db, dc, dd, de, df, dg, dh, di, ar, as, dj int64
	var dk, dl, dm, H, dn, do, dp, dq, dr, ds, dt, at, au, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, I, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, av, dO, aw, dP, dQ, dR, dS, dT, dU, J, dV, dW, dX, dY int64
	var dZ, d0, d1, ax, ay, d2, az, aA, d3, aB, aC, d4, d5, d6, d7, d8 int64
	var d9, ea, aD, eb, ec, aE, ed, aF, aG, ee, ef, eg, eh, aH, K, ei int64
	var aI, ej, ek, aJ, el, em, en, eo, ep, eq, d, L, aK, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, aL, eB, eC, aM, aN, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, aO, eN, eO, aP, aQ, eP, eQ, eR, eS, aR int64
	var eT, eU, eV, eW, eX, eY, e, aS, aT, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, fd, aU, aV, fe, ff, aW, fg, fh, fi int64
	var fj, fk, fl, aX, n int64
	var fm, b, fn, fo, fp, fq, aY, aZ, fr, a0, a1, a2, fs, N, ft, a3 int32
	var u, fu, fv, a4, fw, fx, a5, fy, fz, fA, fB, fC, a6, a7, fD, a8 int32
	var a9, ba, fE, fF, bb, bc, fG, x, fH, bd, be, fI, y, fJ, fK, bf int32
	var bg, fL, z, fM, fN, bh, v, fO, fP, fQ, fR, bi, fS, fT, bj, fU int32
	var fV, fW, fX, fY, bk, bl, fZ, bm, bn, bo, f0, O, bp, bq, f1, A int32
	var f2, f3, g, f4, f5, f6, f7, f8, f9, ga, gb, br, gc, bs, bt, gd int32
	var ge, gf, gg, gh, bu, bv, bw, gi, bx, by, bz, gj, P, bA, bB, gk int32
	var B, gl, f, gm, gn, gp, gq, gr, gs, gt, gu, bC, gv, bD, bE, gw int32
	var gx, gy, gz, bF, gA, bG, bH, gB, gC, w, gD, h, bI, bJ, gE, C int32
	var gF, gG, j, bK, Q, bL, o, bM, R, bN, bO, bP, gH, S, gI, bQ float64
	var bR, bS, gJ, gK, k, bT, T, bU, p, bV, U, bW, gL, V, bX, W float64
	var bY, bZ, b0, b1, b2, b3, b4, b5, gM, X, gN, gO, gP, b6, b7, b8 float64
	var i, gQ, gR, l, b9, Y, ca, q, cb, Z, cc, cd, ce, cf, gS, cg float64
	var ch, D, aa, ci, E, cj, ck, gT, gU, gV, cl, r, cm, ab, cn, s float64
	var co, ac, cp, cq, cr, cs, ct, cu, ad, ae, cv, af, cw, gW, gX, gY float64
	var gZ, g0, g1, g2, g3, cx, g4, t float64
	_, _, _, _ = fu, fO, f7, gq
	c = 0
	fm = m.G0
	b = fm - 1664
	m.G0 = b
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
	cy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cz
	Fn361(m, b+1648, l1, b+1232)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	ag = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ah
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	Fn1510(m, b+1632, b+1216, -1202919206)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cC
	Fn2612(m, b+1616, b+1200, 103632, 1297808)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if cA == 1 {
		j = gF
		goto F
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cE
	Fn1001(m, b+1456, b+1184)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	j = gG
F:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
H:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if cF == 1 {
		a0 = b + 1616
		goto I
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cH
	Fn1001(m, b+1440, b+1168)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	a0 = b + 1440
I:
	o = *(*float64)(unsafe.Add(a, uint32(a0)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
K:
	if a2&aZ == 0 {
		goto L
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(ai+-1) {
		goto M
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bP = float64(0)
	N = base.F64_gt(bO, bP) | base.F64_lt(bO, bP)
N:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(N)
	if N == 0 {
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if ft != 7 {
		goto O
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gH) == 0 {
		goto s
	}
O:
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = base.I32_trunc_sat_f64_u(S)
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u = base.I32_wrap_i64(F)
	fu = base.B2i32(u&-129 == 67)
t:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cL
	Fn2612(m, b+1456, b+1136, 87784, 1297880)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if cM != 1 {
		goto b
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_ne(gI, float64(7)) != 0 {
		goto b
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if aj != 1 {
		goto P
	}
	if F != 1 {
		goto e
	}
	if base.F64_ne(bQ, S) != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4607182418800017408
i:
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
j:
	m.G0 = b + 1664
	return
a:
	return
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aY = 0
		goto Q
	}
	bK = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bK)), j)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto R
	}
	bL = Q
S:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bL))
Q:
	aZ = aY
	goto H
R:
	bL = base.F64_add(Q, bK)
	goto S
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		a1 = 0
		goto T
	}
	bM = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bM)), o)
	if base.F64_lt(R, float64(0)) != 0 {
		goto U
	}
	bN = R
V:
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
T:
	a2 = a1
	goto K
U:
	bN = base.F64_add(R, bM)
	goto V
L:
	am = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = an
	gJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = an
	Fn1510(m, b+1456, b+1024, -1202919206)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ao
	Fn2612(m, b+1456, b+1008, 103600, 1298096)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c3
	if c1 == 1 {
		k = gJ
		goto W
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c5
	Fn1001(m, b+1456, b+992)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	k = gK
W:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
Y:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if c6 == 1 {
		a8 = b + 1616
		goto Z
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c8
	Fn1001(m, b+1440, b+976)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	a8 = b + 1440
Z:
	p = *(*float64)(unsafe.Add(a, uint32(a8)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
ab:
	if ba&a7 == 0 {
		goto ac
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if fE != 7 {
		goto u
	}
	gL = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gL) != 0 {
		goto u
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = da
	Fn2612(m, b+1456, b+800, 94816, 1298168)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = G
	V = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = V
	bX = *(*float64)(unsafe.Add(a, uint32(l6)))
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if aq != 1 {
		goto ad
	}
	x = base.B2i32(G == 1) & base.F64_eq(bX, V)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	W = base.F64_convert_i32_s(x)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = W
	bY = float64(0)
	if base.F64_gt(W, bY)|base.F64_lt(W, bY) != 0 {
		goto ae
	}
	df = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = di
	Fn2612(m, b+1568, b+752, 97168, 1298240)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	as = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if as != 1 {
		goto af
	}
	y = base.B2i32(ar == 1) & base.F64_eq(bZ, b0)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_s(y)
ae:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = H
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dn
	if 1 < uint64(H+-1) {
		goto ag
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) != 1 {
		goto m
	}
v:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto j
M:
	if ai == 0 {
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l4))) = 0
		goto i
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cJ
	fs = Fn2487(m, b+1152)
	a = m.M
	N = fs
	goto N
s:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto i
b:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cY
	Fn2612(m, b+1456, b+1040, 4488, 1298024)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = al
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bS
	if base.I32_wrap_i64(al) != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(bS) != 0 {
		goto t
	}
	goto s
e:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cS
	Fn2612(m, b+1600, b+1088, 87824, 1297952)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if ak != 1 {
		goto ah
	}
	if F != 1 {
		goto b
	}
	if base.F64_ne(bR, S) != 0 {
		goto b
	}
	goto f
P:
	a4 = base.I32_wrap_i64(aj)
	if a4&-129 != 67 {
		goto ai
	}
	if u&-129 == 67 {
		goto aj
	}
ai:
	if a4 != u {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bQ) != a3 {
		goto e
	}
	goto f
aj:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cQ
	fw = Fn2594(m, b+1120, b+1104)
	a = m.M
	if fw != 0 {
		goto f
	}
	goto e
ah:
	a5 = base.I32_wrap_i64(ak)
	if a5&-129 != 67 {
		goto ak
	}
	if u&-129 == 67 {
		goto al
	}
ak:
	if a5 != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bR) == a3 {
		goto f
	}
	goto b
al:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cW
	fy = Fn2594(m, b+1072, b+1056)
	a = m.M
	if fy == 0 {
		goto b
	}
	goto f
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		a6 = 0
		goto am
	}
	bT = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bT)), k)
	if base.F64_lt(T, float64(0)) != 0 {
		goto an
	}
	bU = T
ao:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
am:
	a7 = a6
	goto Y
an:
	bU = base.F64_add(T, bT)
	goto ao
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		a9 = 0
		goto ap
	}
	bV = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bV)), p)
	if base.F64_lt(U, float64(0)) != 0 {
		goto aq
	}
	bW = U
ar:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
ap:
	ba = a9
	goto ab
aq:
	bW = base.F64_add(U, bV)
	goto ar
ac:
	az = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aA
	gQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	Fn1510(m, b+1456, b+640, -1202919206)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	Fn2612(m, b+1456, b+624, 103744, 1298744)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d5
	if d3 == 1 {
		l = gQ
		goto as
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d7
	Fn1001(m, b+1456, b+608)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	l = gR
as:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
au:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if d8 == 1 {
		bm = b + 1616
		goto av
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ea
	Fn1001(m, b+1440, b+592)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	bm = b + 1440
av:
	q = *(*float64)(unsafe.Add(a, uint32(bm)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
ax:
	if bo&bl == 0 {
		goto ay
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aD+-1) {
		goto az
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ce = float64(0)
	O = base.F64_gt(cd, ce) | base.F64_lt(cd, ce)
w:
	cf = base.F64_convert_i32_s(O)
	*(*float64)(unsafe.Add(a, uint32(l3))) = cf
	aE = 2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aE
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aE
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_eq(gS, float64(0)) != 0 {
		E = cf
		goto aA
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cg = *(*float64)(unsafe.Add(a, uint32(l4)))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if aG != 1 {
		goto aB
	}
	A = base.B2i32(aF == 1) & base.F64_eq(ch, cg)
n:
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aH
	D = base.F64_convert_i32_s(A)
	*(*float64)(unsafe.Add(a, uint32(l3))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aH
	aa = float64(0)
	if base.F64_gt(D, aa)|base.F64_lt(D, aa) != 0 {
		goto aC
	}
	ci = float64(1)
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ci
	E = D
aA:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = K
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ei
	if 1 < uint64(K+-1) {
		goto aE
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto x
	}
	t = E
	n = 2
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	goto j
u:
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dD
	Fn779(m, b+1456, b+960)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dF
	b5 = float64(0)
	fN = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if fN != 7 {
		goto aF
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gM) == 0 {
		i = b5
		goto c
	}
aF:
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	bh = base.I32_trunc_sat_f64_u(X)
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	v = base.I32_wrap_i64(I)
	fO = base.B2i32(v&-129 == 67)
y:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dH
	Fn2612(m, b+1456, b+944, 87784, 1298384)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if dI != 1 {
		goto aG
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_eq(gN, float64(5)) != 0 {
		goto z
	}
aG:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dK
	Fn2612(m, b+1600, b+928, 87784, 1298456)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if dL != 1 {
		goto aH
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_eq(gO, float64(3)) != 0 {
		goto z
	}
aH:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dN
	Fn2612(m, b+1456, b+912, 87784, 1298528)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = av
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dO
	if av != 1 {
		goto d
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_ne(gP, float64(27)) != 0 {
		goto d
	}
z:
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if aw != 1 {
		goto aI
	}
	if I != 1 {
		goto h
	}
	if base.F64_ne(b6, X) != 0 {
		goto h
	}
	i = float64(1)
c:
	ay = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = i
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ay
	goto j
ad:
	bb = base.I32_wrap_i64(G)
	bc = base.I32_wrap_i64(aq)
	if bc&-129 != 67 {
		goto aJ
	}
	if bb&-129 == 67 {
		db = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = db
		dc = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = dc
		dd = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
		de = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = de
		fG = Fn2594(m, b+784, b+768)
		a = m.M
		x = fG
		goto k
	}
aJ:
	if bc != bb {
		x = 0
		goto k
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(bX) == base.I32_trunc_sat_f64_u(V))
	goto k
af:
	bd = base.I32_wrap_i64(ar)
	be = base.I32_wrap_i64(as)
	if be&-129 != 67 {
		goto aK
	}
	if bd&-129 == 67 {
		dj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = dj
		dk = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(b)+1568))
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = dl
		dm = *(*int64)(unsafe.Add(a, uint32(b)+1576))
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = dm
		fI = Fn2594(m, b+736, b+720)
		a = m.M
		y = fI
		goto l
	}
aK:
	if be != bd {
		y = 0
		goto l
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(bZ) == base.I32_trunc_sat_f64_u(b0))
	goto l
m:
	dq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dt
	Fn2612(m, b+1552, b+688, 88272, 1298312)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l6)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if au != 1 {
		goto aL
	}
	z = base.B2i32(at == 1) & base.F64_eq(b3, b4)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(z)
	goto v
ag:
	if H == 0 {
		goto m
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dp
	fJ = Fn2487(m, b+704)
	a = m.M
	if fJ != 0 {
		goto v
	}
	goto m
aL:
	bf = base.I32_wrap_i64(at)
	bg = base.I32_wrap_i64(au)
	if bg&-129 != 67 {
		goto aM
	}
	if bf&-129 == 67 {
		du = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = dw
		dx = *(*int64)(unsafe.Add(a, uint32(b)+1560))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = dx
		fL = Fn2594(m, b+672, b+656)
		a = m.M
		z = fL
		goto o
	}
aM:
	if bg != bf {
		z = 0
		goto o
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(b3) == base.I32_trunc_sat_f64_u(b4))
	goto o
aN:
	i = b5
	goto c
d:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d1
	Fn2612(m, b+1456, b+816, 4488, 1298672)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ax
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = b8
	if base.I32_wrap_i64(ax) != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(b8) != 0 {
		goto y
	}
	goto aN
h:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dU
	Fn2612(m, b+1456, b+864, 87824, 1298600)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = J
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dV
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if J != 1 {
		goto aO
	}
	if I != 1 {
		goto d
	}
	if base.F64_ne(b7, X) != 0 {
		goto d
	}
	i = float64(1)
	goto c
aI:
	bi = base.I32_wrap_i64(aw)
	if bi&-129 != 67 {
		goto aP
	}
	if v&-129 == 67 {
		goto aQ
	}
aP:
	if bi != v {
		goto h
	}
	if base.I32_trunc_sat_f64_u(b6) != bh {
		goto h
	}
	i = float64(1)
	goto c
aQ:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dS
	fS = Fn2594(m, b+896, b+880)
	a = m.M
	if fS == 0 {
		goto h
	}
	i = float64(1)
	goto c
aO:
	bj = base.I32_wrap_i64(J)
	if bj&-129 != 67 {
		goto aR
	}
	if v&-129 == 67 {
		goto aS
	}
aR:
	if bj != v {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b7) != bh {
		goto d
	}
	i = float64(1)
	goto c
aS:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dZ
	fU = Fn2594(m, b+848, b+832)
	a = m.M
	if fU == 0 {
		goto d
	}
	i = float64(1)
	goto c
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bk = 0
		goto aT
	}
	b9 = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), b9)), l)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aU
	}
	ca = Y
aV:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
aT:
	bl = bk
	goto au
aU:
	ca = base.F64_add(Y, b9)
	goto aV
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bn = 0
		goto aW
	}
	cb = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cb)), q)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto aX
	}
	cc = Z
aY:
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
aW:
	bo = bn
	goto ax
aX:
	cc = base.F64_add(Z, cb)
	goto aY
A:
	t = float64(0)
	n = 2
	goto g
ay:
	aM = 4681852452465541120
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aN
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	Fn1510(m, b+1584, b+320, -1202919206)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eG
	Fn2612(m, b+1568, b+304, 103776, 1299104)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if eH == 1 {
		bu = b + 1600
		goto aZ
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eJ
	Fn1001(m, b+1456, b+288)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	bu = b + 1456
aZ:
	r = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a1:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if eK == 1 {
		bx = b + 1568
		goto a2
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eM
	Fn1001(m, b+1440, b+272)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	bx = b + 1440
a2:
	s = *(*float64)(unsafe.Add(a, uint32(bx)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto a3
	}
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
a4:
	if bz&bw == 0 {
		goto A
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aO+-1) {
		goto a5
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cr = float64(0)
	P = base.F64_gt(cq, cr) | base.F64_lt(cq, cr)
a6:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	cs = base.F64_convert_i32_s(P)
	*(*float64)(unsafe.Add(a, uint32(l3))) = cs
	if P == 0 {
		af = cs
		goto a7
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(l5)))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if aQ != 1 {
		goto a8
	}
	B = base.B2i32(aP == 1) & base.F64_eq(cu, ct)
p:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	ad = base.F64_convert_i32_s(B)
	*(*float64)(unsafe.Add(a, uint32(l3))) = ad
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 0 {
		goto a9
	}
	cv = float64(1)
ba:
	af = cv
a7:
	cw = float64(0)
	if base.F64_gt(af, cw)|base.F64_lt(af, cw) != 1 {
		goto q
	}
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	f = gl + l1
	gW = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = gW
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aR
	eT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eT
	Fn784(m, l3, b+208, b+192, b+176)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gn != 7 {
		goto B
	}
	gX = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(gX) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
q:
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fl
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aX
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	t = g4
	n = aX
	goto g
az:
	if base.B2i32(aD == 0) != 0 {
		O = 0
		goto w
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ec
	f0 = Fn2487(m, b+576)
	a = m.M
	O = f0
	goto w
aB:
	bp = base.I32_wrap_i64(aF)
	bq = base.I32_wrap_i64(aG)
	if bq&-129 != 67 {
		goto bb
	}
	if bp&-129 == 67 {
		ee = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = ee
		ef = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = ef
		eg = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = eg
		eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = eh
		f1 = Fn2594(m, b+560, b+544)
		a = m.M
		A = f1
		goto n
	}
bb:
	if bq != bp {
		A = 0
		goto n
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(ch) == base.I32_trunc_sat_f64_u(cg))
	goto n
aC:
	ci = aa
	goto aD
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(l1)
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f3 + l1
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aJ
	gT = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gT
	el = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	Fn784(m, l3, b+512, b+496, b+480)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f5 != 7 {
		goto bc
	}
	gU = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(gU) == 0 {
		goto A
	}
bc:
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eq
	gV = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = gV
	f6 = *(*int32)(unsafe.Add(a, _consts[15]))
	f7 = Fn2579(m, f6+136, l1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	er = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Fn778(m, b+1456, b+464, l1, b+448, b+432, b+416, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aL
	cl = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cl
	ga = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+80)) = uint8(ga)
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = 0
	gb = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	if br == gb {
		goto C
	}
	if uint32(l1) < uint32(br) {
		goto bd
	}
	gc = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = int32(uint32(l1) >> 5)
	bt = gc + bs&134217472 + bs&224
	eB = *(*int64)(unsafe.Add(a, uint32(bt)))
	eC = *(*int64)(unsafe.Add(a, uint32(bt)+16))
	if eB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eC^-1) == 0 {
		goto C
	}
bd:
	gd = *(*int32)(unsafe.Add(a, _consts[3]))
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(gd+int32(uint32(l1)>>9)))) = uint8(ge)
C:
	t = base.F64_convert_i32_u(base.B2i32(aL != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cl) != 0))
	n = L
	goto g
aE:
	aI = 2
	if K == 0 {
		t = E
		n = aI
		goto g
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ek
	f2 = Fn2487(m, b+528)
	a = m.M
	if f2 == 0 {
		t = E
		n = aI
		goto g
	}
	goto x
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bv = 0
		goto be
	}
	cm = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cm)), r)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bf
	}
	cn = ab
bg:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
be:
	bw = bv
	goto a1
bf:
	cn = base.F64_add(ab, cm)
	goto bg
a3:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		by = 0
		goto bh
	}
	co = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), co)), s)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bi
	}
	cp = ac
bj:
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
bh:
	bz = by
	goto a4
bi:
	cp = base.F64_add(ac, co)
	goto bj
a5:
	if aO == 0 {
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l3))) = 0
		goto q
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eO
	gj = Fn2487(m, b+256)
	a = m.M
	P = gj
	goto a6
a8:
	bA = base.I32_wrap_i64(aP)
	bB = base.I32_wrap_i64(aQ)
	if bB&-129 != 67 {
		goto bk
	}
	if bA&-129 == 67 {
		eP = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = eP
		eQ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = eQ
		eR = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = eR
		eS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = eS
		gk = Fn2594(m, b+240, b+224)
		a = m.M
		B = gk
		goto p
	}
bk:
	if bB != bA {
		B = 0
		goto p
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(cu) == base.I32_trunc_sat_f64_u(ct))
	goto p
a9:
	cv = ae
	goto ba
B:
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eY
	gY = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gY
	gp = *(*int32)(unsafe.Add(a, _consts[15]))
	gq = Fn2579(m, gp+136, l1)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn778(m, b+1456, b+160, l1, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e9
	gZ = *(*float64)(unsafe.Add(a, uint32(f)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gZ
	gt = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(gt)
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = 0
	gu = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	if bC == gu {
		goto D
	}
	if uint32(l1) < uint32(bC) {
		goto bl
	}
	gv = *(*int32)(unsafe.Add(a, _consts[2]))
	bD = int32(uint32(l1) >> 5)
	bE = gv + bD&134217472 + bD&224
	fa = *(*int64)(unsafe.Add(a, uint32(bE)))
	fb = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	if fa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fb^-1) == 0 {
		goto D
	}
bl:
	gw = *(*int32)(unsafe.Add(a, _consts[3]))
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(gw+int32(uint32(l1)>>9)))) = uint8(gx)
D:
	gy = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(gy)
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = 0
	gz = 0
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if bF == gz {
		goto E
	}
	if uint32(l1) < uint32(bF) {
		goto bm
	}
	gA = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = int32(uint32(l1) >> 5)
	bH = gA + bG&134217472 + bG&224
	fc = *(*int64)(unsafe.Add(a, uint32(bH)))
	fd = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	if fc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fd^-1) == 0 {
		goto E
	}
bm:
	gB = *(*int32)(unsafe.Add(a, _consts[3]))
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(gB+int32(uint32(l1)>>9)))) = uint8(gC)
E:
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aU
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	w = b + 16
	gD = m.G0
	h = gD - 32
	m.G0 = h
	aW = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if aW != 1 {
		goto bn
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g0 = *(*float64)(unsafe.Add(a, uint32(w)))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)))
	C = base.B2i32(fg == 1) & base.F64_eq(g0, g1)
r:
	m.G0 = h + 32
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	if C != 0 {
		goto bo
	}
	cx = float64(1)
bp:
	*(*float64)(unsafe.Add(a, uint32(l3))) = cx
	goto q
bn:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = base.I32_wrap_i64(aW)
	if bJ&-129 != 67 {
		goto bq
	}
	if bI&-129 == 67 {
		fh = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = fh
		fi = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = fi
		fj = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(h))) = fj
		fk = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = fk
		gE = Fn2594(m, h+16, h)
		a = m.M
		C = gE
		goto r
	}
bq:
	if bJ != bI {
		C = 0
		goto r
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(w)))
	g3 = *(*float64)(unsafe.Add(a, uint32(b)))
	C = base.B2i32(base.I32_trunc_sat_f64_u(g2) == base.I32_trunc_sat_f64_u(g3))
	goto r
bo:
	cx = float64(0)
	goto bp
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, aB, b7, b8, aC, E, aD, aE, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, aF, aG, ci, cj, ck, aH, f, aI, cl, cm, cn, co, cp, cq, cr int64
	var aJ, cs, ct, cu, cv, aK, aL, o, V, aM, aN, cw, aO, cx, cy, aP int64
	var aQ, cz, cA, cB, am, cC, cD, cE, cF, cG, cH, cI, aR, aS, aT, aU int64
	var cJ, an, cK, cL, cM, aV, aW, cN, cO, cP, aX, l, ao, cQ, cR, aY int64
	var aZ, a0, p, a1, a2, a3, cS, i, cT, cU, cV, cW, cX, a4, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, a5, c6, j, N, c7, a6, c8, c9, ap, a7 int64
	var da, db, a8, dc, dd, de, df, dg, a9, ba, dh, di, dj, dk, bb, bc int64
	var bd, be, bf, dl, dm, dn, do, dp, dq, dr, bg, bh, ds, dt, du, dv int64
	var dw, dx, bi, dy, aq, ar, dz, dA, dB, dC, bj, dD, dE, bk, dF, O int64
	var k, dG, dH, P, F, dI, dJ, dK, dL, dM, dN, bl, bm, dO, bn, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, bo, bp, bq, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, br int64
	var et, b, as, J, eu, ev, e, bs, at, ew, ex, ey, bt, ez, bu, g int32
	var bv, bw, au, W, eA, eB, eC, eD, Q, eE, bx, X, by, G, bz, Y int32
	var eF, Z, av, eG, bA, bB, bC, eH, eI, bD, eJ, eK, eL, eM, eN, bE int32
	var eO, aa, eP, ab, aw, eQ, bF, bG, bH, eR, eS, q, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, r, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, bI, ac, ft, ad, ax, fu, bJ, bK, bL, fv, fw, s, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, t int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, H, c, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, bM, bN, bO, ay, ae, gF, gG, gH, R, af, bP int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, u, hn, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, v, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, S, K, hV int32
	var w, bQ, bR, hW, ag, x, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, y, ie, ig, ih, ii, ij, ik, il, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, T, L, iw, z, bS, bT, ix int32
	var ah, iy, iz, iA, A, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, B, iW, iX, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, C int32
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var bU, I, jw, jx, jy, bV, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, jK int32
	var jL, jM, az, bW, jN, jO, jP, jQ, jR, jS, D, bX, bY, bZ, b0, jT float64
	var jU, b1, b2, ai, jV, n, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 float64
	var aA, b3, b4, aj, ak, h, b5, U, j6, b6, al float64
	_, _, _ = iV, jc, jf
	d = 0
	et = m.G0
	b = et - 1856
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	as = base.I32_wrap_i64(aB)
	if as != 33 {
		goto Q
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b8
	J = b + 1648
	eu = 0
	ev = m.G0
	e = ev - 48
	m.G0 = e
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	jL = *(*float64)(unsafe.Add(a, uint32(b+1248)))
	at = bs + base.I32_trunc_sat_f64_u(jL)
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if ew == eu {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if ex != 0 {
		goto S
	}
R:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aC
d:
	aE = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aE
	b9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b9
	bt = base.I32_wrap_i64(aE)
	if bt == 33 {
		goto T
	}
	if bt != 6 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665034322607079424
r:
	m.G0 = e + 48
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cd
	ez = Fn2593(m, b+1232, 7576, 6)
	a = m.M
	az = base.F64_convert_i32_s(ez)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = az
	if base.F64_ne(az, float64(0)) != 0 {
		goto W
	}
	bu = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[23]))))
	au = bv * 12
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[24])))
	eA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	if uint32(eA) <= uint32(W) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[24]))) = W + bw
	eB = *(*int32)(unsafe.Add(a, _consts[26]))
	eC = 72
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(W)>>4)))) = uint8(eC)
	Q = W
Y:
	eE = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	X = bx + Q
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	by = Q + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(X))) = bu
	base.MemoryFill(m, bx+by, int32(0), int32(32))
	G = g + Q
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 72
	bW = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = bW
	jN = *(*float64)(unsafe.Add(a, uint32(l3)))
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ce == 7 {
		goto Z
	}
	Y = bz
aa:
	if Y == 0 {
		Z = bu
		goto ab
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(g+Y)+6)))
	Z = eF
ab:
	if Z == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+Z<<2&28)+uint32(_consts[46])))
	if int32(uint32(av)>>16) != Z {
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g+Y)+12))
	bA = g + eG
	bB = av & 65535
	bC = bB << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cf
	jO = *(*float64)(unsafe.Add(a, uint32(bA+bC+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = jO
ac:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aF
	Fn2612(m, b+1824, b+1200, 87840, 1299536)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(l1)
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cj
	bD = g + l1
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[47]))))
	jP = *(*float64)(unsafe.Add(a, uint32(bD)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ck
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[15]))
	eL = Fn2579(m, eK+136, l1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(eL)
	aH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aH
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	co = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	Fn778(m, b+1488, b+1184, l1, b+1168, b+1152, b+1136, b+1120, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aJ
	jQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	bE = base.B2i32(aB&4294967295 != aJ) | base.B2i32(base.I32_trunc_sat_f64_u(jQ) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(bE)
	eO = *(*int32)(unsafe.Add(a, uint32(G)))
	if eO != 0 {
		goto e
	}
	jR = *(*float64)(unsafe.Add(a, uint32(l3)))
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cs == 7 {
		goto ad
	}
	aa = 0
ae:
	if aa == 0 {
		ab = eJ
		goto af
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(g+aa)+6)))
	ab = eP
af:
	if ab == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+ab<<2&28)+uint32(_consts[49])))
	if int32(uint32(aw)>>16) != ab {
		goto t
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g+aa)+12))
	bF = g + eQ
	bG = aw & 65535
	bH = bG << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ct
	jS = *(*float64)(unsafe.Add(a, uint32(bF+bH+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = jS
ag:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aK
	Fn781(m, b+1712, l1, b+1024)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	V = o & -129
	D = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if bE == 0 {
		goto ah
	}
	if V != 67 {
		goto u
	}
	q = base.I32_trunc_sat_f64_u(D)
	eT = *(*int32)(unsafe.Add(a, _consts[50]))
	if eT != q {
		goto ai
	}
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eU
ai:
	eV = *(*int32)(unsafe.Add(a, _consts[52]))
	if eV != q {
		goto aj
	}
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = eW
aj:
	eX = *(*int32)(unsafe.Add(a, _consts[54]))
	if eX != q {
		goto ak
	}
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = eY
ak:
	eZ = *(*int32)(unsafe.Add(a, _consts[56]))
	if eZ != q {
		goto al
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = e0
al:
	e1 = *(*int32)(unsafe.Add(a, _consts[58]))
	if e1 != q {
		goto am
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = e2
am:
	e3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if e3 != q {
		goto an
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = e4
an:
	e5 = *(*int32)(unsafe.Add(a, _consts[62]))
	if e5 != q {
		goto ao
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = e6
ao:
	e7 = *(*int32)(unsafe.Add(a, _consts[64]))
	if e7 != q {
		goto u
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = e8
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = o
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aN
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cw
	Fn1683(m, b+1792, b+928, b+912)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(aO+-1) {
		goto ap
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) != 1 {
		goto f
	}
v:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = am
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cC
	if 1 < uint64(am+-1) {
		goto aq
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) != 1 {
		goto g
	}
	H = b + 1776
c:
	aX = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aX
	l = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = l
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	c = base.I32_trunc_sat_f64_u(ai)
	ao = l & -129
	if ao != 67 {
		goto ar
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if f6 != c {
		goto as
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = f7
as:
	f8 = *(*int32)(unsafe.Add(a, _consts[52]))
	if f8 != c {
		goto at
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = f9
at:
	ga = *(*int32)(unsafe.Add(a, _consts[54]))
	if ga != c {
		goto au
	}
	gb = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gb
au:
	gc = *(*int32)(unsafe.Add(a, _consts[56]))
	if gc != c {
		goto av
	}
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = gd
av:
	ge = *(*int32)(unsafe.Add(a, _consts[58]))
	if ge != c {
		goto aw
	}
	gf = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = gf
aw:
	gg = *(*int32)(unsafe.Add(a, _consts[60]))
	if gg != c {
		goto ax
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = gh
ax:
	gi = *(*int32)(unsafe.Add(a, _consts[62]))
	if gi != c {
		goto ay
	}
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = gj
ay:
	gk = *(*int32)(unsafe.Add(a, _consts[64]))
	if gk != c {
		goto az
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = gl
az:
	gm = *(*int32)(unsafe.Add(a, _consts[50]))
	if gm != c {
		goto aA
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = gn
aA:
	gp = *(*int32)(unsafe.Add(a, _consts[52]))
	if gp != c {
		goto aB
	}
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = gq
aB:
	gr = *(*int32)(unsafe.Add(a, _consts[54]))
	if gr != c {
		goto aC
	}
	gs = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gs
aC:
	gt = *(*int32)(unsafe.Add(a, _consts[56]))
	if gt != c {
		goto aD
	}
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = gu
aD:
	gv = *(*int32)(unsafe.Add(a, _consts[58]))
	if gv != c {
		goto aE
	}
	gw = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = gw
aE:
	gx = *(*int32)(unsafe.Add(a, _consts[60]))
	if gx != c {
		goto aF
	}
	gy = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = gy
aF:
	gz = *(*int32)(unsafe.Add(a, _consts[62]))
	if gz != c {
		goto aG
	}
	gA = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = gA
aG:
	gB = *(*int32)(unsafe.Add(a, _consts[64]))
	if gB != c {
		goto h
	}
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = gC
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cX
	Fn2612(m, b+1488, b+800, 87784, 1299752)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a4
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cY
	if a4 != 1 {
		goto w
	}
	jV = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_ne(jV, float64(6)) != 0 {
		goto w
	}
	if ao != 67 {
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, _consts[50]))
	if gN != c {
		goto aH
	}
	gO = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = gO
aH:
	gP = *(*int32)(unsafe.Add(a, _consts[52]))
	if gP != c {
		goto aI
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = gQ
aI:
	gR = *(*int32)(unsafe.Add(a, _consts[54]))
	if gR != c {
		goto aJ
	}
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gS
aJ:
	gT = *(*int32)(unsafe.Add(a, _consts[56]))
	if gT != c {
		goto aK
	}
	gU = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = gU
aK:
	gV = *(*int32)(unsafe.Add(a, _consts[58]))
	if gV != c {
		goto aL
	}
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = gW
aL:
	gX = *(*int32)(unsafe.Add(a, _consts[60]))
	if gX != c {
		goto aM
	}
	gY = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = gY
aM:
	gZ = *(*int32)(unsafe.Add(a, _consts[62]))
	if gZ != c {
		goto aN
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = g0
aN:
	g1 = *(*int32)(unsafe.Add(a, _consts[64]))
	if g1 != c {
		goto x
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = g2
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cZ
	Fn783(m, l4, b, b+784)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c3
	Fn814(m, b+1488, b+768, b+752)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g5 == 0 {
		goto aO
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
b:
	m.G0 = b + 1856
	return
Q:
	az = base.F64_convert_i32_u(base.B2i32(2 < uint32(as&-5)) & base.B2i32(as&-129 != 67))
	goto V
S:
	ey = *(*int32)(unsafe.Add(a, uint32(at)+4))
	E = *(*int64)(unsafe.Add(a, uint32(bs+ey)))
	if E == 0 {
		aD = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aD
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aD
		goto d
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = E
		goto d
	}
	if E&4398046511104 != 0 {
		Fn2482(m, e+32, E)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto d
U:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665051914793123840
	goto r
T:
	ca = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cb
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	jM = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(jM))
	goto r
e:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(bj+-1) {
		goto aP
	}
	aA = float64(0)
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_gt(b3, aA)|base.F64_lt(b3, aA) == 1 {
		goto y
	}
	aj = aA
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = aj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bk
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dF
	O = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1728))
aQ:
	h = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	k = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	iV = base.B2i32(k&-129 != 67)
	if k&-129 != 67 {
		goto z
	}
	B = base.I32_trunc_sat_f64_u(h)
	iW = *(*int32)(unsafe.Add(a, _consts[50]))
	if iW != B {
		goto aR
	}
	iX = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = iX
aR:
	iY = *(*int32)(unsafe.Add(a, _consts[52]))
	if iY != B {
		goto aS
	}
	iZ = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = iZ
aS:
	i0 = *(*int32)(unsafe.Add(a, _consts[54]))
	if i0 != B {
		goto aT
	}
	i1 = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = i1
aT:
	i2 = *(*int32)(unsafe.Add(a, _consts[56]))
	if i2 != B {
		goto aU
	}
	i3 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = i3
aU:
	i4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if i4 != B {
		goto aV
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = i5
aV:
	i6 = *(*int32)(unsafe.Add(a, _consts[60]))
	if i6 != B {
		goto aW
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = i7
aW:
	i8 = *(*int32)(unsafe.Add(a, _consts[62]))
	if i8 != B {
		goto aX
	}
	i9 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = i9
aX:
	ja = *(*int32)(unsafe.Add(a, _consts[64]))
	if ja != B {
		goto z
	}
	jb = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = jb
z:
	jc = base.B2i32(1 < uint64(O+-1))
	if 1 < uint64(O+-1) {
		goto aY
	}
	b5 = float64(0)
	if base.F64_gt(ak, b5)|base.F64_lt(ak, b5) != 1 {
		goto j
	}
	U = float64(-1)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = U
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = P
	jf = base.B2i32(k != P)
	if k != P {
		goto aZ
	}
	if base.F64_ne(h, U) != 0 {
		goto k
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = h
	jK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if jK == 0 {
		goto a1
	}
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = es
	goto b
W:
	gE = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = 72
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<1)+uint32(_consts[23]))))
	ay = bN * 12
	ae = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	gF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[25])))
	if uint32(gF) <= uint32(ae) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24]))) = ae + bO
	gG = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(ae)>>4)))) = uint8(bM)
	R = ae
a3:
	af = gE + R
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = R + 16
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = bP
	aZ = 4648189804469551104
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	Fn2574(m, R, bP, b+144)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = p
	a1 = 4648189804469551104
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = p
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(R)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	Fn776(m, b+1824, b+128, b+112, b+96, b+80)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn984(m, b+1552, b+64, b+48, b+32, b+16)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	Fn2499(m, b)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eD = Fn2503(m, bw, 72)
	a = m.M
	Q = eD
	goto Y
Z:
	Y = base.I32_trunc_sat_f64_u(jN)
	goto aa
s:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ch
	Fn1525(m, b+1488, b+1216, 98544, 1299464)
	a = m.M
	eH = m.ExcPending
	if eH == 0 {
		goto ac
	}
a:
	return
ad:
	aa = base.I32_trunc_sat_f64_u(jR)
	goto ae
t:
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cv
	Fn1525(m, b+1488, b+1040, 98544, 1299608)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto ag
ah:
	if V != 67 {
		goto B
	}
	s = base.I32_trunc_sat_f64_u(D)
	fx = *(*int32)(unsafe.Add(a, _consts[50]))
	if fx != s {
		goto a4
	}
	fy = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fy
a4:
	fz = *(*int32)(unsafe.Add(a, _consts[52]))
	if fz != s {
		goto a5
	}
	fA = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fA
a5:
	fB = *(*int32)(unsafe.Add(a, _consts[54]))
	if fB != s {
		goto a6
	}
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fC
a6:
	fD = *(*int32)(unsafe.Add(a, _consts[56]))
	if fD != s {
		goto a7
	}
	fE = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fE
a7:
	fF = *(*int32)(unsafe.Add(a, _consts[58]))
	if fF != s {
		goto a8
	}
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = fG
a8:
	fH = *(*int32)(unsafe.Add(a, _consts[60]))
	if fH != s {
		goto a9
	}
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = fI
a9:
	fJ = *(*int32)(unsafe.Add(a, _consts[62]))
	if fJ != s {
		goto ba
	}
	fK = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = fK
ba:
	fL = *(*int32)(unsafe.Add(a, _consts[64]))
	if fL != s {
		goto B
	}
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = fM
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = o
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aU
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cJ
	Fn1683(m, b+1488, b+1008, b+992)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = an
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cK
	if 1 < uint64(an+-1) {
		goto bb
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) != 1 {
		goto l
	}
	H = b + 1792
	goto c
f:
	if V != 67 {
		goto C
	}
	r = base.I32_trunc_sat_f64_u(D)
	fb = *(*int32)(unsafe.Add(a, _consts[50]))
	if fb != r {
		goto bc
	}
	fc = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fc
bc:
	fd = *(*int32)(unsafe.Add(a, _consts[52]))
	if fd != r {
		goto bd
	}
	fe = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fe
bd:
	ff = *(*int32)(unsafe.Add(a, _consts[54]))
	if ff != r {
		goto be
	}
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fg
be:
	fh = *(*int32)(unsafe.Add(a, _consts[56]))
	if fh != r {
		goto bf
	}
	fi = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fi
bf:
	fj = *(*int32)(unsafe.Add(a, _consts[58]))
	if fj != r {
		goto bg
	}
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = fk
bg:
	fl = *(*int32)(unsafe.Add(a, _consts[60]))
	if fl != r {
		goto bh
	}
	fm = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = fm
bh:
	fn = *(*int32)(unsafe.Add(a, _consts[62]))
	if fn != r {
		goto bi
	}
	fo = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = fo
bi:
	fp = *(*int32)(unsafe.Add(a, _consts[64]))
	if fp != r {
		goto C
	}
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = fq
C:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aQ
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	Fn1683(m, b+1488, b+880, b+864)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cB
	goto v
ap:
	if aO == 0 {
		goto f
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cy
	fa = Fn2487(m, b+896)
	a = m.M
	if fa != 0 {
		goto v
	}
	goto f
g:
	bI = 0
	jT = *(*float64)(unsafe.Add(a, uint32(l3)))
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cF == 7 {
		goto bj
	}
	ac = bI
bk:
	if ac == 0 {
		ad = bI
		goto bl
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(g+ac)+6)))
	ad = ft
bl:
	if ad == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+ad<<2&28)+uint32(_consts[66])))
	if int32(uint32(ax)>>16) != ad {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g+ac)+12))
	bJ = g + fu
	bK = ax & 65535
	bL = bK << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cG
	jU = *(*float64)(unsafe.Add(a, uint32(bJ+bL+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = jU
bm:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	Fn779(m, b+1776, b+816)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	H = b + 1776
	goto c
aq:
	if am == 0 {
		goto g
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cE
	fs = Fn2487(m, b+848)
	a = m.M
	if fs == 0 {
		goto g
	}
	H = b + 1776
	goto c
bj:
	ac = base.I32_trunc_sat_f64_u(jT)
	goto bk
D:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cI
	Fn1525(m, b+1488, b+832, 98544, 1299680)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto bm
l:
	if V != 67 {
		goto E
	}
	t = base.I32_trunc_sat_f64_u(D)
	fP = *(*int32)(unsafe.Add(a, _consts[50]))
	if fP != t {
		goto bn
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fQ
bn:
	fR = *(*int32)(unsafe.Add(a, _consts[52]))
	if fR != t {
		goto bo
	}
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fS
bo:
	fT = *(*int32)(unsafe.Add(a, _consts[54]))
	if fT != t {
		goto bp
	}
	fU = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fU
bp:
	fV = *(*int32)(unsafe.Add(a, _consts[56]))
	if fV != t {
		goto bq
	}
	fW = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fW
bq:
	fX = *(*int32)(unsafe.Add(a, _consts[58]))
	if fX != t {
		goto br
	}
	fY = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = fY
br:
	fZ = *(*int32)(unsafe.Add(a, _consts[60]))
	if fZ != t {
		goto bs
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = f0
bs:
	f1 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f1 != t {
		goto bt
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = f2
bt:
	f3 = *(*int32)(unsafe.Add(a, _consts[64]))
	if f3 != t {
		goto E
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = f4
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aW
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cN
	Fn1683(m, b+1488, b+960, b+944)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cP
	H = b + 1792
	goto c
bb:
	if an == 0 {
		goto l
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cM
	fO = Fn2487(m, b+976)
	a = m.M
	if fO == 0 {
		goto l
	}
	H = b + 1792
	goto c
ar:
	if base.I32_wrap_i64(l) != 7 {
		goto h
	}
	if c != 0 {
		goto h
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gD != 0 {
		cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = cR
		goto b
	}
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto b
a2:
	gH = Fn2503(m, bO, bM)
	a = m.M
	R = gH
	goto a3
w:
	if ao != 67 {
		goto F
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if g6 != c {
		goto bu
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = g7
bu:
	g8 = *(*int32)(unsafe.Add(a, _consts[52]))
	if g8 != c {
		goto bv
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = g9
bv:
	ha = *(*int32)(unsafe.Add(a, _consts[54]))
	if ha != c {
		goto bw
	}
	hb = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = hb
bw:
	hc = *(*int32)(unsafe.Add(a, _consts[56]))
	if hc != c {
		goto bx
	}
	hd = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = hd
bx:
	he = *(*int32)(unsafe.Add(a, _consts[58]))
	if he != c {
		goto by
	}
	hf = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = hf
by:
	hg = *(*int32)(unsafe.Add(a, _consts[60]))
	if hg != c {
		goto bz
	}
	hh = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = hh
bz:
	hi = *(*int32)(unsafe.Add(a, _consts[62]))
	if hi != c {
		goto bA
	}
	hj = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = hj
bA:
	hk = *(*int32)(unsafe.Add(a, _consts[64]))
	if hk != c {
		goto F
	}
	hl = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = hl
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c6
	Fn783(m, b+1712, b, b+736)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	j = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	N = j & -129
	if N != 67 {
		goto G
	}
	u = base.I32_trunc_sat_f64_u(n)
	hn = *(*int32)(unsafe.Add(a, _consts[50]))
	if hn != u {
		goto bB
	}
	ho = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = ho
bB:
	hp = *(*int32)(unsafe.Add(a, _consts[52]))
	if hp != u {
		goto bC
	}
	hq = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = hq
bC:
	hr = *(*int32)(unsafe.Add(a, _consts[54]))
	if hr != u {
		goto bD
	}
	hs = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = hs
bD:
	ht = *(*int32)(unsafe.Add(a, _consts[56]))
	if ht != u {
		goto bE
	}
	hu = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = hu
bE:
	hv = *(*int32)(unsafe.Add(a, _consts[58]))
	if hv != u {
		goto bF
	}
	hw = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = hw
bF:
	hx = *(*int32)(unsafe.Add(a, _consts[60]))
	if hx != u {
		goto bG
	}
	hy = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = hy
bG:
	hz = *(*int32)(unsafe.Add(a, _consts[62]))
	if hz != u {
		goto bH
	}
	hA = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = hA
bH:
	hB = *(*int32)(unsafe.Add(a, _consts[64]))
	if hB != u {
		goto G
	}
	hC = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = hC
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c7
	Fn2612(m, b+1488, b+720, 72672, 1300688)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a6
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c8
	if a6 != 1 {
		goto bI
	}
	jW = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_eq(jW, float64(9)) != 0 {
		goto e
	}
bI:
	if N != 67 {
		goto H
	}
	v = base.I32_trunc_sat_f64_u(n)
	hE = *(*int32)(unsafe.Add(a, _consts[50]))
	if hE != v {
		goto bJ
	}
	hF = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = hF
bJ:
	hG = *(*int32)(unsafe.Add(a, _consts[52]))
	if hG != v {
		goto bK
	}
	hH = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = hH
bK:
	hI = *(*int32)(unsafe.Add(a, _consts[54]))
	if hI != v {
		goto bL
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = hJ
bL:
	hK = *(*int32)(unsafe.Add(a, _consts[56]))
	if hK != v {
		goto bM
	}
	hL = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = hL
bM:
	hM = *(*int32)(unsafe.Add(a, _consts[58]))
	if hM != v {
		goto bN
	}
	hN = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = hN
bN:
	hO = *(*int32)(unsafe.Add(a, _consts[60]))
	if hO != v {
		goto bO
	}
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = hP
bO:
	hQ = *(*int32)(unsafe.Add(a, _consts[62]))
	if hQ != v {
		goto bP
	}
	hR = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = hR
bP:
	hS = *(*int32)(unsafe.Add(a, _consts[64]))
	if hS != v {
		goto H
	}
	hT = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = hT
H:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c9
	Fn2612(m, b+1776, b+704, 72672, 1300760)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ap
	a7 = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	da = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = db
	S = b + 688
	K = b + 672
	hV = m.G0
	w = hV - 32
	m.G0 = w
	a8 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if a8 != ap {
		goto bQ
	}
	dc = *(*int64)(unsafe.Add(a, uint32(K)+8))
	jX = *(*float64)(unsafe.Add(a, uint32(S)))
	jY = *(*float64)(unsafe.Add(a, uint32(K)))
	ag = base.B2i32(dc == 1) & base.F64_eq(jX, jY)
m:
	m.G0 = w + 32
	if ag == 0 {
		goto bR
	}
	if N != 67 {
		goto I
	}
	x = base.I32_trunc_sat_f64_u(n)
	hX = *(*int32)(unsafe.Add(a, _consts[50]))
	if hX != x {
		goto bS
	}
	hY = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = hY
bS:
	hZ = *(*int32)(unsafe.Add(a, _consts[52]))
	if hZ != x {
		goto bT
	}
	h0 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = h0
bT:
	h1 = *(*int32)(unsafe.Add(a, _consts[54]))
	if h1 != x {
		goto bU
	}
	h2 = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = h2
bU:
	h3 = *(*int32)(unsafe.Add(a, _consts[56]))
	if h3 != x {
		goto bV
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = h4
bV:
	h5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if h5 != x {
		goto bW
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = h6
bW:
	h7 = *(*int32)(unsafe.Add(a, _consts[60]))
	if h7 != x {
		goto bX
	}
	h8 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = h8
bX:
	h9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if h9 != x {
		goto bY
	}
	ia = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = ia
bY:
	ib = *(*int32)(unsafe.Add(a, _consts[64]))
	if ib != x {
		goto I
	}
	ic = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = ic
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	a9 = 4681884338302746624
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ba
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dh
	Fn1090(m, b+1488, b+656, b+640)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.F64_eq(j1, float64(0)) != 0 {
		goto bZ
	}
	if N != 67 {
		goto J
	}
	y = base.I32_trunc_sat_f64_u(n)
	ie = *(*int32)(unsafe.Add(a, _consts[50]))
	if ie != y {
		goto b0
	}
	ig = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = ig
b0:
	ih = *(*int32)(unsafe.Add(a, _consts[52]))
	if ih != y {
		goto b1
	}
	ii = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = ii
b1:
	ij = *(*int32)(unsafe.Add(a, _consts[54]))
	if ij != y {
		goto b2
	}
	ik = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = ik
b2:
	il = *(*int32)(unsafe.Add(a, _consts[56]))
	if il != y {
		goto b3
	}
	im = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = im
b3:
	in = *(*int32)(unsafe.Add(a, _consts[58]))
	if in != y {
		goto b4
	}
	io = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = io
b4:
	ip = *(*int32)(unsafe.Add(a, _consts[60]))
	if ip != y {
		goto b5
	}
	iq = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = iq
b5:
	ir = *(*int32)(unsafe.Add(a, _consts[62]))
	if ir != y {
		goto b6
	}
	is = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = is
b6:
	it = *(*int32)(unsafe.Add(a, _consts[64]))
	if it != y {
		goto J
	}
	iu = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = iu
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	di = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = di
	Fn2612(m, b+1680, b+624, 104016, 1300832)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dk
b7:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bc
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bd
	be = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	T = b + 608
	L = b + 592
	iw = m.G0
	z = iw - 32
	m.G0 = z
	bf = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if bf != 1 {
		goto b8
	}
	dl = *(*int64)(unsafe.Add(a, uint32(L)+8))
	j2 = *(*float64)(unsafe.Add(a, uint32(T)))
	j3 = *(*float64)(unsafe.Add(a, uint32(L)))
	ah = base.B2i32(dl == 1) & base.F64_eq(j2, j3)
n:
	m.G0 = z + 32
	if ah != 0 {
		goto b9
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dr
	Fn2612(m, b+1488, b+576, 103880, 1300904)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dv
	Fn1682(m, b+1488, b+560, b+544, b+528)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
b9:
	iA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iA == 0 {
		goto ca
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	goto b
aO:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto b
bR:
	if N != 67 {
		goto K
	}
	A = base.I32_trunc_sat_f64_u(n)
	iB = *(*int32)(unsafe.Add(a, _consts[50]))
	if iB != A {
		goto cb
	}
	iC = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = iC
cb:
	iD = *(*int32)(unsafe.Add(a, _consts[52]))
	if iD != A {
		goto cc
	}
	iE = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = iE
cc:
	iF = *(*int32)(unsafe.Add(a, _consts[54]))
	if iF != A {
		goto cd
	}
	iG = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = iG
cd:
	iH = *(*int32)(unsafe.Add(a, _consts[56]))
	if iH != A {
		goto ce
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = iI
ce:
	iJ = *(*int32)(unsafe.Add(a, _consts[58]))
	if iJ != A {
		goto cf
	}
	iK = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = iK
cf:
	iL = *(*int32)(unsafe.Add(a, _consts[60]))
	if iL != A {
		goto cg
	}
	iM = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = iM
cg:
	iN = *(*int32)(unsafe.Add(a, _consts[62]))
	if iN != A {
		goto ch
	}
	iO = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = iO
ch:
	iP = *(*int32)(unsafe.Add(a, _consts[64]))
	if iP != A {
		goto K
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = iQ
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	Fn2612(m, b+1488, b+512, 103880, 1300976)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aq
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	Fn1682(m, b+1488, b+496, b+480, b+464)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto e
bQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bR = base.I32_wrap_i64(a8)
	if bR&-129 != 67 {
		goto ci
	}
	if bQ&-129 == 67 {
		dd = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = dd
		de = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = de
		df = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(w))) = df
		dg = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = dg
		hW = Fn2594(m, w+16, w)
		a = m.M
		ag = hW
		goto m
	}
ci:
	if bR != bQ {
		ag = 0
		goto m
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(S)))
	j0 = *(*float64)(unsafe.Add(a, uint32(K)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(jZ) == base.I32_trunc_sat_f64_u(j0))
	goto m
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = 0
	goto b7
b8:
	bS = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bT = base.I32_wrap_i64(bf)
	if bT&-129 != 67 {
		goto cj
	}
	if bS&-129 == 67 {
		dm = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = dm
		dn = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = dn
		do = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(z))) = do
		dp = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = dp
		ix = Fn2594(m, z+16, z)
		a = m.M
		ah = ix
		goto n
	}
cj:
	if bT != bS {
		ah = 0
		goto n
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(T)))
	j5 = *(*float64)(unsafe.Add(a, uint32(L)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(j4) == base.I32_trunc_sat_f64_u(j5))
	goto n
ca:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
y:
	iU = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = base.F64_add(base.F64_convert_i32_u(iU), float64(-1))
	goto i
aP:
	b4 = float64(0)
	if bj == 0 {
		aj = b4
		goto i
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dE
	iT = Fn2487(m, b+448)
	a = m.M
	if iT == 0 {
		aj = b4
		goto i
	}
	goto y
j:
	je = *(*int32)(unsafe.Add(a, uint32(G)))
	U = base.F64_convert_i32_u(je)
	goto A
aY:
	if O == 0 {
		goto j
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	jd = Fn2487(m, b+432)
	a = m.M
	if jd == 0 {
		goto j
	}
	U = float64(-1)
	goto A
k:
	if k&-129 != 67 {
		goto ck
	}
	C = base.I32_trunc_sat_f64_u(h)
	jg = *(*int32)(unsafe.Add(a, _consts[50]))
	if jg != C {
		goto cl
	}
	jh = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = jh
cl:
	ji = *(*int32)(unsafe.Add(a, _consts[52]))
	if ji != C {
		goto cm
	}
	jj = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = jj
cm:
	jk = *(*int32)(unsafe.Add(a, _consts[54]))
	if jk != C {
		goto cn
	}
	jl = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = jl
cn:
	jm = *(*int32)(unsafe.Add(a, _consts[56]))
	if jm != C {
		goto co
	}
	jn = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = jn
co:
	jo = *(*int32)(unsafe.Add(a, _consts[58]))
	if jo != C {
		goto cp
	}
	jp = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = jp
cp:
	jq = *(*int32)(unsafe.Add(a, _consts[60]))
	if jq != C {
		goto cq
	}
	jr = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = jr
cq:
	js = *(*int32)(unsafe.Add(a, _consts[62]))
	if js != C {
		goto cr
	}
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = jt
cr:
	ju = *(*int32)(unsafe.Add(a, _consts[64]))
	if ju != C {
		goto cs
	}
	jv = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = jv
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = h
ct:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dV
	Fn1683(m, b+1488, b+368, b+352)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dX
L:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	Fn2612(m, b+1488, b+336, 87784, 1301048)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bq
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dY
	if bq != 1 {
		goto M
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_ne(j6, float64(6)) != 0 {
		goto M
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d0
	Fn783(m, b+1664, b, b+320)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	Fn814(m, b+1776, b+304, b+288)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
cu:
	if 1 < uint64(O+-1) {
		goto cv
	}
	b6 = float64(0)
	if base.F64_gt(ak, b6)|base.F64_lt(ak, b6) != 1 {
		goto o
	}
	al = float64(-1)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	if k != P {
		goto cw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_add(h, al)
cx:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eq
	goto aQ
aZ:
	if base.I32_wrap_i64(k) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(U) {
		goto a0
	}
	goto k
ck:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = k
	if k != P {
		goto ct
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto O
	}
	I = base.I32_trunc_sat_f64_u(h)
cy:
	if 2147483646 < uint32(I) {
		goto P
	}
	if base.F64_ne(h, base.F64_convert_i32_u(I)) != 0 {
		goto P
	}
	jw = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(jw) <= uint32(I) {
		goto p
	}
	jx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(jx) <= uint32(I) {
		goto p
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	F = *(*int64)(unsafe.Add(a, uint32(g+jy+I<<3)))
	if F == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(F) {
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = F
q:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bm
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dO
	if base.I32_wrap_i64(bm) != 0 {
		goto cA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bW
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dP
	Fn1583(m, b+1760, b+384, I)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
cA:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dR
	goto L
O:
	if base.F64_gt(h, float64(0)) != 0 {
		goto cB
	}
	bU = 0
cC:
	I = bU
	goto cy
cB:
	bU = -1
	goto cC
p:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bl
	goto q
P:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dL
	Fn1683(m, b+1488, b+416, b+400)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dN
	goto L
cz:
	if F&4398046511104 != 0 {
		bV = b + 1488
		*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto q
M:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d6
	Fn783(m, b+1760, b, b+272)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d8
	Fn2612(m, b+1696, b+256, 103880, 1301120)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ee
	Fn1682(m, b+1488, b+240, b+224, b+208)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eg
	goto cu
o:
	al = float64(1)
	goto N
cv:
	if O == 0 {
		goto o
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ei
	jI = Fn2487(m, b+192)
	a = m.M
	if jI == 0 {
		goto o
	}
	al = float64(-1)
	goto N
cw:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = em
	Fn1004(m, b+1488, b+176, b+160)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eo
	goto cx
a1:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto b
}
func Fn960(m *base.Module) {
	a := m.M
	var cb, b, an, ao, Y, w, cc, cd, ce, cf, e, cg, ap, ch, aq, ci int32
	var ar, cj, as, at, Z, x, ck, cl, cm, cn, y, co, cp, z, au, av int32
	var aw, f, o, cq, cr, cs, ct, cu, d, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ax, cP, ay int32
	var az, aa, A, cQ, cR, cS, cT, B, cU, cV, C, aA, aB, aC, c, cW int32
	var cX, cY, cZ, c0, c1, c2, ab, c3, D, j, c4, g, aD, ac, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, aE, di, aF, aG, dj int32
	var dk, dl, dm, dn, aH, aI, ad, E, do, dp, dq, dr, p, ds, aJ, dt int32
	var aK, du, aL, dv, dw, aM, dx, aN, aO, ae, F, dy, dz, dA, dB, G int32
	var dC, dD, H, aP, aQ, aR, k, dE, aS, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, aT, aU, af, I, dQ, dR, dS, dT, h, aV, dU, J int32
	var dV, aW, aX, ag, K, dW, dX, dY, dZ, q, aY, d0, L, d1, d2, d3 int32
	var d4, d5, aZ, a0, ah, N, d6, d7, d8, d9, r, a1, ea, O, eb, ec int32
	var ed, ee, ef, a2, a3, ai, P, eg, eh, ei, ej, s, a4, ek, Q, el int32
	var em, en, eo, ep, a5, a6, aj, R, eq, er, es, et, t, a7, eu, S int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, a8, a9, ba, ak, T, eF int32
	var eG, eH, l, U, bb, eI, eJ, eK, eL, bc, bd, be, al, V, eM, eN int32
	var eO, u, W, bf, eP, eQ, eR int32
	var eS, bg, bh, bi, bj, bk, eT, bl, eU, eV, eW, eX float64
	var X, bm, eY, eZ, e0, e1, e2, bn, e3, e4, e5, e6, e7, bo, n, bp int64
	var bq, br, e8, e9, am, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, bs, bt, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, v, bu, bv, bw, bx, by, fB, fC, fD, fE, bz, bA, fF, fG int64
	var bB, bC, bD, fH, fI, fJ, bE, bF, bG, fK, fL, fM, bH, bI, bJ, fN int64
	var fO, fP, bK, bL, bM, fQ, bN, bO, bP, bQ, bR, fR, fS, fT, i, bS int64
	var bT, bU, bV, bW, fU, bX, bY, bZ, b0, b1, b2, b3, b4, b5, fV, fW int64
	var fX, b6, b7, b8, b9, ca, fY, fZ, f0 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = c1, c2, de, df, dJ, dK, dN, dO, eA, eB, eD, eE
	cb = m.G0
	b = cb - 1248
	m.G0 = b
	an = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[23]))))
	Y = an * 12
	w = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[25])))
	if uint32(cc) <= uint32(w) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24]))) = w + ao
	cd = *(*int32)(unsafe.Add(a, _consts[26]))
	ce = 37
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(w)>>4)))) = uint8(ce)
	e = w
e:
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cg+e))) = 0
	ap = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = ch + e + ap
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aq)+16)) = uint8(ap)
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ci+e)+4)) = 1
	ar = b + 1232
	cj = 4
	as = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[23]))))
	Z = as * 12
	x = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	if uint32(ck) <= uint32(x) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24]))) = x + at
	cl = *(*int32)(unsafe.Add(a, _consts[26]))
	cm = 7
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(x)>>4)))) = uint8(cm)
	y = x
g:
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_convert_i32_u(y)
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	z = cp + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(cj)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	au = y + 16
	av = 2147483647
	if uint32(au) < uint32(av) {
		goto h
	}
	aw = av
i:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aw
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	o = f + base.I32_trunc_sat_f64_u(eS)
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 33686018
	cq = 4
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cq)
	cr = Fn2581(m, 63992)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cr)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e0
	Fn1456(m, b+1216, b+704, 1049752, b+688)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[68])) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[69])) = e2
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	cv = Fn2579(m, d+23, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	bg = base.F64_convert_i32_u(cv)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bg
	cx = Fn2579(m, d+28, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 6
	bh = base.F64_convert_i32_u(cx)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = bh
	cz = Fn2579(m, d+29, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn2579(m, d+30, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 6
	bi = base.F64_convert_i32_u(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = bi
	cD = Fn2579(m, d+31, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	bj = base.F64_convert_i32_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = bj
	cF = Fn2579(m, d+32, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn2579(m, d+33, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn2579(m, d+34, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn2579(m, d+36, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 6
	bk = base.F64_convert_i32_u(cL)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bk
	cN = Fn2579(m, d+37, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ax = b + 1152
	cP = 16
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[23]))))
	aa = ay * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	if uint32(cQ) <= uint32(A) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24]))) = A + az
	cR = *(*int32)(unsafe.Add(a, _consts[26]))
	cS = 7
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(A)>>4)))) = uint8(cS)
	B = A
k:
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_convert_i32_u(B)
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	C = cV + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(cP)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(cU)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	aA = B + 16
	aB = 2147483647
	if uint32(aA) < uint32(aB) {
		goto l
	}
	aC = aB
m:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aC
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	c = f + base.I32_trunc_sat_f64_u(eT)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(cz)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bi
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bj
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(cF)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(cH)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(cJ)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(cN)
	cW = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(cW)
	cX = 10
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cX)
	cY = Fn2581(m, 64600)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(cY)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bn
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e5
	Fn1456(m, b+1104, b+672, 1049752, b+656)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = 8
	*(*int64)(unsafe.Add(a, _consts[72])) = 6
	c2 = 0
	*(*int64)(unsafe.Add(a, _consts[73])) = 4679322476210028544
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[74])) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, _consts[75])) = e7
	ab = Fn2581(m, 64776)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 72
	bl = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bl
	D = f + e
	j = 0
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(f+ab)))
	if c4 <= j {
		goto o
	}
	g = b + 1104
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = aD + ab
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(c5) <= uint32(j) {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(j) < uint32(c6) {
		goto q
	}
p:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(g))) = bo
b:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if base.I32_wrap_i64(bq) != 0 {
		am = bq
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bl
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	Fn1583(m, b+1104, b+144, j)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	am = e9
r:
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, _consts[76])) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = eU
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, _consts[77])) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = am
	c9 = Fn1330(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(c9)
	db = *(*int32)(unsafe.Add(a, _consts[76]))
	if db != 1 {
		goto s
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fc
	fd = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	fe = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	Fn1121(m, b+1184, b+96, b+80)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
t:
	de = 0
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, _consts[78])) = fl
	df = 8
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, _consts[79])) = fm
	eV = *(*float64)(unsafe.Add(a, _consts[78]))
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = eV
	fn = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(fn)
	dg = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(dg) < 3 {
		goto c
	}
	dh = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if aE == dh {
		goto c
	}
	if uint32(e) < uint32(aE) {
		goto u
	}
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = int32(uint32(e) >> 5)
	aG = di + aF&134217472 + aF&224
	fo = *(*int64)(unsafe.Add(a, uint32(aG)))
	fp = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if fo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(fp^-1) == 0 {
		goto c
	}
u:
	dj = *(*int32)(unsafe.Add(a, _consts[3]))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(e)>>9)))) = uint8(dk)
c:
	dl = Fn1330(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fq
	fr = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(dl)
	eW = *(*float64)(unsafe.Add(a, uint32(D)+8))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[23]))))
	ad = aH * 12
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24])))
	do = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[25])))
	if uint32(do) <= uint32(E) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24]))) = E + aI
	dp = *(*int32)(unsafe.Add(a, _consts[26]))
	dq = 37
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(E)>>4)))) = uint8(dq)
	p = E
w:
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ds+p))) = e
	aJ = 0
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = dt + p + aJ
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aK)+16)) = uint8(aJ)
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(du+p)+4)) = 1
	aL = f + p
	*(*uint8)(unsafe.Add(a, uint32(aL)+16)) = uint8(dn)
	*(*float64)(unsafe.Add(a, uint32(aL)+8)) = eW
	dv = Fn2579(m, d+40, p)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aM = b + 1168
	dx = 4
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[23]))))
	ae = aN * 12
	F = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24])))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[25])))
	if uint32(dy) <= uint32(F) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24]))) = F + aO
	dz = *(*int32)(unsafe.Add(a, _consts[26]))
	dA = 7
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(F)>>4)))) = uint8(dA)
	G = F
y:
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_convert_i32_u(G)
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	H = dD + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(dx)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(dC)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	aP = G + 16
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto z
	}
	aR = aQ
A:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aR
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	k = f + base.I32_trunc_sat_f64_u(eX)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 33686022
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bs
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(dv)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bs
	dE = 4
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(dE)
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	if aS != 0 {
		goto B
	}
	dF = Fn2581(m, 64824)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(dF)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fu
	Fn1456(m, b+1104, b+64, 1050192, b+48)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
C:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fA
	Fn1140(m, b+1104, b+32, b+16, b)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	j = j + 1
	goto n
d:
	cf = Fn2503(m, ao, 37)
	a = m.M
	e = cf
	goto e
f:
	cn = Fn2503(m, at, 7)
	a = m.M
	y = cn
	goto g
h:
	aw = au
	goto i
a:
	return
j:
	cT = Fn2503(m, az, 7)
	a = m.M
	B = cT
	goto k
l:
	aC = aA
	goto m
o:
	dJ = 8
	v = 6
	*(*int64)(unsafe.Add(a, _consts[81])) = v
	dK = 0
	*(*int64)(unsafe.Add(a, _consts[82])) = 4679324125477470208
	*(*int64)(unsafe.Add(a, _consts[83])) = v
	*(*int64)(unsafe.Add(a, _consts[84])) = 4679325774744911872
	*(*int64)(unsafe.Add(a, _consts[85])) = v
	*(*int64)(unsafe.Add(a, _consts[86])) = 4679326324500725760
	*(*int64)(unsafe.Add(a, _consts[87])) = v
	*(*int64)(unsafe.Add(a, _consts[88])) = 4679326874256539648
	bu = 4682995394802614272
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = v
	bv = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	Fn1139(m, b+1216, b+640, b+624, 132808088)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bx
	by = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fE
	Fn1516(m, b+1104, b+608, b+592, b+576, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = 0
	bz = 4679331272303050752
	*(*int64)(unsafe.Add(a, _consts[89])) = bz
	dO = 8
	bA = 6
	*(*int64)(unsafe.Add(a, _consts[90])) = bA
	*(*int64)(unsafe.Add(a, _consts[91])) = 195
	*(*int64)(unsafe.Add(a, _consts[92])) = 4679176241163534336
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bA
	dP = 4
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[23]))))
	af = aT * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	dQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	if uint32(dQ) <= uint32(I) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24]))) = I + aU
	dR = *(*int32)(unsafe.Add(a, _consts[26]))
	dS = 72
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(I)>>4)))) = uint8(dS)
	h = I
E:
	aV = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	J = dU + h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = aV
	dV = 2
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[23]))))
	ag = aW * 12
	K = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	dW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	if uint32(dW) <= uint32(K) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24]))) = K + aX
	dX = *(*int32)(unsafe.Add(a, _consts[26]))
	dY = 72
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(K)>>4)))) = uint8(dY)
	q = K
G:
	aY = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = d0 + q
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = aY
	fF = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fF
	d1 = 0
	fG = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fG
	Fn2575(m, q, d1, b+560)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bB
	bC = 4679038802210062336
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	Fn2574(m, q, 1, b+544)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(q)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bD
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fH
	Fn2578(m, h, 0, b+528)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = 2
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[23]))))
	ah = aZ * 12
	N = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[25])))
	if uint32(d6) <= uint32(N) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24]))) = N + a0
	d7 = *(*int32)(unsafe.Add(a, _consts[26]))
	d8 = 72
	*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(N)>>4)))) = uint8(d8)
	r = N
I:
	a1 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ea + r
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	fI = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fI
	eb = 0
	fJ = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fJ
	Fn2575(m, r, eb, b+512)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bE
	bF = 4679185037256556544
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bE
	Fn2574(m, r, 1, b+496)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(r)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bG
	fK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fK
	Fn2578(m, h, 1, b+480)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[23]))))
	ai = a2 * 12
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	eg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[25])))
	if uint32(eg) <= uint32(P) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24]))) = P + a3
	eh = *(*int32)(unsafe.Add(a, _consts[26]))
	ei = 72
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(P)>>4)))) = uint8(ei)
	s = P
K:
	a4 = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = ek + s
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	fL = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fL
	el = 0
	fM = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fM
	Fn2575(m, s, el, b+464)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bH
	bI = 4679191634326323200
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bH
	Fn2574(m, s, 1, b+448)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(s)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	fN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fN
	Fn2578(m, h, 2, b+432)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = 2
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[23]))))
	aj = a5 * 12
	R = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	eq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	if uint32(eq) <= uint32(R) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24]))) = R + a6
	er = *(*int32)(unsafe.Add(a, _consts[26]))
	es = 72
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(R)>>4)))) = uint8(es)
	t = R
M:
	a7 = 0
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	S = eu + t
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = a7
	fO = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fO
	ev = 0
	fP = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fP
	Fn2575(m, t, ev, b+416)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bK
	bL = 4679193833349578752
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	Fn2574(m, t, 1, b+400)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(t)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fQ
	Fn2578(m, h, 3, b+384)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(h)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bN
	bO = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bO
	bP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bP
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bQ
	bR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fR
	Fn986(m, b+1104, b+368, b+352, b+336)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = 8
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, _consts[101])) = fS
	eB = 0
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, _consts[102])) = fT
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	bS = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	bV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	Fn1689(m, b+1104, b+320, b+304, b+288, b+272)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = 8
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, _consts[103])) = bW
	eE = 0
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, _consts[104])) = fU
	bX = 1
	*(*int64)(unsafe.Add(a, _consts[105])) = bX
	bY = -4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[106])) = bY
	*(*int64)(unsafe.Add(a, _consts[107])) = bX
	*(*int64)(unsafe.Add(a, _consts[108])) = bY
	*(*uint32)(unsafe.Add(a, _consts[109])) = uint32(bW)
	a8 = 72
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[23]))))
	ak = a9 * 12
	T = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24])))
	eF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[25])))
	if uint32(eF) <= uint32(T) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24]))) = T + ba
	eG = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(eG+int32(uint32(T)>>4)))) = uint8(a8)
	l = T
O:
	U = f + l
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l + 16
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bb
	bZ = 4679202629442600960
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bZ
	Fn2574(m, l, bb, b+256)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b1
	b2 = 4679163047024001024
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	Fn2574(m, l, 1, b+240)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b3
	b4 = 4679203728954228736
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b3
	Fn2574(m, l, 2, b+224)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	fV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fV
	Fn954(m, b+1104, b+208)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, _consts[110])) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, _consts[111])) = fX
	bc = 72
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[23]))))
	al = bd * 12
	V = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	eM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	if uint32(eM) <= uint32(V) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24]))) = V + be
	eN = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(eN+int32(uint32(V)>>4)))) = uint8(bc)
	u = V
Q:
	W = f + u
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = u + 16
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bf
	b6 = 4679202629442600960
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	Fn2574(m, u, bf, b+192)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b8
	b9 = 4679207027489112064
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	Fn2574(m, u, 1, b+176)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(u)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ca
	fY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fY
	Fn954(m, b+1104, b+160)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, _consts[112])) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, _consts[113])) = f0
	m.G0 = b + 1248
	return
q:
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aD+c7+j<<3)))
	if n == 0 {
		bp = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bp
		*(*int64)(unsafe.Add(a, uint32(g))) = bp
		goto b
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = n
		goto b
	}
	if n&4398046511104 != 0 {
		Fn2482(m, g, n)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto b
s:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	fh = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fh
	fi = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fi
	Fn1121(m, b+1104, b+128, b+112)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fk
	goto t
v:
	dr = Fn2503(m, aI, 37)
	a = m.M
	p = dr
	goto w
x:
	dB = Fn2503(m, aO, 7)
	a = m.M
	G = dB
	goto y
z:
	aR = aP
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aS)
	goto C
D:
	dT = Fn2503(m, aU, 72)
	a = m.M
	h = dT
	goto E
F:
	dZ = Fn2503(m, aX, 72)
	a = m.M
	q = dZ
	goto G
H:
	d9 = Fn2503(m, a0, 72)
	a = m.M
	r = d9
	goto I
J:
	ej = Fn2503(m, a3, 72)
	a = m.M
	s = ej
	goto K
L:
	et = Fn2503(m, a6, 72)
	a = m.M
	t = et
	goto M
N:
	eH = Fn2503(m, ba, a8)
	a = m.M
	l = eH
	goto O
P:
	eO = Fn2503(m, be, bc)
	a = m.M
	u = eO
	goto Q
}
func Fn1678(m *base.Module, l0 int32) {
	a := m.M
	var v, w, e, i, x, f, n, y, b, z, c, A, B, C, D, E int32
	var F, G, H, o, j, p, I, k, l, q, r, J, g, s, K, L int32
	var N, h, O, t, d, P, u int64
	var Q, R, S, T, U, V, W, X float64
	if l0 == 0 {
		goto b
	}
	if 1 <= l0 {
		goto d
	}
	n = 0
e:
	if n == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	b = y + l0
	z = m.G0
	c = z - 16
	m.G0 = c
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2513(m, Q, A)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2513(m, R, B)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2513(m, S, C)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2513(m, T, D)
	a = m.M
	U = *(*float64)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2513(m, U, E)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2513(m, V, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G != 1 {
		goto f
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+96))
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2513(m, W, H)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(o) < 2 {
		goto g
	}
	Fn2513(m, base.F64_convert_i32_u(o), 72)
	a = m.M
g:
	j = b + 168
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p < 1 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	k = j + I
	l = p
	q = 0
i:
	d = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(d) < 18444492273895866368 {
		g = l
		goto c
	}
	if d&4398046511104 == 0 {
		goto j
	}
	Fn2482(m, c, d)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = P
k:
	r = base.I32_wrap_i64(u)
	if uint32(r) < 3 {
		g = l
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn2513(m, X, r)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = J
c:
	s = q + 1
	if s < g {
		k = k + 8
		l = g
		q = s
		goto i
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K != 2 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn2568(m, j, j+L)
	a = m.M
l:
	m.G0 = c + 16
b:
	return
d:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	e = w + int32(uint32(l0)>>5)&67108832
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	h = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if N&h == 0 {
		f = v
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	if x == i {
		goto m
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if O&h == 0 {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
m:
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if t&h != 0 {
		f = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t | h
	f = 1
a:
	n = f
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	u = int64(uint64(d)>>43) & 255
	goto k
}
func Fn1679(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, c, r, s, t, u, v, w, x, y, i, f, j, z int32
	var g, h, k, l, A, e, n, B, C int32
	var D, E, F, G, H, I, J, K float64
	var d, L, o int64
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	b = p + l0
	q = m.G0
	c = q - 16
	m.G0 = c
	D = *(*float64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2513(m, D, r)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2513(m, E, s)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2513(m, F, t)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+48))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2513(m, G, u)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(b)+64))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2513(m, H, v)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2513(m, I, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x != 1 {
	} else {
		J = *(*float64)(unsafe.Add(a, uint32(b)+96))
		y = *(*int32)(unsafe.Add(a, uint32(b)+104))
		Fn2513(m, J, y)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(i) < 2 {
	} else {
		Fn2513(m, base.F64_convert_i32_u(i), 72)
		a = m.M
	}
	f = b + 168
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j < 1 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(b)+128))
		g = f + z
		h = j
		k = 0
		for {
			d = *(*int64)(unsafe.Add(a, uint32(g)))
			if uint64(d) < 18444492273895866368 {
				e = h
			} else {
				if d&4398046511104 == 0 {
					*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
					o = int64(uint64(d)>>43) & 255
				} else {
					Fn2482(m, c, d)
					a = m.M
					L = *(*int64)(unsafe.Add(a, uint32(c)+8))
					o = L
				}
				l = base.I32_wrap_i64(o)
				if uint32(l) < 3 {
					e = h
				} else {
					K = *(*float64)(unsafe.Add(a, uint32(c)))
					Fn2513(m, K, l)
					a = m.M
					A = *(*int32)(unsafe.Add(a, uint32(b)+132))
					e = A
				}
			}
			n = k + 1
			if n < e {
				g = g + 8
				h = e
				k = n
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B != 2 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn2568(m, f, f+C)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn2449(m *base.Module) {
	a := m.M
	var h, i, b, j, e, f, k, c, d, l, g int32
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	if h != -1 {
		goto c
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn1043(m, b+12, b+8)
	a = m.M
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto d
	}
	g = 17001040
e:
	*(*int32)(unsafe.Add(a, _consts[116])) = g
	m.G0 = b + 16
c:
	return
a:
	Fn1631(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e + 1
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn903(m, k)
	a = m.M
	if c == 0 {
		goto b
	}
	d = Fn907(m, f, 4)
	a = m.M
	if d != 0 {
		goto f
	}
	Fn905(m, c)
	a = m.M
b:
	Fn1631(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = Fn1042(m, d, c)
	a = m.M
	if l == 0 {
		g = d
		goto e
	}
	Fn905(m, c)
	a = m.M
	Fn905(m, d)
	a = m.M
	goto a
}
func Fn2515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var do, c, dp, bZ, b0, aD, dq, aE, dr, ds, aF, aG, t, dt, du, dv int32
	var aH, dw, aI, b1, aJ, b2, aK, b3, i, dx, J, b4, dy, aL, aM, u int32
	var dz, dA, dB, aN, dC, b5, b6, b7, b8, j, b9, dD, K, ca, dE, aO int32
	var aP, v, dF, dG, dH, aQ, dI, cb, L, N, dJ, dK, h, b, dL, O int32
	var dM, dN, cc, dO, dP, dQ, aR, dR, dS, dT, aS, dU, dV, cd, dW, dX int32
	var dY, dZ, ce, d0, d1, aT, d2, d3, d4, d5, d6, cf, k, cg, d7, d8 int32
	var P, ch, d, ci, d9, Q, R, cj, aU, aV, ck, cl, aW, cm, cn, aX int32
	var co, aY, aZ, S, ea, eb, cp, cq, cr, cs, ct, cu, cv, T, cw, ec int32
	var a0, cx, cy, ed, cz, ee, a1, w, ef, cA, cB, cC, cD, cE, cF, cG int32
	var U, eg, V, eh, ei, ej, l, ek, W, cH, el, a2, a3, x, em, en int32
	var eo, a4, ep, e, a5, cI, eq, X, cJ, a6, er, cK, es, a7, cL, a8 int32
	var et, cM, eu, cN, cO, ev, ew, ex, cP, a9, ey, ba, ez, eA, bb, bc int32
	var y, eB, eC, eD, bd, eE, eF, be, bf, cQ, cR, bg, eG, bh, eH, eI int32
	var bi, bj, z, eJ, eK, eL, bk, bl, eM, bm, eN, eO, bn, bo, A, eP int32
	var eQ, eR, bp, eS, Y, eT, eU, eV, eW, bq, br, f, g, cS, Z, eX int32
	var bs, eY, bt, eZ, bu, cT, e0, e1, aa, cU, e2, e3, e4, e5, e6, bv int32
	var e7, e8, e9, bw, fa, fb, cV, fc, fd, fe, ff, fg, n, fh, fi, fj int32
	var bx, fk, fl, fm, by, fn, fo, cW, fp, fq, fr, fs, ft, ab, cX, fu int32
	var fv, fw, fx, fy, bz, fz, fA, fB, bA, fC, fD, cY, fE, fF, fG, fH int32
	var fI, o, fJ, fK, fL, bB, fM, fN, fO, bC, fP, fQ, cZ, fR, fS, fT int32
	var fU, fV, ac, fW, fX, fY, c0, ad, fZ, bD, f0, bE, f1, bF, c1, f2 int32
	var B, f3, ae, c2, f4, bG, bH, C, f5, f6, f7, bI, f8, D, f9, af int32
	var c3, ga, bJ, bK, E, gb, gc, gd, bL, ge, gf, gg, bM, gh, ag, c4 int32
	var gi, bN, bO, F, gj, gk, gl, bP, gm, c5, ah, gn, ai, gp, gq, gr int32
	var c6, c7, bQ, gs, bR, gt, gu, bS, bT, G, gv, gw, gx, bU, gy, gz int32
	var c8, c9, gA, bV, gB, aj, gC, gD, gE, gF, da, db, gG, bW, gH, ak int32
	var gI, gJ int32
	var al, gK, am, gL, an, gM, dc, gN, ao, gO, gP, gQ, ap, gR, aq, gS float64
	var ar, gT, gU, p, gV, gW, q, gX, as, gY, at, gZ float64
	var g0, au, g1, dd, g2, g3, av, g4, de, H, g5, df, I, g6, dg, g7 int64
	var aw, g8, dh, g9, ax, ha, di, hb, ay, hc, dj, hd, az, he, dk, r int64
	var hf, bX, s, hg, bY, hh, aA, hi, dl, hj, aB, hk, dm, hl, aC, hm int64
	var dn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ds, dy, dE, ec, el, eA, eI, eO, eV, fY, f4, ga, ge, gi, gu
	do = m.G0
	c = do - 16
	m.G0 = c
	switch l1 + -5 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	case 4:
		goto V
	case 6, 7:
		goto W
	case 10:
		goto X
	case 23:
		goto Y
	case 24:
		goto Z
	case 25, 26:
		goto aa
	case 27:
		goto ab
	case 32:
		goto ac
	case 33, 34:
		goto ad
	case 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45:
		goto ae
	case 53:
		goto af
	case 67:
		goto ag
	case 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto ah
	}
a:
	m.G0 = c + 16
	return
w:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	da = gF + l0
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if db == gE {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(da)+8))
	bW = db - gG + -4
	if bW < 1 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = gH + int32(uint32(bW)>>5)&67108832
	hl = *(*int64)(unsafe.Add(a, uint32(ak)))
	aC = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bW)>>4))) % 64)
	if hl&aC == 0 {
		goto a
	}
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[114]))
	if gJ == gI {
		goto ai
	}
	hm = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if hm&aC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
ai:
	dn = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if dn&aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dn | aC
	goto a
X:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = gz + l0
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if c9 == gy {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	bV = c9 - gA + -4
	if 1 <= bV {
		goto aj
	}
ak:
	goto a
V:
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+l0)))
	as = base.F64_convert_i32_u(gg)
	bM = 195
	gh = *(*int32)(unsafe.Add(a, _consts[117]))
	if gh != 0 {
		goto al
	}
	Fn2516(m, as, bM)
	a = m.M
x:
	gm = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(c5+l0)+12))
	if ah == gm {
		c6 = c5
		goto am
	}
	if 1 <= ah {
		goto an
	}
ao:
	gr = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = gr
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+l0)+16))
	if c7 == 0 {
		goto a
	}
	at = base.F64_convert_i32_s(c7)
	bQ = 72
	gs = *(*int32)(unsafe.Add(a, _consts[117]))
	if gs != 0 {
		goto ap
	}
	Fn2516(m, at, bQ)
	a = m.M
y:
	goto a
ae:
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int64)(unsafe.Add(a, uint32(f8+l0)))
	if 18444492273895866367 < uint64(s) {
		goto aq
	}
	bY = 1
	q = base.F64_reinterpret_i64(s)
z:
	D = base.I32_wrap_i64(bY)
	f9 = *(*int32)(unsafe.Add(a, _consts[117]))
	if f9 != 0 {
		goto ar
	}
	Fn2516(m, q, D)
	a = m.M
A:
	goto a
S:
	f2 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int64)(unsafe.Add(a, uint32(f2+l0)))
	if 18444492273895866367 < uint64(r) {
		goto as
	}
	bX = 1
	p = base.F64_reinterpret_i64(r)
B:
	B = base.I32_wrap_i64(bX)
	f3 = *(*int32)(unsafe.Add(a, _consts[117]))
	if f3 != 0 {
		goto at
	}
	Fn2516(m, p, B)
	a = m.M
C:
	goto a
Z:
	Fn2551(m, l0)
	a = m.M
	goto a
Y:
	fY = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[123]))
	ad = *(*int32)(unsafe.Add(a, _consts[124]))
	fZ = *(*int32)(unsafe.Add(a, _consts[125]))
	if ad != fZ {
		bF = ad
		c1 = c0
		goto au
	}
	if ad != 0 {
		goto av
	}
	bD = 64
aw:
	*(*int32)(unsafe.Add(a, _consts[125])) = bD
	f0 = 0
	bE = Fn906(m, c0, bD<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[123])) = bE
	if bE == f0 {
		goto w
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[124]))
	bF = f1
	c1 = bE
au:
	*(*int32)(unsafe.Add(a, _consts[124])) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(c1+bF<<2))) = l0
	goto a
aa:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = eW + l0
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	f = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	cS = *(*int32)(unsafe.Add(a, _consts[126]))
	Z = *(*int32)(unsafe.Add(a, _consts[127]))
	eX = *(*int32)(unsafe.Add(a, _consts[128]))
	if Z != eX {
		bu = Z
		cT = cS
		goto ax
	}
	if Z != 0 {
		goto ay
	}
	bs = 64
az:
	*(*int32)(unsafe.Add(a, _consts[128])) = bs
	eY = 0
	bt = Fn906(m, cS, bs<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[126])) = bt
	if bt == eY {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[127]))
	bu = eZ
	cT = bt
ax:
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(cT+bu<<2))) = l0
	if g == e0 {
		goto b
	}
	if g < 1 {
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = e1 + int32(uint32(g)>>5)&67108832
	g9 = *(*int64)(unsafe.Add(a, uint32(aa)))
	cU = int32(uint32(g) >> 4)
	ax = int64(1) << (uint(base.I64_extend_i32_u(cU)) % 64)
	if g9&ax == 0 {
		goto j
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[114]))
	if e3 == e2 {
		goto aA
	}
	ha = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if ha&ax == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
aA:
	di = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if di&ax != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = di | ax
j:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if e5 == e4 {
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[129]))
	bv = int32(uint32(g) >> 13)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+bv))))
	switch e7 + -1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
d:
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(fg+g)+4))
	if n == g+16 {
		goto b
	}
	if n < 1 {
		goto b
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	if fi == fh {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, _consts[129]))
	bx = int32(uint32(n) >> 13)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj+bx))))
	switch fk + -1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
b:
	if f == 0 {
		goto c
	}
	if f < 1 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = ft + int32(uint32(f)>>5)&67108832
	hb = *(*int64)(unsafe.Add(a, uint32(ab)))
	cX = int32(uint32(f) >> 4)
	ay = int64(1) << (uint(base.I64_extend_i32_u(cX)) % 64)
	if hb&ay == 0 {
		goto k
	}
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[114]))
	if fv == fu {
		goto aF
	}
	hc = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if hc&ay == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
aF:
	dj = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if dj&ay != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = dj | ay
k:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[1]))
	if fx == fw {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, _consts[129]))
	bz = int32(uint32(f) >> 13)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy+bz))))
	switch fz + -1 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
e:
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(fI+f)+4))
	if o == f+16 {
		goto c
	}
	if o < 1 {
		goto c
	}
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	if fK == fJ {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[129]))
	bB = int32(uint32(o) >> 13)
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+bB))))
	switch fM + -1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
c:
	if br < 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = fV + int32(uint32(br)>>5)&67108832
	hd = *(*int64)(unsafe.Add(a, uint32(ac)))
	az = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(br)>>4))) % 64)
	if hd&az == 0 {
		goto a
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[114]))
	if fX == fW {
		goto aK
	}
	he = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if he&az == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
aK:
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if dk&az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dk | az
	goto a
W:
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	be = eF + l0
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	if cR == eE {
		goto l
	}
	aq = base.F64_convert_i32_s(cR)
	bg = 72
	eG = *(*int32)(unsafe.Add(a, _consts[117]))
	if eG != 0 {
		goto aL
	}
	Fn2516(m, aq, bg)
	a = m.M
l:
	if cQ == 0 {
		goto m
	}
	ar = base.F64_convert_i32_s(cQ)
	bl = 72
	eM = *(*int32)(unsafe.Add(a, _consts[117]))
	if eM != 0 {
		goto aM
	}
	Fn2516(m, ar, bl)
	a = m.M
m:
	if bf < 1 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = eS + int32(uint32(bf)>>5)&67108832
	g7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	aw = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bf)>>4))) % 64)
	if g7&aw == 0 {
		goto a
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[114]))
	if eU == eT {
		goto aN
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if g8&aw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
aN:
	dh = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if dh&aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dh | aw
	goto a
T:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = *(*int32)(unsafe.Add(a, uint32(ex+l0)+4))
	if cP == ew {
		goto a
	}
	ap = base.F64_convert_i32_s(cP)
	a9 = 37
	ey = *(*int32)(unsafe.Add(a, _consts[117]))
	if ey != 0 {
		goto aO
	}
	Fn2516(m, ap, a9)
	a = m.M
D:
	goto a
ad:
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn2621(m, ev+l0)
	a = m.M
	goto a
ab:
	ep = m.G0
	e = ep - 16
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int64)(unsafe.Add(a, uint32(a5+l0)))
	if uint64(H) < 18444492273895866368 {
		X = a5
		goto E
	}
	if H&4398046511104 == 0 {
		goto aP
	}
	Fn2482(m, e, H)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	df = g5
aQ:
	cI = base.I32_wrap_i64(df)
	if uint32(cI) < 3 {
		X = a5
		goto E
	}
	gP = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn2513(m, gP, cI)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	X = eq
E:
	cJ = *(*int32)(unsafe.Add(a, uint32(X+l0)+8))
	if cJ == 0 {
		a7 = X
		goto aR
	}
	a6 = cJ
aS:
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, uint32(er+a6)+24))
	Fn2543(m, a6)
	a = m.M
	if cK != 0 {
		a6 = cK
		goto aS
	}
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = es
aR:
	cL = *(*int32)(unsafe.Add(a, uint32(a7+l0)+16))
	if cL == 0 {
		cN = a7
		goto aT
	}
	a8 = cL
aU:
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*int32)(unsafe.Add(a, uint32(et+a8)+24))
	Fn2543(m, a8)
	a = m.M
	if cM != 0 {
		a8 = cM
		goto aU
	}
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = eu
aT:
	I = *(*int64)(unsafe.Add(a, uint32(cN+l0)+24))
	if uint64(I) < 18444492273895866368 {
		goto F
	}
	if I&4398046511104 == 0 {
		goto aV
	}
	Fn2482(m, e, I)
	a = m.M
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dg = g6
aW:
	cO = base.I32_wrap_i64(dg)
	if uint32(cO) < 3 {
		goto F
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn2513(m, gQ, cO)
	a = m.M
F:
	m.G0 = e + 16
	goto a
af:
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = cE + l0
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	U = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if U < 1 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, _consts[2]))
	V = eg + int32(uint32(U)>>5)&67108832
	g3 = *(*int64)(unsafe.Add(a, uint32(V)))
	av = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(U)>>4))) % 64)
	if g3&av == 0 {
		goto g
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[114]))
	if ei == eh {
		goto aX
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if g4&av == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
aX:
	de = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if de&av != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = de | av
g:
	if cG == 0 {
		goto a
	}
	ao = base.F64_convert_i32_u(cG)
	ej = *(*int32)(unsafe.Add(a, uint32(cE+U)+8))
	if ej != 0 {
		goto aY
	}
	l = 195
aZ:
	ek = *(*int32)(unsafe.Add(a, _consts[117]))
	if ek != 0 {
		goto a0
	}
	Fn2516(m, ao, l)
	a = m.M
G:
	goto a
ag:
	Fn2541(m, l0)
	a = m.M
	goto a
U:
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = b7 + l0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+5)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if b9 != 0 {
		goto a1
	}
	if j == 0 {
		cb = b7
		goto a2
	}
a1:
	an = base.F64_convert_i32_s(b9)
	dD = *(*int32)(unsafe.Add(a, _consts[117]))
	if dD != 0 {
		goto a3
	}
	Fn2516(m, an, j)
	a = m.M
H:
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = dI
a2:
	L = cb + l0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if N == 0 {
		goto a4
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	h = dJ
a5:
	b = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b == 0 {
		d = h
		goto h
	}
	if b == l0+16 {
		d = h
		goto h
	}
	if 1 <= b {
		goto a6
	}
a7:
	if N != 0 {
		goto a8
	}
	cc = 249
a9:
	if b < 1 {
		goto f
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
	if dP == dO {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[129]))
	aR = int32(uint32(b) >> 13)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aR))))
	switch dR + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
f:
	if b < 1 {
		d = h
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	ce = int32(uint32(b) >> 5)
	g2 = *(*int64)(unsafe.Add(a, uint32(dZ+ce&67108608+ce&224)))
	if int64(uint64(g2)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		d = h
		goto h
	}
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[129]))
	aT = int32(uint32(b) >> 13)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+aT))))
	switch d2 + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
		cf = d0
	}
be:
	k = cf
bf:
	if N == 0 {
		goto bg
	}
	if 71 < uint32(k) {
		goto bh
	}
	if uint32(k) < 8 {
		goto bi
	}
	cg = int32(uint32(k+-8) >> 3)
bj:
	P = cg
I:
	if uint32(h) < uint32(P) {
		goto bk
	}
	ch = P
bl:
	d = ch
h:
	if N == 0 {
		goto bm
	}
	ci = 0
	if uint32(d) <= uint32(ci) {
		goto bn
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = ci
bo:
	R = Q & 7
	cj = Q & -8
	aU = cj + 8
	if uint32(d) < uint32(aU) {
		goto bp
	}
	aV = aU
bq:
	ck = aV - cj
	if uint32(ck) <= uint32(R) {
		goto br
	}
	cl = 3
	aW = int32(uint32(Q)>>(uint(cl)%32)) * 72
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = R << (uint(cl) % 32)
	aX = cm + b + R
	co = R
	aY = cm + (b + 8) + cn
	aZ = b + cn
bs:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aX+aW))))
	if uint32(S) < 3 {
		goto i
	}
	if S != 255 {
		goto bt
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = eb + aW + aZ
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if cr == ea {
		goto bu
	}
	Fn2513(m, base.F64_convert_i32_u(cr), 6)
	a = m.M
bu:
	if cq == 0 {
		goto i
	}
	Fn2513(m, base.F64_convert_i32_u(cq), 6)
	a = m.M
i:
	cs = 1
	ct = 8
	cu = co + cs
	if uint32(cu) < uint32(ck) {
		aX = aX + cs
		co = cu
		aY = aY + ct
		aZ = aZ + ct
		goto bs
	}
br:
	if uint32(aU) < uint32(d) {
		Q = aV
		goto bo
	}
bn:
	goto a
ac:
	dp = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+l0)))
	if b0 == dp {
		aI = bZ
		goto bv
	}
	al = base.F64_convert_i32_u(b0)
	aD = 37
	dq = *(*int32)(unsafe.Add(a, _consts[117]))
	if dq != 0 {
		goto bw
	}
	Fn2516(m, al, aD)
	a = m.M
J:
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = dw
bv:
	b1 = *(*int32)(unsafe.Add(a, uint32(aI+l0)+4))
	if b1 == 0 {
		goto a
	}
	aJ = l0 + 16
	b2 = b1
	aK = aI
bx:
	b3 = aK + aJ
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32(i) < 3 {
		b5 = aK
		goto by
	}
	am = *(*float64)(unsafe.Add(a, uint32(b3+-8)))
	dx = *(*int32)(unsafe.Add(a, _consts[117]))
	if dx != 0 {
		goto bz
	}
	Fn2516(m, am, i)
	a = m.M
K:
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = dC
by:
	b6 = b2 + -1
	if b6 != 0 {
		aJ = aJ + 16
		b2 = b6
		aK = b5
		goto bx
	}
	goto a
bw:
	aE = base.I32_trunc_sat_f64_s(al)
	if aE != 0 {
		goto bA
	}
bB:
	goto J
bA:
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	if aE < 1 {
		goto bC
	}
	if !(uint32(aE) < uint32(dr)) {
	}
bC:
	ds = 0
	aF = *(*int32)(unsafe.Add(a, _consts[118]))
	aG = *(*int32)(unsafe.Add(a, _consts[119]))
	if aG == 16 {
		t = aF << 4
		dt = 0
		*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120]))) = dt
		du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121]))) = aD
		gK = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[122]))) = al
		*(*int32)(unsafe.Add(a, _consts[118])) = (aF + 1) & 15
		Fn2516(m, gK, du)
		a = m.M
		goto J
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = aG + 1
	aH = (aF + aG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[120]))) = dv
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[121]))) = aD
	*(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[122]))) = al
	goto bB
bz:
	J = base.I32_trunc_sat_f64_s(am)
	if J != 0 {
		goto bD
	}
	if i != 4 {
		goto n
	}
bD:
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if i&-129 != 67 {
		goto bE
	}
	if uint32(J) < uint32(b4) {
		goto n
	}
bE:
	if J < 1 {
		goto bF
	}
	if !(uint32(J) < uint32(b4)) {
	}
bF:
	dy = 0
	aL = *(*int32)(unsafe.Add(a, _consts[118]))
	aM = *(*int32)(unsafe.Add(a, _consts[119]))
	if aM != 16 {
		goto bG
	}
	u = aL << 4
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121]))) = i
	gL = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[122]))) = am
	*(*int32)(unsafe.Add(a, _consts[118])) = (aL + 1) & 15
	Fn2516(m, gL, dA)
	a = m.M
	goto K
n:
	goto K
bG:
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = aM + 1
	aN = (aL + aM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120]))) = dB
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[121]))) = i
	*(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[122]))) = am
	goto n
a3:
	K = base.I32_trunc_sat_f64_s(an)
	if K != 0 {
		goto bH
	}
	if j != 4 {
		goto o
	}
bH:
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	if j&-129 != 67 {
		goto bI
	}
	if uint32(K) < uint32(ca) {
		goto o
	}
bI:
	if K < 1 {
		goto bJ
	}
	if !(uint32(K) < uint32(ca)) {
	}
bJ:
	dE = 0
	aO = *(*int32)(unsafe.Add(a, _consts[118]))
	aP = *(*int32)(unsafe.Add(a, _consts[119]))
	if aP != 16 {
		goto bK
	}
	v = aO << 4
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120]))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121]))) = j
	gM = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[122]))) = an
	*(*int32)(unsafe.Add(a, _consts[118])) = (aO + 1) & 15
	Fn2516(m, gM, dG)
	a = m.M
	goto H
o:
	goto H
bK:
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = aP + 1
	aQ = (aO + aP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120]))) = dH
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121]))) = j
	*(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122]))) = an
	goto o
a4:
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	h = dK
	goto a5
a6:
	dL = *(*int32)(unsafe.Add(a, _consts[2]))
	O = dL + int32(uint32(b)>>5)&67108832
	g0 = *(*int64)(unsafe.Add(a, uint32(O)))
	au = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if g0&au == 0 {
		goto p
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[114]))
	if dN == dM {
		goto bL
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if g1&au == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
bL:
	dd = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if dd&au != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dd | au
p:
	goto a7
a8:
	cc = 245
	goto a9
L:
	dY = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(b)>>4)))) = uint8(cc)
	goto f
bb:
	if b&8191 != 0 {
		goto f
	}
	goto L
ba:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[130]))
	aS = dT + aR*12
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+2)))
	if dU&8 == dS {
		cd = aR
		goto bM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	cd = dV
bM:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	dX = base.I32_rem_u_s(b-cd<<13, dW)
	if dX == 0 {
		goto L
	}
	goto f
bd:
	d5 = *(*int32)(unsafe.Add(a, _consts[130]))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+aT*12)+8))
	cf = d6 << 13
	goto be
bc:
	d3 = *(*int32)(unsafe.Add(a, _consts[130]))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d3+aT*12))))
	k = d4
	goto bf
bg:
	d8 = base.I32_div_u_s(k, int32(20))
	P = d8
	goto I
bh:
	d7 = base.I32_div_u_s(k, int32(72))
	P = d7 << 3
	goto I
bi:
	cg = 0
	goto bj
bk:
	ch = h
	goto bl
bm:
	cv = 0
	if uint32(d) <= uint32(cv) {
		goto bN
	}
	T = b + 0
	cw = d - cv
bO:
	ec = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = a0 + T
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cy) < uint32(ed) {
		a1 = a0
		goto M
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx+18))))
	if uint32(cz) < 3 {
		a1 = a0
		goto M
	}
	Fn2513(m, base.F64_convert_i32_u(cy), cz)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = ee
M:
	w = a1 + T
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if ef&1 == 0 {
		goto bP
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cB == 0 {
		goto bQ
	}
	Fn2513(m, base.F64_convert_i32_u(cB), 6)
	a = m.M
bQ:
	if cA == 0 {
		goto q
	}
	Fn2513(m, base.F64_convert_i32_u(cA), 6)
	a = m.M
q:
	cD = cw + -1
	if cD != 0 {
		T = T + 20
		cw = cD
		goto bO
	}
bN:
	goto a
bp:
	aV = d
	goto bq
bt:
	dc = *(*float64)(unsafe.Add(a, uint32(aY+aW)))
	if S&127 != 67 {
		goto bR
	}
	if uint32(base.I32_trunc_sat_f64_u(dc)) < uint32(d9) {
		goto i
	}
bR:
	Fn2513(m, dc, S)
	a = m.M
	goto i
bP:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(w+17))))
	if uint32(cC) < 3 {
		goto q
	}
	gN = *(*float64)(unsafe.Add(a, uint32(w+8)))
	Fn2513(m, gN, cC)
	a = m.M
	goto q
aY:
	l = 67
	goto aZ
a0:
	W = base.I32_trunc_sat_f64_s(ao)
	if W != 0 {
		goto bS
	}
	if l != 4 {
		goto r
	}
bS:
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	if l&-129 != 67 {
		goto bT
	}
	if uint32(W) < uint32(cH) {
		goto r
	}
bT:
	if W < 1 {
		goto bU
	}
	if !(uint32(W) < uint32(cH)) {
	}
bU:
	el = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[118]))
	a3 = *(*int32)(unsafe.Add(a, _consts[119]))
	if a3 != 16 {
		goto bV
	}
	x = a2 << 4
	em = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120]))) = em
	en = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121]))) = l
	gO = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[122]))) = ao
	*(*int32)(unsafe.Add(a, _consts[118])) = (a2 + 1) & 15
	Fn2516(m, gO, en)
	a = m.M
	goto G
r:
	goto G
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = a3 + 1
	a4 = (a2 + a3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[120]))) = eo
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[121]))) = l
	*(*float64)(unsafe.Add(a, uint32(a4)+uint32(_consts[122]))) = ao
	goto r
aP:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	df = int64(uint64(H)>>43) & 255
	goto aQ
aV:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	dg = int64(uint64(I)>>43) & 255
	goto aW
aO:
	ba = base.I32_trunc_sat_f64_s(ap)
	if ba != 0 {
		goto bW
	}
bX:
	goto D
bW:
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	if ba < 1 {
		goto bY
	}
	if !(uint32(ba) < uint32(ez)) {
	}
bY:
	eA = 0
	bb = *(*int32)(unsafe.Add(a, _consts[118]))
	bc = *(*int32)(unsafe.Add(a, _consts[119]))
	if bc == 16 {
		y = bb << 4
		eB = 0
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120]))) = eB
		eC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121]))) = a9
		gR = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[122]))) = ap
		*(*int32)(unsafe.Add(a, _consts[118])) = (bb + 1) & 15
		Fn2516(m, gR, eC)
		a = m.M
		goto D
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = bc + 1
	bd = (bb + bc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[120]))) = eD
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[121]))) = a9
	*(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[122]))) = ap
	goto bX
aL:
	bh = base.I32_trunc_sat_f64_s(aq)
	if bh != 0 {
		goto bZ
	}
b0:
	goto l
bZ:
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	if bh < 1 {
		goto b1
	}
	if !(uint32(bh) < uint32(eH)) {
	}
b1:
	eI = 0
	bi = *(*int32)(unsafe.Add(a, _consts[118]))
	bj = *(*int32)(unsafe.Add(a, _consts[119]))
	if bj == 16 {
		z = bi << 4
		eJ = 0
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121]))) = bg
		gS = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[122]))) = aq
		*(*int32)(unsafe.Add(a, _consts[118])) = (bi + 1) & 15
		Fn2516(m, gS, eK)
		a = m.M
		goto l
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = bj + 1
	bk = (bi + bj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[120]))) = eL
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[121]))) = bg
	*(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[122]))) = aq
	goto b0
aM:
	bm = base.I32_trunc_sat_f64_s(ar)
	if bm != 0 {
		goto b2
	}
b3:
	goto m
b2:
	eN = *(*int32)(unsafe.Add(a, _consts[1]))
	if bm < 1 {
		goto b4
	}
	if !(uint32(bm) < uint32(eN)) {
	}
b4:
	eO = 0
	bn = *(*int32)(unsafe.Add(a, _consts[118]))
	bo = *(*int32)(unsafe.Add(a, _consts[119]))
	if bo == 16 {
		A = bn << 4
		eP = 0
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120]))) = eP
		eQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121]))) = bl
		gT = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[122]))) = ar
		*(*int32)(unsafe.Add(a, _consts[118])) = (bn + 1) & 15
		Fn2516(m, gT, eQ)
		a = m.M
		goto m
	}
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = bo + 1
	bp = (bn + bo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[120]))) = eR
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[121]))) = bl
	*(*float64)(unsafe.Add(a, uint32(bp)+uint32(_consts[122]))) = ar
	goto b3
ay:
	bs = Z << 1
	goto az
N:
	fe = *(*int32)(unsafe.Add(a, _consts[26]))
	ff = 246
	*(*uint8)(unsafe.Add(a, uint32(fe+cU))) = uint8(ff)
	goto d
aC:
	if g&8191 != 0 {
		goto d
	}
	goto N
aB:
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[130]))
	bw = e9 + bv*12
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	if fa&8 == e8 {
		cV = bv
		goto b5
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	cV = fb
b5:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	fd = base.I32_rem_u_s(g-cV<<13, fc)
	if fd == 0 {
		goto N
	}
	goto d
O:
	fr = *(*int32)(unsafe.Add(a, _consts[26]))
	fs = 246
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(n)>>4)))) = uint8(fs)
	goto b
aE:
	if n&8191 != 0 {
		goto b
	}
	goto O
aD:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[130]))
	by = fm + bx*12
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(by)+2)))
	if fn&8 == fl {
		cW = bx
		goto b6
	}
	fo = *(*int32)(unsafe.Add(a, uint32(by)+8))
	cW = fo
b6:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	fq = base.I32_rem_u_s(n-cW<<13, fp)
	if fq == 0 {
		goto O
	}
	goto b
P:
	fG = *(*int32)(unsafe.Add(a, _consts[26]))
	fH = 246
	*(*uint8)(unsafe.Add(a, uint32(fG+cX))) = uint8(fH)
	goto e
aH:
	if f&8191 != 0 {
		goto e
	}
	goto P
aG:
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[130]))
	bA = fB + bz*12
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	if fC&8 == fA {
		cY = bz
		goto b7
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	cY = fD
b7:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	fF = base.I32_rem_u_s(f-cY<<13, fE)
	if fF == 0 {
		goto P
	}
	goto e
Q:
	fT = *(*int32)(unsafe.Add(a, _consts[26]))
	fU = 246
	*(*uint8)(unsafe.Add(a, uint32(fT+int32(uint32(o)>>4)))) = uint8(fU)
	goto c
aJ:
	if o&8191 != 0 {
		goto c
	}
	goto Q
aI:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[130]))
	bC = fO + bB*12
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
	if fP&8 == fN {
		cZ = bB
		goto b8
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	cZ = fQ
b8:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	fS = base.I32_rem_u_s(o-cZ<<13, fR)
	if fS == 0 {
		goto Q
	}
	goto c
av:
	bD = ad << 1
	goto aw
as:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		hf = *(*int64)(unsafe.Add(a, uint32(c)+8))
		gU = *(*float64)(unsafe.Add(a, uint32(c)))
		bX = hf
		p = gU
		goto B
	}
	bX = int64(uint64(r)>>43) & 255
	p = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto B
at:
	ae = base.I32_trunc_sat_f64_s(p)
	if ae != 0 {
		goto b9
	}
	if B != 4 {
		goto s
	}
b9:
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if B&-129 != 67 {
		goto ca
	}
	if uint32(ae) < uint32(c2) {
		goto s
	}
ca:
	if ae < 1 {
		goto cb
	}
	if !(uint32(ae) < uint32(c2)) {
	}
cb:
	f4 = 0
	bG = *(*int32)(unsafe.Add(a, _consts[118]))
	bH = *(*int32)(unsafe.Add(a, _consts[119]))
	if bH != 16 {
		goto cc
	}
	C = bG << 4
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[120]))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121]))) = B
	gV = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[122]))) = p
	*(*int32)(unsafe.Add(a, _consts[118])) = (bG + 1) & 15
	Fn2516(m, gV, f6)
	a = m.M
	goto C
s:
	goto C
cc:
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = bH + 1
	bI = (bG + bH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[120]))) = f7
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[121]))) = B
	*(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[122]))) = p
	goto s
aq:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		hg = *(*int64)(unsafe.Add(a, uint32(c)+8))
		gW = *(*float64)(unsafe.Add(a, uint32(c)))
		bY = hg
		q = gW
		goto z
	}
	bY = int64(uint64(s)>>43) & 255
	q = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto z
ar:
	af = base.I32_trunc_sat_f64_s(q)
	if af != 0 {
		goto cd
	}
	if D != 4 {
		goto t
	}
cd:
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if D&-129 != 67 {
		goto ce
	}
	if uint32(af) < uint32(c3) {
		goto t
	}
ce:
	if af < 1 {
		goto cf
	}
	if !(uint32(af) < uint32(c3)) {
	}
cf:
	ga = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[118]))
	bK = *(*int32)(unsafe.Add(a, _consts[119]))
	if bK != 16 {
		goto cg
	}
	E = bJ << 4
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120]))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121]))) = D
	gX = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[122]))) = q
	*(*int32)(unsafe.Add(a, _consts[118])) = (bJ + 1) & 15
	Fn2516(m, gX, gc)
	a = m.M
	goto A
t:
	goto A
cg:
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = bK + 1
	bL = (bJ + bK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[120]))) = gd
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[121]))) = D
	*(*float64)(unsafe.Add(a, uint32(bL)+uint32(_consts[122]))) = q
	goto t
al:
	ag = base.I32_trunc_sat_f64_s(as)
	if ag != 0 {
		goto ch
	}
R:
	goto x
ch:
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag) < uint32(c4) {
		goto R
	}
	if ag < 1 {
		goto ci
	}
	if !(uint32(ag) < uint32(c4)) {
	}
ci:
	gi = 0
	bN = *(*int32)(unsafe.Add(a, _consts[118]))
	bO = *(*int32)(unsafe.Add(a, _consts[119]))
	if bO == 16 {
		F = bN << 4
		gj = 0
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120]))) = gj
		gk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121]))) = bM
		gY = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[122]))) = as
		*(*int32)(unsafe.Add(a, _consts[118])) = (bN + 1) & 15
		Fn2516(m, gY, gk)
		a = m.M
		goto x
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = bO + 1
	bP = (bN + bO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[120]))) = gl
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[121]))) = bM
	*(*float64)(unsafe.Add(a, uint32(bP)+uint32(_consts[122]))) = as
	goto R
an:
	gn = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = gn + int32(uint32(ah)>>5)&67108832
	hh = *(*int64)(unsafe.Add(a, uint32(ai)))
	aA = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(ah)>>4))) % 64)
	if hh&aA == 0 {
		goto u
	}
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[114]))
	if gq == gp {
		goto cj
	}
	hi = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if hi&aA == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
cj:
	dl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if dl&aA != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = dl | aA
u:
	goto ao
ap:
	bR = base.I32_trunc_sat_f64_s(at)
	if bR != 0 {
		goto ck
	}
cl:
	goto y
ck:
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	if bR < 1 {
		goto cm
	}
	if !(uint32(bR) < uint32(gt)) {
	}
cm:
	gu = 0
	bS = *(*int32)(unsafe.Add(a, _consts[118]))
	bT = *(*int32)(unsafe.Add(a, _consts[119]))
	if bT == 16 {
		G = bS << 4
		gv = 0
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120]))) = gv
		gw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121]))) = bQ
		gZ = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[122]))) = at
		*(*int32)(unsafe.Add(a, _consts[118])) = (bS + 1) & 15
		Fn2516(m, gZ, gw)
		a = m.M
		goto y
	}
	gx = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = bT + 1
	bU = (bS + bT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[120]))) = gx
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[121]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[122]))) = at
	goto cl
aj:
	gB = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = gB + int32(uint32(bV)>>5)&67108832
	hj = *(*int64)(unsafe.Add(a, uint32(aj)))
	aB = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bV)>>4))) % 64)
	if hj&aB == 0 {
		goto v
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[114]))
	if gD == gC {
		goto cn
	}
	hk = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if hk&aB == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
cn:
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if dm&aB != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = dm | aB
v:
	goto ak
}
func Fn2543(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, c, k, l, n, o, p, q, r, e, s, t, u, f int32
	var v, w, i, x, y, z, A int32
	var B, b, C, D, j int64
	if l0 < 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	h = int32(uint32(l0) >> 5)
	B = *(*int64)(unsafe.Add(a, uint32(g+h&67108608+h&224)))
	d = int32(uint32(l0) >> 4)
	b = int64(1) << (uint(base.I64_extend_i32_u(d)) % 64)
	if B&b == 0 {
		goto b
	}
	c = g + int32(uint32(l0)>>8)&8388604<<3
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if C&b == 0 {
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	if l == k {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if D&b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
e:
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j&b != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j | b
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q == p {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[129]))
	e = int32(uint32(l0) >> 13)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+e))))
	switch s + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	Fn2544(m, l0)
	a = m.M
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	if o == 248 {
		goto b
	}
	goto f
d:
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	A = 248
	*(*uint8)(unsafe.Add(a, uint32(z+d))) = uint8(A)
	goto a
h:
	if l0&8191 != 0 {
		goto a
	}
	goto d
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[130]))
	f = u + e*12
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if v&8 == t {
		i = e
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = w
i:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	y = base.I32_rem_u_s(l0-i<<13, x)
	if y == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2544(m *base.Module, l0 int32) {
	a := m.M
	var X, b, Y, O, Z, y, aa, ab, c, ac, q, P, ad, z, A, h int32
	var ae, af, ag, B, C, d, ah, r, Q, ai, D, E, i, aj, ak, al int32
	var F, am, j, e, an, s, R, ao, G, H, k, ap, aq, ar, I, as int32
	var J, f, at, t, S, au, K, L, l, av, aw, ax, N int32
	var g, ay, T, n, az, U, o, aA, V, p, aB, W int64
	var u, aC, v, aD, w, aE, x, aF float64
	_, _, _, _ = ad, ai, ao, au
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	O = Y + l0
	g = *(*int64)(unsafe.Add(a, uint32(O)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(O)+32)))
	if Z != 11 {
		goto l
	}
	y = base.I32_wrap_i64(g)
	if y == 0 {
		goto a
	}
	aa = Fn2536(m, y)
	a = m.M
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn2621(m, ab+y)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int64)(unsafe.Add(a, uint32(C+l0)+8))
	if uint64(n) < 18444492273895866368 {
		j = C
		goto g
	}
	if n&4398046511104 == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	U = az
n:
	d = base.I32_wrap_i64(U)
	if uint32(d) < 3 {
		j = C
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, _consts[117]))
	if ah != 0 {
		goto o
	}
	Fn2516(m, v, d)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	j = am
g:
	o = *(*int64)(unsafe.Add(a, uint32(j+l0)+16))
	if uint64(o) < 18444492273895866368 {
		J = j
		goto i
	}
	if o&4398046511104 == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = aA
q:
	e = base.I32_wrap_i64(V)
	if uint32(e) < 3 {
		J = j
		goto i
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, _consts[117]))
	if an != 0 {
		goto r
	}
	Fn2516(m, w, e)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	J = as
i:
	p = *(*int64)(unsafe.Add(a, uint32(J+l0)+40))
	if uint64(p) < 18444492273895866368 {
		goto b
	}
	if p&4398046511104 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	W = aB
t:
	f = base.I32_wrap_i64(W)
	if uint32(f) < 3 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, _consts[117]))
	if at != 0 {
		goto u
	}
	Fn2516(m, x, f)
	a = m.M
b:
	m.G0 = b + 16
	return
l:
	if uint64(g) < 18444492273895866368 {
		goto a
	}
	if g&4398046511104 == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	T = ay
w:
	c = base.I32_wrap_i64(T)
	if uint32(c) < 3 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, _consts[117]))
	if ac != 0 {
		goto x
	}
	Fn2516(m, u, c)
	a = m.M
k:
	goto a
v:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	T = int64(uint64(g)>>43) & 255
	goto w
x:
	q = base.I32_trunc_sat_f64_s(u)
	if q != 0 {
		goto y
	}
	if c != 4 {
		goto c
	}
y:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if c&-129 != 67 {
		goto z
	}
	if uint32(q) < uint32(P) {
		goto c
	}
z:
	if q < 1 {
		goto A
	}
	if !(uint32(q) < uint32(P)) {
	}
A:
	ad = 0
	z = *(*int32)(unsafe.Add(a, _consts[118]))
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	if A != 16 {
		goto B
	}
	h = z << 4
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))) = c
	aC = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = u
	*(*int32)(unsafe.Add(a, _consts[118])) = (z + 1) & 15
	Fn2516(m, aC, af)
	a = m.M
	goto k
c:
	goto k
B:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120]))) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121]))) = c
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[122]))) = u
	goto c
m:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	U = int64(uint64(n)>>43) & 255
	goto n
o:
	r = base.I32_trunc_sat_f64_s(v)
	if r != 0 {
		goto C
	}
	if d != 4 {
		goto d
	}
C:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if d&-129 != 67 {
		goto D
	}
	if uint32(r) < uint32(Q) {
		goto d
	}
D:
	if r < 1 {
		goto E
	}
	if !(uint32(r) < uint32(Q)) {
	}
E:
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[118]))
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	if E != 16 {
		goto F
	}
	i = D << 4
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))) = d
	aD = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))) = v
	*(*int32)(unsafe.Add(a, _consts[118])) = (D + 1) & 15
	Fn2516(m, aD, ak)
	a = m.M
	goto h
d:
	goto h
F:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = E + 1
	F = (D + E) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120]))) = al
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121]))) = d
	*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[122]))) = v
	goto d
p:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	V = int64(uint64(o)>>43) & 255
	goto q
r:
	s = base.I32_trunc_sat_f64_s(w)
	if s != 0 {
		goto G
	}
	if e != 4 {
		goto e
	}
G:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if e&-129 != 67 {
		goto H
	}
	if uint32(s) < uint32(R) {
		goto e
	}
H:
	if s < 1 {
		goto I
	}
	if !(uint32(s) < uint32(R)) {
	}
I:
	ao = 0
	G = *(*int32)(unsafe.Add(a, _consts[118]))
	H = *(*int32)(unsafe.Add(a, _consts[119]))
	if H != 16 {
		goto J
	}
	k = G << 4
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121]))) = e
	aE = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[122]))) = w
	*(*int32)(unsafe.Add(a, _consts[118])) = (G + 1) & 15
	Fn2516(m, aE, aq)
	a = m.M
	goto j
e:
	goto j
J:
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = H + 1
	I = (G + H) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120]))) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121]))) = e
	*(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[122]))) = w
	goto e
s:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	W = int64(uint64(p)>>43) & 255
	goto t
u:
	t = base.I32_trunc_sat_f64_s(x)
	if t != 0 {
		goto K
	}
	if f != 4 {
		goto f
	}
K:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if f&-129 != 67 {
		goto L
	}
	if uint32(t) < uint32(S) {
		goto f
	}
L:
	if t < 1 {
		goto M
	}
	if !(uint32(t) < uint32(S)) {
	}
M:
	au = 0
	K = *(*int32)(unsafe.Add(a, _consts[118]))
	L = *(*int32)(unsafe.Add(a, _consts[119]))
	if L != 16 {
		goto N
	}
	l = K << 4
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121]))) = f
	aF = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))) = x
	*(*int32)(unsafe.Add(a, _consts[118])) = (K + 1) & 15
	Fn2516(m, aF, aw)
	a = m.M
	goto b
f:
	goto b
N:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = L + 1
	N = (K + L) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120]))) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121]))) = f
	*(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[122]))) = x
	goto f
}
func Fn2546(m *base.Module, l0 int32) {
	a := m.M
	var aa, b, u, e, ab, n, I, ac, v, w, g, ad, ae, af, x, ag int32
	var o, J, c, ah, K, L, N, y, p, ai, aj, ak, al, am, an, ao int32
	var z, ap, aq, ar, A, as, at, O, au, av, aw, ax, ay, B, P, d int32
	var az, Q, R, S, C, q, aA, aB, aC, aD, aE, aF, aG, D, aH, aI int32
	var aJ, E, aK, aL, T, aM, aN, aO, aP, aQ, U, f, aR, r, V, aS int32
	var F, G, h, aT, aU, aV, H int32
	var i, aW, W, aX, j, aY, aZ, X, a0, k, a1, a2, Y, l, a3, Z int64
	var s, a4, t, a5 float64
	_, _ = ac, aS
	aa = m.G0
	b = aa - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int64)(unsafe.Add(a, uint32(u+l0)))
	if uint64(i) < 18444492273895866368 {
		o = u
		goto j
	}
	if i&4398046511104 == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	W = aW
o:
	e = base.I32_wrap_i64(W)
	if uint32(e) < 3 {
		o = u
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	if ab != 0 {
		goto p
	}
	Fn2516(m, s, e)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ag
j:
	J = *(*int32)(unsafe.Add(a, uint32(o+l0)+8))
	if J == 0 {
		B = o
		goto q
	}
	c = J
r:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(ah+c)+24))
	if c < 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = int32(uint32(c) >> 5)
	aX = *(*int64)(unsafe.Add(a, uint32(L+N&67108608+N&224)))
	y = int32(uint32(c) >> 4)
	j = int64(1) << (uint(base.I64_extend_i32_u(y)) % 64)
	if aX&j == 0 {
		goto d
	}
	p = L + int32(uint32(c)>>8)&8388604<<3
	aY = *(*int64)(unsafe.Add(a, uint32(p)))
	if aY&j == 0 {
		goto e
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[114]))
	if aj == ai {
		goto s
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if aZ&j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
s:
	X = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if X&j != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = X | j
t:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if an == am {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[129]))
	z = int32(uint32(c) >> 13)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+z))))
	switch ap + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	Fn2544(m, c)
	a = m.M
d:
	if K != 0 {
		c = K
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ay
q:
	P = *(*int32)(unsafe.Add(a, uint32(B+l0)+16))
	if P == 0 {
		U = B
		goto w
	}
	d = P
x:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(az+d)+24))
	if d < 1 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = int32(uint32(d) >> 5)
	a0 = *(*int64)(unsafe.Add(a, uint32(R+S&67108608+S&224)))
	C = int32(uint32(d) >> 4)
	k = int64(1) << (uint(base.I64_extend_i32_u(C)) % 64)
	if a0&k == 0 {
		goto f
	}
	q = R + int32(uint32(d)>>8)&8388604<<3
	a1 = *(*int64)(unsafe.Add(a, uint32(q)))
	if a1&k == 0 {
		goto g
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[114]))
	if aB == aA {
		goto y
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a2&k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
y:
	Y = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if Y&k != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Y | k
z:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if aF == aE {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[129]))
	D = int32(uint32(d) >> 13)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+D))))
	switch aH + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
b:
	Fn2544(m, d)
	a = m.M
f:
	if Q != 0 {
		d = Q
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aQ
w:
	l = *(*int64)(unsafe.Add(a, uint32(U+l0)+24))
	if uint64(l) < 18444492273895866368 {
		goto c
	}
	if l&4398046511104 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = a3
D:
	f = base.I32_wrap_i64(Z)
	if uint32(f) < 3 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, _consts[117]))
	if aR != 0 {
		goto E
	}
	Fn2516(m, t, f)
	a = m.M
c:
	m.G0 = b + 16
	return
n:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	W = int64(uint64(i)>>43) & 255
	goto o
p:
	n = base.I32_trunc_sat_f64_s(s)
	if n != 0 {
		goto F
	}
	if e != 4 {
		goto h
	}
F:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if e&-129 != 67 {
		goto G
	}
	if uint32(n) < uint32(I) {
		goto h
	}
G:
	if n < 1 {
		goto H
	}
	if !(uint32(n) < uint32(I)) {
	}
H:
	ac = 0
	v = *(*int32)(unsafe.Add(a, _consts[118]))
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	if w != 16 {
		goto I
	}
	g = v << 4
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))) = e
	a4 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))) = s
	*(*int32)(unsafe.Add(a, _consts[118])) = (v + 1) & 15
	Fn2516(m, a4, ae)
	a = m.M
	goto k
h:
	goto k
I:
	af = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = w + 1
	x = (v + w) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120]))) = af
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121]))) = e
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[122]))) = s
	goto h
e:
	ak = *(*int32)(unsafe.Add(a, _consts[26]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+y))))
	if al == 248 {
		goto d
	}
	goto t
l:
	aw = *(*int32)(unsafe.Add(a, _consts[26]))
	ax = 248
	*(*uint8)(unsafe.Add(a, uint32(aw+y))) = uint8(ax)
	goto a
v:
	if c&8191 != 0 {
		goto a
	}
	goto l
u:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[130]))
	A = ar + z*12
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if as&8 == aq {
		O = z
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	O = at
J:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	av = base.I32_rem_u_s(c-O<<13, au)
	if av == 0 {
		goto l
	}
	goto a
g:
	aC = *(*int32)(unsafe.Add(a, _consts[26]))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+C))))
	if aD == 248 {
		goto f
	}
	goto z
m:
	aO = *(*int32)(unsafe.Add(a, _consts[26]))
	aP = 248
	*(*uint8)(unsafe.Add(a, uint32(aO+C))) = uint8(aP)
	goto b
B:
	if d&8191 != 0 {
		goto b
	}
	goto m
A:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[130]))
	E = aJ + D*12
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if aK&8 == aI {
		T = D
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	T = aL
K:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aN = base.I32_rem_u_s(d-T<<13, aM)
	if aN == 0 {
		goto m
	}
	goto b
C:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	Z = int64(uint64(l)>>43) & 255
	goto D
E:
	r = base.I32_trunc_sat_f64_s(t)
	if r != 0 {
		goto L
	}
	if f != 4 {
		goto i
	}
L:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if f&-129 != 67 {
		goto M
	}
	if uint32(r) < uint32(V) {
		goto i
	}
M:
	if r < 1 {
		goto N
	}
	if !(uint32(r) < uint32(V)) {
	}
N:
	aS = 0
	F = *(*int32)(unsafe.Add(a, _consts[118]))
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	if G != 16 {
		goto O
	}
	h = F << 4
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))) = f
	a5 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = t
	*(*int32)(unsafe.Add(a, _consts[118])) = (F + 1) & 15
	Fn2516(m, a5, aU)
	a = m.M
	goto c
i:
	goto c
O:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120]))) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121]))) = f
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[122]))) = t
	goto i
}
func Fn2558(m *base.Module, l0 int32) {
	a := m.M
	var aP, Z, aa, aQ, w, aR, aS, x, aT, aU, aV, aW, aX, y, ab, ac int32
	var j, ad, aY, z, ae, af, aZ, ag, a0, A, e, a1, ah, ai, aj, ak int32
	var al, a2, B, a3, a4, a5, a6, a7, f, a8, b, am, a9, k, l, an int32
	var C, D, ao, ap, E, aq, ar, F, as, G, H, n, ba, bb, at, au int32
	var av, aw, ax, ay, bc, I, bd, be, bf, bg, bh, az, aA, bi, bj, bk int32
	var J, aB, aC, c, o, K, bl, L, bm, bn, N, O, g, bo, bp, bq int32
	var P, br, p, aD, bs, Q, R, h, bt, bu, bv, S, aE, bw, bx, aF int32
	var T, by, U, bz, bA, V, W, i, bB, bC, bD, X, d, bE, aG, bF int32
	var bG, bH, aH, bI, bJ, aI, aJ, Y, bK, q, bL, bM, aK, bN, aL, aM int32
	var bO int32
	var bP, r, bQ, bR, s, bS, aN int64
	var bT, aO, t, bU, u, bV, v, bW float64
	_, _, _, _, _, _ = aY, bi, bn, bs, bA, bF
	if l0 < 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = int32(uint32(l0) >> 5)
	bP = *(*int64)(unsafe.Add(a, uint32(aP+Z&67108608+Z&224)))
	aa = int32(uint32(l0) >> 4)
	if int64(uint64(bP)>>(uint(base.I64_extend_i32_u(aa))%64))&1 == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aa))))
	switch w + -245 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto a
	case 8:
		goto u
	}
	if 194 < uint32((w+-1)&255) {
		goto a
	}
	Fn2515(m, l0, w)
	a = m.M
a:
	return
p:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn2621(m, bO+l0)
	a = m.M
	return
q:
	Fn2544(m, l0)
	a = m.M
	return
u:
	if l0 < 1 {
		goto h
	}
	d = l0
v:
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = int32(uint32(d) >> 5)
	bQ = *(*int64)(unsafe.Add(a, uint32(bE+aG&67108608+aG&224)))
	if int64(uint64(bQ)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto h
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+d)+4))
	aH = 195
	Fn2513(m, base.F64_convert_i32_u(bH), aH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+d)+8))
	Fn2513(m, base.F64_convert_i32_u(bJ), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = aI + d
	Y = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if Y < 1 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, _consts[2]))
	q = bK + int32(uint32(Y)>>5)&67108832
	bR = *(*int64)(unsafe.Add(a, uint32(q)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(Y)>>4))) % 64)
	if bR&s == 0 {
		goto c
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[114]))
	if bM == bL {
		goto w
	}
	bS = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if bS&s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
w:
	aN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aN&s != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aN | s
c:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if aK == 0 {
		aL = aI
		goto x
	}
	Fn2513(m, base.F64_convert_i32_s(aK), 72)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = bN
x:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+d)))
	if 0 < aM {
		d = aM
		goto v
	}
h:
	return
t:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(bx+l0)+4))
	if aF == bw {
		goto a
	}
	v = base.F64_convert_i32_s(aF)
	T = 37
	by = *(*int32)(unsafe.Add(a, _consts[117]))
	if by != 0 {
		goto y
	}
	Fn2516(m, v, T)
	a = m.M
i:
	return
s:
	bc = *(*int32)(unsafe.Add(a, _consts[129]))
	I = int32(uint32(l0) >> 13)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+I))))
	switch bd + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		goto a
	}
o:
	al = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[129]))
	B = int32(uint32(l0) >> 13)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+B))))
	switch a3 + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		b = al
	}
e:
	am = 0
	if uint32(b) <= uint32(am) {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	k = am
E:
	l = k & 7
	an = k & -8
	C = an + 8
	if uint32(b) < uint32(C) {
		goto F
	}
	D = C
G:
	ao = D - an
	if uint32(ao) <= uint32(l) {
		goto H
	}
	ap = 3
	E = int32(uint32(k)>>(uint(ap)%32)) * 72
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = l << (uint(ap) % 32)
	F = aq + l0 + l
	as = l
	G = aq + (l0 + 8) + ar
	H = l0 + ar
I:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	if uint32(n) < 3 {
		goto d
	}
	if n != 255 {
		goto J
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bb + E + H
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	av = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if av == ba {
		goto K
	}
	Fn2513(m, base.F64_convert_i32_u(av), 6)
	a = m.M
K:
	if au == 0 {
		goto d
	}
	Fn2513(m, base.F64_convert_i32_u(au), 6)
	a = m.M
d:
	aw = 1
	ax = 8
	ay = as + aw
	if uint32(ay) < uint32(ao) {
		F = F + aw
		as = ay
		G = G + ax
		H = H + ax
		goto I
	}
H:
	if uint32(C) < uint32(b) {
		k = D
		goto E
	}
D:
	return
r:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[129]))
	x = int32(uint32(l0) >> 13)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+x))))
	switch aT + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		y = aR
	}
j:
	ab = 0
	ac = base.I32_div_u_s(y, int32(20))
	if uint32(ac) <= uint32(ab) {
		goto N
	}
	j = l0 + 0
	ad = ac - ab
O:
	aY = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = z + j
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af) < uint32(aZ) {
		A = z
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae+18))))
	if uint32(ag) < 3 {
		A = z
		goto k
	}
	Fn2513(m, base.F64_convert_i32_u(af), ag)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	A = a0
k:
	e = A + j
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if a1&1 == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto Q
	}
	Fn2513(m, base.F64_convert_i32_u(ai), 6)
	a = m.M
Q:
	if ah == 0 {
		goto f
	}
	Fn2513(m, base.F64_convert_i32_u(ah), 6)
	a = m.M
f:
	ak = ad + -1
	if ak != 0 {
		j = j + 20
		ad = ak
		goto O
	}
N:
	return
M:
	aW = *(*int32)(unsafe.Add(a, _consts[130]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+x*12)+8))
	y = aX << 13
	goto j
L:
	aU = *(*int32)(unsafe.Add(a, _consts[130]))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+x*12))))
	y = aV
	goto j
P:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if uint32(aj) < 3 {
		goto f
	}
	bT = *(*float64)(unsafe.Add(a, uint32(e+8)))
	Fn2513(m, bT, aj)
	a = m.M
	goto f
l:
	if 71 < uint32(f) {
		goto R
	}
	if uint32(f) <= 7 {
		b = al
		goto e
	}
	b = int32(uint32(f+-8) >> 3)
	goto e
C:
	a6 = *(*int32)(unsafe.Add(a, _consts[130]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+B*12)+8))
	f = a7 << 13
	goto l
B:
	a4 = *(*int32)(unsafe.Add(a, _consts[130]))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+B*12))))
	f = a5
	goto l
R:
	a8 = base.I32_div_u_s(f, int32(72))
	b = a8 << 3
	goto e
F:
	D = b
	goto G
J:
	aO = *(*float64)(unsafe.Add(a, uint32(G+E)))
	if n&127 != 67 {
		goto S
	}
	if uint32(base.I32_trunc_sat_f64_u(aO)) < uint32(a9) {
		goto d
	}
S:
	Fn2513(m, aO, n)
	a = m.M
	goto d
m:
	aA = int32(uint32(az) >> 3)
	if aA == 0 {
		goto a
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	J = bj + l0
	aB = aA
T:
	r = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(r) < 18444492273895866368 {
		goto b
	}
	aC = base.I32_wrap_i64(int64(uint64(r) >> 43))
	c = aC & 255
	if uint32(c) < 3 {
		goto b
	}
	o = base.I32_wrap_i64(r)
	if c != 4 {
		goto U
	}
	if r&4398046511104 == 0 {
		goto b
	}
	t = base.F64_add(base.F64_convert_i32_u(o), float64(2.251799813685248e+15))
	K = 4
	bl = *(*int32)(unsafe.Add(a, _consts[117]))
	if bl != 0 {
		goto V
	}
	Fn2516(m, t, K)
	a = m.M
b:
	aE = aB + -1
	if aE != 0 {
		J = J + 8
		aB = aE
		goto T
	}
	goto a
A:
	bg = *(*int32)(unsafe.Add(a, _consts[130]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+I*12)+8))
	az = bh << 13
	goto m
z:
	be = *(*int32)(unsafe.Add(a, _consts[130]))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+I*12))))
	az = bf
	goto m
U:
	if o == 0 {
		goto b
	}
	if uint32(bk) <= uint32(o) {
		goto W
	}
	if aC&127 == 67 {
		goto b
	}
W:
	u = base.F64_convert_i32_u(o)
	br = *(*int32)(unsafe.Add(a, _consts[117]))
	if br != 0 {
		goto X
	}
	Fn2516(m, u, c)
	a = m.M
n:
	goto b
V:
	L = base.I32_trunc_sat_f64_s(t)
	if L == 0 {
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	if L < 1 {
		goto Y
	}
	if !(uint32(L) < uint32(bm)) {
	}
Y:
	bn = 0
	N = *(*int32)(unsafe.Add(a, _consts[118]))
	O = *(*int32)(unsafe.Add(a, _consts[119]))
	if O == 16 {
		g = N << 4
		bo = 0
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))) = bo
		bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))) = K
		bU = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))) = t
		*(*int32)(unsafe.Add(a, _consts[118])) = (N + 1) & 15
		Fn2516(m, bU, bp)
		a = m.M
		goto b
	}
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = O + 1
	P = (N + O) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120]))) = bq
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[121]))) = K
	*(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[122]))) = t
	goto b
X:
	p = base.I32_trunc_sat_f64_s(u)
	if p != 0 {
		goto Z
	}
	if c != 4 {
		goto g
	}
Z:
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if c&-129 != 67 {
		goto aa
	}
	if uint32(p) < uint32(aD) {
		goto g
	}
aa:
	if p < 1 {
		goto ab
	}
	if !(uint32(p) < uint32(aD)) {
	}
ab:
	bs = 0
	Q = *(*int32)(unsafe.Add(a, _consts[118]))
	R = *(*int32)(unsafe.Add(a, _consts[119]))
	if R != 16 {
		goto ac
	}
	h = Q << 4
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120]))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))) = c
	bV = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = u
	*(*int32)(unsafe.Add(a, _consts[118])) = (Q + 1) & 15
	Fn2516(m, bV, bu)
	a = m.M
	goto n
g:
	goto n
ac:
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = R + 1
	S = (Q + R) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[120]))) = bv
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121]))) = c
	*(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[122]))) = u
	goto g
y:
	U = base.I32_trunc_sat_f64_s(v)
	if U != 0 {
		goto ad
	}
ae:
	goto i
ad:
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	if U < 1 {
		goto af
	}
	if !(uint32(U) < uint32(bz)) {
	}
af:
	bA = 0
	V = *(*int32)(unsafe.Add(a, _consts[118]))
	W = *(*int32)(unsafe.Add(a, _consts[119]))
	if W == 16 {
		i = V << 4
		bB = 0
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = bB
		bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))) = T
		bW = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))) = v
		*(*int32)(unsafe.Add(a, _consts[118])) = (V + 1) & 15
		Fn2516(m, bW, bC)
		a = m.M
		goto i
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = W + 1
	X = (V + W) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[120]))) = bD
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121]))) = T
	*(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[122]))) = v
	goto ae
}
func Fn2566(m *base.Module, l0 float64) {
	a := m.M
	var l, b, n, o, d, p, q, r, f, s, t, u, j, v, w, x int32
	var g, y, c, z, A, e, B, C, D, h, E, F, G, k, H, I int32
	var J, i int32
	if base.F64_gt(l0, float64(0)) == 0 {
		goto a
	}
	if base.F64_lt(l0, float64(4.294967296e+09)) == 0 {
		goto a
	}
	if base.F64_ne(l0, base.F64_trunc(l0)) != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	b = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l0))
	if uint32(b) < uint32(l) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(n) <= uint32(b) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	d = int32(uint32(b) >> 13)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	switch p + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
a:
	if base.F64_ge(l0, float64(2.251799813685248e+15)) == 0 {
		goto b
	}
	if base.F64_lt(l0, float64(2.251804108652544e+15)) == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = base.I32_trunc_sat_f64_u(base.F64_add(l0, float64(-2.251799813685248e+15)))
	if uint32(c) < uint32(y) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(z) <= uint32(c) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[129]))
	e = int32(uint32(c) >> 13)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+e))))
	switch B + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
b:
	return
c:
	Fn2567(m, g)
	a = m.M
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[130]))
	x = *(*int32)(unsafe.Add(a, uint32(w+d*12)+8))
	g = x << 13
	goto c
f:
	g = b & -8192
	goto c
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[130]))
	f = r + d*12
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if t&8 == q {
		j = d
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = u
k:
	v = base.I32_rem_u_s(b-j<<13, s)
	g = b - v
	goto c
d:
	Fn2567(m, i)
	a = m.M
	goto b
j:
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	J = *(*int32)(unsafe.Add(a, uint32(I+e*12)+8))
	i = J << 13
	goto d
i:
	i = c & -8192
	goto d
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[130]))
	h = D + e*12
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if F&8 == C {
		k = e
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = G
l:
	H = base.I32_rem_u_s(c-k<<13, E)
	i = c - H
	goto d
}
func Fn2567(m *base.Module, l0 int32) {
	a := m.M
	var ar, k, R, as, at, au, av, aw, ax, ay, S, l, az, z, A, aA int32
	var aB, B, T, U, aC, V, W, aD, C, aE, aF, aG, aH, aI, X, aJ int32
	var Y, aK, D, Z, aa, ab, b, aL, ac, aM, aN, E, aO, aP, aQ, aR int32
	var aS, ad, ae, af, n, aT, ag, o, aU, F, G, aV, aW, H, ah, ai int32
	var aX, I, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, p, h, i, j int32
	var d, a7, q, a8, a9, ba, J, bb, bc, bd, aj, be, bf, bg, K, bh int32
	var bi, bj, bk, r, s, t, u, bl, bm, bn, e, bo, bp, v, bq, br int32
	var bs, L, bt, bu, bv, ak, bw, bx, by, N, bz, f, bA, bB, w, bC int32
	var bD, bE, O, bF, bG, bH, al, bI, bJ, bK, P int32
	var bL, x, bM, am, bN, y, an, bO, ao, ap, aq, Q int64
	var c float64
	_, _, _, _, _, _ = ay, aA, aL, aT, aV, bh
	if l0 < 1 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	k = ar + int32(uint32(l0)>>5)&67108832
	bL = *(*int64)(unsafe.Add(a, uint32(k)))
	R = int32(uint32(l0) >> 4)
	x = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if bL&x == 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[114]))
	if at == as {
		goto o
	}
	bM = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if bM&x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 1
o:
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if am&x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = am | x
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+R))))
	if aw == au {
		goto p
	}
	Fn2558(m, l0)
	a = m.M
	return
a:
	return
p:
	ax = Fn2533(m, l0)
	a = m.M
	if ax == 0 {
		goto q
	}
	ay = 0
	S = *(*int32)(unsafe.Add(a, _consts[132]))
	l = *(*int32)(unsafe.Add(a, _consts[133]))
	az = *(*int32)(unsafe.Add(a, _consts[134]))
	if l != az {
		B = l
		T = S
		goto r
	}
	if l != 0 {
		goto s
	}
	z = 4096
t:
	A = Fn906(m, S, z<<3)
	a = m.M
	if A == 0 {
		goto i
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = z
	*(*int32)(unsafe.Add(a, _consts[132])) = A
	aB = *(*int32)(unsafe.Add(a, _consts[133]))
	B = aB
	T = A
r:
	*(*int32)(unsafe.Add(a, _consts[133])) = B + 1
	U = T + B<<3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(U))) = l0
	return
u:
	if uint32(g) < 8 {
		goto a
	}
	u = 0
v:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*float64)(unsafe.Add(a, uint32(bm+l0+u)))
	if base.F64_gt(c, float64(0)) == bl {
		goto b
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto b
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
	if uint32(e) < uint32(bn) {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(bo) <= uint32(e) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, _consts[129]))
	v = int32(uint32(e) >> 13)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+v))))
	switch bq + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
b:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	f = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
	if uint32(f) < uint32(bz) {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(bA) <= uint32(f) {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[129]))
	w = int32(uint32(f) >> 13)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+w))))
	switch bC + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
c:
	if uint32(u+16) <= uint32(g) {
		u = u + 8
		goto v
	}
	goto a
i:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 1 <= l0 {
		goto C
	}
	n = 0
d:
	if n == 0 {
		goto D
	}
	aT = 0
	ag = *(*int32)(unsafe.Add(a, _consts[132]))
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	aU = *(*int32)(unsafe.Add(a, _consts[134]))
	if o != aU {
		H = o
		ah = ag
		goto E
	}
	if o != 0 {
		goto F
	}
	F = 4096
G:
	G = Fn906(m, ag, F<<3)
	a = m.M
	if G == 0 {
		goto i
	}
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = F
	*(*int32)(unsafe.Add(a, _consts[132])) = G
	aW = *(*int32)(unsafe.Add(a, _consts[133]))
	H = aW
	ah = G
E:
	*(*int32)(unsafe.Add(a, _consts[133])) = H + 1
	ai = ah + H<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 72
	*(*int32)(unsafe.Add(a, uint32(ai))) = l0
	return
s:
	z = l << 1
	goto t
D:
	aX = *(*int32)(unsafe.Add(a, _consts[129]))
	I = int32(uint32(l0) >> 13)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+I))))
	switch aY + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		goto a
	}
C:
	aC = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = int32(uint32(l0) >> 5)
	bN = *(*int64)(unsafe.Add(a, uint32(V+W&67108608+W&224)))
	if int64(uint64(bN)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, _consts[129]))
	C = int32(uint32(l0) >> 13)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+C))))
	switch aE + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		X = aC
	}
M:
	y = base.I64_extend_i32_u(X)
j:
	if 16 <= y {
		goto N
	}
	n = 0
	goto d
k:
	n = af
	goto d
J:
	aJ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y) <= uint32(l0) {
		af = aJ
		goto k
	}
	y = base.I64_extend_i32_u(Y) - base.I64_extend_i32_u(l0)
	goto j
L:
	aH = *(*int32)(unsafe.Add(a, _consts[130]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+C*12)+8))
	X = aI << 13
	goto M
K:
	aF = *(*int32)(unsafe.Add(a, _consts[130]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+C*12))))
	y = base.I64_extend_i32_u(aG)
	goto j
N:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aK + l0
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(Z) < uint32(aa) {
		goto O
	}
	ab = aa
P:
	an = base.I64_extend_i32_u(ab) << 3
	b = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if b != l0+16 {
		goto Q
	}
	n = base.B2i32(uint64(an+16) <= uint64(y))
	goto d
O:
	ab = Z
	goto P
Q:
	aL = base.B2i32(b < 1)
	if b < 1 {
		goto l
	}
	ac = int32(uint32(b) >> 5)
	bO = *(*int64)(unsafe.Add(a, uint32(V+ac&67108608+ac&224)))
	if int64(uint64(bO)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto l
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[129]))
	E = int32(uint32(b) >> 13)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+E))))
	switch aO + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		ad = aM
	}
T:
	Q = base.I64_extend_i32_u(ad)
m:
	af = base.B2i32(an <= Q)
	goto k
l:
	ao = -1
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ae) <= uint32(b) {
		goto U
	}
	ap = base.I64_extend_i32_u(ae) - base.I64_extend_i32_s(b)
V:
	if b < 1 {
		goto W
	}
	aq = ap
X:
	Q = aq
	goto m
S:
	aR = *(*int32)(unsafe.Add(a, _consts[130]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+E*12)+8))
	ad = aS << 13
	goto T
R:
	aP = *(*int32)(unsafe.Add(a, _consts[130]))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+E*12))))
	Q = base.I64_extend_i32_u(aQ)
	goto m
U:
	ap = ao
	goto V
W:
	aq = ao
	goto X
F:
	F = o << 1
	goto G
n:
	if uint32(g) < 4 {
		goto a
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[131]))
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	p = a3
	h = a4
	i = a5
	j = a6
Y:
	d = *(*int32)(unsafe.Add(a, uint32(j+l0+p)))
	if uint32(d) < uint32(i) {
		r = h
		s = i
		t = j
		goto e
	}
	if uint32(h) <= uint32(d) {
		r = h
		s = i
		t = j
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[129]))
	q = int32(uint32(d) >> 13)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+q))))
	switch a8 + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		r = h
		s = i
		t = j
	}
e:
	if uint32(g) < uint32(p+8) {
		goto u
	}
	p = p + 4
	h = r
	i = s
	j = t
	goto Y
I:
	a1 = *(*int32)(unsafe.Add(a, _consts[130]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+I*12)+8))
	g = a2 << 13
	goto n
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[130]))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+I*12))))
	g = a0
	goto n
f:
	Fn2567(m, K)
	a = m.M
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[131]))
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bi
	s = bj
	t = bk
	goto e
ab:
	bf = *(*int32)(unsafe.Add(a, _consts[130]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+q*12)+8))
	K = bg << 13
	goto f
aa:
	K = d & -8192
	goto f
Z:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[130]))
	J = ba + q*12
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if bc&8 == a9 {
		aj = q
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aj = bd
ac:
	be = base.I32_rem_u_s(d-aj<<13, bb)
	K = d - be
	goto f
g:
	Fn2567(m, N)
	a = m.M
	goto b
y:
	bx = *(*int32)(unsafe.Add(a, _consts[130]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+v*12)+8))
	N = by << 13
	goto g
x:
	N = e & -8192
	goto g
w:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[130]))
	L = bs + v*12
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if bu&8 == br {
		ak = v
		goto ad
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ak = bv
ad:
	bw = base.I32_rem_u_s(e-ak<<13, bt)
	N = e - bw
	goto g
h:
	Fn2567(m, P)
	a = m.M
	goto c
B:
	bJ = *(*int32)(unsafe.Add(a, _consts[130]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+w*12)+8))
	P = bK << 13
	goto h
A:
	P = f & -8192
	goto h
z:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[130]))
	O = bE + w*12
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bG&8 == bD {
		al = w
		goto ae
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	al = bH
ae:
	bI = base.I32_rem_u_s(f-al<<13, bF)
	P = f - bI
	goto h
}
func Fn2568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, K, i, j, c, L, k, N, O, P, t, Q, R, S, D, T int32
	var U, V, u, W, X, Y, l, n, d, Z, o, aa, ab, ac, v, ad int32
	var ae, af, E, ag, ah, ai, w, aj, e, ak, al, p, am, an, ao, x int32
	var ap, aq, ar, F, as, at, au, y, av, f, aw, ax, q, ay, az, aA int32
	var z, aB, aC, aD, G, aE, aF, aG, A, aH, g, aI, aJ, r, aK, aL int32
	var aM, B, aN, aO, aP, H, aQ, aR, aS, C, I int32
	var s, aT, J int64
	var b float64
	_, _ = K, W
	if uint32(l1) <= uint32(l0) {
		goto k
	}
	h = l0
l:
	s = *(*int64)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto a
	}
	K = 0
	i = *(*int32)(unsafe.Add(a, _consts[131]))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = base.I32_wrap_i64(s)
	if uint32(c) < uint32(j) {
		l = i
		n = j
		goto d
	}
	if uint32(i) <= uint32(c) {
		l = i
		n = j
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[129]))
	k = int32(uint32(c) >> 13)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+k))))
	switch N + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		l = i
		n = j
	}
d:
	d = base.I32_wrap_i64(int64(uint64(s) >> 32))
	if uint32(d) < uint32(n) {
		goto e
	}
	if uint32(l) <= uint32(d) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[129]))
	o = int32(uint32(d) >> 13)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+o))))
	switch aa + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
e:
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[0])))
	J = s - aT
	if 4294967295 < uint64(J) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	e = base.I32_wrap_i64(J)
	if uint32(e) < uint32(aj) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(ak) <= uint32(e) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[129]))
	p = int32(uint32(e) >> 13)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+p))))
	switch am + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
c:
	b = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_gt(b, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(b, float64(4.294967296e+09)) == 0 {
		goto b
	}
	if base.F64_ne(b, base.F64_trunc(b)) != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b))
	if uint32(f) < uint32(av) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(aw) <= uint32(f) {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[129]))
	q = int32(uint32(f) >> 13)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+q))))
	switch ay + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
b:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto a
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	g = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
	if uint32(g) < uint32(aH) {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(aI) <= uint32(g) {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[129]))
	r = int32(uint32(g) >> 13)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+r))))
	switch aK + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
a:
	I = h + 8
	if uint32(I) < uint32(l1) {
		h = I
		goto l
	}
k:
	return
f:
	Fn2567(m, u)
	a = m.M
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[131]))
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	l = X
	n = Y
	goto d
o:
	U = *(*int32)(unsafe.Add(a, _consts[130]))
	V = *(*int32)(unsafe.Add(a, uint32(U+k*12)+8))
	u = V << 13
	goto f
n:
	u = c & -8192
	goto f
m:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[130]))
	t = P + k*12
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if R&8 == O {
		D = k
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	D = S
B:
	T = base.I32_rem_u_s(c-D<<13, Q)
	u = c - T
	goto f
g:
	Fn2567(m, w)
	a = m.M
	goto e
r:
	ah = *(*int32)(unsafe.Add(a, _consts[130]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+o*12)+8))
	w = ai << 13
	goto g
q:
	w = d & -8192
	goto g
p:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[130]))
	v = ac + o*12
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if ae&8 == ab {
		E = o
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	E = af
C:
	ag = base.I32_rem_u_s(d-E<<13, ad)
	w = d - ag
	goto g
h:
	Fn2567(m, y)
	a = m.M
	goto c
u:
	at = *(*int32)(unsafe.Add(a, _consts[130]))
	au = *(*int32)(unsafe.Add(a, uint32(at+p*12)+8))
	y = au << 13
	goto h
t:
	y = e & -8192
	goto h
s:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[130]))
	x = ao + p*12
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if aq&8 == an {
		F = p
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)+8))
	F = ar
D:
	as = base.I32_rem_u_s(e-F<<13, ap)
	y = e - as
	goto h
i:
	Fn2567(m, A)
	a = m.M
	goto b
x:
	aF = *(*int32)(unsafe.Add(a, _consts[130]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+q*12)+8))
	A = aG << 13
	goto i
w:
	A = f & -8192
	goto i
v:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[130]))
	z = aA + q*12
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if aC&8 == az {
		G = q
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	G = aD
E:
	aE = base.I32_rem_u_s(f-G<<13, aB)
	A = f - aE
	goto i
j:
	Fn2567(m, C)
	a = m.M
	goto a
A:
	aR = *(*int32)(unsafe.Add(a, _consts[130]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+r*12)+8))
	C = aS << 13
	goto j
z:
	C = g & -8192
	goto j
y:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[130]))
	B = aM + r*12
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if aO&8 == aL {
		H = r
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	H = aP
F:
	aQ = base.I32_rem_u_s(g-H<<13, aN)
	C = g - aQ
	goto j
}
func Fn2621(m *base.Module, l0 int32) {
	a := m.M
	var aH, b, d, aI, v, au, aJ, O, P, e, aK, aL, aM, Q, f, aN int32
	var w, av, aO, R, S, g, aP, aQ, aR, T, h, aS, x, aw, aT, U int32
	var V, i, aU, aV, aW, W, j, aX, y, ax, aY, X, Y, k, aZ, a0 int32
	var a1, Z, l, a2, z, ay, a3, aa, ab, n, a4, a5, a6, ac, o, a7 int32
	var A, az, a8, ad, ae, p, a9, ba, bb, af, bc, q, bd, B, aA, be int32
	var ag, ah, r, bf, bg, bh, ai, aB, aj, bi, ak, bj, bk, al, am, s int32
	var bl, bm, bn, an, ao, aC, bo, ap, aq, aD, c, bp, C, aE, bq, ar int32
	var as, t, br, bs, bt, at, bu, D, aF, bv, bw int32
	var E, bx, F, by, G, bz, H, bA, I, bB, J, bC, K, bD, L, bE float64
	var N, bF float64
	var u, bG, aG int64
	_, _, _, _, _, _, _, _, _ = aJ, aO, aT, aY, a3, a8, be, bk, bq
	aH = m.G0
	b = aH - 16
	m.G0 = b
	E = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, _consts[117]))
	if aI != 0 {
		goto s
	}
	Fn2516(m, E, d)
	a = m.M
k:
	F = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, _consts[117]))
	if aN != 0 {
		goto t
	}
	Fn2516(m, F, f)
	a = m.M
l:
	G = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, _consts[117]))
	if aS != 0 {
		goto u
	}
	Fn2516(m, G, h)
	a = m.M
m:
	H = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, _consts[117]))
	if aX != 0 {
		goto v
	}
	Fn2516(m, H, j)
	a = m.M
n:
	I = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a2 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a2 != 0 {
		goto w
	}
	Fn2516(m, I, l)
	a = m.M
o:
	J = *(*float64)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a7 != 0 {
		goto x
	}
	Fn2516(m, J, o)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bc != 1 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bd = *(*int32)(unsafe.Add(a, _consts[117]))
	if bd != 0 {
		goto y
	}
	Fn2516(m, K, q)
	a = m.M
a:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(aB) < 2 {
		goto b
	}
	L = base.F64_convert_i32_u(aB)
	aj = 72
	bi = *(*int32)(unsafe.Add(a, _consts[117]))
	if bi != 0 {
		goto z
	}
	Fn2516(m, L, aj)
	a = m.M
b:
	ao = l0 + 168
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aC < 1 {
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ap = ao + bo
	aq = aC
	aD = 0
B:
	u = *(*int64)(unsafe.Add(a, uint32(ap)))
	if uint64(u) < 18444492273895866368 {
		D = aq
		goto q
	}
	if u&4398046511104 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aG = bG
D:
	c = base.I32_wrap_i64(aG)
	if uint32(c) < 3 {
		D = aq
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	bp = *(*int32)(unsafe.Add(a, _consts[117]))
	if bp != 0 {
		goto E
	}
	Fn2516(m, N, c)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	D = bu
q:
	aF = aD + 1
	if aF < D {
		ap = ap + 8
		aq = D
		aD = aF
		goto B
	}
A:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bv != 2 {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn2568(m, ao, ao+bw)
	a = m.M
F:
	m.G0 = b + 16
	return
s:
	v = base.I32_trunc_sat_f64_s(E)
	if v != 0 {
		goto G
	}
	if d != 4 {
		goto c
	}
G:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if d&-129 != 67 {
		goto H
	}
	if uint32(v) < uint32(au) {
		goto c
	}
H:
	if v < 1 {
		goto I
	}
	if !(uint32(v) < uint32(au)) {
	}
I:
	aJ = 0
	O = *(*int32)(unsafe.Add(a, _consts[118]))
	P = *(*int32)(unsafe.Add(a, _consts[119]))
	if P != 16 {
		goto J
	}
	e = O << 4
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = d
	bx = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = E
	*(*int32)(unsafe.Add(a, _consts[118])) = (O + 1) & 15
	Fn2516(m, bx, aL)
	a = m.M
	goto k
c:
	goto k
J:
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = P + 1
	Q = (O + P) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120]))) = aM
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121]))) = d
	*(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[122]))) = E
	goto c
t:
	w = base.I32_trunc_sat_f64_s(F)
	if w != 0 {
		goto K
	}
	if f != 4 {
		goto d
	}
K:
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if f&-129 != 67 {
		goto L
	}
	if uint32(w) < uint32(av) {
		goto d
	}
L:
	if w < 1 {
		goto M
	}
	if !(uint32(w) < uint32(av)) {
	}
M:
	aO = 0
	R = *(*int32)(unsafe.Add(a, _consts[118]))
	S = *(*int32)(unsafe.Add(a, _consts[119]))
	if S != 16 {
		goto N
	}
	g = R << 4
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))) = f
	by = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))) = F
	*(*int32)(unsafe.Add(a, _consts[118])) = (R + 1) & 15
	Fn2516(m, by, aQ)
	a = m.M
	goto l
d:
	goto l
N:
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[120]))) = aR
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121]))) = f
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[122]))) = F
	goto d
u:
	x = base.I32_trunc_sat_f64_s(G)
	if x != 0 {
		goto O
	}
	if h != 4 {
		goto e
	}
O:
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if h&-129 != 67 {
		goto P
	}
	if uint32(x) < uint32(aw) {
		goto e
	}
P:
	if x < 1 {
		goto Q
	}
	if !(uint32(x) < uint32(aw)) {
	}
Q:
	aT = 0
	U = *(*int32)(unsafe.Add(a, _consts[118]))
	V = *(*int32)(unsafe.Add(a, _consts[119]))
	if V != 16 {
		goto R
	}
	i = U << 4
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))) = h
	bz = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))) = G
	*(*int32)(unsafe.Add(a, _consts[118])) = (U + 1) & 15
	Fn2516(m, bz, aV)
	a = m.M
	goto m
e:
	goto m
R:
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120]))) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[121]))) = h
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[122]))) = G
	goto e
v:
	y = base.I32_trunc_sat_f64_s(H)
	if y != 0 {
		goto S
	}
	if j != 4 {
		goto f
	}
S:
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if j&-129 != 67 {
		goto T
	}
	if uint32(y) < uint32(ax) {
		goto f
	}
T:
	if y < 1 {
		goto U
	}
	if !(uint32(y) < uint32(ax)) {
	}
U:
	aY = 0
	X = *(*int32)(unsafe.Add(a, _consts[118]))
	Y = *(*int32)(unsafe.Add(a, _consts[119]))
	if Y != 16 {
		goto V
	}
	k = X << 4
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121]))) = j
	bA = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[122]))) = H
	*(*int32)(unsafe.Add(a, _consts[118])) = (X + 1) & 15
	Fn2516(m, bA, a0)
	a = m.M
	goto n
f:
	goto n
V:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = Y + 1
	Z = (X + Y) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[120]))) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121]))) = j
	*(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[122]))) = H
	goto f
w:
	z = base.I32_trunc_sat_f64_s(I)
	if z != 0 {
		goto W
	}
	if l != 4 {
		goto g
	}
W:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	if l&-129 != 67 {
		goto X
	}
	if uint32(z) < uint32(ay) {
		goto g
	}
X:
	if z < 1 {
		goto Y
	}
	if !(uint32(z) < uint32(ay)) {
	}
Y:
	a3 = 0
	aa = *(*int32)(unsafe.Add(a, _consts[118]))
	ab = *(*int32)(unsafe.Add(a, _consts[119]))
	if ab != 16 {
		goto Z
	}
	n = aa << 4
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121]))) = l
	bB = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[122]))) = I
	*(*int32)(unsafe.Add(a, _consts[118])) = (aa + 1) & 15
	Fn2516(m, bB, a5)
	a = m.M
	goto o
g:
	goto o
Z:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = ab + 1
	ac = (aa + ab) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[120]))) = a6
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[121]))) = l
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[122]))) = I
	goto g
x:
	A = base.I32_trunc_sat_f64_s(J)
	if A != 0 {
		goto aa
	}
	if o != 4 {
		goto h
	}
aa:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if o&-129 != 67 {
		goto ab
	}
	if uint32(A) < uint32(az) {
		goto h
	}
ab:
	if A < 1 {
		goto ac
	}
	if !(uint32(A) < uint32(az)) {
	}
ac:
	a8 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[118]))
	ae = *(*int32)(unsafe.Add(a, _consts[119]))
	if ae != 16 {
		goto ad
	}
	p = ad << 4
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121]))) = o
	bC = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[122]))) = J
	*(*int32)(unsafe.Add(a, _consts[118])) = (ad + 1) & 15
	Fn2516(m, bC, ba)
	a = m.M
	goto p
h:
	goto p
ad:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[120]))) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[121]))) = o
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[122]))) = J
	goto h
y:
	B = base.I32_trunc_sat_f64_s(K)
	if B != 0 {
		goto ae
	}
	if q != 4 {
		goto i
	}
ae:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if q&-129 != 67 {
		goto af
	}
	if uint32(B) < uint32(aA) {
		goto i
	}
af:
	if B < 1 {
		goto ag
	}
	if !(uint32(B) < uint32(aA)) {
	}
ag:
	be = 0
	ag = *(*int32)(unsafe.Add(a, _consts[118]))
	ah = *(*int32)(unsafe.Add(a, _consts[119]))
	if ah != 16 {
		goto ah
	}
	r = ag << 4
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121]))) = q
	bD = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[122]))) = K
	*(*int32)(unsafe.Add(a, _consts[118])) = (ag + 1) & 15
	Fn2516(m, bD, bg)
	a = m.M
	goto a
i:
	goto a
ah:
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[120]))) = bh
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121]))) = q
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[122]))) = K
	goto i
z:
	ak = base.I32_trunc_sat_f64_s(L)
	if ak != 0 {
		goto ai
	}
aj:
	goto b
ai:
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	if ak < 1 {
		goto ak
	}
	if !(uint32(ak) < uint32(bj)) {
	}
ak:
	bk = 0
	al = *(*int32)(unsafe.Add(a, _consts[118]))
	am = *(*int32)(unsafe.Add(a, _consts[119]))
	if am == 16 {
		s = al << 4
		bl = 0
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120]))) = bl
		bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121]))) = aj
		bE = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
		*(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[122]))) = L
		*(*int32)(unsafe.Add(a, _consts[118])) = (al + 1) & 15
		Fn2516(m, bE, bm)
		a = m.M
		goto b
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = am + 1
	an = (al + am) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[120]))) = bn
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[121]))) = aj
	*(*float64)(unsafe.Add(a, uint32(an)+uint32(_consts[122]))) = L
	goto aj
C:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	aG = int64(uint64(u)>>43) & 255
	goto D
E:
	C = base.I32_trunc_sat_f64_s(N)
	if C != 0 {
		goto al
	}
	if c != 4 {
		goto j
	}
al:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if c&-129 != 67 {
		goto am
	}
	if uint32(C) < uint32(aE) {
		goto j
	}
am:
	if C < 1 {
		goto an
	}
	if !(uint32(C) < uint32(aE)) {
	}
an:
	bq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[118]))
	as = *(*int32)(unsafe.Add(a, _consts[119]))
	if as != 16 {
		goto ao
	}
	t = ar << 4
	br = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121]))) = c
	bF = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[122]))) = N
	*(*int32)(unsafe.Add(a, _consts[118])) = (ar + 1) & 15
	Fn2516(m, bF, bs)
	a = m.M
	goto r
j:
	goto r
ao:
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = as + 1
	at = (ar + as) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[120]))) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121]))) = c
	*(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[122]))) = N
	goto j
}
