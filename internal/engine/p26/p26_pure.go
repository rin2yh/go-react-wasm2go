package p26

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p25"
	"unsafe"
)

func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, b9, b, aE, h, d, i, aa, ab, ac, aF, ca, cb, cc, cd, n int32
	var ce, w, x, aG, cf, aH, aI, cg, ch, ci, cj, aJ, ck, aK, aL, cl int32
	var cm, cn, co, cp, aM, cq, aN, aO, cr, cs, ct, cu, cv, aP, aQ, cw int32
	var cx, aR, ad, ae, J, aS, cy, cz, aT, cA, aU, cB, aV, aW, c, g int32
	var f, aX, cC, cD, cE, cF, cG, cH, cI, cJ, aY, cK, aZ, a0, cL, cM int32
	var cN, cO, cP, cQ, cR, a1, cS, a2, a3, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, a4, c2, a5, a6, c3, c4, c5, c6, c7, c8, c9, da, a7, af int32
	var j, a8, ag, db, ah, dc, dd, ai, k, a9, aj, de, K, z, df, p int32
	var ba, bb, dg, T, L, A, dh, q, bc, bd, di, U, dj, N, B, dk int32
	var r, be, bf, dl, V, dm, dn, do, O, C, dp, s, bg, bh, dq, W int32
	var dr, P, D, ds, t, bi, bj, dt, Q, du, R, E, dv, u, bk, bl int32
	var dw, X, dx, dy, dz, dA, bm, ak, al, bn, dB, F, G, dC, dD, bo int32
	var bp, am, bq, br, dE, an, dF, dG, dH, dI, dJ, dK, dL int32
	var ao, o, e, dM, bs, bt, bu, H, bv, ap, bw, aq, bx, dN, ar, by float64
	var bz, dO, y, bA, as, bB, dP, dQ, dR, dS, at, bC, dT, dU, dV, dW float64
	var bD, bE, dX, dY, dZ, d0, au, Y, bF, d1, d2, d3, d4, av, bG, d5 float64
	var d6, d7, d8, d9, bH, ea, eb, ec, ed, Z, bI, I, bJ, aw, bK, ee float64
	var l, bL, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, bM, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, bN, eQ, eR, ax, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, bO, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, bP int64
	var fq, fr, bQ, ay, bR, fs, ft, bS, fu, fv, fw, fx, fy, az, bT, fz int64
	var fA, bU, fB, fC, fD, fE, fF, aA, fG, fH, fI, aB, bV, fJ, fK, bW int64
	var fL, fM, fN, fO, fP, fQ, fR, S, fS, fT, fU, aC, bX, fV, fW, bY int64
	var fX, fY, fZ, f0, f1, bZ, f2, f3, f4, b0, b1, f5, f6, b2, f7, f8 int64
	var f9, ga, gb, gc, gd, aD, b3, ge, gf, b4, gg, gh, gi, gj, gk, b5 int64
	var b6, gl, gm, gn, gp, gq, b7, gr, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, b8 int64
	_, _, _, _, _, _ = cv, cx, cy, cN, cP, c5
	v = 0
	b9 = m.G0
	b = b9 - 3472
	m.G0 = b
	aE = -1
	h = v
	d = v
	i = v
	aa = v
	ab = v
	ac = v
	ao = float64(0)
	aF = v
I:
	if aE == 1 {
		c = aa
		g = ab
		f = ac
		e = ao
		aX = aF
		goto o
	}
	if 33030144 <= uint32(b+1328) {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ca-(b+1328)) < 131073 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = ao
	Fn937(m, b+1328)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
p:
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
	bL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bL
	o = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = o
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	n = cd + l1
	*(*int64)(unsafe.Add(a, uint32(n)+2136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bL
	ce = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+2144)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = n
	w = b + 1304
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = w
	x = b + 1320
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = o
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if aG == cc {
		goto q
	}
	if uint32(l1) < uint32(aG) {
		goto J
	}
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = int32(uint32(l1) >> 5)
	aI = cf + aH&134217472 + aH&224
	ef = *(*int64)(unsafe.Add(a, uint32(aI)))
	eg = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	if ef&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eg^-1) == 0 {
		goto q
	}
J:
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(l1)>>9)))) = uint8(ch)
q:
	ci = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+2160)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(n)+2152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = o
	cj = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if aJ == cj {
		goto r
	}
	if uint32(l1) < uint32(aJ) {
		goto K
	}
	ck = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = int32(uint32(l1) >> 5)
	aL = ck + aK&134217472 + aK&224
	eh = *(*int64)(unsafe.Add(a, uint32(aL)))
	ei = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	if eh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ei^-1) == 0 {
		goto r
	}
K:
	cl = *(*int32)(unsafe.Add(a, _consts[4]))
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(l1)>>9)))) = uint8(cm)
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = o
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ek
	Fn244(m, b+1104, l1, b+792)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = o
	co = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+2496)) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(n)+2488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = o
	cp = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if aM == cp {
		goto s
	}
	if uint32(l1) < uint32(aM) {
		goto L
	}
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = int32(uint32(l1) >> 5)
	aO = cq + aN&134217472 + aN&224
	el = *(*int64)(unsafe.Add(a, uint32(aO)))
	em = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	if el&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(em^-1) == 0 {
		goto s
	}
L:
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(l1)>>9)))) = uint8(cs)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = o
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2480)) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(n)+2472)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = o
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eo
	Fn2649(m, b+1312, b+776, 4488, 1360160)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 0
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, _consts[5])) = aQ
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eq
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	if aP < cw {
		aU = aQ
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = o
	cx = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	if aR <= ad {
		aS = ad
		goto M
	}
	ae = ad
N:
	if ae != 0 {
		goto O
	}
	J = 8
P:
	if J < aR {
		ae = J
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = J
	aS = J
M:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = Fn933(m, cz, aS*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[7])) = aT
	if aT != 0 {
		goto Q
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 3472
	return
R:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto c
v:
	goto R
a:
	dD = int32(m.ExcTag)
	gA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dD == 0 {
		goto S
	}
	m.ExcPending = 1
T:
	return
o:
	if aX != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	er = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(g))) = er
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	dM = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dM
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = es
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eB
	Fn761(m, b+1088, l1, b+664, b+648, b+632, b+616, b+600)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(bM+-1) {
		goto V
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto w
	}
x:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = c6 + -1
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 != 9 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fb
	Fn1133(m, b+1040, b+472)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fd
X:
	fi = *(*int64)(unsafe.Add(a, uint32(f)))
	if fi != 1 {
		goto Y
	}
	a7 = b + 1312
Z:
	H = *(*float64)(unsafe.Add(a, uint32(a7)))
	if base.F64_lt(base.F64_abs(H), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	j = i
	a8 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
ab:
	if a8&32768 == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	aq = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = base.I64_extend_i32_u(ag) & 255
	if 1 < uint32((ag+-1)&255) {
		goto ad
	}
	bx = float64(0)
	if base.F64_gt(aq, bx)|base.F64_lt(aq, bx) != 1 {
		goto d
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	F = h
	G = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gz
	Fn252(m, b+832, l1, b+40, b+24)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto v
t:
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	aV = cB + aU*164 + -164
	aW = b + 812
	if aW == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	c = n
	g = w
	f = x
	e = o
	aX = 0
	goto o
Q:
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	aU = cA
	goto t
O:
	J = ae << 1
	goto P
ae:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = cQ + -1
	eQ = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eQ
	eR = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eR
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if ax != 7 {
		goto af
	}
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto ag
	}
af:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = bu
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	cR = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a1 == cR {
		goto e
	}
	if uint32(l1) < uint32(a1) {
		goto ah
	}
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = int32(uint32(l1) >> 5)
	a3 = cS + a2&134217472 + a2&224
	eS = *(*int64)(unsafe.Add(a, uint32(a3)))
	eT = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if eS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eT^-1) == 0 {
		goto e
	}
ah:
	cT = *(*int32)(unsafe.Add(a, _consts[4]))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(l1)>>9)))) = uint8(cU)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eV
	Fn2536(m, b+760)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto u
w:
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(cE)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eF
	Fn2649(m, b+1232, b+568, 70904, 1369448)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eJ
	Fn239(m, b+1216, l1, b+552, b+536)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eN
	Fn246(m, b+1072, b+520, b+504)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	cJ = 0
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	if aY == cJ {
		goto z
	}
	if uint32(l1) < uint32(aY) {
		goto ai
	}
	cK = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = int32(uint32(l1) >> 5)
	a0 = cK + aZ&134217472 + aZ&224
	eO = *(*int64)(unsafe.Add(a, uint32(a0)))
	eP = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if eO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eP^-1) == 0 {
		goto z
	}
ai:
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(l1)>>9)))) = uint8(cM)
z:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = cO + -1
	goto c
V:
	if bM == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eD
	cD = Fn2524(m, b+584)
	a = m.M
	if cD == 0 {
		goto x
	}
	goto w
ag:
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eZ
	Fn2649(m, b+1264, b+744, 70904, 1369520)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e3
	Fn239(m, b+1248, l1, b+728, b+712)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e7
	Fn246(m, b+1056, b+696, b+680)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = 0
	c0 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = uint8(c0)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	c1 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a4 == c1 {
		goto A
	}
	if uint32(l1) < uint32(a4) {
		goto aj
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = int32(uint32(l1) >> 5)
	a6 = c2 + a5&134217472 + a5&224
	e8 = *(*int64)(unsafe.Add(a, uint32(a6)))
	e9 = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	if e8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(e9^-1) == 0 {
		goto A
	}
aj:
	c3 = *(*int32)(unsafe.Add(a, _consts[4]))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(l1)>>9)))) = uint8(c4)
A:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ff
	Fn2649(m, b+1024, b+488, 32952, 1369592)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fh
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fk
	Fn1035(m, b+1008, b+456)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a7 = b + 1008
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(H)&9223372036854775807 {
		af = 0
		goto ak
	}
	bv = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(H, base.F64_mul(base.F64_trunc(base.F64_mul(H, float64(2.3283064365386963e-10))), bv)), H)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto al
	}
	bw = ap
am:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bw))
ak:
	j = af
	a8 = af
	goto ab
al:
	bw = base.F64_add(ap, bv)
	goto am
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bZ
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f2
	Fn2649(m, b+1168, b+216, 70904, 1369664)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l5))) = f4
	b0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b0
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b1
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f6
	P = b + 200
	D = b + 184
	ds = m.G0
	t = ds - 32
	m.G0 = t
	b2 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if b2 != 1 {
		goto an
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(P)))
	d7 = *(*float64)(unsafe.Add(a, uint32(D)))
	Q = base.B2i32(f7 == 1) & base.F64_eq(d6, d7)
f:
	m.G0 = t + 32
	if Q == 0 {
		goto ao
	}
	if Q != 0 {
		goto ap
	}
	bH = float64(1)
aq:
	Z = bH
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = Z
	bI = float64(0)
	if base.F64_gt(Z, bI)|base.F64_lt(Z, bI) != 1 {
		F = k
		G = d
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dx != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	Fn2538(m, 42, 67144)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto u
C:
	bG = float64(0)
	if base.F64_gt(av, bG)|base.F64_lt(av, bG) != 1 {
		F = k
		G = d
		goto b
	}
	goto B
g:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	bX = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	fV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fW
	O = b + 248
	C = b + 232
	dp = m.G0
	s = dp - 32
	m.G0 = s
	bY = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if bY != aC {
		goto at
	}
	fX = *(*int64)(unsafe.Add(a, uint32(C)+8))
	d1 = *(*float64)(unsafe.Add(a, uint32(O)))
	d2 = *(*float64)(unsafe.Add(a, uint32(C)))
	W = base.B2i32(fX == 1) & base.F64_eq(d1, d2)
h:
	m.G0 = s + 32
	av = base.F64_convert_i32_s(W)
	goto C
D:
	bF = float64(0)
	if base.F64_gt(Y, bF)|base.F64_lt(Y, bF) == 1 {
		av = Y
		goto C
	}
	goto g
E:
	au = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	S = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = au
	if uint64(S+-1) <= 1 {
		Y = au
		goto D
	}
	if S == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fT
	dn = Fn2524(m, b+312)
	a = m.M
	if dn == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fU
	do = Fn2524(m, b+296)
	a = m.M
	if do != 0 {
		goto B
	}
	F = k
	G = d
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fR
	Fn251(m, b+816, l1, b+8)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto v
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = e
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	ar = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = base.I64_extend_i32_u(ah) & 255
	if 1 < uint32((ah+-1)&255) {
		goto au
	}
	by = float64(0)
	if base.F64_gt(ar, by)|base.F64_lt(ar, by) != 1 {
		goto i
	}
	aj = h
G:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	F = aj
	G = d
	goto b
d:
	fn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if fn != 1 {
		goto F
	}
	dN = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ne(dN, float64(1)) != 0 {
		goto F
	}
	goto y
ad:
	if ag&255 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fm
	db = Fn2524(m, b+440)
	a = m.M
	if db != 0 {
		goto y
	}
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l2))) = bQ
	de = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint8(de)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = bQ
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ay
	bR = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	fs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ft
	K = b + 392
	z = b + 376
	df = m.G0
	p = df - 32
	m.G0 = p
	bS = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if bS != ay {
		goto aw
	}
	fu = *(*int64)(unsafe.Add(a, uint32(z)+8))
	dP = *(*float64)(unsafe.Add(a, uint32(K)))
	dQ = *(*float64)(unsafe.Add(a, uint32(z)))
	T = base.B2i32(fu == 1) & base.F64_eq(dP, dQ)
j:
	m.G0 = p + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	at = base.F64_convert_i32_s(T)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = at
	bC = float64(0)
	if base.F64_gt(at, bC)|base.F64_lt(at, bC) != 0 {
		goto ax
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	bT = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	fz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fA
	L = b + 360
	A = b + 344
	dh = m.G0
	q = dh - 32
	m.G0 = q
	bU = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if bU != az {
		goto ay
	}
	fB = *(*int64)(unsafe.Add(a, uint32(A)+8))
	dT = *(*float64)(unsafe.Add(a, uint32(L)))
	dU = *(*float64)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(fB == 1) & base.F64_eq(dT, dU)
k:
	m.G0 = q + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_s(U)
ax:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aA
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fG
	if 1 < uint64(aA+-1) {
		goto az
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto l
	}
	goto E
i:
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bP
	bz = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bz
	if bP == 1 {
		y = bz
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fr
	Fn1035(m, b+992, b+408)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+992))
	y = dO
aA:
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	k = h
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
aC:
	if a9&536870912 == 0 {
		goto av
	}
	aj = k
	goto G
au:
	if ah&255 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fp
	dc = Fn2524(m, b+424)
	a = m.M
	if dc != 0 {
		aj = h
		goto G
	}
	goto i
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		ai = 0
		goto aD
	}
	bA = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), bA)), y)
	if base.F64_lt(as, float64(0)) != 0 {
		goto aE
	}
	bB = as
aF:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bB))
aD:
	k = ai
	a9 = ai
	goto aC
aE:
	bB = base.F64_add(as, bA)
	goto aF
aw:
	ba = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bb = base.I32_wrap_i64(bS)
	if bb&-129 != 67 {
		goto aG
	}
	if ba&-129 == 67 {
		fv = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = fv
		fw = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(p))) = fx
		fy = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fy
		dg = Fn2631(m, p+16, p)
		a = m.M
		T = dg
		goto j
	}
aG:
	if bb != ba {
		T = 0
		goto j
	}
	dR = *(*float64)(unsafe.Add(a, uint32(K)))
	dS = *(*float64)(unsafe.Add(a, uint32(z)))
	T = base.B2i32(base.I32_trunc_sat_f64_u(dR) == base.I32_trunc_sat_f64_u(dS))
	goto j
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bd = base.I32_wrap_i64(bU)
	if bd&-129 != 67 {
		goto aH
	}
	if bc&-129 == 67 {
		fC = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(q))) = fE
		fF = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = fF
		di = Fn2631(m, q+16, q)
		a = m.M
		U = di
		goto k
	}
aH:
	if bd != bc {
		U = 0
		goto k
	}
	dV = *(*float64)(unsafe.Add(a, uint32(L)))
	dW = *(*float64)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(base.I32_trunc_sat_f64_u(dV) == base.I32_trunc_sat_f64_u(dW))
	goto k
l:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	bV = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	fJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fK
	N = b + 280
	B = b + 264
	dk = m.G0
	r = dk - 32
	m.G0 = r
	bW = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if bW != aB {
		goto aI
	}
	fL = *(*int64)(unsafe.Add(a, uint32(B)+8))
	dX = *(*float64)(unsafe.Add(a, uint32(N)))
	dY = *(*float64)(unsafe.Add(a, uint32(B)))
	V = base.B2i32(fL == 1) & base.F64_eq(dX, dY)
m:
	m.G0 = r + 32
	Y = base.F64_convert_i32_s(V)
	goto D
az:
	if aA == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fI
	dj = Fn2524(m, b+328)
	a = m.M
	if dj != 0 {
		goto E
	}
	goto l
aI:
	be = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bf = base.I32_wrap_i64(bW)
	if bf&-129 != 67 {
		goto aJ
	}
	if be&-129 == 67 {
		fM = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = fN
		fO = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(r))) = fO
		fP = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = fP
		dl = Fn2631(m, r+16, r)
		a = m.M
		V = dl
		goto m
	}
aJ:
	if bf != be {
		V = 0
		goto m
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(N)))
	d0 = *(*float64)(unsafe.Add(a, uint32(B)))
	V = base.B2i32(base.I32_trunc_sat_f64_u(dZ) == base.I32_trunc_sat_f64_u(d0))
	goto m
at:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bh = base.I32_wrap_i64(bY)
	if bh&-129 != 67 {
		goto aK
	}
	if bg&-129 == 67 {
		fY = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = fY
		fZ = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = fZ
		f0 = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(s))) = f0
		f1 = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = f1
		dq = Fn2631(m, s+16, s)
		a = m.M
		W = dq
		goto h
	}
aK:
	if bh != bg {
		W = 0
		goto h
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(O)))
	d4 = *(*float64)(unsafe.Add(a, uint32(C)))
	W = base.B2i32(base.I32_trunc_sat_f64_u(d3) == base.I32_trunc_sat_f64_u(d4))
	goto h
an:
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bj = base.I32_wrap_i64(b2)
	if bj&-129 != 67 {
		goto aL
	}
	if bi&-129 == 67 {
		f8 = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = f8
		f9 = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = f9
		ga = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(t))) = ga
		gb = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = gb
		dt = Fn2631(m, t+16, t)
		a = m.M
		Q = dt
		goto f
	}
aL:
	if bj != bi {
		Q = 0
		goto f
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(P)))
	d9 = *(*float64)(unsafe.Add(a, uint32(D)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(d8) == base.I32_trunc_sat_f64_u(d9))
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gd
	Fn2649(m, b+1152, b+168, 87584, 1369736)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	b3 = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gf
	R = b + 152
	E = b + 136
	dv = m.G0
	u = dv - 32
	m.G0 = u
	b4 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if b4 != aD {
		goto aM
	}
	gg = *(*int64)(unsafe.Add(a, uint32(E)+8))
	ea = *(*float64)(unsafe.Add(a, uint32(R)))
	eb = *(*float64)(unsafe.Add(a, uint32(E)))
	X = base.B2i32(gg == 1) & base.F64_eq(ea, eb)
n:
	m.G0 = u + 32
	Z = base.F64_convert_i32_s(X)
	goto ar
ap:
	bH = float64(0)
	goto aq
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bl = base.I32_wrap_i64(b4)
	if bl&-129 != 67 {
		goto aN
	}
	if bk&-129 == 67 {
		gh = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = gh
		gi = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = gi
		gj = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(u))) = gj
		gk = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = gk
		dw = Fn2631(m, u+16, u)
		a = m.M
		X = dw
		goto n
	}
aN:
	if bl != bk {
		X = 0
		goto n
	}
	ec = *(*float64)(unsafe.Add(a, uint32(R)))
	ed = *(*float64)(unsafe.Add(a, uint32(E)))
	X = base.B2i32(base.I32_trunc_sat_f64_u(ec) == base.I32_trunc_sat_f64_u(ed))
	goto n
as:
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b5
	b6 = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	Fn1173(m, b+1120, b+120, b+104, -1554927784)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if gn != 1 {
		goto aO
	}
	bm = b + 1120
aP:
	I = *(*float64)(unsafe.Add(a, uint32(bm)))
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	al = d
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
aR:
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(bn | 16384)
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	Fn1565(m, b+1136, b+72, 32952, b+56, 1369808, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gv
	F = k
	G = al
	goto b
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gq
	Fn1035(m, b+848, b+88)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bm = b + 848
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+3444)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3440)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3448)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3452)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3456)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3460)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3464)) = e
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		ak = 0
		goto aS
	}
	bJ = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), bJ)), I)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto aT
	}
	bK = aw
aU:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bK))
aS:
	al = ak
	bn = ak
	goto aR
aT:
	bK = base.F64_add(aw, bJ)
	goto aU
S:
	bo = int32(gA)
	m.G0 = b
	bp = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = b + 812
	br = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if br == 0 {
		goto H
	}
	if bq == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	if dE == bq {
		goto aV
	}
	an = 0
aW:
	if an != 0 {
		ee = *(*float64)(unsafe.Add(a, uint32(b)+3464))
		dF = *(*int32)(unsafe.Add(a, uint32(b)+3460))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+3456))
		dH = *(*int32)(unsafe.Add(a, uint32(b)+3452))
		dI = *(*int32)(unsafe.Add(a, uint32(b)+3448))
		dJ = *(*int32)(unsafe.Add(a, uint32(b)+3444))
		dK = *(*int32)(unsafe.Add(a, uint32(b)+3440))
		aE = an
		h = dJ
		d = dK
		i = dI
		aa = dH
		ab = dG
		ac = dF
		ao = ee
		aF = bp
		goto I
	}
	Fn21(m, am, bp)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	an = br
	goto aW
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bN, b, bO, bP, d, g, bQ, bR, bS, V, bT, W, X, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, Y, x, b9, ca int32
	var cb, cc, cd, Z, h, aa, E, ce, cf, cg, ab, ch, ci, cj, ck, F int32
	var v, cl, ac, i, ad, G, cm, cn, co, ae, cp, cq, cr, cs, ct, H int32
	var af, j, ag, I, cu, cv, cw, ah, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, ai, aj, J int32
	var y, cS, cT, cU, w, z, ak, cV, al, cW, K, am, an, cX, cY, ao int32
	var cZ, c0, c1, ap, aq, L, A, c2, c3, c4, c5, p, c6, ar, B, as int32
	var at, c7, au, c8, N, av, aw, c9, da, ax, db int32
	var c, O, ay, q, az, aA, aB, r, aC, aD, aE, dc, dd, aF, aG, aH int64
	var de, df, aI, dg, dh, aJ, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, aK, P, du, dv, aL, aM, s, aN, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aO, dQ int64
	var dR, aP, aQ, dS, dT, dU, dV, dW, dX, aR, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, Q, d8, d9, ea, eb, k, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, aS, aT, eu, aU int64
	var ev, ew, ex, ey, ez, aV, eA, l, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, aW, aX, eR, aY, eS, eT, eU, aZ int64
	var eV, eW, n, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, a0, a1, fd, a2, fe, ff, fg, a3, fh, fi, fj, fk, a4 int64
	var a5, a6, a7, a8, a9, fl, fm, fn, fo, fp, fq, ba, bb, bc, bd, R int64
	var S, fr, fs, ft, fu, T, fv, fw, fx, be, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, bf, fI, fJ, bg, bh, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, bi, bj, bk, bl, bm, C, bn, bo, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	var bp, bq, br, bs, bt, D, bu, bv, gf, gg, gh, gi, gj, gk, gl, gm int64
	var gn int64
	var bw, gp, bx, by, bz, bA, bB, bC, bD, gq, o, gr, gs, U, gt, t float64
	var gu, bE, bF, u, gv, bG, bH, bI, bJ, gw, gx, bK, bL, gy, e, f float64
	var gz, bM float64
	_, _ = b9, cl
	bN = m.G0
	b = bN - 4096
	m.G0 = b
	if 33030144 <= uint32(b+2032) {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bO-(b+2032)) < 131073 {
		goto x
	}
	Fn937(m, b+2032)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
x:
	c = 0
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = d + l1
	bw = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
	if O != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(bw) != 0 {
		goto y
	}
	ay = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ay
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = q
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = q
	aA = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = q
	Fn1020(m, l0, b+1360, b+1344, b+1328)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aB
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = r
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = r
	aD = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = r
	Fn1020(m, b+2000, b+1312, b+1296, b+1280)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = gp
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto d
	}
	bS = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if V == bS {
		goto d
	}
	if uint32(l1) < uint32(V) {
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	W = int32(uint32(l1) >> 5)
	X = bT + W&134217472 + W&224
	dc = *(*int64)(unsafe.Add(a, uint32(X)))
	dd = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if dc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dd^-1) == 0 {
		goto d
	}
P:
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(l1)>>9)))) = uint8(bV)
d:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aF
	Fn1541(m, b+1712, b+1264)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(aH+-1) {
		goto Q
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto z
	}
A:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dL
	Fn1431(m, b+4080, b+1136, b+1120, b+1104)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
c:
	dM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dP
	Fn1720(m, b+1632, b+1088, b+1072)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(aO+-1) {
		goto R
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto e
	}
f:
	m.G0 = b + 4096
	return
a:
	return
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = O
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ds
	Fn1714(m, b+4080, b+1504, b+1488)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	aK = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aK
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = P
	if 1 < uint64(P+-1) {
		goto S
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l0)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto g
	}
	goto c
z:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aI
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dh
	aJ = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aI
	Fn1173(m, b+1984, b+1232, b+1216, 1512546099)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dp
	Fn1723(m, b+4080, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
Q:
	if aH == 0 {
		goto A
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = df
	bW = Fn2524(m, b+1248)
	a = m.M
	if bW == 0 {
		goto A
	}
	goto z
g:
	aL = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aL
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aM
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = s
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = s
	Fn1020(m, b+4080, b+1456, b+1440, b+1424)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dD
	Fn1721(m, b+4080, b+1408, b+1392, b+1376)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dF
	goto c
S:
	if P == 0 {
		goto g
	}
	du = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dv
	b0 = Fn2524(m, b+1472)
	a = m.M
	if b0 != 0 {
		goto c
	}
	goto g
e:
	bD = base.F64_convert_i32_u(l1)
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aQ
	dS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aP
	Fn1721(m, b+4080, b+1040, b+1024, b+1008)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dX
	Fn2649(m, b+4080, b+992, 97600, 1203992)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = gq
	aR = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aR
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d2
	Fn1716(m, b+4080, b+976, b+960, b+944)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(l4))) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 0
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	b9 = base.B2i32(x != 72)
	o = float64(0)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	if x != 72 {
		goto U
	}
	gr = *(*float64)(unsafe.Add(a, uint32(l4)))
	ca = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gr))))
	Q = 1
	U = base.F64_convert_i32_u(ca)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = Q
	if Q != 1 {
		goto W
	}
	if base.F64_lt(o, U) == 0 {
		goto f
	}
X:
	if x != 72 {
		goto Y
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto B
	}
	h = base.I32_trunc_sat_f64_u(o)
Z:
	if 2147483646 < uint32(h) {
		goto C
	}
	if base.F64_ne(o, base.F64_convert_i32_u(h)) != 0 {
		goto C
	}
	gt = *(*float64)(unsafe.Add(a, uint32(l4)))
	aa = base.I32_trunc_sat_f64_u(gt)
	E = d + aa
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(ce) <= uint32(h) {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(cf) <= uint32(h) {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+cg+h<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = k
i:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aT
	eu = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eu
	if base.I32_wrap_i64(aT) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(aa)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aU
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ev
	Fn1617(m, b+4080, b+784, h)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ex
ab:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ez
j:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eA
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+784)))
	t = *(*float64)(unsafe.Add(a, uint32(g)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = base.I64_extend_i32_u(F) & 255
	v = base.I32_wrap_i64(aV)
	cl = base.B2i32(v != 72)
	if v != 72 {
		goto ac
	}
	if F&255 != 1 {
		goto k
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto D
	}
	i = base.I32_trunc_sat_f64_u(t)
ad:
	if 2147483646 < uint32(i) {
		goto E
	}
	if base.F64_ne(t, base.F64_convert_i32_u(i)) != 0 {
		goto E
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ad = base.I32_trunc_sat_f64_u(gu)
	G = d + ad
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(cm) <= uint32(i) {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cn) <= uint32(i) {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+co+i<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = l
m:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aX
	eR = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eR
	if base.I32_wrap_i64(aX) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(ad)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eS
	Fn1617(m, b+1936, b+672, i)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
af:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eU
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(aZ+-1) {
		goto ag
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto o
	}
b:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gn
	gz = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bM = base.F64_add(gz, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = bM
	o = bM
	goto T
R:
	if aO == 0 {
		goto e
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dR
	b5 = Fn2524(m, b+1056)
	a = m.M
	if b5 != 0 {
		goto f
	}
	goto e
U:
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d6
	Fn1724(m, b+4080, b+928)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	Q = d7
	U = gs
	goto V
W:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eb
	cc = Fn2643(m, b+912, b+896)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != -1 {
		goto f
	}
	goto X
h:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = aS
	goto i
Y:
	if x&-129 != 67 {
		goto ah
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = el
	Fn1120(m, b+4080, b+848, b+832)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = en
	goto j
B:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ai
	}
	Z = 0
aj:
	h = Z
	goto Z
ai:
	Z = -1
	goto aj
C:
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ef
	Fn1717(m, b+4080, b+816, b+800)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eh
	goto j
aa:
	if k&4398046511104 != 0 {
		ab = b + 4080
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
ah:
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = er
	Fn1717(m, b+4080, b+880, b+864)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = et
	goto j
l:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = aW
	goto m
k:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eO
	Fn1717(m, b+4080, b+736, b+720)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eQ
	goto n
ac:
	if v&-129 != 67 {
		goto k
	}
	if F&255 != 1 {
		goto k
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eI
	Fn1120(m, b+4080, b+768, b+752)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eK
	goto n
D:
	if base.F64_gt(t, float64(0)) != 0 {
		goto ak
	}
	ac = 0
al:
	i = ac
	goto ad
ak:
	ac = -1
	goto al
E:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE
	Fn1717(m, b+1952, b+704, b+688)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto n
ae:
	if l&4398046511104 != 0 {
		ae = b + 4080
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = bD
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+688)))
	u = *(*float64)(unsafe.Add(a, uint32(g)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = base.I64_extend_i32_u(H) & 255
	if v != 72 {
		goto am
	}
	if H&255 != 1 {
		goto p
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto F
	}
	j = base.I32_trunc_sat_f64_u(u)
an:
	if 2147483646 < uint32(j) {
		goto G
	}
	if base.F64_ne(u, base.F64_convert_i32_u(j)) != 0 {
		goto G
	}
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ag = base.I32_trunc_sat_f64_u(gv)
	I = d + ag
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cu) <= uint32(j) {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cv) <= uint32(j) {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cw+j<<3)))
	if n == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(n) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = n
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a1
	fd = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fd
	if base.I32_wrap_i64(a1) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(ag)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fe
	Fn1617(m, b+1888, b+544, j)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
ap:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fg
s:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(a3+-1) {
		goto aq
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto t
	}
	goto b
ag:
	if aZ == 0 {
		goto o
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eW
	ct = Fn2524(m, b+656)
	a = m.M
	if ct != 0 {
		goto b
	}
	goto o
q:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = a0
	goto r
p:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fa
	Fn1717(m, b+4080, b+608, b+592)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fc
	goto s
am:
	if v&-129 != 67 {
		goto p
	}
	if H&255 != 1 {
		goto p
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e4
	Fn1120(m, b+4080, b+640, b+624)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e6
	goto s
F:
	if base.F64_gt(u, float64(0)) != 0 {
		goto ar
	}
	af = 0
as:
	j = af
	goto an
ar:
	af = -1
	goto as
G:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e0
	Fn1717(m, b+1904, b+576, b+560)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto s
ao:
	if n&4398046511104 != 0 {
		ah = b + 4080
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto r
t:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fk
	cC = Fn2630(m, b+512, 87928, 4)
	a = m.M
	if cC == 0 {
		goto at
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	Fn2649(m, b+1920, b+496, 95728, 1204064)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a6 = 4680780978384273408
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fm
	Fn1716(m, b+1552, b+480, b+464, b+448)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fo
	cF = Fn2630(m, b+432, 88000, 10)
	a = m.M
	if cF != 0 {
		goto b
	}
at:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fq
	Fn2649(m, b+4080, b+416, 97624, 1204136)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	cH = Fn2630(m, b+400, 97640, 26)
	a = m.M
	if cH != 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	Fn2649(m, b+4080, b+384, 95728, 1204208)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = R
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fu
	Fn1716(m, b+4080, b+368, b+352, b+336)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = T
	fv = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fv
	if 1 < uint64(T+-1) {
		goto au
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto u
	}
H:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = be
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fz != 1 {
		goto I
	}
	if be != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	gw = *(*float64)(unsafe.Add(a, uint32(l2)))
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_add(gw, gx)
av:
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fH
	Fn1714(m, b+1856, b+272, b+256)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(bf+-1) {
		goto aw
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto J
	}
K:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[20]))))
	L = ap * 12
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	if uint32(c2) <= uint32(A) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21]))) = A + aq
	c3 = *(*int32)(unsafe.Add(a, _consts[23]))
	c4 = 72
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(A)>>4)))) = uint8(c4)
	p = A
ay:
	c6 = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ar + p
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c6
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	as = p + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, ar+as, int32(0), int32(32))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ge
	at = b + 48
	f = *(*float64)(unsafe.Add(a, uint32(at)))
	bp = *(*int64)(unsafe.Add(a, uint32(at)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto v
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto az
	}
	br = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(br) {
		goto aA
	}
	bs = br
aB:
	D = bs
L:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = da + p
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	if D == 0 {
		goto aC
	}
	bu = D
aD:
	*(*int64)(unsafe.Add(a, uint32(ax+c9)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(d+p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(p)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bv
	gf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b))) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn1721(m, b+4080, b+32, b+16, b)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gl
	goto b
aq:
	if a3 == 0 {
		goto t
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fi
	cB = Fn2524(m, b+528)
	a = m.M
	if cB != 0 {
		goto b
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	goto H
au:
	if T == 0 {
		goto u
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fx
	cK = Fn2524(m, b+320)
	a = m.M
	if cK != 0 {
		goto H
	}
	goto u
I:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fD
	Fn1535(m, b+1872, b+304, b+288)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto av
J:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if cO != 72 {
		goto aE
	}
	gy = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	cP = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gy))+12))
	if cP == 0 {
		goto aF
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	Fn2649(m, b+1840, b+160, 67336, 1204280)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fP
	Fn1716(m, b+4080, b+144, b+128, b+112)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fR
aG:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f0
aH:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gc
	goto b
aw:
	if bf == 0 {
		goto K
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fJ
	cN = Fn2524(m, b+240)
	a = m.M
	if cN == 0 {
		goto K
	}
	goto J
aE:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f2
	Fn2649(m, b+1824, b+224, 67336, 1472912)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f8
	Fn1716(m, b+4080, b+208, b+192, b+176)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ga
	goto aH
aF:
	ai = 72
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[20]))))
	J = Y * 12
	y = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	cS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	if uint32(cS) <= uint32(y) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21]))) = y + aj
	cT = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(y)>>4)))) = uint8(ai)
	w = y
aJ:
	z = d + w
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fT
	ak = b + 96
	e = *(*float64)(unsafe.Add(a, uint32(ak)))
	bi = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto w
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto aK
	}
	bk = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bk) {
		goto aL
	}
	bl = bk
aM:
	C = bl
M:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = cY + w
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	if C == 0 {
		goto aN
	}
	bn = C
aO:
	*(*int64)(unsafe.Add(a, uint32(ao+cX)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(w)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	Fn1170(m, b+4080, b+80, b+64)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fY
	goto aG
aI:
	cU = Fn2540(m, aj, ai)
	a = m.M
	w = cU
	goto aJ
w:
	C = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto M
aK:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto w
	}
aP:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aQ:
	C = base.I64_extend_i32_u(an) | -2212217395085312
	goto M
aL:
	bl = 9221120237041090560
	goto aM
N:
	cV = 0
	al = Fn2518(m, cV, 4)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, _consts[1]))
	K = al + cW
	bm = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(e, float64(0))
	if uint64(bm) < 4294967296 {
		goto aR
	}
	am = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = am
	an = al
	goto aQ
aR:
	am = 1
	goto aS
aN:
	bn = -2243003720663040
	goto aO
ax:
	c5 = Fn2540(m, aq, 72)
	a = m.M
	p = c5
	goto ay
v:
	D = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto L
az:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto v
	}
aT:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aU:
	D = base.I64_extend_i32_u(aw) | -2212217395085312
	goto L
aA:
	bs = 9221120237041090560
	goto aB
O:
	c7 = 0
	au = Fn2518(m, c7, 4)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	N = au + c8
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(f, float64(0))
	if uint64(bt) < 4294967296 {
		goto aV
	}
	av = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = av
	aw = au
	goto aU
aV:
	av = 1
	goto aW
aC:
	bu = -2243003720663040
	goto aD
}
func Fn558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dn, b, do, dp, dq, Q, ao, ap, R, B, dr, ds, dt, du, c, dv int32
	var C, aq, ar, dw, as, dx, at, S, dy, dz, au, dA, d, dB, av, dC int32
	var aw, ax, dD, dE, dF, k, ay, dG, az, dH, dI, aA, dJ, aB, aC, dK int32
	var dL, dM, aD, dN, aE, dO, dP, aF, dQ, aG, aH, dR, dS, dT, aI, dU int32
	var aJ, dV, dW, aK, dX, aL, aM, dY, dZ, d0, d1, T, t, d2, d3, e int32
	var aN, U, d4, d5, d6, aO, d7, d8, d9, aP, u, ea, eb, f, aQ, V int32
	var ec, ed, ee, aR, ef, eg, eh, aS, ei, aT, aU, ej, ek, el, aV, em int32
	var aW, en, eo, ep, eq, er, es, et, aX, eu, aY, aZ, ev, ew, ex, ey int32
	var ez, a0, eA, a1, a2, eB, eC, eD, a3, eE, a4, eF, eG, a5, a6, W int32
	var D, eH, eI, eJ, eK, y, eL, a7, E, a8, a9, eM, ba, eN, bb, bc int32
	var eO, eP, bd, be, X, F, eQ, eR, eS, eT, z, eU, bf, G, bg, bh int32
	var eV, bi, eW, bj, bk, eX, eY, eZ, e0, e1, bl, e2, bm, bn, e3, e4 int32
	var e5, H, e6, bo, v, e7, e8, g, bp, Y, e9, fa, fb, bq, fc, fd int32
	var fe, ff, br, fg, bs, bt, fh, fi, fj, bu, w, fk, fl, h, bv, Z int32
	var fm, fn, fo, bw, fp, fq, fr, fs, bx, ft, by, bz, fu, fv, fw, fx int32
	var aa, fy, bA, fz, bB, bC, fA, fB, ab, fC, x, fD, fE, i, bD, ac int32
	var fF, fG, fH, bE, fI, fJ, bF, fK, bG, fL, fM, A, ad, fN, j, bH int32
	var fO, bI, ae, fP, fQ, fR, fS, fT, fU, fV, bJ, fW, bK, bL, af, I int32
	var fX, fY, fZ, f0, J, f1, f2, K, bM, bN, bO, f3, f4, f5, f6, f7 int32
	var bP, f8, bQ, bR, f9, ga, gb, gc, gd, bS, ge, bT, gf, bU, gg, bV int32
	var gh, gi, bW, gj, bX, bY, gk, gl, gm, gn, gp, gq, gr, gs, bZ, b0 int32
	var gt, b1, gu, gv, gw, b2, gx, b3, gy, gz, gA, b4, gB, b5, gC, gD int32
	var gE, b6, gF, b7, gG, gH, gI, b8, gJ, b9, gK, gL, gM, ca, gN, cb int32
	var gO, gP, gQ, cc, gR, cd, gS, gT, gU, gV, ce, gW, cf, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var l, cg, ag, hd, he, hf, hg, hh, hi, hj, hk, ch, hl, L, hm, hn int64
	var ho, hp, hq, hr, ci, n, cj, ck, hs, ht, hu, hv, hw, hx, hy, hz int64
	var hA, hB, hC, cl, o, cm, cn, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var co, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, cp, hW, cq, cr, hX int64
	var hY, cs, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int64
	var id, ie, N, ig, ih, ct, ii, ij, ik, cu, p, cv, cw, il, im, in int64
	var io, ip, cx, iq, ir, O, cy, is, it, iu, iv, cz, iw, ix, iy, cA int64
	var q, cB, cC, iz, iA, iB, iC, iD, cD, iE, iF, P, cE, iG, iH, iI int64
	var iJ, cF, iK, iL, iM, cG, cH, cI, iN, iO, cJ, iP, iQ, cK, r, cL int64
	var cM, iR, iS, iT, iU, iV, iW, iX, cN, iY, iZ, i0, cO, cP, cQ, s int64
	var cR, cS, cT, cU, i1, i2, i3, i4, i5, i6, cV, cW, i7, i8, cX, cY int64
	var i9, ja, jb, jc, cZ, jd, je, jf, jg, c0, jh, ji, jj, jk, jl, jm int64
	var jn, jo, jp, jq, c1, c2, jr, js, jt, ju, c3, c4, jv, jw, jx, jy int64
	var c5, c6, jz, jA, jB, jC, c7, c8, jD, jE, jF, jG, c9, da, jH, jI int64
	var jJ, jK, db, dc, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int64
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int64
	var kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, dd, kH int64
	var kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, de int64
	var kS, kT, kU, ah, kV, kW, df, ai, kX, aj, kY, kZ, k0, k1, dg, ak float64
	var k2, k3, k4, dh, al, k5, k6, k7, k8, di, am, dj, k9, la, dk, dl float64
	var lb, lc, an, dm, ld float64
	dn = m.G0
	b = dn - 3552
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(do-(b+1504)) < 131073 {
		goto p
	}
	Fn937(m, b+1504)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
p:
	l = 0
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
	dq = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[20]))))
	R = ao * 12
	B = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	if uint32(dr) <= uint32(B) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21]))) = B + ap
	ds = *(*int32)(unsafe.Add(a, _consts[23]))
	dt = 37
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(B)>>4)))) = uint8(dt)
	c = B
I:
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dv+c))) = dq
	C = c + 32
	aq = 0
J:
	ar = 0
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	as = dw + C
	*(*uint8)(unsafe.Add(a, uint32(as+-16))) = uint8(ar)
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(as+-24))) = cg
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	at = dx + C
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(at+-8))) = cg
	S = aq + 2
	if 24 != S {
		C = C + 32
		aq = S
		goto J
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	au = dz + c + S<<4
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(au)+16)) = uint8(dy)
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dA+c)+4)) = 25
	d = Q + c
	kS = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = kS
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto h
	}
	dB = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	if av == dB {
		goto h
	}
	if uint32(c) < uint32(av) {
		goto K
	}
	dC = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = int32(uint32(c) >> 5)
	ax = dC + aw&134217472 + aw&224
	hd = *(*int64)(unsafe.Add(a, uint32(ax)))
	he = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	if hd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(he^-1) == 0 {
		goto h
	}
K:
	dD = *(*int32)(unsafe.Add(a, _consts[4]))
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(c)>>9)))) = uint8(dE)
h:
	dF = 0
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	ay = Fn2518(m, dF, 6)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	az = ay + dG
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(az))) = k + 15
	dH = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(dH)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(ay)
	dI = 0
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	if aA == dI {
		goto q
	}
	if uint32(c) < uint32(aA) {
		goto L
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = int32(uint32(c) >> 5)
	aC = dJ + aB&134217472 + aB&224
	hf = *(*int64)(unsafe.Add(a, uint32(aC)))
	hg = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if hf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hg^-1) == 0 {
		goto q
	}
L:
	dK = *(*int32)(unsafe.Add(a, _consts[4]))
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(dK+int32(uint32(c)>>9)))) = uint8(dL)
q:
	dM = 0
	aD = Fn2518(m, dM, 6)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = aD + dN
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aE))) = k + 16
	dO = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(dO)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = base.F64_convert_i32_u(aD)
	dP = 0
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	if aF == dP {
		goto r
	}
	if uint32(c) < uint32(aF) {
		goto M
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = int32(uint32(c) >> 5)
	aH = dQ + aG&134217472 + aG&224
	hh = *(*int64)(unsafe.Add(a, uint32(aH)))
	hi = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	if hh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hi^-1) == 0 {
		goto r
	}
M:
	dR = *(*int32)(unsafe.Add(a, _consts[4]))
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(c)>>9)))) = uint8(dS)
r:
	dT = 0
	aI = Fn2518(m, dT, 6)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = aI + dU
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k + 17
	dV = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(dV)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = base.F64_convert_i32_u(aI)
	dW = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if aK == dW {
		goto s
	}
	if uint32(c) < uint32(aK) {
		goto N
	}
	dX = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = int32(uint32(c) >> 5)
	aM = dX + aL&134217472 + aL&224
	hj = *(*int64)(unsafe.Add(a, uint32(aM)))
	hk = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if hj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hk^-1) == 0 {
		goto s
	}
N:
	dY = *(*int32)(unsafe.Add(a, _consts[4]))
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(c)>>9)))) = uint8(dZ)
s:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ch
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hl
	if base.I32_wrap_i64(ch) == 0 {
		goto O
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = L
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = L
	Fn1565(m, b+1472, b+1160, 67128, b+1144, 1074752, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ho
	hp = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hp
	Fn2649(m, b+1488, b+1128, 67184, 1074824)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if T != 33 {
		goto P
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hr
	t = b + 1376
	d2 = 0
	d3 = m.G0
	e = d3 - 48
	m.G0 = e
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	kT = *(*float64)(unsafe.Add(a, uint32(b+1112)))
	U = aN + base.I32_trunc_sat_f64_u(kT)
	d4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if d4 == d2 {
		goto Q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if d5 != 0 {
		goto R
	}
Q:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ci
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ci
b:
	ck = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ck
	hs = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hs
	aO = base.I32_wrap_i64(ck)
	if aO == 33 {
		goto S
	}
	if aO != 6 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665131079630323712
t:
	m.G0 = e + 48
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hw
	d7 = Fn2630(m, b+1096, 7664, 6)
	a = m.M
	ah = base.F64_convert_i32_s(d7)
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = ah
	if base.F64_eq(ah, float64(0)) != 0 {
		goto u
	}
	hx = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hx
	hy = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hy
	Fn2649(m, b+1456, b+1080, 67184, 1074896)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hA
	Fn2649(m, b+1440, b+1064, 67200, 1074968)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if aP != 33 {
		goto V
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hC
	u = b + 1360
	ea = 0
	eb = m.G0
	f = eb - 48
	m.G0 = f
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	kV = *(*float64)(unsafe.Add(a, uint32(b+1048)))
	V = aQ + base.I32_trunc_sat_f64_u(kV)
	ec = *(*int32)(unsafe.Add(a, uint32(V)))
	if ec == ea {
		goto W
	}
	ed = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ed != 0 {
		goto X
	}
W:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cl
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cl
c:
	cn = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cn
	hD = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hD
	aR = base.I32_wrap_i64(cn)
	if aR == 33 {
		goto Y
	}
	if aR != 6 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665131079630323712
v:
	m.G0 = f + 48
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hH
	ef = Fn2630(m, b+1032, 7648, 8)
	a = m.M
	ai = base.F64_convert_i32_s(ef)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ai
	if base.F64_eq(ai, float64(0)) != 0 {
		goto u
	}
	hI = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hI
	hJ = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hJ
	Fn2649(m, b+1344, b+936, 67184, 1075040)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hL
	kX = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = kX
	co = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(co)
	if uint32(base.I32_wrap_i64(co)) < 3 {
		goto i
	}
	eh = 0
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	if aS == eh {
		goto i
	}
	if uint32(c) < uint32(aS) {
		goto ab
	}
	ei = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = int32(uint32(c) >> 5)
	aU = ei + aT&134217472 + aT&224
	hM = *(*int64)(unsafe.Add(a, uint32(aU)))
	hN = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	if hM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hN^-1) == 0 {
		goto i
	}
ab:
	ej = *(*int32)(unsafe.Add(a, _consts[4]))
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(c)>>9)))) = uint8(ek)
i:
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hP
	el = 0
	aV = Fn2518(m, el, 6)
	a = m.M
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = aV + em
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aW))) = k + 12
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aV)
	en = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if en == 0 {
		goto ac
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hT
	Fn1565(m, b+1424, b+920, 67128, b+904, 1075184, 1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
ad:
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[20]))))
	W = a5 * 12
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	eH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	if uint32(eH) <= uint32(D) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21]))) = D + a6
	eI = *(*int32)(unsafe.Add(a, _consts[23]))
	eJ = 72
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(D)>>4)))) = uint8(eJ)
	y = D
af:
	eL = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	E = a7 + y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	a8 = y + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, a7+a8, int32(0), int32(32))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(Q+y))) = a9
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(y)
	eM = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(eM)
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	if ba == a9 {
		goto w
	}
	if uint32(c) < uint32(ba) {
		goto ag
	}
	eN = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = int32(uint32(c) >> 5)
	bc = eN + bb&134217472 + bb&224
	h9 = *(*int64)(unsafe.Add(a, uint32(bc)))
	ia = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	if h9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ia^-1) == 0 {
		goto w
	}
ag:
	eO = *(*int32)(unsafe.Add(a, _consts[4]))
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(eO+int32(uint32(c)>>9)))) = uint8(eP)
w:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[20]))))
	X = bd * 12
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21])))
	eQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	if uint32(eQ) <= uint32(F) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21]))) = F + be
	eR = *(*int32)(unsafe.Add(a, _consts[23]))
	eS = 72
	*(*uint8)(unsafe.Add(a, uint32(eR+int32(uint32(F)>>4)))) = uint8(eS)
	z = F
ai:
	eU = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	G = bf + z
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eU
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	bg = z + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, bf+bg, int32(0), int32(32))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(Q+z))) = bh
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(z)
	eV = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(eV)
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	if bi == bh {
		goto x
	}
	if uint32(c) < uint32(bi) {
		goto aj
	}
	eW = *(*int32)(unsafe.Add(a, _consts[3]))
	bj = int32(uint32(c) >> 5)
	bk = eW + bj&134217472 + bj&224
	ib = *(*int64)(unsafe.Add(a, uint32(bk)))
	ic = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ib&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ic^-1) == 0 {
		goto x
	}
aj:
	eX = *(*int32)(unsafe.Add(a, _consts[4]))
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(c)>>9)))) = uint8(eY)
x:
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+400)) = uint8(eZ)
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 4607182418800017408
	e0 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(e0)
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = 0
	e1 = 0
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	if bl == e1 {
		goto y
	}
	if uint32(c) < uint32(bl) {
		goto ak
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[3]))
	bm = int32(uint32(c) >> 5)
	bn = e2 + bm&134217472 + bm&224
	id = *(*int64)(unsafe.Add(a, uint32(bn)))
	ie = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	if id&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ie^-1) == 0 {
		goto y
	}
ak:
	e3 = *(*int32)(unsafe.Add(a, _consts[4]))
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(c)>>9)))) = uint8(e4)
y:
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(e5)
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
	ig = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ig
	ih = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ih
	Fn2649(m, b+1344, b+888, 67208, 1075472)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ct
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ii
	bo = base.I32_wrap_i64(ct)
	if bo != 33 {
		goto al
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ik
	v = b + 1328
	e7 = 0
	e8 = m.G0
	g = e8 - 48
	m.G0 = g
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	k0 = *(*float64)(unsafe.Add(a, uint32(b+872)))
	Y = bp + base.I32_trunc_sat_f64_u(k0)
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if e9 == e7 {
		goto am
	}
	fa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fa != 0 {
		goto an
	}
am:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cu
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cu
d:
	cw = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cw
	il = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = il
	bq = base.I32_wrap_i64(cw)
	if bq == 33 {
		goto ao
	}
	if bq != 6 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665131079630323712
z:
	m.G0 = g + 48
	io = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ip
	fc = Fn2630(m, b+856, 7648, 8)
	a = m.M
	ak = base.F64_convert_i32_s(fc)
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = ak
	if base.F64_ne(ak, float64(0)) != 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 7
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cx
	fd = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = cx
as:
	ff = 0
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	if br == ff {
		goto j
	}
	if uint32(c) < uint32(br) {
		goto at
	}
	fg = *(*int32)(unsafe.Add(a, _consts[3]))
	bs = int32(uint32(c) >> 5)
	bt = fg + bs&134217472 + bs&224
	is = *(*int64)(unsafe.Add(a, uint32(bt)))
	it = *(*int64)(unsafe.Add(a, uint32(bt)+16))
	if is&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(it^-1) == 0 {
		goto j
	}
at:
	fh = *(*int32)(unsafe.Add(a, _consts[4]))
	fi = 1
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(c)>>9)))) = uint8(fi)
j:
	iu = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iu
	iv = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iv
	Fn2649(m, b+1344, b+824, 67224, 1075616)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cz
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iw
	bu = base.I32_wrap_i64(cz)
	if bu != 33 {
		goto au
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iy
	w = b + 1312
	fk = 0
	fl = m.G0
	h = fl - 48
	m.G0 = h
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	k3 = *(*float64)(unsafe.Add(a, uint32(b+808)))
	Z = bv + base.I32_trunc_sat_f64_u(k3)
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fm == fk {
		goto av
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if fn != 0 {
		goto aw
	}
av:
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cA
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cA
e:
	cC = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cC
	iz = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = iz
	bw = base.I32_wrap_i64(cC)
	if bw == 33 {
		goto ax
	}
	if bw != 6 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
A:
	m.G0 = h + 48
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iD
	fp = Fn2630(m, b+792, 7648, 8)
	a = m.M
	al = base.F64_convert_i32_s(fp)
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = al
	if base.F64_ne(al, float64(0)) != 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 7
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cD
	fq = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(fq)
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = cD
aB:
	fs = 0
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	if bx == fs {
		goto k
	}
	if uint32(c) < uint32(bx) {
		goto aC
	}
	ft = *(*int32)(unsafe.Add(a, _consts[3]))
	by = int32(uint32(c) >> 5)
	bz = ft + by&134217472 + by&224
	iG = *(*int64)(unsafe.Add(a, uint32(bz)))
	iH = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	if iG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(iH^-1) == 0 {
		goto k
	}
aC:
	fu = *(*int32)(unsafe.Add(a, _consts[4]))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(c)>>9)))) = uint8(fv)
k:
	iI = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iI
	iJ = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iJ
	Fn2649(m, b+1344, b+760, 67240, 1075760)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cF
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iK
	if base.I32_wrap_i64(cF) == 0 {
		goto aD
	}
	iL = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iL
	iM = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iM
	Fn2649(m, b+1344, b+744, 67240, 1075832)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cG
aE:
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(cI)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = k6
	aa = base.I32_wrap_i64(cI)
	if uint32(aa) < 3 {
		goto l
	}
	fy = 0
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	if bA == fy {
		goto l
	}
	if uint32(c) < uint32(bA) {
		goto aF
	}
	fz = *(*int32)(unsafe.Add(a, _consts[3]))
	bB = int32(uint32(c) >> 5)
	bC = fz + bB&134217472 + bB&224
	iN = *(*int64)(unsafe.Add(a, uint32(bC)))
	iO = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if iN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(iO^-1) == 0 {
		goto l
	}
aF:
	fA = *(*int32)(unsafe.Add(a, _consts[4]))
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(fA+int32(uint32(c)>>9)))) = uint8(fB)
l:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(ab)
	cJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = cJ
	fC = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(fC)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = 4617315517961601024
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = cJ
	if aa != 33 {
		goto aG
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iQ
	x = b + 1296
	fD = 0
	fE = m.G0
	i = fE - 48
	m.G0 = i
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	k7 = *(*float64)(unsafe.Add(a, uint32(b+728)))
	ac = bD + base.I32_trunc_sat_f64_u(k7)
	fF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fF == fD {
		goto aH
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if fG != 0 {
		goto aI
	}
aH:
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cK
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cK
f:
	cM = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cM
	iR = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = iR
	bE = base.I32_wrap_i64(cM)
	if bE == 33 {
		goto aJ
	}
	if bE != 6 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
B:
	m.G0 = i + 48
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iV
	fI = Fn2630(m, b+712, 7648, 8)
	a = m.M
	am = base.F64_convert_i32_s(fI)
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = am
	if base.F64_eq(am, float64(0)) != 0 {
		goto aM
	}
	fJ = 0
	bF = Fn2518(m, fJ, 6)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = bF + fK
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bG))) = k + 18
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	dj = base.F64_convert_i32_u(bF)
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dj
	dm = dj
aN:
	gh = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(gh)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = dm
	gi = 0
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	if bW == gi {
		goto C
	}
	if uint32(c) < uint32(bW) {
		goto aO
	}
	gj = *(*int32)(unsafe.Add(a, _consts[3]))
	bX = int32(uint32(c) >> 5)
	bY = gj + bX&134217472 + bX&224
	jp = *(*int64)(unsafe.Add(a, uint32(bY)))
	jq = *(*int64)(unsafe.Add(a, uint32(bY)+16))
	if jp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(jq^-1) == 0 {
		goto C
	}
aO:
	gk = *(*int32)(unsafe.Add(a, _consts[4]))
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(gk+int32(uint32(c)>>9)))) = uint8(gl)
C:
	if ag&4294967295 == 0 {
		goto aP
	}
	c1 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c1
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c2
	jr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c2
	Fn1565(m, b+1344, b+472, 67488, b+456, 1077920, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ju
	c3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c3
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c4
	jv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c4
	Fn1565(m, b+1344, b+440, 67520, b+424, 1077992, 1)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jy
	c5 = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c5
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c6
	jz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c6
	Fn1565(m, b+1344, b+408, 67552, b+392, 1078064, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jC
	c7 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c7
	c8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c8
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c8
	Fn1565(m, b+1344, b+376, 67576, b+360, 1078136, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jG
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c9
	da = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = da
	jH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = da
	Fn1565(m, b+1344, b+344, 67608, b+328, 1078208, 1)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jK
	db = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = db
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dc
	jL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	Fn1565(m, b+1344, b+312, 67632, b+296, 1078280, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jO
	bZ = 0
	b0 = Fn2518(m, bZ, 6)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = b0 + gt
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b1))) = k + 23
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(b0)
	gu = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gu == 0 {
		goto aQ
	}
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jS
	Fn1565(m, b+1344, b+280, 67672, b+264, 1078424, 1)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jW
	gw = 0
	b2 = Fn2518(m, gw, 6)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = b2 + gx
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b3))) = k + 24
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(b2)
	gy = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gy == 0 {
		goto aR
	}
	jX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j0
	Fn1565(m, b+1344, b+248, 67704, b+232, 1078640, 1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j4
	gA = 0
	b4 = Fn2518(m, gA, 6)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = b4 + gB
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b5))) = k + 25
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(b4)
	gC = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gC == 0 {
		goto aS
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j8
	Fn1565(m, b+1344, b+216, 67888, b+200, 1078712, 1)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kc
	gE = 0
	b6 = Fn2518(m, gE, 6)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = b6 + gF
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b7))) = k + 26
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(b6)
	gG = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gG == 0 {
		goto aT
	}
	kd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kg
	Fn1565(m, b+1344, b+184, 67928, b+168, 1078784, 1)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kk
	gI = 0
	b8 = Fn2518(m, gI, 6)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = b8 + gJ
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b9))) = k + 27
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(b8)
	gK = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gK == 0 {
		goto aU
	}
	kl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ko
	Fn1565(m, b+1344, b+152, 67952, b+136, 1078856, 1)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ks
	gM = 0
	ca = Fn2518(m, gM, 6)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = ca + gN
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cb))) = k + 28
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(ca)
	gO = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gO == 0 {
		goto aV
	}
	kt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kw
	Fn1565(m, b+1344, b+120, 67984, b+104, 1078928, 1)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kA
	gQ = 0
	cc = Fn2518(m, gQ, 6)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = cc + gR
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cd))) = k + 29
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cc)
	gS = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gS == 0 {
		goto aW
	}
	kB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kE
	Fn1565(m, b+1344, b+88, 68016, b+72, 1079144, 1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = kG
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dd
	ld = *(*float64)(unsafe.Add(a, uint32(d)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ld
	kH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dd
	Fn1565(m, b+1344, b+56, 68128, b+40, 1079216, 1)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kN
	gV = 0
	ce = Fn2518(m, gV, 6)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = ce + gW
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cf))) = k + 30
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(ce)
	gX = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if gX == 0 {
		goto aX
	}
	kO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kR
	Fn1565(m, b+1344, b+24, 68152, b+8, 1079360, 1)
	a = m.M
	gY = m.ExcPending
	if gY == 0 {
		de = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
		*(*int64)(unsafe.Add(a, uint32(l0))) = de
		m.G0 = b + 3552
		return
	}
a:
	return
H:
	du = Fn2540(m, ap, 37)
	a = m.M
	c = du
	goto I
m:
	Fn2538(m, 42, 67392)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn2538(m, 42, 67144)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn2538(m, 42, 67144)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn2538(m, 42, 67144)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn2538(m, 42, 67144)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn2538(m, 42, 67144)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn2538(m, 42, 67144)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn2538(m, 42, 67144)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn2538(m, 42, 67144)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn2538(m, 42, 67144)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn2538(m, 42, 67144)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn2538(m, 42, 67144)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn2538(m, 42, 67144)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2538(m, 42, 67144)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ah = base.F64_convert_i32_u(base.B2i32(2 < uint32(T&-5)) & base.B2i32(T&-129 != 67))
	goto U
R:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aN+d6)))
	if n == 0 {
		cj = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cj
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cj
		goto b
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
		goto b
	}
	if n&4398046511104 != 0 {
		Fn2519(m, e+32, n)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665148671816368128
	goto t
S:
	ht = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hu
	Fn1317(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	kU = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kU))
	goto t
u:
	ep = *(*int32)(unsafe.Add(a, _consts[28]))
	if ep != 0 {
		aj = float64(57568)
		goto a0
	}
	eq = Fn1351(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aj = base.F64_convert_i32_u(eq)
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aj
	es = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(es)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aj
	et = 0
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	if aX == et {
		goto D
	}
	if uint32(c) < uint32(aX) {
		goto a1
	}
	eu = *(*int32)(unsafe.Add(a, _consts[3]))
	aY = int32(uint32(c) >> 5)
	aZ = eu + aY&134217472 + aY&224
	hU = *(*int64)(unsafe.Add(a, uint32(aZ)))
	hV = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if hU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(hV^-1) == 0 {
		goto D
	}
a1:
	ev = *(*int32)(unsafe.Add(a, _consts[4]))
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(ev+int32(uint32(c)>>9)))) = uint8(ew)
D:
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kY = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cp
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hW
	Fn2649(m, b+1344, b+1016, 67200, 1075256)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cq
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hY
	Fn1727(m, b+1344, b+1000, b+984)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(cs)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = kZ
	if uint32(base.I32_wrap_i64(cs)) < 3 {
		goto n
	}
	ez = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a0 == ez {
		goto n
	}
	if uint32(c) < uint32(a0) {
		goto a2
	}
	eA = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = int32(uint32(c) >> 5)
	a2 = eA + a1&134217472 + a1&224
	hZ = *(*int64)(unsafe.Add(a, uint32(a2)))
	h0 = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if hZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(h0^-1) == 0 {
		goto n
	}
a2:
	eB = *(*int32)(unsafe.Add(a, _consts[4]))
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(c)>>9)))) = uint8(eC)
n:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h2
	eD = 0
	a3 = Fn2518(m, eD, 6)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = a3 + eE
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a4))) = k + 13
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(a3)
	eF = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if eF == 0 {
		goto aZ
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h6
	Fn1565(m, b+1344, b+968, 67128, b+952, 1075400, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h8
	goto ad
V:
	if aP == 6 {
		goto a3
	}
	df = float64(0)
a4:
	ai = df
	goto aa
X:
	ee = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aQ+ee)))
	if o == 0 {
		cm = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cm
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cm
		goto c
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
		goto c
	}
	if o&4398046511104 != 0 {
		Fn2519(m, f+32, o)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665148671816368128
	goto v
Y:
	hE = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hF
	Fn1317(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	kW = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kW))
	goto v
a3:
	df = float64(1)
	goto a4
ae:
	eK = Fn2540(m, a6, 72)
	a = m.M
	y = eK
	goto af
ah:
	eT = Fn2540(m, be, 72)
	a = m.M
	z = eT
	goto ai
al:
	if bo == 6 {
		goto a5
	}
	dg = float64(0)
a6:
	ak = dg
	goto aq
an:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = *(*int64)(unsafe.Add(a, uint32(bp+fb)))
	if p == 0 {
		cv = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = cv
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = cv
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2519(m, g+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665148671816368128
	goto z
ao:
	im = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = im
	in = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = in
	Fn1317(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	k1 = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(k1))
	goto z
a5:
	dg = float64(1)
	goto a6
ar:
	iq = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iq
	ir = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ir
	Fn2649(m, b+1344, b+840, 67208, 1075544)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = O
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = O
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = k2
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto j
	}
	goto as
au:
	if bu == 6 {
		goto a7
	}
	dh = float64(0)
a8:
	al = dh
	goto az
aw:
	fo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(bv+fo)))
	if q == 0 {
		cB = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = cB
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = cB
		goto e
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = q
		goto e
	}
	if q&4398046511104 != 0 {
		Fn2519(m, h+32, q)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
ay:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto A
ax:
	iA = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = iB
	Fn1317(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	k4 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(k4))
	goto A
a7:
	dh = float64(1)
	goto a8
aA:
	iE = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iE
	iF = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iF
	Fn2649(m, b+1344, b+776, 67224, 1075688)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = P
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = k5
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto k
	}
	goto aB
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 0
	goto aE
aG:
	if aa == 6 {
		goto a9
	}
	di = float64(0)
ba:
	am = di
	goto aL
aI:
	fH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r = *(*int64)(unsafe.Add(a, uint32(bD+fH)))
	if r == 0 {
		cL = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = cL
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = cL
		goto f
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = r
		goto f
	}
	if r&4398046511104 != 0 {
		Fn2519(m, i+32, r)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto f
aK:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto B
aJ:
	iS = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = iT
	Fn1317(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	k8 = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(k8))
	goto B
a9:
	di = float64(1)
	goto ba
aM:
	iW = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iW
	iX = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iX
	Fn2649(m, b+1344, b+696, 67368, 1077416)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cN
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iY
	if base.I32_wrap_i64(cN) == 0 {
		goto bb
	}
	iZ = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iZ
	i0 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i0
	Fn2649(m, b+1344, b+680, 67368, 1077488)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cO
	A = b + 1280
	ad = b + 664
	fN = m.G0
	j = fN - 48
	m.G0 = j
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bH == 6 {
		goto bc
	}
	if bH != 33 {
		goto bd
	}
	fO = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	k9 = *(*float64)(unsafe.Add(a, uint32(ad)))
	ae = bI + base.I32_trunc_sat_f64_u(k9)
	fP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if fP == fO {
		goto be
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if fQ != 0 {
		goto bf
	}
be:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = cQ
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cQ
g:
	cS = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(j))) = cT
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cS
	Fn1255(m, A, j)
	a = m.M
E:
	m.G0 = j + 48
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(cU+-1) {
		goto bg
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto F
	}
	goto m
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = an
	dm = an
	goto aN
bb:
	gf = 0
	bU = Fn2518(m, gf, 6)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = bU + gg
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bV))) = k + 20
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	an = base.F64_convert_i32_u(bU)
	goto G
bc:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	fS = *(*int32)(unsafe.Add(a, _consts[1]))
	la = *(*float64)(unsafe.Add(a, uint32(ad)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+base.I32_trunc_sat_f64_u(la))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[29]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(fU)>>4) & 1)
	goto E
bd:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto E
bf:
	fR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bI+fR)))
	if s == 0 {
		cR = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = cR
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = cR
		goto g
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = s
		goto g
	}
	if s&4398046511104 != 0 {
		Fn2519(m, j+32, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
F:
	bJ = b + 1344
	fW = 4
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[20]))))
	af = bK * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	if uint32(fX) <= uint32(I) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21]))) = I + bL
	fY = *(*int32)(unsafe.Add(a, _consts[23]))
	fZ = 7
	*(*uint8)(unsafe.Add(a, uint32(fY+int32(uint32(I)>>4)))) = uint8(fZ)
	J = I
bi:
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bJ))) = base.F64_convert_i32_u(J)
	f1 = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = f2 + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(fW)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(f1)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	bM = J + 16
	bN = 2147483647
	if uint32(bM) < uint32(bN) {
		goto bj
	}
	bO = bN
bk:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bO
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i6
	Fn2649(m, b+1344, b+632, 328, 1077560)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cW
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cV
	Fn1182(m, b+1344, b+616, b+600)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = -2251799813685248
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cY
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cY
	Fn1752(m, b+1408, b+584, b+568, b+552, 0, b+1272)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jc
	Fn2649(m, b+1344, b+536, 67424, 1077632)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	lb = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(cZ)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = lb
	if uint32(base.I32_wrap_i64(cZ)) < 3 {
		goto o
	}
	f7 = 0
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	if bP == f7 {
		goto o
	}
	if uint32(c) < uint32(bP) {
		goto bl
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[3]))
	bQ = int32(uint32(c) >> 5)
	bR = f8 + bQ&134217472 + bQ&224
	jd = *(*int64)(unsafe.Add(a, uint32(bR)))
	je = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	if jd&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(je^-1) == 0 {
		goto o
	}
bl:
	f9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(f9+int32(uint32(c)>>9)))) = uint8(ga)
o:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jg
	Fn2649(m, b+1344, b+520, 67440, 1077704)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c0
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jh
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ji
	lc = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = lc
	if base.I32_wrap_i64(c0) == 0 {
		goto aY
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jm
	Fn1565(m, b+1344, b+504, 67456, b+488, 1077776, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jo
	gd = 0
	bS = Fn2518(m, gd, 6)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = bS + ge
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bT))) = k + 19
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	an = base.F64_convert_i32_u(bS)
	goto G
bg:
	if cU == 0 {
		goto m
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i2
	fV = Fn2524(m, b+648)
	a = m.M
	if fV == 0 {
		goto m
	}
	goto F
bh:
	f0 = Fn2540(m, bL, 7)
	a = m.M
	J = f0
	goto bi
bj:
	bO = bM
	goto bk
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var fM, b, fN, fO, h, e, P, fP, av, fQ, fR, fS, bk, bl, bm, aw int32
	var Q, fT, fU, fV, K, R, bn, fW, bo, fX, ax, bp, bq, fY, fZ, br int32
	var f0, f1, f2, f3, f4, bs, bt, bu, ay, S, f5, f6, f7, L, T, bv int32
	var f8, bw, f9, az, bx, by, ga, gb, bz, gc, gd, ge, gf, bA, bB, gg int32
	var gh, gi, bC, gj, bD, bE, aA, U, gk, gl, gm, gn, V, gp, gq, W int32
	var bF, bG, bH, G, gr, bI, gs, gt, z, gu, N, aB, bJ, aC, gv, gw int32
	var gx, aD, aE, aF, gy, gz, bK, bL, gA, gB, gC, gD, gE, gF, gG, gH int32
	var bM, bN, bO, aG, X, gI, gJ, gK, E, Y, bP, gL, bQ, gM, aH, bR int32
	var bS, gN, gO, bT, bU, gP, bV, gQ, aI, bW, bX, gR, bY, bZ, gS, b0 int32
	var gT, aJ, b1, b2, gU, b3, gV, b4, b5, aK, Z, gW, gX, gY, gZ, H int32
	var g0, b6, aa, b7, b8, g1, b9, g2, aL, ca, cb, g3, g4, cc, g5, g6 int32
	var g7, cd, ce, cf, g8, g9, cg, ch, aM, ab, ha, hb, hc, hd, ac, he int32
	var hf, ad, ci, cj, ck, ae, hg, hh, cl, hi, hj, A, hk, O, aN, cm int32
	var aO, hl, hm, hn, aP, aQ, aR, ho, hp, cn, co, hq, hr, hs, ht, cp int32
	var hu, aS, cq, cr, hv, cs, hw, aT, ct, cu, hx, cv, hy, aU, cw, cx int32
	var hz, cy, hA, aV, cz, cA, hB, hC, hD, cB, hE, aW, cC, cD, hF, cE int32
	var hG, aX, cF, cG, hH, cH, hI, aY, cI, cJ, hJ, cK, hK, aZ, cL, cM int32
	var hL, hM, cN, cO, cP, a0, af, hN, hO, hP, B, ag, cQ, hQ, cR, hR int32
	var a1, cS, cT, hS, hT, cU, cV, hU, cW, hV, a2, cX, cY, hW, cZ, c0 int32
	var hX, c1, hY, a3, c2, c3, hZ, c4, c5, h0, c6, h1, a4, c7, c8, h2 int32
	var c9, h3, h4, h5, a5, a6, a7 int32
	var c, a8, h6, h7, ah, h8, h9, ia, ib, da, db, dc, dd, de, df, dg int64
	var ai, dh, C, di, dj, dk, ic, f, id, ie, ig, ih, aj, ii, ij, dl int64
	var dm, dn, do, dp, dq, dr, ak, ds, D, dt, du, dv, ik, g, il, im int64
	var in, io, dw, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	var iC, iD, iE, iF, iG, dx, dy, iH, dz, iI, iJ, iK, dA, dB, iL, iM int64
	var dC, iN, dD, iO, iP, dE, iQ, iR, dF, dG, dH, dI, dJ, dK, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, dL, dM, dN, dO, i0, i1, i2, i3, i4, i5 int64
	var i6, i7, i8, i9, dP, ja, jb, dQ, dR, dS, dT, dU, al, dV, jc, jd int64
	var dW, dX, dY, dZ, d0, am, d1, je, jf, d2, d3, d4, d5, d6, an, d7 int64
	var d8, d9, ea, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, eb, ec int64
	var ed, ee, ef, ao, eg, ap, eh, jr, js, jt, ju, jv, ei, jw, jx, ej int64
	var jy, jz, jA, ek, jB, jC, jD, jE, jF, jG, jH, el, em, jI, en, jJ int64
	var jK, jL, jM, jN, eo, jO, jP, ep, jQ, jR, jS, jT, eq, er, es, et int64
	var eu, ev, a9, ew, ex, ey, ez, eA, ba, eB, eC, eD, eE, eF, bb, eG int64
	var eH, eI, eJ, eK, bc, jU, jV, jW, jX, jY, jZ, j0, j1, eL, eM, j2 int64
	var j3, eN, eO, eP, eQ, bd, eR, eS, eT, eU, eV, be, eW, eX, eY, eZ int64
	var e0, bf, e1, e2, e3, e4, e5, bg, j4, j5, j6, j7, j8, j9, ka, kb int64
	var kc, kd, e6, e7, e8, e9, fa, aq, fb, ke, kf, fc, fd, fe, ff, fg int64
	var ar, fh, kg, kh, fi, fj, fk, fl, fm, as, fn, ki, kj, fo, fp, fq int64
	var fr, fs, at, ft, fu, fv, fw, kk, kl, km, kn, ko, kp, kq, fx, fy int64
	var fz, fA, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int64
	var I, d, bh, fB, kD, i, kE, j, fC, kF, F, fD, bi, fE, au, fF float64
	var kG, kH, kI, kJ, kK, fG, fH, k, l, n, o, J, fI, bj, fJ, kL float64
	var kM, fK, fL, p, q, r, s, t, u, v, w, x, y, kN float64
	fM = m.G0
	b = fM - 4432
	m.G0 = b
	if 33030144 <= uint32(b+2368) {
		goto s
	}
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fN-(b+2368)) < 131073 {
		goto s
	}
	Fn937(m, b+2368)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
s:
	c = 0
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
	I = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	e = h + l1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2736)))
	d = *(*float64)(unsafe.Add(a, uint32(e)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	a8 = base.I64_extend_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a8
	Fn683(m, b+2320, l1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = I
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2048)))
	bh = *(*float64)(unsafe.Add(a, uint32(e)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.I64_extend_i32_u(av) & 255
	if 1 < uint32((av+-1)&255) {
		goto al
	}
	fB = float64(0)
	if base.F64_gt(bh, fB)|base.F64_lt(bh, fB) == 1 {
		goto t
	}
u:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aj
	ii = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aj
	Fn1727(m, l6, b+1248, b+1232)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2400)))
	if f4 != 7 {
		goto v
	}
	kE = *(*float64)(unsafe.Add(a, uint32(e)+2392))
	if base.I32_trunc_sat_f64_u(kE) != 0 {
		goto v
	}
	bs = 72
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[20]))))
	ay = bt * 12
	S = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[21])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[22])))
	if uint32(f5) <= uint32(S) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[21]))) = S + bu
	f6 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(S)>>4)))) = uint8(bs)
	L = S
an:
	T = h + L
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	dl = 4644847289121112064
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dl
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	bv = b + 144
	j = *(*float64)(unsafe.Add(a, uint32(bv)))
	dn = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	do = dn + -1
	if 3 < uint64(do) {
		goto b
	}
	switch base.I32_wrap_i64(do) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto ao
	}
	dp = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dp) {
		goto ap
	}
	dq = dp
aq:
	ak = dq
w:
	ga = 0
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = gb + L
	*(*int32)(unsafe.Add(a, uint32(bz))) = 1
	if ak == 0 {
		goto ar
	}
	ds = ak
as:
	*(*int64)(unsafe.Add(a, uint32(bz+ga)+16)) = ds
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = D
	dt = 4644847289121112064
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = D
	du = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = du
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(L)
	dv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ik
	Fn831(m, b+2288, b+128, b+112, b+96, b+80)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	il = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = im
	Fn1018(m, b+1888, b+64, b+48, b+32, b+16)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b))) = io
	Fn2536(m, b)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if gh == 0 {
		goto at
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iA
	Fn1565(m, b+2336, b+1152, 87736, b+1136, 1264256, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iE
	bC = b + 2288
	gj = 2
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[20]))))
	aA = bD * 12
	U = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[21])))
	gk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[22])))
	if uint32(gk) <= uint32(U) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[21]))) = U + bE
	gl = *(*int32)(unsafe.Add(a, _consts[23]))
	gm = 7
	*(*uint8)(unsafe.Add(a, uint32(gl+int32(uint32(U)>>4)))) = uint8(gm)
	V = U
av:
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_convert_i32_u(V)
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[1]))
	W = gq + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(gj)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(gp)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bF = V + 16
	bG = 2147483647
	if uint32(bF) < uint32(bG) {
		goto aw
	}
	bH = bG
ax:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bH
	kG = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	G = h + base.I32_trunc_sat_f64_u(kG)
	kH = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(G)+24)) = kH
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(iF)
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	*(*float64)(unsafe.Add(a, uint32(G)+32)) = kI
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*uint8)(unsafe.Add(a, uint32(G)+17)) = uint8(iG)
	gr = 2
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(gr)
	bI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	if bI != 0 {
		goto ay
	}
	gs = 0
	gt = m.G0
	z = gt - 32
	m.G0 = z
	gu = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[35])))
	aB = Fn2609(m, N, N)
	a = m.M
	bJ = N << 3
	if bJ == gs {
		goto az
	}
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*int32)(unsafe.Add(a, uint32(aC+aB)+4))
	base.MemoryCopy(m, aC+gv, aC+99904, bJ)
az:
	if N < 1 {
		goto aA
	}
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = 99904
	aE = gw
	aF = gx
aB:
	dx = *(*int64)(unsafe.Add(a, uint32(aF+aD)))
	if dx&-8796093022208 != -1618481116086272 {
		bK = aF
		goto aC
	}
	gy = Fn2618(m, base.I32_wrap_i64(dx))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = base.F64_convert_i32_u(gy)
	dy = 72
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dy
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dy
	iH = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = iH
	Fn2615(m, aB, aE, z)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = gz
aC:
	bL = aE + 1
	if N != bL {
		aD = aD + 8
		aE = bL
		aF = bK
		goto aB
	}
aA:
	m.G0 = z + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(aB)
	dz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dz
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iK
	Fn1490(m, b+4416, b+1120, 1063952, b+1104)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
aD:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dB
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dA
	Fn1565(m, b+4416, b+1088, 88616, b+1072, 1264328, 1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = I
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3248)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iN
	kJ = *(*float64)(unsafe.Add(a, uint32(e)+3240))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = kJ
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = I
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3040)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dD
	kK = *(*float64)(unsafe.Add(a, uint32(e)+3032))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = kK
	if dD != 6 {
		goto aE
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iP
	Fn1541(m, b+1808, b+944)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(dE+-1) {
		goto aF
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	fH = float64(0)
	if base.F64_gt(fG, fH)|base.F64_lt(fG, fH) == 1 {
		goto x
	}
y:
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	bN = 72
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[20]))))
	aG = bM * 12
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	gI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[22])))
	if uint32(gI) <= uint32(X) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21]))) = X + bO
	gJ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(gJ+int32(uint32(X)>>4)))) = uint8(bN)
	E = X
aH:
	Y = h + E
	dP = 3
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jb
	bP = b + 800
	k = *(*float64)(unsafe.Add(a, uint32(bP)))
	dQ = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	dR = dQ + -1
	if uint64(dP) < uint64(dR) {
		goto d
	}
	switch base.I32_wrap_i64(dR) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aI
	}
	dS = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dS) {
		goto aJ
	}
	dT = dS
aK:
	al = dT
z:
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = gO + E
	*(*int32)(unsafe.Add(a, uint32(bT))) = 1
	if al == 0 {
		goto aL
	}
	dV = al
aM:
	*(*int64)(unsafe.Add(a, uint32(bT+gN)+16)) = dV
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jd
	bU = b + 784
	l = *(*float64)(unsafe.Add(a, uint32(bU)))
	dW = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	dX = dW + -1
	if 3 < uint64(dX) {
		goto e
	}
	switch base.I32_wrap_i64(dX) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aN
	}
	dY = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dY) {
		goto aO
	}
	dZ = dY
aP:
	am = dZ
A:
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = gR + E
	*(*int32)(unsafe.Add(a, uint32(bY))) = 2
	if am == 0 {
		goto aQ
	}
	d1 = am
aR:
	*(*int64)(unsafe.Add(a, uint32(bY+8)+16)) = d1
	je = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jf
	bZ = b + 768
	n = *(*float64)(unsafe.Add(a, uint32(bZ)))
	d2 = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	d3 = d2 + -1
	if 3 < uint64(d3) {
		goto f
	}
	switch base.I32_wrap_i64(d3) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aS
	}
	d4 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(d4) {
		goto aT
	}
	d5 = d4
aU:
	an = d5
B:
	gU = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = gU + E
	*(*int32)(unsafe.Add(a, uint32(b3))) = 3
	if an == 0 {
		goto aV
	}
	d7 = an
aW:
	*(*int64)(unsafe.Add(a, uint32(b3+16)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(Y))) = 3
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d8
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(E)
	d9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d9
	ea = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ea
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d8
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ji
	Fn1172(m, b+4416, b+752, b+736, b+720)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jk
aX:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = jm
aY:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jo
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[20]))))
	aK = b4 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21])))
	gW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	if uint32(gW) <= uint32(Z) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21]))) = Z + b5
	gX = *(*int32)(unsafe.Add(a, _consts[23]))
	gY = 72
	*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(Z)>>4)))) = uint8(gY)
	H = Z
a0:
	g0 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = b6 + H
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 4
	b7 = H + 16
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	base.MemoryFill(m, b6+b7, int32(0), int32(32))
	jp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jq
	b8 = b + 704
	o = *(*float64)(unsafe.Add(a, uint32(b8)))
	eb = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	ec = eb + -1
	if 3 < uint64(ec) {
		goto g
	}
	switch base.I32_wrap_i64(ec) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto a1
	}
	ed = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ed) {
		goto a2
	}
	ee = ed
a3:
	ao = ee
C:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = g4 + H
	*(*int32)(unsafe.Add(a, uint32(cc))) = 1
	if ao == 0 {
		goto a4
	}
	eg = ao
a5:
	*(*int64)(unsafe.Add(a, uint32(cc+g3)+16)) = eg
	*(*int32)(unsafe.Add(a, uint32(h+H))) = 1
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(H)
	eh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eh
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eh
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jv
	Fn1723(m, b+4416, b+688, b+672, b+656, b+640)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if P == 0 {
		goto a6
	}
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ei
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jx
	ej = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	Fn1173(m, b+2176, b+624, b+608, -1554927784)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if jy == 1 {
		cd = b + 2176
		goto a7
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jA
	Fn1035(m, b+1680, b+592)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	cd = b + 1680
a7:
	J = *(*float64)(unsafe.Add(a, uint32(cd)))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto a8
	}
	cf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
a9:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(cf | 2048)
	ek = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ek
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ek
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jD
	Fn1565(m, b+4416, b+576, 32952, b+560, 1264616, 1)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jF
	g9 = 2
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[20]))))
	aM = cg * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[21])))
	ha = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[22])))
	if uint32(ha) <= uint32(ab) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[21]))) = ab + ch
	hb = *(*int32)(unsafe.Add(a, _consts[23]))
	hc = 7
	*(*uint8)(unsafe.Add(a, uint32(hb+int32(uint32(ab)>>4)))) = uint8(hc)
	ac = ab
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(ac)
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = hf + ac
	*(*uint16)(unsafe.Add(a, uint32(ad)+2)) = uint16(g9)
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(he)
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = 65536
	ci = ac + 16
	cj = 2147483647
	if uint32(ci) < uint32(cj) {
		goto bc
	}
	ck = cj
bd:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ck
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = jH
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	ae = h + base.I32_trunc_sat_f64_u(kL)
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+16)) = uint8(hg)
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = 0
	hh = 1
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(hh)
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	if cl != 0 {
		goto be
	}
	hi = 0
	hj = m.G0
	A = hj - 32
	m.G0 = A
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[37])))
	aN = Fn2609(m, O, O)
	a = m.M
	cm = O << 3
	if cm == hi {
		goto bf
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	hl = *(*int32)(unsafe.Add(a, uint32(aO+aN)+4))
	base.MemoryCopy(m, aO+hl, aO+99936, cm)
bf:
	if O < 1 {
		goto bg
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = 99936
	aQ = hm
	aR = hn
bh:
	el = *(*int64)(unsafe.Add(a, uint32(aR+aP)))
	if el&-8796093022208 != -1618481116086272 {
		cn = aR
		goto bi
	}
	ho = Fn2618(m, base.I32_wrap_i64(el))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = base.F64_convert_i32_u(ho)
	em = 72
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = em
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = em
	jI = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = jI
	Fn2615(m, aN, aQ, A)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = hp
bi:
	co = aQ + 1
	if O != co {
		aP = aP + 8
		aQ = co
		aR = cn
		goto bh
	}
bg:
	m.G0 = A + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(aN)
	en = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = en
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jL
	Fn1490(m, b+4416, b+544, 1064024, b+528)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jN
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = I
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3056)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eo
	kM = *(*float64)(unsafe.Add(a, uint32(e)+3048))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = kM
	if eo != 6 {
		goto bk
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jP
	Fn1541(m, b+1648, b+448)
	a = m.M
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(ep+-1) {
		goto bl
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fL = float64(0)
	if base.F64_gt(fK, fL)|base.F64_lt(fK, fL) == 1 {
		goto D
	}
E:
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	cO = 72
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cN<<1)+uint32(_consts[20]))))
	a0 = cN * 12
	af = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[21])))
	hN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	if uint32(hN) <= uint32(af) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[21]))) = af + cP
	hO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(af)>>4)))) = uint8(cO)
	B = af
bn:
	ag = h + B
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kd
	cQ = b + 352
	v = *(*float64)(unsafe.Add(a, uint32(cQ)))
	e6 = *(*int64)(unsafe.Add(a, uint32(cQ)+8))
	e7 = e6 + -1
	if 3 < uint64(e7) {
		goto h
	}
	switch base.I32_wrap_i64(e7) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bo
	}
	e8 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(e8) {
		goto bp
	}
	e9 = e8
bq:
	aq = e9
F:
	hS = 0
	hT = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = hT + B
	*(*int32)(unsafe.Add(a, uint32(cU))) = 1
	if aq == 0 {
		goto br
	}
	fb = aq
bs:
	*(*int64)(unsafe.Add(a, uint32(cU+hS)+16)) = fb
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kf
	cV = b + 336
	w = *(*float64)(unsafe.Add(a, uint32(cV)))
	fc = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	fd = fc + -1
	if 3 < uint64(fd) {
		goto i
	}
	switch base.I32_wrap_i64(fd) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bt
	}
	fe = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(fe) {
		goto bu
	}
	ff = fe
bv:
	ar = ff
G:
	hW = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = hW + B
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 2
	if ar == 0 {
		goto bw
	}
	fh = ar
bx:
	*(*int64)(unsafe.Add(a, uint32(cZ+8)+16)) = fh
	kg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kh
	c0 = b + 320
	x = *(*float64)(unsafe.Add(a, uint32(c0)))
	fi = *(*int64)(unsafe.Add(a, uint32(c0)+8))
	fj = fi + -1
	if 3 < uint64(fj) {
		goto j
	}
	switch base.I32_wrap_i64(fj) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto by
	}
	fk = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(fk) {
		goto bz
	}
	fl = fk
bA:
	as = fl
H:
	hZ = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = hZ + B
	*(*int32)(unsafe.Add(a, uint32(c4))) = 3
	if as == 0 {
		goto bB
	}
	fn = as
bC:
	*(*int64)(unsafe.Add(a, uint32(c4+16)+16)) = fn
	ki = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kj
	c5 = b + 304
	y = *(*float64)(unsafe.Add(a, uint32(c5)))
	fo = *(*int64)(unsafe.Add(a, uint32(c5)+8))
	fp = fo + -1
	if 3 < uint64(fp) {
		goto k
	}
	switch base.I32_wrap_i64(fp) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bD
	}
	fq = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(fq) {
		goto bE
	}
	fr = fq
bF:
	at = fr
I:
	h2 = *(*int32)(unsafe.Add(a, _consts[1]))
	c9 = h2 + B
	*(*int32)(unsafe.Add(a, uint32(c9))) = 4
	if at == 0 {
		goto bG
	}
	ft = at
bH:
	*(*int64)(unsafe.Add(a, uint32(c9+24)+16)) = ft
	*(*int32)(unsafe.Add(a, uint32(ag))) = 4
	fu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fu
	*(*float64)(unsafe.Add(a, uint32(b)+1560)) = base.F64_convert_i32_u(B)
	fv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fv
	fw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fw
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fu
	km = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = km
	Fn1172(m, b+4416, b+288, b+272, b+256)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ko
bI:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kq
bJ:
	fx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fx
	fy = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fy
	fz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fz
	fA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fx
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fz
	Fn687(m, b+4416, l1, b+240, b+224, b+208, b+192)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h5 == 0 {
		goto bK
	}
	kv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ky
	a5 = b + 176
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if a6 < 6 {
		goto J
	}
	if a6&2147483519 == 67 {
		goto J
	}
	kN = *(*float64)(unsafe.Add(a, uint32(a5)))
	if base.B2i32(a6 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(kN) != 0) != 0 {
		a7 = a5
		goto bL
	}
J:
	a7 = b + 160
bL:
	kz = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kA
bM:
	m.G0 = b + 4432
	return
t:
	fR = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if fR != 0 {
		goto bN
	}
	kD = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(kD) == 0 {
		goto bO
	}
bN:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ah
	h8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	Fn1727(m, b+4416, b+1440, b+1424)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ib
	goto c
al:
	if av&255 == 0 {
		goto u
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h7
	fQ = Fn2524(m, b+1456)
	a = m.M
	if fQ == 0 {
		goto u
	}
	goto t
bO:
	bk = 72
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[20]))))
	aw = bl * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21])))
	fT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[22])))
	if uint32(fT) <= uint32(Q) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21]))) = Q + bm
	fU = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(fU+int32(uint32(Q)>>4)))) = uint8(bk)
	K = Q
bQ:
	R = h + K
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	da = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = da
	db = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = da
	bn = b + 1408
	i = *(*float64)(unsafe.Add(a, uint32(bn)))
	dc = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	dd = dc + -1
	if 3 < uint64(dd) {
		goto l
	}
	switch base.I32_wrap_i64(dd) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bR
	}
	de = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(de) {
		goto bS
	}
	df = de
bT:
	ai = df
K:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[1]))
	br = fZ + K
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	if ai == 0 {
		goto bU
	}
	dh = ai
bV:
	*(*int64)(unsafe.Add(a, uint32(br+fY)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = C
	di = 4645867635911688192
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = C
	dj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(K)
	dk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dk
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ic
	Fn831(m, b+2304, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	id = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ie
	Fn1018(m, b+2064, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ih
	Fn2536(m, b+1264)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	fV = Fn2540(m, bm, bk)
	a = m.M
	K = fV
	goto bQ
l:
	ai = dc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto K
bR:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto l
	}
bW:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	bq = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bX:
	ai = base.I64_extend_i32_u(bq) | -2212217395085312
	goto K
bS:
	df = 9221120237041090560
	goto bT
L:
	fW = 0
	bo = Fn2518(m, fW, 4)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = bo + fX
	dg = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(i, float64(0))
	if uint64(dg) < 4294967296 {
		goto bY
	}
	bp = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bp
	bq = bo
	goto bX
bY:
	bp = 1
	goto bZ
bU:
	dh = -2243003720663040
	goto bV
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = I
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dw
	fC = *(*float64)(unsafe.Add(a, uint32(e)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = fC
	if dw == 1 {
		F = fC
		goto b0
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iq
	Fn1035(m, b+4416, b+1216)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	kF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	F = kF
b0:
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto b1
	}
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 2
	if bB&127 != 0 {
		goto b3
	}
	au = float64(0)
b4:
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = au
	fF = float64(0)
	if base.F64_gt(au, fF)|base.F64_lt(au, fF) != 0 {
		goto c
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iw
	Fn688(m, b+4416, l1, b+1200, b+1184, b+1168)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto c
am:
	f7 = Fn2540(m, bu, bs)
	a = m.M
	L = f7
	goto an
b:
	ak = dn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
ao:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
b5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	by = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b6:
	ak = base.I64_extend_i32_u(by) | -2212217395085312
	goto w
ap:
	dq = 9221120237041090560
	goto aq
M:
	f8 = 0
	bw = Fn2518(m, f8, 4)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	az = bw + f9
	dr = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(az))) = base.F64_lt(j, float64(0))
	if uint64(dr) < 4294967296 {
		goto b7
	}
	bx = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bx
	by = bw
	goto b6
b7:
	bx = 1
	goto b8
ar:
	ds = -2243003720663040
	goto as
b1:
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		bA = 0
		goto b9
	}
	fD = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), fD)), F)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto ca
	}
	fE = bi
cb:
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fE))
b9:
	bB = bA
	goto b2
ca:
	fE = base.F64_add(bi, fD)
	goto cb
b3:
	au = float64(1)
	goto b4
at:
	Fn2538(m, 42, 67144)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gn = Fn2540(m, bE, 7)
	a = m.M
	V = gn
	goto av
aw:
	bH = bF
	goto ax
ay:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(bI)
	goto aD
aE:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dL
	Fn2649(m, b+2160, b+1056, 70448, 1476224)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dN
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dN
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i9
	Fn2477(m, b+2240, b+1040, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto aY
x:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dF
	Fn2649(m, b+2192, b+912, 70448, 1264544)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dH
	dI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dJ
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iZ
	Fn2477(m, b+2224, b+896, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto aX
aF:
	if dE == 0 {
		goto y
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iR
	gC = Fn2524(m, b+928)
	a = m.M
	if gC == 0 {
		goto y
	}
	goto x
aG:
	gK = Fn2540(m, bO, bN)
	a = m.M
	E = gK
	goto aH
d:
	al = dQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto z
aI:
	if base.F64_ge(k, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
cc:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	bS = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
cd:
	al = base.I64_extend_i32_u(bS) | -2212217395085312
	goto z
aJ:
	dT = 9221120237041090560
	goto aK
N:
	gL = 0
	bQ = Fn2518(m, gL, 4)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = bQ + gM
	dU = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(k, float64(0))
	if uint64(dU) < 4294967296 {
		goto ce
	}
	bR = 2
cf:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bR
	bS = bQ
	goto cd
ce:
	bR = 1
	goto cf
aL:
	dV = -2243003720663040
	goto aM
e:
	am = dW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto A
aN:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cg
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
cg:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	bX = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
ch:
	am = base.I64_extend_i32_u(bX) | -2212217395085312
	goto A
aO:
	dZ = 9221120237041090560
	goto aP
O:
	gP = 0
	bV = Fn2518(m, gP, 4)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = bV + gQ
	d0 = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(l, float64(0))
	if uint64(d0) < 4294967296 {
		goto ci
	}
	bW = 2
cj:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bW
	bX = bV
	goto ch
ci:
	bW = 1
	goto cj
aQ:
	d1 = -2243003720663040
	goto aR
f:
	an = d2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto B
aS:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ck
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto f
	}
ck:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	b2 = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
cl:
	an = base.I64_extend_i32_u(b2) | -2212217395085312
	goto B
aT:
	d5 = 9221120237041090560
	goto aU
P:
	gS = 0
	b0 = Fn2518(m, gS, 4)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = b0 + gT
	d6 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(n, float64(0))
	if uint64(d6) < 4294967296 {
		goto cm
	}
	b1 = 2
cn:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = b1
	b2 = b0
	goto cl
cm:
	b1 = 1
	goto cn
aV:
	d7 = -2243003720663040
	goto aW
aZ:
	gZ = Fn2540(m, b5, 72)
	a = m.M
	H = gZ
	goto a0
g:
	ao = eb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto C
a1:
	if base.F64_ge(o, float64(0)) == 0 {
		goto co
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto g
	}
co:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	cb = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cp:
	ao = base.I64_extend_i32_u(cb) | -2212217395085312
	goto C
a2:
	ee = 9221120237041090560
	goto a3
Q:
	g1 = 0
	b9 = Fn2518(m, g1, 4)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = b9 + g2
	ef = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(aL))) = base.F64_lt(o, float64(0))
	if uint64(ef) < 4294967296 {
		goto cq
	}
	ca = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ca
	cb = b9
	goto cp
cq:
	ca = 1
	goto cr
a4:
	eg = -2243003720663040
	goto a5
a6:
	Fn2538(m, 42, 67144)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		ce = 0
		goto cs
	}
	fI = float64(4.294967296e+09)
	bj = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), fI)), J)
	if base.F64_lt(bj, float64(0)) != 0 {
		goto ct
	}
	fJ = bj
cu:
	ce = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fJ))
cs:
	cf = ce
	goto a9
ct:
	fJ = base.F64_add(bj, fI)
	goto cu
ba:
	hd = Fn2540(m, ch, 7)
	a = m.M
	ac = hd
	goto bb
bc:
	ck = ci
	goto bd
be:
	*(*uint16)(unsafe.Add(a, uint32(ae)+6)) = uint16(cl)
	goto bj
bk:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eL
	Fn2649(m, b+4416, b+512, 70448, 1476296)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = j3
	eN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = -2190227162529792
	switch P + -1 {
	case 0:
		goto cv
	default:
	case 3:
		goto cw
	}
cx:
	bd = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bd
	s = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	eS = eR + -1
	if 3 < uint64(eS) {
		goto m
	}
	switch base.I32_wrap_i64(eS) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto cy
	}
	eT = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(eT) {
		goto cz
	}
	eU = eT
cA:
	be = eU
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = be
	t = *(*float64)(unsafe.Add(a, uint32(l6)))
	eW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eX = eW + -1
	if 3 < uint64(eX) {
		goto n
	}
	switch base.I32_wrap_i64(eX) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto cB
	}
	eY = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(eY) {
		goto cC
	}
	eZ = eY
cD:
	bf = eZ
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bf
	u = *(*float64)(unsafe.Add(a, uint32(l5)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	e2 = e1 + -1
	if 3 < uint64(e2) {
		goto o
	}
	switch base.I32_wrap_i64(e2) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cE
	}
	e3 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(e3) {
		goto cF
	}
	e4 = e3
cG:
	bg = e4
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bg
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j9
	Fn1752(m, b+4416, b+496, b+480, b+464, 5, b+1504)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kb
	goto bJ
D:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jT
	Fn2649(m, b+4416, b+416, 70448, 1264832)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eq
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = -2190227162529792
	switch P + -1 {
	case 0:
		goto cH
	default:
	case 3:
		goto cI
	}
cJ:
	a9 = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a9
	p = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	ex = ew + -1
	if 3 < uint64(ex) {
		goto p
	}
	switch base.I32_wrap_i64(ex) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto cK
	}
	ey = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ey) {
		goto cL
	}
	ez = ey
cM:
	ba = ez
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ba
	q = *(*float64)(unsafe.Add(a, uint32(l6)))
	eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eC = eB + -1
	if 3 < uint64(eC) {
		goto q
	}
	switch base.I32_wrap_i64(eC) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto cN
	}
	eD = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(eD) {
		goto cO
	}
	eE = eD
cP:
	bb = eE
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bb
	r = *(*float64)(unsafe.Add(a, uint32(l5)))
	eG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eH = eG + -1
	if 3 < uint64(eH) {
		goto r
	}
	switch base.I32_wrap_i64(eH) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto cQ
	}
	eI = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(eI) {
		goto cR
	}
	eJ = eI
cS:
	bc = eJ
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bc
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jZ
	Fn1752(m, b+4416, b+400, b+384, b+368, 5, b+1592)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = j1
	goto bI
bl:
	if ep == 0 {
		goto E
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jR
	hr = Fn2524(m, b+432)
	a = m.M
	if hr == 0 {
		goto E
	}
	goto D
cI:
	if base.F64_ge(d, float64(0)) == 0 {
		goto cT
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto cJ
	}
cT:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	cr = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
cU:
	a9 = base.I64_extend_i32_u(cr) | -2212217395085312
	goto V
cH:
	et = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(et) {
		goto cV
	}
	eu = et
cW:
	a9 = eu
	goto V
cV:
	eu = 9221120237041090560
	goto cW
Z:
	ht = 0
	cp = Fn2518(m, ht, 4)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = cp + hu
	ev = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(d, float64(0))
	if uint64(ev) < 4294967296 {
		goto cX
	}
	cq = 2
cY:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cq
	cr = cp
	goto cU
cX:
	cq = 1
	goto cY
p:
	ba = ew<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto W
cK:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cZ
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto p
	}
cZ:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	cu = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
c0:
	ba = base.I64_extend_i32_u(cu) | -2212217395085312
	goto W
cL:
	ez = 9221120237041090560
	goto cM
aa:
	hv = 0
	cs = Fn2518(m, hv, 4)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = cs + hw
	eA = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(p, float64(0))
	if uint64(eA) < 4294967296 {
		goto c1
	}
	ct = 2
c2:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ct
	cu = cs
	goto c0
c1:
	ct = 1
	goto c2
q:
	bb = eB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto X
cN:
	if base.F64_ge(q, float64(0)) == 0 {
		goto c3
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto q
	}
c3:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	cx = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
c4:
	bb = base.I64_extend_i32_u(cx) | -2212217395085312
	goto X
cO:
	eE = 9221120237041090560
	goto cP
ab:
	hx = 0
	cv = Fn2518(m, hx, 4)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = cv + hy
	eF = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(q, float64(0))
	if uint64(eF) < 4294967296 {
		goto c5
	}
	cw = 2
c6:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cw
	cx = cv
	goto c4
c5:
	cw = 1
	goto c6
r:
	bc = eG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto Y
cQ:
	if base.F64_ge(r, float64(0)) == 0 {
		goto c7
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto r
	}
c7:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	cA = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
c8:
	bc = base.I64_extend_i32_u(cA) | -2212217395085312
	goto Y
cR:
	eJ = 9221120237041090560
	goto cS
ac:
	hz = 0
	cy = Fn2518(m, hz, 4)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = cy + hA
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(r, float64(0))
	if uint64(eK) < 4294967296 {
		goto c9
	}
	cz = 2
da:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cz
	cA = cy
	goto c8
c9:
	cz = 1
	goto da
cw:
	if base.F64_ge(d, float64(0)) == 0 {
		goto db
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto cx
	}
db:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	cD = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
dc:
	bd = base.I64_extend_i32_u(cD) | -2212217395085312
	goto R
cv:
	eO = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(eO) {
		goto dd
	}
	eP = eO
de:
	bd = eP
	goto R
dd:
	eP = 9221120237041090560
	goto de
ad:
	hD = 0
	cB = Fn2518(m, hD, 4)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = cB + hE
	eQ = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(d, float64(0))
	if uint64(eQ) < 4294967296 {
		goto df
	}
	cC = 2
dg:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cC
	cD = cB
	goto dc
df:
	cC = 1
	goto dg
m:
	be = eR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto S
cy:
	if base.F64_ge(s, float64(0)) == 0 {
		goto dh
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto m
	}
dh:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ae
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ae
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
di:
	be = base.I64_extend_i32_u(cG) | -2212217395085312
	goto S
cz:
	eU = 9221120237041090560
	goto cA
ae:
	hF = 0
	cE = Fn2518(m, hF, 4)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = cE + hG
	eV = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.F64_lt(s, float64(0))
	if uint64(eV) < 4294967296 {
		goto dj
	}
	cF = 2
dk:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cF
	cG = cE
	goto di
dj:
	cF = 1
	goto dk
n:
	bf = eW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto T
cB:
	if base.F64_ge(t, float64(0)) == 0 {
		goto dl
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto n
	}
dl:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto af
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto af
	}
	cJ = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
dm:
	bf = base.I64_extend_i32_u(cJ) | -2212217395085312
	goto T
cC:
	eZ = 9221120237041090560
	goto cD
af:
	hH = 0
	cH = Fn2518(m, hH, 4)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = cH + hI
	e0 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.F64_lt(t, float64(0))
	if uint64(e0) < 4294967296 {
		goto dn
	}
	cI = 2
do:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cI
	cJ = cH
	goto dm
dn:
	cI = 1
	goto do
o:
	bg = e1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto U
cE:
	if base.F64_ge(u, float64(0)) == 0 {
		goto dp
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto o
	}
dp:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto ag
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto ag
	}
	cM = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
dq:
	bg = base.I64_extend_i32_u(cM) | -2212217395085312
	goto U
cF:
	e4 = 9221120237041090560
	goto cG
ag:
	hJ = 0
	cK = Fn2518(m, hJ, 4)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = cK + hK
	e5 = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.F64_lt(u, float64(0))
	if uint64(e5) < 4294967296 {
		goto dr
	}
	cL = 2
ds:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cL
	cM = cK
	goto dq
dr:
	cL = 1
	goto ds
bm:
	hP = Fn2540(m, cP, cO)
	a = m.M
	B = hP
	goto bn
h:
	aq = e6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto F
bo:
	if base.F64_ge(v, float64(0)) == 0 {
		goto dt
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto h
	}
dt:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto ah
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto ah
	}
	cT = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
du:
	aq = base.I64_extend_i32_u(cT) | -2212217395085312
	goto F
bp:
	e9 = 9221120237041090560
	goto bq
ah:
	hQ = 0
	cR = Fn2518(m, hQ, 4)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = cR + hR
	fa = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(v, float64(0))
	if uint64(fa) < 4294967296 {
		goto dv
	}
	cS = 2
dw:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cS
	cT = cR
	goto du
dv:
	cS = 1
	goto dw
br:
	fb = -2243003720663040
	goto bs
i:
	ar = fc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto G
bt:
	if base.F64_ge(w, float64(0)) == 0 {
		goto dx
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto i
	}
dx:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	cY = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
dy:
	ar = base.I64_extend_i32_u(cY) | -2212217395085312
	goto G
bu:
	ff = 9221120237041090560
	goto bv
ai:
	hU = 0
	cW = Fn2518(m, hU, 4)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = cW + hV
	fg = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(a2))) = base.F64_lt(w, float64(0))
	if uint64(fg) < 4294967296 {
		goto dz
	}
	cX = 2
dA:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cX
	cY = cW
	goto dy
dz:
	cX = 1
	goto dA
bw:
	fh = -2243003720663040
	goto bx
j:
	as = fi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto H
by:
	if base.F64_ge(x, float64(0)) == 0 {
		goto dB
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto j
	}
dB:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	c3 = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
dC:
	as = base.I64_extend_i32_u(c3) | -2212217395085312
	goto H
bz:
	fl = 9221120237041090560
	goto bA
aj:
	hX = 0
	c1 = Fn2518(m, hX, 4)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = c1 + hY
	fm = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(a3))) = base.F64_lt(x, float64(0))
	if uint64(fm) < 4294967296 {
		goto dD
	}
	c2 = 2
dE:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = c2
	c3 = c1
	goto dC
dD:
	c2 = 1
	goto dE
bB:
	fn = -2243003720663040
	goto bC
k:
	at = fo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto I
bD:
	if base.F64_ge(y, float64(0)) == 0 {
		goto dF
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto k
	}
dF:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	c8 = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
dG:
	at = base.I64_extend_i32_u(c8) | -2212217395085312
	goto I
bE:
	fr = 9221120237041090560
	goto bF
ak:
	h0 = 0
	c6 = Fn2518(m, h0, 4)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = c6 + h1
	fs = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(a4))) = base.F64_lt(y, float64(0))
	if uint64(fs) < 4294967296 {
		goto dH
	}
	c7 = 2
dI:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = c7
	c8 = c6
	goto dG
dH:
	c7 = 1
	goto dI
bG:
	ft = -2243003720663040
	goto bH
bK:
	kB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kC
	goto bM
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bA, b, bB, bC, bD, bE, p, j, bF, bG, c, O, t, bH, bI, bJ int32
	var P, Q, bK, bL, bM, bN, bO, bP, bQ, R, bR, bS, S, bT, bU, T int32
	var bV, u, bW, bX, bY, bZ, b0, b1, v, b2, b3, U, V, W, b4, X int32
	var b5, w, b6, b7, b8, b9, Y, ca, cb, cc, cd, ce, cf, Z, cg, ch int32
	var aa, ci, cj, ck, cl, cm, cn, co, ab, cp, cq, ac, cr, cs, x, ct int32
	var cu, ad, cv, ae, k, cw, cx, d, af, y, cy, cz, cA, ag, cB, ah int32
	var cC, cD, cE, q, cF, l, cG, cH, e, ai, z, cI, cJ, cK, aj, ak int32
	var cL, cM, cN, cO, cP, cQ, cR, A, cS, cT, cU, cV, cW int32
	var f, al, am, cX, cY, B, cZ, c0, an, g, ao, ap, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, aq, ar, as, at, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, n, dk, dl, dm, dn, au, av, do, dp, aw, ax, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, ay, az, dA, dB, dC, dD, dE, dF int64
	var aA, aB, dG, dH, dI, dJ, dK, dL, dM, dN, aC, aD, dO, dP, aE, aF int64
	var dQ, dR, dS, dT, dU, dV, aG, aH, dW, dX, aI, aJ, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, aK, d6, d7, aL, d8, d9, aM, aN, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, C, ek, el, em, en, eo, ep, eq, D, E int64
	var aO, aP, er, es, et, eu, ev, ew, aQ, aR, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, aS, aT, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, aU, eT, eU, eV, eW, eX, eY, eZ, e0, aV, e1, e2, e3, e4 int64
	var F, G, aW, aX, e5, e6, e7, e8, e9, fa, fb, fc, o, aY, H, fd int64
	var fe, ff, fg, fh, aZ, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int64
	var I, ft, fu, fv, fw, a0, h, a1, a2, fx, fy, fz, fA, fB, a3, fC int64
	var J, fD, fE, fF, fG, fH, fI, fJ, fK, fL, K, fM, fN, a4, i, a5 int64
	var a6, fO, fP, fQ, fR, fS, fT, fU, fV, fW, L, N, a7, a8, fX, fY int64
	var fZ, f0, f1, f2, a9, ba, f3, f4, f5, f6, f7, f8, bb, bc, f9, ga int64
	var gb, gc, gd, ge, gf, gg, bd int64
	var gh, gi, gj, be, bf, bg, gk, gl, r, s, bh, bi, gm, bj, bk, bl float64
	var bm, gn, gp, gq, bn, gr, bo, bp, bq, br, bs, bt, bu, gs, gt, bv float64
	var bw, bx, gu, by, gv, gw, bz, gx float64
	_, _ = bO, b4
	bA = m.G0
	b = bA - 3920
	m.G0 = b
	if 33030144 <= uint32(b+1872) {
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bB-(b+1872)) < 131073 {
		goto r
	}
	Fn937(m, b+1872)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
r:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bD == 0 {
		goto H
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = am
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = al
	Fn1565(m, b+1856, b+1424, 320, b+1408, 1161584, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if B == 0 {
		goto c
	}
	if B != 7 {
		goto I
	}
	gh = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(gh) == 0 {
		goto c
	}
I:
	p = base.I32_wrap_i64(B)
	if p != 33 {
		goto J
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c0
	j = b + 1696
	bF = 0
	bG = m.G0
	c = bG - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	gi = *(*float64)(unsafe.Add(a, uint32(b+1392)))
	t = O + base.I32_trunc_sat_f64_u(gi)
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if bH == bF {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bI != 0 {
		goto L
	}
K:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = an
e:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c1
	P = base.I32_wrap_i64(ap)
	if P == 33 {
		goto M
	}
	if P != 6 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
s:
	m.G0 = c + 48
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c5
	Q = Fn2630(m, b+1376, 7648, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if Q != 0 {
		goto O
	}
	be = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = be
	if Q != 0 {
		goto c
	}
Q:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dh
	Fn1565(m, b+1840, b+1360, 69568, b+1344, 1161656, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dj
R:
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bO = base.B2i32(n == 0)
	if n == 0 {
		goto t
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l3)))
	if n != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto t
	}
S:
	dk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dl
	bP = Fn2630(m, b+1264, 2784, 6)
	a = m.M
	if bP == 0 {
		goto T
	}
	if n != 1 {
		goto u
	}
	if base.F64_ne(bg, float64(0)) != 0 {
		goto u
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dn
	Fn2649(m, b+1680, b+1248, 4392, 1161800)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = au
	R = 0
	bR = Fn2630(m, b+1232, R, R)
	a = m.M
	if bR != 0 {
		goto U
	}
u:
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dp
	Fn2649(m, b+1680, b+1216, 4392, 1161872)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aw
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dr
	S = Fn2644(m, b+1200, b+1184)
	a = m.M
	if S != 2 {
		T = S
		goto V
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dv
	bT = Fn1037(m, b+1168, b+1152)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	T = bT
V:
	if T != 0 {
		goto b
	}
U:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dz
	Fn779(m, b+1840, b+1136)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if u < 6 {
		goto i
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gk) == 0) != 0 {
		goto i
	}
	if u|128 == 195 {
		goto i
	}
	ay = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = az
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = az
	Fn1161(m, b+1680, b+1120, b+1104)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dD
W:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aA
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aA
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dH
	Fn1202(m, b+1808, b+1088, b+1072)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if bY == 0 {
		goto X
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dL
	Fn1565(m, b+1792, b+1056, 4392, b+1040, 1161944, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
b:
	if n != 7 {
		goto Y
	}
	gn = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(gn) == 0 {
		goto v
	}
Y:
	et = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eu
	ce = Fn2630(m, b+672, 2784, 6)
	a = m.M
	if ce == 0 {
		goto w
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ew
	Fn2649(m, b+1680, b+656, 4392, 1162232)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ey
	Z = Fn2644(m, b+640, b+624)
	a = m.M
	if Z != 2 {
		aa = Z
		goto Z
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eC
	cg = Fn1037(m, b+608, b+592)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aa = cg
Z:
	if aa == 0 {
		goto w
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eG
	Fn2649(m, b+1680, b+576, 4392, 1162448)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	Fn779(m, b+1792, b+560)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eK
	Fn784(m, b+1840, b+544, b+528)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
j:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fc
	bn = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if o == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	ac = base.B2i32(o == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bn) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(ac)
	if ac != 1 {
		goto ab
	}
aa:
	aY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.B2i32(aY == 0) == 0 {
		goto ac
	}
	bo = float64(0)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bo
ab:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = H
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fd
	if 1 < uint64(H+-1) {
		goto ae
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto x
	}
k:
	if o != 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 0
y:
	K = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if K == 0 {
		goto d
	}
	if K != 7 {
		goto ag
	}
	gu = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(gu) == 0 {
		goto d
	}
ag:
	q = base.I32_wrap_i64(K)
	if q == 33 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	cF = base.B2i32(q != 6)
	if q != 6 {
		goto ai
	}
	by = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = by
	if cF == 0 {
		goto d
	}
	switch q + -2 {
	case 0, 3:
		goto d
	default:
	}
ak:
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f2
	Fn779(m, b+1824, b+160)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if A < 6 {
		goto l
	}
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gx) == 0) != 0 {
		goto l
	}
	if A|128 == 195 {
		goto l
	}
	a9 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ba
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	Fn1161(m, b+1680, b+144, b+128)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f6
al:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ga
	Fn1202(m, b+1680, b+112, b+96)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gc
	cU = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if cU == 0 {
		goto am
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	Fn1565(m, b+1776, b+80, 320, b+64, 1162736, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
an:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	m.G0 = b + 3920
	return
a:
	return
H:
	Fn2538(m, 42, 67144)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c9
	Fn2649(m, b+1824, b+1328, 93152, 1161728)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = as
	at = 4679517089768144896
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aq
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = da
	Fn1716(m, b+1680, b+1312, b+1296, b+1280)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dd
	goto R
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if p != 6 {
		goto ao
	}
	bf = float64(0)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bf
	if p == 6 {
		goto c
	}
	switch p + -2 {
	case 0, 3:
		goto c
	default:
		goto Q
	}
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(O+bJ)))
	if g == 0 {
		ao = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn2519(m, c+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
N:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto s
M:
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c3
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	gj = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gj))
	goto s
O:
	be = float64(0)
	goto P
ao:
	bf = float64(1)
	goto ap
am:
	Fn2538(m, 42, 67144)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2538(m, 42, 67144)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn2538(m, 42, 67144)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn2538(m, 42, 67144)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2538(m, 42, 67144)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aU == 0 {
		goto z
	}
	if aU != 7 {
		goto at
	}
	gp = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(gp) == 0 {
		goto z
	}
at:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eW
	Fn779(m, b+1808, b+464)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e0
	Fn784(m, b+1840, b+448, b+432)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto j
t:
	eg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eh
	Y = Fn2630(m, b+784, 89184, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if Y != 0 {
		goto au
	}
	bj = float64(1)
av:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bj
	if Y != 0 {
		goto aw
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ej
	ca = Fn2630(m, b+768, 89344, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if ca != 0 {
		goto ax
	}
	bk = float64(1)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bk
aw:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = C
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ek
	if 1 < uint64(C+-1) {
		goto az
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto m
	}
A:
	if n == 0 {
		goto v
	}
	goto b
T:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dN
	Fn2649(m, b+1680, b+1024, 4392, 1162016)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aC
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dP
	Fn779(m, b+1824, b+1008)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if v < 6 {
		goto n
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gl) == 0) != 0 {
		goto n
	}
	if v|128 == 195 {
		goto n
	}
	aE = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aF
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aF
	Fn1161(m, b+1680, b+992, b+976)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dT
aA:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aG
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aG
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dX
	Fn1202(m, b+1600, b+960, b+944)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	s = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if aJ != 1 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	U = base.B2i32(aI != 1) | base.F64_ne(r, s)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(U)
	if U != 0 {
		goto f
	}
	goto b
i:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dF
	goto W
n:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dV
	goto aA
f:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d5
	Fn779(m, b+1760, b+896)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if w < 6 {
		goto o
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gm) == 0) != 0 {
		goto o
	}
	if w|128 == 195 {
		goto o
	}
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aK
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d7
	aL = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aK
	Fn1161(m, b+1744, b+880, b+864)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
aC:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aM
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aM
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eb
	Fn1202(m, b+1728, b+848, b+832)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if b8 == 0 {
		goto as
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ef
	Fn1565(m, b+1680, b+816, 4392, b+800, 1162088, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aB:
	V = base.I32_wrap_i64(aI)
	W = base.I32_wrap_i64(aJ)
	if W&-129 != 67 {
		goto aD
	}
	if V&-129 == 67 {
		goto aE
	}
aD:
	if W == V {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4607182418800017408
	goto f
aE:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d1
	X = Fn2631(m, b+928, b+912)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	if X != 0 {
		goto aG
	}
	bi = float64(1)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bi
	if X != 0 {
		goto b
	}
	goto f
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	b4 = base.B2i32(base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(s))
	if base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(s) {
		goto aI
	}
	bh = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bh
	if base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(s) {
		goto f
	}
	goto b
aI:
	bh = float64(1)
	goto aJ
aG:
	bi = float64(0)
	goto aH
o:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d9
	goto aC
au:
	bj = float64(0)
	goto av
ax:
	bk = float64(0)
	goto ay
m:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eq
	Fn2649(m, b+1680, b+736, 93152, 1162160)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = E
	aO = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = D
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = er
	Fn1716(m, b+1680, b+720, b+704, b+688)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto A
az:
	if C == 0 {
		goto m
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = em
	cb = Fn2524(m, b+752)
	a = m.M
	if cb != 0 {
		goto A
	}
	goto m
w:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eO
	Fn779(m, b+1808, b+512)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eS
	Fn784(m, b+1840, b+496, b+480)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto j
z:
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aV != 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 0
B:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fa
	goto j
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	gq = *(*float64)(unsafe.Add(a, uint32(l5)))
	ab = base.B2i32(aV != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gq) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(ab)
	if ab != 1 {
		goto B
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e4
	Fn2649(m, b+1680, b+416, 93152, 1162520)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	aW = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e5
	Fn1716(m, b+1680, b+400, b+384, b+368)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e8
	goto B
ac:
	gr = *(*float64)(unsafe.Add(a, uint32(l7)))
	bo = base.F64_convert_i32_u(base.B2i32(aY != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gr) != 0))
	goto ad
x:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fh
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(aZ+-1) {
		goto aL
	}
	br = *(*float64)(unsafe.Add(a, uint32(l7)))
	bs = float64(0)
	x = base.F64_gt(br, bs) | base.F64_lt(br, bs)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_s(x)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if ct == 0 {
		goto ar
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fn
	Fn1565(m, b+1680, b+320, 92872, b+304, 1162592, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fp
	goto k
ae:
	if H == 0 {
		goto k
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ff
	cr = Fn2524(m, b+352)
	a = m.M
	if cr == 0 {
		goto k
	}
	goto x
aL:
	if base.B2i32(aZ == 0) != 0 {
		x = 0
		goto C
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fj
	cs = Fn2524(m, b+336)
	a = m.M
	x = cs
	goto C
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	ad = base.B2i32(o != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bn) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(ad)
	if ad != 1 {
		goto y
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fs
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = I
	if 1 < uint64(I+-1) {
		goto aM
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l6)))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto D
	}
p:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = J
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fD
	if 1 < uint64(J+-1) {
		goto aN
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto E
	}
q:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if cD == 0 {
		goto aq
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fJ
	Fn1565(m, b+1680, b+224, 93936, b+208, 1162664, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fL
	goto y
D:
	ae = base.I32_wrap_i64(o)
	if ae != 33 {
		goto aO
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fw
	k = b + 1504
	cw = 0
	cx = m.G0
	d = cx - 48
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	gs = *(*float64)(unsafe.Add(a, uint32(b+272)))
	y = af + base.I32_trunc_sat_f64_u(gs)
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if cy == cw {
		goto aP
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cz != 0 {
		goto aQ
	}
aP:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a0
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
	fx = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fx
	ag = base.I32_wrap_i64(a2)
	if ag == 33 {
		goto aR
	}
	if ag != 6 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665131079630323712
F:
	m.G0 = d + 48
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fB
	cB = Fn2630(m, b+256, 7648, 8)
	a = m.M
	ah = base.B2i32(cB == 0)
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ah)
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a3
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fC
	goto p
aM:
	if I == 0 {
		goto p
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fu
	cv = Fn2524(m, b+288)
	a = m.M
	if cv == 0 {
		goto p
	}
	goto D
aO:
	ah = base.B2i32(ae != 6)
	goto aT
aQ:
	cA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(af+cA)))
	if h == 0 {
		a1 = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = a1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = a1
		goto g
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto g
	}
	if h&4398046511104 != 0 {
		Fn2519(m, d+32, h)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
aS:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665148671816368128
	goto F
aR:
	fy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fz
	Fn1317(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	gt = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gt))
	goto F
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	if base.I32_wrap_i64(o) != 5 {
		goto aU
	}
	bx = float64(0)
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = bx
	goto q
aN:
	if J == 0 {
		goto q
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fF
	cC = Fn2524(m, b+240)
	a = m.M
	if cC == 0 {
		goto q
	}
	goto E
aU:
	bx = float64(1)
	goto aV
d:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fW
	Fn2649(m, b+1680, b+48, 93152, 1162808)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = L
	a7 = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fX
	Fn1716(m, b+1680, b+32, b+16, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto an
ah:
	fM = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fN
	l = b + 1488
	cG = 0
	cH = m.G0
	e = cH - 48
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*float64)(unsafe.Add(a, uint32(b+192)))
	z = ai + base.I32_trunc_sat_f64_u(gv)
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if cI == cG {
		goto aW
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cJ != 0 {
		goto aX
	}
aW:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a4
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6
	fO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fO
	aj = base.I32_wrap_i64(a6)
	if aj == 33 {
		goto aY
	}
	if aj != 6 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
G:
	m.G0 = e + 48
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fS
	ak = Fn2630(m, b+176, 7648, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if ak != 0 {
		goto a0
	}
	bz = float64(1)
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bz
	if ak == 0 {
		goto ak
	}
	goto d
ai:
	by = float64(1)
	goto aj
aX:
	cK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ai+cK)))
	if i == 0 {
		a5 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = a5
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = a5
		goto h
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto h
	}
	if i&4398046511104 != 0 {
		Fn2519(m, e+32, i)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
aZ:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto G
aY:
	fP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fQ
	Fn1317(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	gw = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gw))
	goto G
a0:
	bz = float64(0)
	goto a1
l:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f8
	goto al
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cA, b, cB, cC, cD, cE, cF, cG, ag, ah, cH, ai, aj, ak, cI, F int32
	var cJ, al, u, cK, cL, am, cM, cN, an, cO, cP, cQ, cR, cS, ao, ap int32
	var cT, aq, ar, as, cU, cV, at, au, cW, x, cX, av, aw, cY, y, cZ int32
	var c0, ax, ay, c1, z, c2, c3, az, v, c4, c5, c6, c7, aA, c8, c9 int32
	var aB, da, db, dc, dd, de, aC, aD, df, aE, aF, aG, dg, G, aH, aI int32
	var dh, A, di, dj, g, dk, dl, dm, dn, do, dp, aJ, dq, dr, ds, aK int32
	var dt, aL, aM, du, dv, dw, dx, dy, aN, aO, aP, dz, aQ, aR, aS, dA int32
	var H, aT, aU, dB, B, dC, f, dD, dE, dF, dG, dH, dI, aV, dJ, dK int32
	var dL, aW, dM, aX, aY, dN, dO, dP, dQ, aZ, dR, a0, a1, dS, dT, w int32
	var dU, h, a2, a3, dV, C int32
	var c, dW, dX, a4, a5, dY, dZ, d0, d1, d2, d3, d4, d5, a6, d6, d7 int64
	var I, d8, d9, ea, a7, eb, ec, ed, ee, ef, eg, a8, eh, ei, ej, ek int64
	var el, em, a9, en, eo, ba, bb, ep, bc, bd, eq, er, es, et, eu, ev int64
	var ew, ex, ey, J, be, ez, eA, eB, eC, eD, eE, eF, eG, bf, bg, eH int64
	var eI, eJ, eK, K, eL, eM, eN, eO, eP, eQ, eR, bh, bi, eS, eT, eU int64
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, L, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, bj, fc, bk, fd, fe, ff, fg, fh, fi, N, fj, fk, fl, fm int64
	var fn, fo, fp, bl, bm, fq, bn, bo, fr, bp, bq, fs, ft, fu, fv, fw int64
	var fx, fy, br, fz, fA, bs, fB, bt, bu, fC, fD, fE, fF, bv, O, fG int64
	var bw, fH, fI, bx, fJ, fK, fL, fM, fN, fO, d, P, by, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, bz, fZ, f0, bA, bB, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, bC, gb, gc, bD, bE, gd, ge, gf, gg, bF int64
	var gh, gi, gj, gk, gl, gm, e, bG, bH, gn, gp, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, gC, bI, bJ, gD, gE, bK, gF, gG, gH int64
	var gI, gJ, gK, bL, n int64
	var gL, gM, j, bM, Q, bN, o, bO, R, bP, bQ, bR, gN, S, gO, bS float64
	var bT, bU, gP, gQ, k, bV, T, bW, p, bX, U, bY, gR, V, bZ, W float64
	var b0, b1, b2, b3, b4, b5, b6, b7, gS, X, gT, gU, gV, b8, b9, ca float64
	var i, gW, gX, l, cb, Y, cc, q, cd, Z, ce, cf, cg, ch, gY, ci float64
	var cj, D, aa, ck, E, cl, cm, gZ, g0, g1, cn, r, co, ab, cp, s float64
	var cq, ac, cr, cs, ct, cu, cv, cw, ad, ae, cx, af, cy, g2, g3, g4 float64
	var g5, g6, g7, g8, g9, cz, ha, t float64
	_, _ = cK, c4
	cA = m.G0
	b = cA - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cB-(b+1664)) < 131073 {
		goto s
	}
	Fn937(m, b+1664)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
s:
	c = 0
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
	dW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dX
	Fn372(m, b+1648, l1, b+1232)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a4 = 4681838708570193920
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a5
	gL = *(*float64)(unsafe.Add(a, uint32(l2)))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a5
	Fn1544(m, b+1632, b+1216, -1202919206)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d0
	Fn2649(m, b+1616, b+1200, 103432, 1297304)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if dY == 1 {
		j = gL
		goto G
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d2
	Fn1035(m, b+1456, b+1184)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	j = gM
G:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
I:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if d3 == 1 {
		ai = b + 1616
		goto J
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d5
	Fn1035(m, b+1440, b+1168)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ai = b + 1440
J:
	o = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
L:
	if ak&ah == 0 {
		goto M
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(a6+-1) {
		goto N
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bR = float64(0)
	F = base.F64_gt(bQ, bR) | base.F64_lt(bQ, bR)
O:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(F)
	if F == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if cJ != 7 {
		goto P
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gN) == 0 {
		goto t
	}
P:
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = base.I32_trunc_sat_f64_u(S)
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u = base.I32_wrap_i64(I)
	cK = base.B2i32(u&-129 == 67)
u:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d9
	Fn2649(m, b+1456, b+1136, 87584, 1297376)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if ea != 1 {
		goto b
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_ne(gO, float64(7)) != 0 {
		goto b
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if a7 != 1 {
		goto Q
	}
	if I != 1 {
		goto e
	}
	if base.F64_ne(bS, S) != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4607182418800017408
i:
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
j:
	m.G0 = b + 3712
	return
a:
	return
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ag = 0
		goto R
	}
	bM = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bM)), j)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto S
	}
	bN = Q
T:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
R:
	ah = ag
	goto I
S:
	bN = base.F64_add(Q, bM)
	goto T
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aj = 0
		goto U
	}
	bO = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bO)), o)
	if base.F64_lt(R, float64(0)) != 0 {
		goto V
	}
	bP = R
W:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bP))
U:
	ak = aj
	goto L
V:
	bP = base.F64_add(R, bO)
	goto W
M:
	ba = 4681838708570193920
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bb
	gP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	Fn1544(m, b+1456, b+1024, -1202919206)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	Fn2649(m, b+1456, b+1008, 103400, 1297592)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = er
	if ep == 1 {
		k = gP
		goto X
	}
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = et
	Fn1035(m, b+1456, b+992)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	k = gQ
X:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
Z:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if eu == 1 {
		aq = b + 1616
		goto aa
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ew
	Fn1035(m, b+1440, b+976)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aq = b + 1440
aa:
	p = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
ac:
	if as&ap == 0 {
		goto ad
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if cU != 7 {
		goto v
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gR) != 0 {
		goto v
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ey
	Fn2649(m, b+1456, b+800, 94616, 1297664)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = J
	V = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = V
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if be != 1 {
		goto ae
	}
	x = base.B2i32(J == 1) & base.F64_eq(bZ, V)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	W = base.F64_convert_i32_s(x)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = W
	b0 = float64(0)
	if base.F64_gt(W, b0)|base.F64_lt(W, b0) != 0 {
		goto af
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eG
	Fn2649(m, b+1568, b+752, 96968, 1297736)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l6)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if bg != 1 {
		goto ag
	}
	y = base.B2i32(bf == 1) & base.F64_eq(b1, b2)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_s(y)
af:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = K
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eL
	if 1 < uint64(K+-1) {
		goto ah
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto m
	}
w:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eX
	goto j
N:
	if a6 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l4))) = 0
		goto i
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d7
	cI = Fn2524(m, b+1152)
	a = m.M
	F = cI
	goto O
t:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto i
b:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = em
	Fn2649(m, b+1456, b+1040, 4488, 1297520)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a9
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bU
	if base.I32_wrap_i64(a9) != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(bU) != 0 {
		goto u
	}
	goto t
e:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eg
	Fn2649(m, b+1600, b+1088, 87624, 1297448)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if a8 != 1 {
		goto ai
	}
	if I != 1 {
		goto b
	}
	if base.F64_ne(bT, S) != 0 {
		goto b
	}
	goto f
Q:
	am = base.I32_wrap_i64(a7)
	if am&-129 != 67 {
		goto aj
	}
	if u&-129 == 67 {
		goto ak
	}
aj:
	if am != u {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bS) != al {
		goto e
	}
	goto f
ak:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ee
	cM = Fn2631(m, b+1120, b+1104)
	a = m.M
	if cM != 0 {
		goto f
	}
	goto e
ai:
	an = base.I32_wrap_i64(a8)
	if an&-129 != 67 {
		goto al
	}
	if u&-129 == 67 {
		goto am
	}
al:
	if an != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bT) == al {
		goto f
	}
	goto b
am:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ek
	cO = Fn2631(m, b+1072, b+1056)
	a = m.M
	if cO == 0 {
		goto b
	}
	goto f
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ao = 0
		goto an
	}
	bV = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bV)), k)
	if base.F64_lt(T, float64(0)) != 0 {
		goto ao
	}
	bW = T
ap:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
an:
	ap = ao
	goto Z
ao:
	bW = base.F64_add(T, bV)
	goto ap
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ar = 0
		goto aq
	}
	bX = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bX)), p)
	if base.F64_lt(U, float64(0)) != 0 {
		goto ar
	}
	bY = U
as:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bY))
aq:
	as = ar
	goto ac
ar:
	bY = base.F64_add(U, bX)
	goto as
ad:
	bn = 4681838708570193920
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bo
	gW = *(*float64)(unsafe.Add(a, uint32(l2)))
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	Fn1544(m, b+1456, b+640, -1202919206)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	Fn2649(m, b+1456, b+624, 103544, 1298240)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ft
	if fr == 1 {
		l = gW
		goto at
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fv
	Fn1035(m, b+1456, b+608)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	l = gX
at:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
av:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if fw == 1 {
		aE = b + 1616
		goto aw
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fy
	Fn1035(m, b+1440, b+592)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aE = b + 1440
aw:
	q = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
ay:
	if aG&aD == 0 {
		goto az
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(br+-1) {
		goto aA
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cg = float64(0)
	G = base.F64_gt(cf, cg) | base.F64_lt(cf, cg)
x:
	ch = base.F64_convert_i32_s(G)
	*(*float64)(unsafe.Add(a, uint32(l3))) = ch
	bs = 2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bs
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bs
	gY = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_eq(gY, float64(0)) != 0 {
		E = ch
		goto aB
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ci = *(*float64)(unsafe.Add(a, uint32(l4)))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if bu != 1 {
		goto aC
	}
	A = base.B2i32(bt == 1) & base.F64_eq(cj, ci)
n:
	bv = 2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bv
	D = base.F64_convert_i32_s(A)
	*(*float64)(unsafe.Add(a, uint32(l3))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bv
	aa = float64(0)
	if base.F64_gt(D, aa)|base.F64_lt(D, aa) != 0 {
		goto aD
	}
	ck = float64(1)
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ck
	E = D
aB:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = O
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fG
	if 1 < uint64(O+-1) {
		goto aF
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto y
	}
	t = E
	n = 2
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	goto j
v:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e1
	Fn834(m, b+1456, b+960)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l3))) = e3
	b7 = float64(0)
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if c3 != 7 {
		goto aG
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gS) == 0 {
		i = b7
		goto c
	}
aG:
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = base.I32_trunc_sat_f64_u(X)
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	v = base.I32_wrap_i64(L)
	c4 = base.B2i32(v&-129 == 67)
z:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e5
	Fn2649(m, b+1456, b+944, 87584, 1297880)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if e6 != 1 {
		goto aH
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_eq(gT, float64(5)) != 0 {
		goto A
	}
aH:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e8
	Fn2649(m, b+1600, b+928, 87584, 1297952)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if e9 != 1 {
		goto aI
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_eq(gU, float64(3)) != 0 {
		goto A
	}
aI:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fb
	Fn2649(m, b+1456, b+912, 87584, 1298024)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bj
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fc
	if bj != 1 {
		goto d
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_ne(gV, float64(27)) != 0 {
		goto d
	}
A:
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if bk != 1 {
		goto aJ
	}
	if L != 1 {
		goto h
	}
	if base.F64_ne(b8, X) != 0 {
		goto h
	}
	i = float64(1)
c:
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = i
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bm
	goto j
ae:
	at = base.I32_wrap_i64(J)
	au = base.I32_wrap_i64(be)
	if au&-129 != 67 {
		goto aK
	}
	if at&-129 == 67 {
		ez = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = ez
		eA = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = eA
		eB = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = eC
		cW = Fn2631(m, b+784, b+768)
		a = m.M
		x = cW
		goto k
	}
aK:
	if au != at {
		x = 0
		goto k
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(bZ) == base.I32_trunc_sat_f64_u(V))
	goto k
ag:
	av = base.I32_wrap_i64(bf)
	aw = base.I32_wrap_i64(bg)
	if aw&-129 != 67 {
		goto aL
	}
	if av&-129 == 67 {
		eH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = eH
		eI = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = eI
		eJ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = eJ
		eK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = eK
		cY = Fn2631(m, b+736, b+720)
		a = m.M
		y = cY
		goto l
	}
aL:
	if aw != av {
		y = 0
		goto l
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(b2))
	goto l
m:
	eO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eR
	Fn2649(m, b+1552, b+688, 88072, 1297808)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l6)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if bi != 1 {
		goto aM
	}
	z = base.B2i32(bh == 1) & base.F64_eq(b5, b6)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(z)
	goto w
ah:
	if K == 0 {
		goto m
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eN
	cZ = Fn2524(m, b+704)
	a = m.M
	if cZ != 0 {
		goto w
	}
	goto m
aM:
	ax = base.I32_wrap_i64(bh)
	ay = base.I32_wrap_i64(bi)
	if ay&-129 != 67 {
		goto aN
	}
	if ax&-129 == 67 {
		eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = eS
		eT = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = eT
		eU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = eU
		eV = *(*int64)(unsafe.Add(a, uint32(b)+1560))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = eV
		c1 = Fn2631(m, b+672, b+656)
		a = m.M
		z = c1
		goto o
	}
aN:
	if ay != ax {
		z = 0
		goto o
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(b5) == base.I32_trunc_sat_f64_u(b6))
	goto o
aO:
	i = b7
	goto c
d:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fp
	Fn2649(m, b+1456, b+816, 4488, 1298168)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bl
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ca
	if base.I32_wrap_i64(bl) != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(ca) != 0 {
		goto z
	}
	goto aO
h:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fi
	Fn2649(m, b+1456, b+864, 87624, 1298096)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = N
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fj
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if N != 1 {
		goto aP
	}
	if L != 1 {
		goto d
	}
	if base.F64_ne(b9, X) != 0 {
		goto d
	}
	i = float64(1)
	goto c
aJ:
	aA = base.I32_wrap_i64(bk)
	if aA&-129 != 67 {
		goto aQ
	}
	if v&-129 == 67 {
		goto aR
	}
aQ:
	if aA != v {
		goto h
	}
	if base.I32_trunc_sat_f64_u(b8) != az {
		goto h
	}
	i = float64(1)
	goto c
aR:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fg
	c8 = Fn2631(m, b+896, b+880)
	a = m.M
	if c8 == 0 {
		goto h
	}
	i = float64(1)
	goto c
aP:
	aB = base.I32_wrap_i64(N)
	if aB&-129 != 67 {
		goto aS
	}
	if v&-129 == 67 {
		goto aT
	}
aS:
	if aB != v {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b9) != az {
		goto d
	}
	i = float64(1)
	goto c
aT:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fn
	da = Fn2631(m, b+848, b+832)
	a = m.M
	if da == 0 {
		goto d
	}
	i = float64(1)
	goto c
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aC = 0
		goto aU
	}
	cb = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cb)), l)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aV
	}
	cc = Y
aW:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
aU:
	aD = aC
	goto av
aV:
	cc = base.F64_add(Y, cb)
	goto aW
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aF = 0
		goto aX
	}
	cd = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cd)), q)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto aY
	}
	ce = Z
aZ:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
aX:
	aG = aF
	goto ay
aY:
	ce = base.F64_add(Z, cd)
	goto aZ
B:
	t = float64(0)
	n = 2
	goto g
az:
	bA = 4681838708570193920
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bB
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	Fn1544(m, b+1584, b+320, -1202919206)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f4
	Fn2649(m, b+1568, b+304, 103576, 1298600)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if f5 == 1 {
		aN = b + 1600
		goto a0
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f7
	Fn1035(m, b+1456, b+288)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aN = b + 1456
a0:
	r = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a2:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if f8 == 1 {
		aQ = b + 1568
		goto a3
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ga
	Fn1035(m, b+1440, b+272)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aQ = b + 1440
a3:
	s = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto a4
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
a5:
	if aS&aP == 0 {
		goto B
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(bC+-1) {
		goto a6
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ct = float64(0)
	H = base.F64_gt(cs, ct) | base.F64_lt(cs, ct)
a7:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	cu = base.F64_convert_i32_s(H)
	*(*float64)(unsafe.Add(a, uint32(l3))) = cu
	if H == 0 {
		af = cu
		goto a8
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if bE != 1 {
		goto a9
	}
	B = base.B2i32(bD == 1) & base.F64_eq(cw, cv)
p:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	ad = base.F64_convert_i32_s(B)
	*(*float64)(unsafe.Add(a, uint32(l3))) = ad
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 0 {
		goto ba
	}
	cx = float64(1)
bb:
	af = cx
a8:
	cy = float64(0)
	if base.F64_gt(af, cy)|base.F64_lt(af, cy) != 1 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	f = dC + l1
	g2 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = g2
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bF
	gh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gh
	Fn839(m, l3, b+208, b+192, b+176)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dE != 7 {
		goto C
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(g3) != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
q:
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bL
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	t = ha
	n = bL
	goto g
aA:
	if base.B2i32(br == 0) != 0 {
		G = 0
		goto x
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fA
	dg = Fn2524(m, b+576)
	a = m.M
	G = dg
	goto x
aC:
	aH = base.I32_wrap_i64(bt)
	aI = base.I32_wrap_i64(bu)
	if aI&-129 != 67 {
		goto bc
	}
	if aH&-129 == 67 {
		fC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = fE
		fF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = fF
		dh = Fn2631(m, b+560, b+544)
		a = m.M
		A = dh
		goto n
	}
bc:
	if aI != aH {
		A = 0
		goto n
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(cj) == base.I32_trunc_sat_f64_u(ci))
	goto n
aD:
	ck = aa
	goto aE
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(l1)
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	g = dj + l1
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bx
	gZ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gZ
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	Fn839(m, l3, b+512, b+496, b+480)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dl != 7 {
		goto bd
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(g0) == 0 {
		goto B
	}
bd:
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fO
	g1 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = g1
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[25]))
	do = Fn2518(m, dm, 6)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = do + dp
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dn + 133
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = P
	by = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Fn833(m, b+1456, b+464, l1, b+448, b+432, b+416, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bz
	cn = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = cn
	dr = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+80)) = uint8(dr)
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = 0
	ds = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if aK == ds {
		goto D
	}
	if uint32(l1) < uint32(aK) {
		goto be
	}
	dt = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = int32(uint32(l1) >> 5)
	aM = dt + aL&134217472 + aL&224
	fZ = *(*int64)(unsafe.Add(a, uint32(aM)))
	f0 = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if fZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(f0^-1) == 0 {
		goto D
	}
be:
	du = *(*int32)(unsafe.Add(a, _consts[4]))
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(l1)>>9)))) = uint8(dv)
D:
	t = base.F64_convert_i32_u(base.B2i32(bz != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cn) != 0))
	n = P
	goto g
aF:
	bw = 2
	if O == 0 {
		t = E
		n = bw
		goto g
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fI
	di = Fn2524(m, b+528)
	a = m.M
	if di == 0 {
		t = E
		n = bw
		goto g
	}
	goto y
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aO = 0
		goto bf
	}
	co = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), co)), r)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bg
	}
	cp = ab
bh:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
bf:
	aP = aO
	goto a2
bg:
	cp = base.F64_add(ab, co)
	goto bh
a4:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aR = 0
		goto bi
	}
	cq = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cq)), s)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bj
	}
	cr = ac
bk:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cr))
bi:
	aS = aR
	goto a5
bj:
	cr = base.F64_add(ac, cq)
	goto bk
a6:
	if bC == 0 {
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l3))) = 0
		goto q
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gc
	dA = Fn2524(m, b+256)
	a = m.M
	H = dA
	goto a7
a9:
	aT = base.I32_wrap_i64(bD)
	aU = base.I32_wrap_i64(bE)
	if aU&-129 != 67 {
		goto bl
	}
	if aT&-129 == 67 {
		gd = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = gd
		ge = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = ge
		gf = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = gf
		gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = gg
		dB = Fn2631(m, b+240, b+224)
		a = m.M
		B = dB
		goto p
	}
bl:
	if aU != aT {
		B = 0
		goto p
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(cw) == base.I32_trunc_sat_f64_u(cv))
	goto p
ba:
	cx = ae
	goto bb
C:
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gm
	g4 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = g4
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[25]))
	dH = Fn2518(m, dF, 6)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = dH + dI
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dG + 133
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	bG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bG
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn833(m, b+1456, b+160, l1, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gy
	g5 = *(*float64)(unsafe.Add(a, uint32(f)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = g5
	dK = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+80)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = 0
	dL = 0
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	if aW == dL {
		goto E
	}
	if uint32(l1) < uint32(aW) {
		goto bm
	}
	dM = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = int32(uint32(l1) >> 5)
	aY = dM + aX&134217472 + aX&224
	gz = *(*int64)(unsafe.Add(a, uint32(aY)))
	gA = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	if gz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gA^-1) == 0 {
		goto E
	}
bm:
	dN = *(*int32)(unsafe.Add(a, _consts[4]))
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(l1)>>9)))) = uint8(dO)
E:
	dP = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+96)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = 0
	dQ = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	if aZ == dQ {
		goto F
	}
	if uint32(l1) < uint32(aZ) {
		goto bn
	}
	dR = *(*int32)(unsafe.Add(a, _consts[3]))
	a0 = int32(uint32(l1) >> 5)
	a1 = dR + a0&134217472 + a0&224
	gB = *(*int64)(unsafe.Add(a, uint32(a1)))
	gC = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	if gB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gC^-1) == 0 {
		goto F
	}
bn:
	dS = *(*int32)(unsafe.Add(a, _consts[4]))
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(l1)>>9)))) = uint8(dT)
F:
	bI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gE
	w = b + 16
	dU = m.G0
	h = dU - 32
	m.G0 = h
	bK = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if bK != 1 {
		goto bo
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g6 = *(*float64)(unsafe.Add(a, uint32(w)))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)))
	C = base.B2i32(gF == 1) & base.F64_eq(g6, g7)
r:
	m.G0 = h + 32
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	if C != 0 {
		goto bp
	}
	cz = float64(1)
bq:
	*(*float64)(unsafe.Add(a, uint32(l3))) = cz
	goto q
bo:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a3 = base.I32_wrap_i64(bK)
	if a3&-129 != 67 {
		goto br
	}
	if a2&-129 == 67 {
		gG = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = gG
		gH = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(h))) = gI
		gJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = gJ
		dV = Fn2631(m, h+16, h)
		a = m.M
		C = dV
		goto r
	}
br:
	if a3 != a2 {
		C = 0
		goto r
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(w)))
	g9 = *(*float64)(unsafe.Add(a, uint32(b)))
	C = base.B2i32(base.I32_trunc_sat_f64_u(g8) == base.I32_trunc_sat_f64_u(g9))
	goto r
bp:
	cz = float64(0)
	goto bq
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cn, b, co, cp, ao, K, cq, cr, e, aE, ap, cs, ct, cu, aF, cv int32
	var aG, g, aH, aI, aq, W, cw, cx, cy, cz, O, cA, aJ, X, aK, F int32
	var aL, Y, cB, Z, ar, cC, aM, aN, aO, cD, cE, aP, aQ, cF, aR, cG int32
	var aS, cH, aT, cI, aa, cJ, ab, as, cK, aU, aV, aW, cL, cM, q, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, r, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, aX, ac, dn, ad, at, do, aY, aZ, a0, dp, dq, s int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, t, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, G, c, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, a1, a2, a3, au, ae, ey, ez, eA int32
	var P, af, a4, eB, a5, eC, av, a6, a7, eD, eE, a8, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, u, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, v, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, Q, L, fR, w, a9, ba, fS, ag int32
	var x, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, y, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, R, N, gs, z, bb, bc, gt, ah, gu, gv, gw, A int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, B, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, C, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, bd, H, hs, ht, hu int32
	var be, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var d, bf, hH, hI, bg, I, bh, bi, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, bj, bk, hS, hT, hU, bl, f, bm, hV, hW, hX, hY, hZ, h0, h1 int64
	var bn, h2, h3, h4, h5, bo, bp, o, ai, bq, br, h6, bs, h7, h8, bt int64
	var bu, h9, ia, ib, aw, ic, id, ie, ig, ih, ii, ij, bv, bw, bx, by int64
	var ik, ax, il, im, in, bz, bA, io, ip, iq, bB, l, ay, ir, is, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, aj, bK, D, bL, bM, bN, it, i, iu int64
	var iv, iw, ix, iy, bO, iz, iA, iB, iC, iD, iE, iF, iG, bP, iH, j int64
	var S, iI, bQ, iJ, iK, az, bR, iL, iM, bS, iN, iO, iP, iQ, iR, bT int64
	var bU, iS, iT, iU, iV, bV, bW, bX, bY, bZ, iW, iX, iY, iZ, i0, i1 int64
	var i2, b0, b1, i3, i4, i5, i6, i7, i8, b2, i9, aA, aB, ja, jb, jc int64
	var jd, b3, je, jf, b4, jg, T, k, jh, ji, U, J, jj, jk, jl, jm int64
	var jn, jo, b5, b6, jp, b7, jq, jr, js, jt, ju, jv, jw, jx, jy, b8 int64
	var b9, ca, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int64
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, cb int64
	var j4, j5, aC, cc, j6, j7, j8, j9, ka, kb, E, cd, ce, cf, cg, kc float64
	var kd, ch, ci, ak, p, ke, n, kf, kg, kh, ki, kj, kk, kl, km, kn float64
	var ko, aD, cj, ck, al, am, h, cl, V, kp, cm, an float64
	_, _, _ = gR, g8, hb
	cn = m.G0
	b = cn - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(co-(b+1856)) < 131073 {
		goto s
	}
	Fn937(m, b+1856)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
s:
	d = 0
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
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ao = base.I32_wrap_i64(bf)
	if ao != 33 {
		goto U
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hI
	K = b + 1648
	cq = 0
	cr = m.G0
	e = cr - 48
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	j4 = *(*float64)(unsafe.Add(a, uint32(b+1248)))
	ap = aE + base.I32_trunc_sat_f64_u(j4)
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cs == cq {
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if ct != 0 {
		goto W
	}
V:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bg
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bg
d:
	bi = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bi
	hJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hJ
	aF = base.I32_wrap_i64(bi)
	if aF == 33 {
		goto X
	}
	if aF != 6 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665131079630323712
t:
	m.G0 = e + 48
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hN
	cv = Fn2630(m, b+1232, 7664, 6)
	a = m.M
	aC = base.F64_convert_i32_s(cv)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = aC
	if base.F64_ne(aC, float64(0)) != 0 {
		goto aa
	}
	aG = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[20]))))
	aq = aH * 12
	W = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21])))
	cw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22])))
	if uint32(cw) <= uint32(W) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[21]))) = W + aI
	cx = *(*int32)(unsafe.Add(a, _consts[23]))
	cy = 72
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(W)>>4)))) = uint8(cy)
	O = W
ac:
	cA = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	X = aJ + O
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	aK = O + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	base.MemoryFill(m, aJ+aK, int32(0), int32(32))
	F = g + O
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 72
	cc = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = cc
	j6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hO == 7 {
		goto ad
	}
	Y = aL
ae:
	if Y == 0 {
		Z = aG
		goto af
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(g+Y)+6)))
	Z = cB
af:
	if Z == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+Z<<2&28)+uint32(_consts[44])))
	if int32(uint32(ar)>>16) != Z {
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+Y)+12))
	aM = g + cC
	aN = ar & 65535
	aO = aN << 3
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hP
	j7 = *(*float64)(unsafe.Add(a, uint32(aM+aO+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = j7
ag:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bj
	Fn2649(m, b+1824, b+1200, 87640, 1299032)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(l1)
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hT
	aP = g + l1
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[45]))))
	j8 = *(*float64)(unsafe.Add(a, uint32(aP)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hU
	aQ = 0
	cF = *(*int32)(unsafe.Add(a, _consts[25]))
	aR = Fn2518(m, aQ, 6)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = aR + cG
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cF + 133
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(aR)
	bl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bl
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	Fn833(m, b+1488, b+1184, l1, b+1168, b+1152, b+1136, b+1120, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bn
	j9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aT = base.B2i32(bf&4294967295 != bn) | base.B2i32(base.I32_trunc_sat_f64_u(j9) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(aT)
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if cI != 0 {
		goto e
	}
	ka = *(*float64)(unsafe.Add(a, uint32(l3)))
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h2 == 7 {
		goto ah
	}
	aa = 0
ai:
	if aa == 0 {
		ab = aQ
		goto aj
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(g+aa)+6)))
	ab = cJ
aj:
	if ab == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+ab<<2&28)+uint32(_consts[47])))
	if int32(uint32(as)>>16) != ab {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g+aa)+12))
	aU = g + cK
	aV = as & 65535
	aW = aV << 3
	h3 = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = h3
	kb = *(*float64)(unsafe.Add(a, uint32(aU+aW+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = kb
ak:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bo
	Fn836(m, b+1712, l1, b+1024)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	ai = o & -129
	E = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if aT == 0 {
		goto al
	}
	if ai != 67 {
		goto w
	}
	q = base.I32_trunc_sat_f64_u(E)
	cN = *(*int32)(unsafe.Add(a, _consts[48]))
	if cN != q {
		goto am
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = cO
am:
	cP = *(*int32)(unsafe.Add(a, _consts[50]))
	if cP != q {
		goto an
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = cQ
an:
	cR = *(*int32)(unsafe.Add(a, _consts[52]))
	if cR != q {
		goto ao
	}
	cS = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = cS
ao:
	cT = *(*int32)(unsafe.Add(a, _consts[54]))
	if cT != q {
		goto ap
	}
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = cU
ap:
	cV = *(*int32)(unsafe.Add(a, _consts[56]))
	if cV != q {
		goto aq
	}
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = cW
aq:
	cX = *(*int32)(unsafe.Add(a, _consts[58]))
	if cX != q {
		goto ar
	}
	cY = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = cY
ar:
	cZ = *(*int32)(unsafe.Add(a, _consts[60]))
	if cZ != q {
		goto as
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = c0
as:
	c1 = *(*int32)(unsafe.Add(a, _consts[62]))
	if c1 != q {
		goto w
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = c2
w:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = o
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bq
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = br
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h6
	Fn1717(m, b+1792, b+928, b+912)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(bs+-1) {
		goto at
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		goto f
	}
x:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aw
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ic
	if 1 < uint64(aw+-1) {
		goto au
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		goto g
	}
	G = b + 1776
c:
	bB = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bB
	l = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = l
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	c = base.I32_trunc_sat_f64_u(ak)
	ay = l & -129
	if ay != 67 {
		goto av
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[48]))
	if d0 != c {
		goto aw
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = d1
aw:
	d2 = *(*int32)(unsafe.Add(a, _consts[50]))
	if d2 != c {
		goto ax
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = d3
ax:
	d4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if d4 != c {
		goto ay
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = d5
ay:
	d6 = *(*int32)(unsafe.Add(a, _consts[54]))
	if d6 != c {
		goto az
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = d7
az:
	d8 = *(*int32)(unsafe.Add(a, _consts[56]))
	if d8 != c {
		goto aA
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = d9
aA:
	ea = *(*int32)(unsafe.Add(a, _consts[58]))
	if ea != c {
		goto aB
	}
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = eb
aB:
	ec = *(*int32)(unsafe.Add(a, _consts[60]))
	if ec != c {
		goto aC
	}
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = ed
aC:
	ee = *(*int32)(unsafe.Add(a, _consts[62]))
	if ee != c {
		goto aD
	}
	ef = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = ef
aD:
	eg = *(*int32)(unsafe.Add(a, _consts[48]))
	if eg != c {
		goto aE
	}
	eh = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = eh
aE:
	ei = *(*int32)(unsafe.Add(a, _consts[50]))
	if ei != c {
		goto aF
	}
	ej = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = ej
aF:
	ek = *(*int32)(unsafe.Add(a, _consts[52]))
	if ek != c {
		goto aG
	}
	el = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = el
aG:
	em = *(*int32)(unsafe.Add(a, _consts[54]))
	if em != c {
		goto aH
	}
	en = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = en
aH:
	eo = *(*int32)(unsafe.Add(a, _consts[56]))
	if eo != c {
		goto aI
	}
	ep = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = ep
aI:
	eq = *(*int32)(unsafe.Add(a, _consts[58]))
	if eq != c {
		goto aJ
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = er
aJ:
	es = *(*int32)(unsafe.Add(a, _consts[60]))
	if es != c {
		goto aK
	}
	et = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = et
aK:
	eu = *(*int32)(unsafe.Add(a, _consts[62]))
	if eu != c {
		goto h
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = ev
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	iy = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iy
	Fn2649(m, b+1488, b+800, 87584, 1299248)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bO
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iz
	if bO != 1 {
		goto y
	}
	ke = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_ne(ke, float64(6)) != 0 {
		goto y
	}
	if ay != 67 {
		goto z
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if eJ != c {
		goto aL
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = eK
aL:
	eL = *(*int32)(unsafe.Add(a, _consts[50]))
	if eL != c {
		goto aM
	}
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eM
aM:
	eN = *(*int32)(unsafe.Add(a, _consts[52]))
	if eN != c {
		goto aN
	}
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = eO
aN:
	eP = *(*int32)(unsafe.Add(a, _consts[54]))
	if eP != c {
		goto aO
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = eQ
aO:
	eR = *(*int32)(unsafe.Add(a, _consts[56]))
	if eR != c {
		goto aP
	}
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = eS
aP:
	eT = *(*int32)(unsafe.Add(a, _consts[58]))
	if eT != c {
		goto aQ
	}
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = eU
aQ:
	eV = *(*int32)(unsafe.Add(a, _consts[60]))
	if eV != c {
		goto aR
	}
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = eW
aR:
	eX = *(*int32)(unsafe.Add(a, _consts[62]))
	if eX != c {
		goto z
	}
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = eY
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iA
	Fn838(m, l4, b, b+784)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iE
	Fn869(m, b+1488, b+768, b+752)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e1 == 0 {
		goto aS
	}
	iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
b:
	m.G0 = b + 3904
	return
a:
	return
U:
	aC = base.F64_convert_i32_u(base.B2i32(2 < uint32(ao&-5)) & base.B2i32(ao&-129 != 67))
	goto Z
W:
	cu = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	I = *(*int64)(unsafe.Add(a, uint32(aE+cu)))
	if I == 0 {
		bh = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bh
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bh
		goto d
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
		goto d
	}
	if I&4398046511104 != 0 {
		Fn2519(m, e+32, I)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto d
Y:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665148671816368128
	goto t
X:
	hK = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hL
	Fn1317(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	j5 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(j5))
	goto t
e:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(b3+-1) {
		goto aT
	}
	aD = float64(0)
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_gt(cj, aD)|base.F64_lt(cj, aD) == 1 {
		goto A
	}
	al = aD
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = al
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = b4
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jg
	T = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	am = *(*float64)(unsafe.Add(a, uint32(b)+1728))
aU:
	h = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	k = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	gR = base.B2i32(k&-129 != 67)
	if k&-129 != 67 {
		goto B
	}
	B = base.I32_trunc_sat_f64_u(h)
	gS = *(*int32)(unsafe.Add(a, _consts[48]))
	if gS != B {
		goto aV
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = gT
aV:
	gU = *(*int32)(unsafe.Add(a, _consts[50]))
	if gU != B {
		goto aW
	}
	gV = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = gV
aW:
	gW = *(*int32)(unsafe.Add(a, _consts[52]))
	if gW != B {
		goto aX
	}
	gX = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = gX
aX:
	gY = *(*int32)(unsafe.Add(a, _consts[54]))
	if gY != B {
		goto aY
	}
	gZ = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gZ
aY:
	g0 = *(*int32)(unsafe.Add(a, _consts[56]))
	if g0 != B {
		goto aZ
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = g1
aZ:
	g2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if g2 != B {
		goto a0
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = g3
a0:
	g4 = *(*int32)(unsafe.Add(a, _consts[60]))
	if g4 != B {
		goto a1
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = g5
a1:
	g6 = *(*int32)(unsafe.Add(a, _consts[62]))
	if g6 != B {
		goto B
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = g7
B:
	g8 = base.B2i32(1 < uint64(T+-1))
	if 1 < uint64(T+-1) {
		goto a2
	}
	cl = float64(0)
	if base.F64_gt(am, cl)|base.F64_lt(am, cl) != 1 {
		goto j
	}
	V = float64(-1)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = V
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = U
	hb = base.B2i32(k != U)
	if k != U {
		goto a3
	}
	if base.F64_ne(h, V) != 0 {
		goto k
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = h
	hG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hG == 0 {
		goto a5
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j3
	goto b
aa:
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = 72
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[20]))))
	au = a2 * 12
	ae = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
	ey = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[22])))
	if uint32(ey) <= uint32(ae) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21]))) = ae + a3
	ez = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(ez+int32(uint32(ae)>>4)))) = uint8(a1)
	P = ae
a7:
	af = ex + P
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	bD = 4648189804469551104
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	a4 = b + 144
	p = *(*float64)(unsafe.Add(a, uint32(a4)))
	bF = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto l
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a8
	}
	bH = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bH) {
		goto a9
	}
	bI = bH
ba:
	aj = bI
D:
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = eE + P
	*(*int32)(unsafe.Add(a, uint32(a8))) = 1
	if aj == 0 {
		goto bb
	}
	bK = aj
bc:
	*(*int64)(unsafe.Add(a, uint32(a8+eD)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = D
	bL = 4648189804469551104
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = D
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(P)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	it = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = it
	Fn831(m, b+1824, b+128, b+112, b+96, b+80)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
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
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iv
	Fn1018(m, b+1552, b+64, b+48, b+32, b+16)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = ix
	Fn2536(m, b)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cz = Fn2540(m, aI, 72)
	a = m.M
	O = cz
	goto ac
ad:
	Y = base.I32_trunc_sat_f64_u(j6)
	goto ae
u:
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hR
	Fn1559(m, b+1488, b+1216, 98344, 1298960)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto ag
ah:
	aa = base.I32_trunc_sat_f64_u(ka)
	goto ai
v:
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h5
	Fn1559(m, b+1488, b+1040, 98344, 1299104)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto ak
al:
	if ai != 67 {
		goto E
	}
	s = base.I32_trunc_sat_f64_u(E)
	dr = *(*int32)(unsafe.Add(a, _consts[48]))
	if dr != s {
		goto bd
	}
	ds = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = ds
bd:
	dt = *(*int32)(unsafe.Add(a, _consts[50]))
	if dt != s {
		goto be
	}
	du = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = du
be:
	dv = *(*int32)(unsafe.Add(a, _consts[52]))
	if dv != s {
		goto bf
	}
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = dw
bf:
	dx = *(*int32)(unsafe.Add(a, _consts[54]))
	if dx != s {
		goto bg
	}
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = dy
bg:
	dz = *(*int32)(unsafe.Add(a, _consts[56]))
	if dz != s {
		goto bh
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = dA
bh:
	dB = *(*int32)(unsafe.Add(a, _consts[58]))
	if dB != s {
		goto bi
	}
	dC = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = dC
bi:
	dD = *(*int32)(unsafe.Add(a, _consts[60]))
	if dD != s {
		goto bj
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = dE
bj:
	dF = *(*int32)(unsafe.Add(a, _consts[62]))
	if dF != s {
		goto E
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = dG
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = o
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bx
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = by
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ik
	Fn1717(m, b+1488, b+1008, b+992)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ax
	il = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = il
	if 1 < uint64(ax+-1) {
		goto bk
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) != 1 {
		goto m
	}
	G = b + 1792
	goto c
f:
	if ai != 67 {
		goto F
	}
	r = base.I32_trunc_sat_f64_u(E)
	c5 = *(*int32)(unsafe.Add(a, _consts[48]))
	if c5 != r {
		goto bl
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = c6
bl:
	c7 = *(*int32)(unsafe.Add(a, _consts[50]))
	if c7 != r {
		goto bm
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = c8
bm:
	c9 = *(*int32)(unsafe.Add(a, _consts[52]))
	if c9 != r {
		goto bn
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = da
bn:
	db = *(*int32)(unsafe.Add(a, _consts[54]))
	if db != r {
		goto bo
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = dc
bo:
	dd = *(*int32)(unsafe.Add(a, _consts[56]))
	if dd != r {
		goto bp
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = de
bp:
	df = *(*int32)(unsafe.Add(a, _consts[58]))
	if df != r {
		goto bq
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = dg
bq:
	dh = *(*int32)(unsafe.Add(a, _consts[60]))
	if dh != r {
		goto br
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = di
br:
	dj = *(*int32)(unsafe.Add(a, _consts[62]))
	if dj != r {
		goto F
	}
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = dk
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bt
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h9
	Fn1717(m, b+1488, b+880, b+864)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ib
	goto x
at:
	if bs == 0 {
		goto f
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h8
	c4 = Fn2524(m, b+896)
	a = m.M
	if c4 != 0 {
		goto x
	}
	goto f
g:
	aX = 0
	kc = *(*float64)(unsafe.Add(a, uint32(l3)))
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ig == 7 {
		goto bs
	}
	ac = aX
bt:
	if ac == 0 {
		ad = aX
		goto bu
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(g+ac)+6)))
	ad = dn
bu:
	if ad == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+ad<<2&28)+uint32(_consts[64])))
	if int32(uint32(at)>>16) != ad {
		goto G
	}
	do = *(*int32)(unsafe.Add(a, uint32(g+ac)+12))
	aY = g + do
	aZ = at & 65535
	a0 = aZ << 3
	ih = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ih
	kd = *(*float64)(unsafe.Add(a, uint32(aY+a0+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = kd
bv:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	Fn834(m, b+1776, b+816)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	G = b + 1776
	goto c
au:
	if aw == 0 {
		goto g
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ie
	dm = Fn2524(m, b+848)
	a = m.M
	if dm == 0 {
		goto g
	}
	G = b + 1776
	goto c
bs:
	ac = base.I32_trunc_sat_f64_u(kc)
	goto bt
G:
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ij
	Fn1559(m, b+1488, b+832, 98344, 1299176)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto bv
m:
	if ai != 67 {
		goto H
	}
	t = base.I32_trunc_sat_f64_u(E)
	dJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if dJ != t {
		goto bw
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = dK
bw:
	dL = *(*int32)(unsafe.Add(a, _consts[50]))
	if dL != t {
		goto bx
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = dM
bx:
	dN = *(*int32)(unsafe.Add(a, _consts[52]))
	if dN != t {
		goto by
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = dO
by:
	dP = *(*int32)(unsafe.Add(a, _consts[54]))
	if dP != t {
		goto bz
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = dQ
bz:
	dR = *(*int32)(unsafe.Add(a, _consts[56]))
	if dR != t {
		goto bA
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = dS
bA:
	dT = *(*int32)(unsafe.Add(a, _consts[58]))
	if dT != t {
		goto bB
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = dU
bB:
	dV = *(*int32)(unsafe.Add(a, _consts[60]))
	if dV != t {
		goto bC
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = dW
bC:
	dX = *(*int32)(unsafe.Add(a, _consts[62]))
	if dX != t {
		goto H
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = dY
H:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	bz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bA
	io = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = io
	Fn1717(m, b+1488, b+960, b+944)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iq
	G = b + 1792
	goto c
bk:
	if ax == 0 {
		goto m
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = in
	dI = Fn2524(m, b+976)
	a = m.M
	if dI == 0 {
		goto m
	}
	G = b + 1792
	goto c
av:
	if base.I32_wrap_i64(l) != 7 {
		goto h
	}
	if c != 0 {
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ew != 0 {
		ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ir
		is = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = is
		goto b
	}
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto b
a6:
	eA = Fn2540(m, a3, a1)
	a = m.M
	P = eA
	goto a7
l:
	aj = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto D
a8:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto l
	}
bD:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	a7 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bE:
	aj = base.I64_extend_i32_u(a7) | -2212217395085312
	goto D
a9:
	bI = 9221120237041090560
	goto ba
I:
	eB = 0
	a5 = Fn2518(m, eB, 4)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	av = a5 + eC
	bJ = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(av))) = base.F64_lt(p, float64(0))
	if uint64(bJ) < 4294967296 {
		goto bF
	}
	a6 = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a6
	a7 = a5
	goto bE
bF:
	a6 = 1
	goto bG
bb:
	bK = -2243003720663040
	goto bc
y:
	if ay != 67 {
		goto J
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if e2 != c {
		goto bH
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = e3
bH:
	e4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if e4 != c {
		goto bI
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = e5
bI:
	e6 = *(*int32)(unsafe.Add(a, _consts[52]))
	if e6 != c {
		goto bJ
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = e7
bJ:
	e8 = *(*int32)(unsafe.Add(a, _consts[54]))
	if e8 != c {
		goto bK
	}
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = e9
bK:
	fa = *(*int32)(unsafe.Add(a, _consts[56]))
	if fa != c {
		goto bL
	}
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fb
bL:
	fc = *(*int32)(unsafe.Add(a, _consts[58]))
	if fc != c {
		goto bM
	}
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = fd
bM:
	fe = *(*int32)(unsafe.Add(a, _consts[60]))
	if fe != c {
		goto bN
	}
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = ff
bN:
	fg = *(*int32)(unsafe.Add(a, _consts[62]))
	if fg != c {
		goto J
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = fh
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iH
	Fn838(m, b+1712, b, b+736)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	j = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	S = j & -129
	if S != 67 {
		goto K
	}
	u = base.I32_trunc_sat_f64_u(n)
	fj = *(*int32)(unsafe.Add(a, _consts[48]))
	if fj != u {
		goto bO
	}
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = fk
bO:
	fl = *(*int32)(unsafe.Add(a, _consts[50]))
	if fl != u {
		goto bP
	}
	fm = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fm
bP:
	fn = *(*int32)(unsafe.Add(a, _consts[52]))
	if fn != u {
		goto bQ
	}
	fo = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fo
bQ:
	fp = *(*int32)(unsafe.Add(a, _consts[54]))
	if fp != u {
		goto bR
	}
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fq
bR:
	fr = *(*int32)(unsafe.Add(a, _consts[56]))
	if fr != u {
		goto bS
	}
	fs = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fs
bS:
	ft = *(*int32)(unsafe.Add(a, _consts[58]))
	if ft != u {
		goto bT
	}
	fu = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = fu
bT:
	fv = *(*int32)(unsafe.Add(a, _consts[60]))
	if fv != u {
		goto bU
	}
	fw = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = fw
bU:
	fx = *(*int32)(unsafe.Add(a, _consts[62]))
	if fx != u {
		goto K
	}
	fy = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = fy
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iI
	Fn2649(m, b+1488, b+720, 72472, 1300184)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bQ
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iJ
	if bQ != 1 {
		goto bV
	}
	kf = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_eq(kf, float64(9)) != 0 {
		goto e
	}
bV:
	if S != 67 {
		goto L
	}
	v = base.I32_trunc_sat_f64_u(n)
	fA = *(*int32)(unsafe.Add(a, _consts[48]))
	if fA != v {
		goto bW
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = fB
bW:
	fC = *(*int32)(unsafe.Add(a, _consts[50]))
	if fC != v {
		goto bX
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fD
bX:
	fE = *(*int32)(unsafe.Add(a, _consts[52]))
	if fE != v {
		goto bY
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fF
bY:
	fG = *(*int32)(unsafe.Add(a, _consts[54]))
	if fG != v {
		goto bZ
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fH
bZ:
	fI = *(*int32)(unsafe.Add(a, _consts[56]))
	if fI != v {
		goto b0
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fJ
b0:
	fK = *(*int32)(unsafe.Add(a, _consts[58]))
	if fK != v {
		goto b1
	}
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = fL
b1:
	fM = *(*int32)(unsafe.Add(a, _consts[60]))
	if fM != v {
		goto b2
	}
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = fN
b2:
	fO = *(*int32)(unsafe.Add(a, _consts[62]))
	if fO != v {
		goto L
	}
	fP = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = fP
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iK
	Fn2649(m, b+1776, b+704, 72472, 1300256)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = az
	bR = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iM
	Q = b + 688
	L = b + 672
	fR = m.G0
	w = fR - 32
	m.G0 = w
	bS = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if bS != az {
		goto b3
	}
	iN = *(*int64)(unsafe.Add(a, uint32(L)+8))
	kg = *(*float64)(unsafe.Add(a, uint32(Q)))
	kh = *(*float64)(unsafe.Add(a, uint32(L)))
	ag = base.B2i32(iN == 1) & base.F64_eq(kg, kh)
n:
	m.G0 = w + 32
	if ag == 0 {
		goto b4
	}
	if S != 67 {
		goto M
	}
	x = base.I32_trunc_sat_f64_u(n)
	fT = *(*int32)(unsafe.Add(a, _consts[48]))
	if fT != x {
		goto b5
	}
	fU = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = fU
b5:
	fV = *(*int32)(unsafe.Add(a, _consts[50]))
	if fV != x {
		goto b6
	}
	fW = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fW
b6:
	fX = *(*int32)(unsafe.Add(a, _consts[52]))
	if fX != x {
		goto b7
	}
	fY = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fY
b7:
	fZ = *(*int32)(unsafe.Add(a, _consts[54]))
	if fZ != x {
		goto b8
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = f0
b8:
	f1 = *(*int32)(unsafe.Add(a, _consts[56]))
	if f1 != x {
		goto b9
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = f2
b9:
	f3 = *(*int32)(unsafe.Add(a, _consts[58]))
	if f3 != x {
		goto ca
	}
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = f4
ca:
	f5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if f5 != x {
		goto cb
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = f6
cb:
	f7 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f7 != x {
		goto M
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = f8
M:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	bT = 4681870594407399424
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iS
	Fn1124(m, b+1488, b+656, b+640)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	kk = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.F64_eq(kk, float64(0)) != 0 {
		goto cc
	}
	if S != 67 {
		goto N
	}
	y = base.I32_trunc_sat_f64_u(n)
	ga = *(*int32)(unsafe.Add(a, _consts[48]))
	if ga != y {
		goto cd
	}
	gb = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = gb
cd:
	gc = *(*int32)(unsafe.Add(a, _consts[50]))
	if gc != y {
		goto ce
	}
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = gd
ce:
	ge = *(*int32)(unsafe.Add(a, _consts[52]))
	if ge != y {
		goto cf
	}
	gf = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = gf
cf:
	gg = *(*int32)(unsafe.Add(a, _consts[54]))
	if gg != y {
		goto cg
	}
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gh
cg:
	gi = *(*int32)(unsafe.Add(a, _consts[56]))
	if gi != y {
		goto ch
	}
	gj = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = gj
ch:
	gk = *(*int32)(unsafe.Add(a, _consts[58]))
	if gk != y {
		goto ci
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = gl
ci:
	gm = *(*int32)(unsafe.Add(a, _consts[60]))
	if gm != y {
		goto cj
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = gn
cj:
	gp = *(*int32)(unsafe.Add(a, _consts[62]))
	if gp != y {
		goto N
	}
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = gq
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iT
	Fn2649(m, b+1680, b+624, 103816, 1300328)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iV
ck:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bW
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bX
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bV
	R = b + 608
	N = b + 592
	gs = m.G0
	z = gs - 32
	m.G0 = z
	bZ = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if bZ != 1 {
		goto cl
	}
	iW = *(*int64)(unsafe.Add(a, uint32(N)+8))
	kl = *(*float64)(unsafe.Add(a, uint32(R)))
	km = *(*float64)(unsafe.Add(a, uint32(N)))
	ah = base.B2i32(iW == 1) & base.F64_eq(kl, km)
o:
	m.G0 = z + 32
	if ah != 0 {
		goto cm
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i2
	Fn2649(m, b+1488, b+576, 103680, 1300400)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b0
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i6
	Fn1716(m, b+1488, b+560, b+544, b+528)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
cm:
	gw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gw == 0 {
		goto cn
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i8
	goto b
aS:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto b
b4:
	if S != 67 {
		goto O
	}
	A = base.I32_trunc_sat_f64_u(n)
	gx = *(*int32)(unsafe.Add(a, _consts[48]))
	if gx != A {
		goto co
	}
	gy = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = gy
co:
	gz = *(*int32)(unsafe.Add(a, _consts[50]))
	if gz != A {
		goto cp
	}
	gA = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = gA
cp:
	gB = *(*int32)(unsafe.Add(a, _consts[52]))
	if gB != A {
		goto cq
	}
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = gC
cq:
	gD = *(*int32)(unsafe.Add(a, _consts[54]))
	if gD != A {
		goto cr
	}
	gE = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gE
cr:
	gF = *(*int32)(unsafe.Add(a, _consts[56]))
	if gF != A {
		goto cs
	}
	gG = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = gG
cs:
	gH = *(*int32)(unsafe.Add(a, _consts[58]))
	if gH != A {
		goto ct
	}
	gI = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = gI
ct:
	gJ = *(*int32)(unsafe.Add(a, _consts[60]))
	if gJ != A {
		goto cu
	}
	gK = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = gK
cu:
	gL = *(*int32)(unsafe.Add(a, _consts[62]))
	if gL != A {
		goto O
	}
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = gM
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i9
	Fn2649(m, b+1488, b+512, 103680, 1300472)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aA
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	jc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jd
	Fn1716(m, b+1488, b+496, b+480, b+464)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto e
b3:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ba = base.I32_wrap_i64(bS)
	if ba&-129 != 67 {
		goto cv
	}
	if a9&-129 == 67 {
		iO = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = iP
		iQ = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(w))) = iQ
		iR = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = iR
		fS = Fn2631(m, w+16, w)
		a = m.M
		ag = fS
		goto n
	}
cv:
	if ba != a9 {
		ag = 0
		goto n
	}
	ki = *(*float64)(unsafe.Add(a, uint32(Q)))
	kj = *(*float64)(unsafe.Add(a, uint32(L)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(ki) == base.I32_trunc_sat_f64_u(kj))
	goto n
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = 0
	goto ck
cl:
	bb = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bc = base.I32_wrap_i64(bZ)
	if bc&-129 != 67 {
		goto cw
	}
	if bb&-129 == 67 {
		iX = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = iX
		iY = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = iY
		iZ = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(z))) = iZ
		i0 = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = i0
		gt = Fn2631(m, z+16, z)
		a = m.M
		ah = gt
		goto o
	}
cw:
	if bc != bb {
		ah = 0
		goto o
	}
	kn = *(*float64)(unsafe.Add(a, uint32(R)))
	ko = *(*float64)(unsafe.Add(a, uint32(N)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(kn) == base.I32_trunc_sat_f64_u(ko))
	goto o
cn:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	goto b
A:
	gQ = *(*int32)(unsafe.Add(a, uint32(F)))
	al = base.F64_add(base.F64_convert_i32_u(gQ), float64(-1))
	goto i
aT:
	ck = float64(0)
	if b3 == 0 {
		al = ck
		goto i
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jf
	gP = Fn2524(m, b+448)
	a = m.M
	if gP == 0 {
		al = ck
		goto i
	}
	goto A
j:
	ha = *(*int32)(unsafe.Add(a, uint32(F)))
	V = base.F64_convert_i32_u(ha)
	goto C
a2:
	if T == 0 {
		goto j
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ji
	g9 = Fn2524(m, b+432)
	a = m.M
	if g9 == 0 {
		goto j
	}
	V = float64(-1)
	goto C
k:
	if k&-129 != 67 {
		goto cx
	}
	C = base.I32_trunc_sat_f64_u(h)
	hc = *(*int32)(unsafe.Add(a, _consts[48]))
	if hc != C {
		goto cy
	}
	hd = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = hd
cy:
	he = *(*int32)(unsafe.Add(a, _consts[50]))
	if he != C {
		goto cz
	}
	hf = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = hf
cz:
	hg = *(*int32)(unsafe.Add(a, _consts[52]))
	if hg != C {
		goto cA
	}
	hh = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = hh
cA:
	hi = *(*int32)(unsafe.Add(a, _consts[54]))
	if hi != C {
		goto cB
	}
	hj = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = hj
cB:
	hk = *(*int32)(unsafe.Add(a, _consts[56]))
	if hk != C {
		goto cC
	}
	hl = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = hl
cC:
	hm = *(*int32)(unsafe.Add(a, _consts[58]))
	if hm != C {
		goto cD
	}
	hn = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = hn
cD:
	ho = *(*int32)(unsafe.Add(a, _consts[60]))
	if ho != C {
		goto cE
	}
	hp = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = hp
cE:
	hq = *(*int32)(unsafe.Add(a, _consts[62]))
	if hq != C {
		goto cF
	}
	hr = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = hr
cF:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = h
cG:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jw
	Fn1717(m, b+1488, b+368, b+352)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jy
P:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	Fn2649(m, b+1488, b+336, 87584, 1300544)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ca
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jz
	if ca != 1 {
		goto Q
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_ne(kp, float64(6)) != 0 {
		goto Q
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jB
	Fn838(m, b+1664, b, b+320)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jF
	Fn869(m, b+1776, b+304, b+288)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
cH:
	if 1 < uint64(T+-1) {
		goto cI
	}
	cm = float64(0)
	if base.F64_gt(am, cm)|base.F64_lt(am, cm) != 1 {
		goto p
	}
	an = float64(-1)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	if k != U {
		goto cJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_add(h, an)
cK:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = j1
	goto aU
a3:
	if base.I32_wrap_i64(k) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(V) {
		goto a4
	}
	goto k
cx:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = k
	if k != U {
		goto cG
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto S
	}
	H = base.I32_trunc_sat_f64_u(h)
cL:
	if 2147483646 < uint32(H) {
		goto T
	}
	if base.F64_ne(h, base.F64_convert_i32_u(H)) != 0 {
		goto T
	}
	hs = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(hs) <= uint32(H) {
		goto q
	}
	ht = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(ht) <= uint32(H) {
		goto q
	}
	hu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	J = *(*int64)(unsafe.Add(a, uint32(g+hu+H<<3)))
	if J == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(J) {
		goto cM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = J
r:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = b6
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jp
	if base.I32_wrap_i64(b6) != 0 {
		goto cN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cc
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jq
	Fn1617(m, b+1760, b+384, H)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
cN:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = js
	goto P
S:
	if base.F64_gt(h, float64(0)) != 0 {
		goto cO
	}
	bd = 0
cP:
	H = bd
	goto cL
cO:
	bd = -1
	goto cP
q:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = b5
	goto r
T:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jm
	Fn1717(m, b+1488, b+416, b+400)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jo
	goto P
cM:
	if J&4398046511104 != 0 {
		be = b + 1488
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto r
Q:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jH
	Fn838(m, b+1760, b, b+272)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jJ
	Fn2649(m, b+1696, b+256, 103680, 1300616)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jP
	Fn1716(m, b+1488, b+240, b+224, b+208)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jR
	goto cH
p:
	an = float64(1)
	goto R
cI:
	if T == 0 {
		goto p
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jT
	hE = Fn2524(m, b+192)
	a = m.M
	if hE == 0 {
		goto p
	}
	an = float64(-1)
	goto R
cJ:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jX
	Fn1038(m, b+1488, b+176, b+160)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = jZ
	goto cK
a5:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto b
}
func Fn1001(m *base.Module) {
	a := m.M
	var mg, mh, b, a2, er, es, et, mi, eu, ev, ew, cL, ag, cM, ex, ey int32
	var ez, eA, eB, cN, eC, eD, a3, mj, bq, eE, mk, eF, eG, eH, ah, cO int32
	var cP, eI, eJ, eK, eL, cQ, eM, eN, ai, ml, br, cR, eO, a4, bs, bt int32
	var a5, mm, eP, eQ, mn, eR, mo, cS, eS, mp, cT, bu, a6, eT, eU, a7 int32
	var eV, bv, cU, eW, eX, mq, eY, eZ, e0, mr, ms, mt, e1, bw, cV, e2 int32
	var mu, mv, e3, e4, e5, e6, e7, mw, mx, e8, my, aj, e9, mz, fa, fb int32
	var fc, fd, fe, mA, mB, ff, mC, ak, fg, fh, mD, mE, mF, fi, fj, cW int32
	var mG, fk, fl, fm, fn, fo, mH, mI, fp, mJ, al, fq, fr, mK, mL, mM int32
	var mN, fs, cX, ft, mO, fu, fv, fw, fx, fy, mP, mQ, fz, mR, am, fA int32
	var fB, mS, mT, cY, cZ, c0, mU, mV, mW, mX, mY, mZ, fC, fD, fE, fF int32
	var fG, m0, m1, fH, m2, an, fI, fJ, m3, fK, m4, fL, m5, fM, m6, m7 int32
	var m8, fN, m9, fO, fP, na, nb, nc, nd, fQ, ne, fR, nf, fS, ng, nh int32
	var ni, fT, nj, fU, fV, nk, nl, nm, nn, O, ao, c1, no, ap, fW, fX int32
	var c2, np, fY, fZ, f0, c3, f1, f, nq, nr, c4, c5, ns, nt, f2, f3 int32
	var f4, f5, nu, nv, f6, nw, aq, f7, f8, nx, f9, ny, ga, nz, gb, nA int32
	var nB, nC, gc, nD, gd, ge, nE, nF, nG, nH, gf, nI, gg, nJ, gh, nK int32
	var nL, nM, gi, nN, gj, gk, nO, nP, nQ, nR, nS, gl, bx, c6, gm, gn int32
	var nT, gp, gq, gr, nU, nV, c7, gs, by, c8, gt, gu, nW, gv, gw, gx int32
	var nX, nY, gy, c9, nZ, g, gz, n0, gA, gB, gC, gD, bz, bA, da, gE int32
	var gF, n1, gG, gH, n2, gI, gJ, db, bB, n3, gK, gL, gM, bC, ar, gN int32
	var gO, gP, n4, gQ, gR, n5, dc, gS, gT, gU, gV, n6, n7, gW, dd, de int32
	var gX, as, n8, gY, n9, oa, ob, gZ, oc, od, g0, oe, of, g1, bD, g2 int32
	var og, oh, df, g3, oi, bE, g4, dg, g5, at, dh, oj, au, g6, g7, di int32
	var ok, g8, g9, ha, dj, hb, i, av, dk, ol, aw, hc, hd, dl, om, he int32
	var hf, hg, dm, hh, s, hi, on, bF, hj, dn, bG, hk, oo, op, hl, hm int32
	var hn, ho, hp, oq, or, hq, hr, os, ax, hs, ht, bH, bI, a8, ay, hu int32
	var ot, hv, ou, ov, hw, hx, hy, hz, hA, ow, ox, hB, oy, oz, oA, oB int32
	var oC, do, oD, bJ, oE, hC, hD, hE, hF, hG, oF, oG, hH, oH, az, hI int32
	var w, hJ, oI, bK, oJ, hK, dp, dq, bL, hL, dr, a9, oK, oL, hM, oM int32
	var hN, hO, hP, hQ, hR, oN, oO, hS, oP, aA, hT, hU, oQ, ba, bb, hV int32
	var hW, hX, oR, hY, oS, hZ, oT, oU, oV, h0, oW, h1, h2, oX, oY, oZ int32
	var o0, h3, o1, h4, o2, h5, o3, o4, o5, h6, o6, h7, h8, o7, o8, o9 int32
	var pa, pb, pc, aB, ds, pd, aC, h9, ia, dt, pe, ib, ic, id, du, ie int32
	var bM, aD, dv, pf, aE, ig, ih, dw, pg, ii, ij, ik, dx, il, bN, bO int32
	var aF, dy, ph, aG, im, in, dz, pi, io, ip, iq, dA, ir, D, is, bP int32
	var P, bc, bQ, dB, aH, Q, R, S, aI, aJ, T, U, dC, dD, pj, pk int32
	var pl, pm, pn, po, pp, it, pq, iu, pr, iv, ps, pt, pu, iw, pv, ix int32
	var iy, pw, px, iz, iA, py, iB, pz, iC, pA, pB, pC, iD, pD, iE, iF int32
	var pE, bR, iG, dE, iH, iI, pF, dF, iJ, iK, pG, dG, iL, pH, pI, c int32
	var pJ, pK, pL, bS, iM, pM, pN, pO, pP, dH, pQ, V, aK, aL, aM, aN int32
	var aO, bd, be, iN, pR, bT, dI, bU, bV, bf, aP, aQ, bg, bh, aR, aS int32
	var pS, pT, iO, pU, iP, pV, iQ, pW, pX, pY, iR, pZ, iS, iT, p0, iU int32
	var iV, p1, dJ, iW, p2, iX, p3, dK, iY, p4, p5, d, p6, p7, p8, bW int32
	var iZ, p9, qa, qb, qc, dL, qd, qe, qf, bX, dM, bY, bZ, b0, b1, b2 int32
	var dN, dO, i0, dP, dQ, dR, aT, aU, qg, dS, x, bi, y, z, dT, bj int32
	var A, E, F, B, C, qh, qi, i1, i2, i3, i4, i5, i6, qj, qk, i7 int32
	var ql, i8, b3, qm, qn, qo, qp, qq, qr, qs, i9, qt, ja, qu, jb, qv int32
	var qw, qx, jc, qy, jd, je, qz, jf, qA, qB, qC, jg, dU, jh, qD, dV int32
	var ji, jj, qE, dW, jk, qF, qG, e, qH, qI, qJ, b4, jl, qK, qL, qM int32
	var qN, dX, W, X, aV, Y, Z, aW, aX, jm, qO, b5, bk, bl, jn, qP int32
	var jo, qQ, jp, qR, qS, qT, jq, qU, jr, js, qV, qW, jt, qX, ju, qY int32
	var jv, qZ, q0, q1, jw, q2, jx, jy, q3, q4, q5, q6, jz, q7, jA, q8 int32
	var jB, q9, ra, rb, jC, rc, jD, jE, rd, re, rf, rg, rh, ri, rj, rk int32
	var aY, dY, G, b6, b7, H, aa, ab, I, J, rl, rm, rn, jF, jG, jH int32
	var jI, jJ, ro, rp, jK, jL, rq, dZ, jM, rr, jN, b8, jO, rs, rt, ru int32
	var rv, d0, jP, rw, d1, jQ, jR, K, aZ, L, N, bm, bn, jS, rx, ry int32
	var rz, rA, rB, bo, bp, rC, d2, jT, b9, d3, jU, jV, rD, jW, jX, jY int32
	var rE, jZ, d4, j0, ca, d5, j1, j2, rF, j3, j4, j5, rG, cb, j6, cc int32
	var d6, j7, j8, rH, j9, ka, kb, rI, kc, cd, d7, kd, ke, rJ, kf, kg int32
	var kh, rK, ki, ce, d8, kj, kk, rL, kl, km, kn, rM, ko, cf, d9, kp int32
	var kq, rN, kr, ks, kt, rO, ku, cg, ea, kv, kw, rP, kx, ky, kz, rQ int32
	var kA, ch, eb, kB, kC, rR, kD, kE, kF, rS, kG, ci, ec, kH, kI, rT int32
	var kJ, kK, kL, rU, rV, ed, kM, cj, ee, kN, kO, rW, kP, kQ, kR, rX int32
	var kS, kT, ck, ef, kU, kV, rY, kW, kX, kY, rZ, kZ, cl, eg, k0, k1 int32
	var r0, k2, k3, k4, r1, k5, cm, eh, k6, k7, r2, k8, k9, la, r3, lb int32
	var cn, ei, lc, ld, r4, le, lf, lg, r5 int32
	var r6, co, r7, r8, r9, sa, sb, cp, sc, sd, se, sf, lh, li, j, sg int64
	var sh, si, lj, k, sj, sk, sl, lk, l, sm, sn, so, ll, n, sp, sq int64
	var sr, lm, o, ss, st, su, ln, lo, p, sv, sw, sx, lp, lq, lr, sy int64
	var sz, sA, ls, lt, lu, a0, sB, sC, a1, sD, sE, q, sF, sG, sH, lv int64
	var r, sI, sJ, sK, lw, lx, ly, lz, t, cq, sL, lA, sM, sN, sO, lB int64
	var sP, u, cr, sQ, lC, sR, sS, sT, lD, ac, sU, sV, ad, sW, lE, lF int64
	var v, cs, sX, lG, sY, sZ, s0, lH, ae, s1, s2, af, s3, lI, lJ, h int64
	var lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int64
	var s4, ct, lY, s5, cu, lZ, s6, cv, l0, s7, cw, l1, s8, cx, l2, s9 float64
	var ta, tb, cy, l3, tc, td, te, cz, l4, l5, l6, cA, l7, cB, l8, cC float64
	var l9, tf, cD, ma, tg, th, ti, tj, tk, ej, tl, cE, ek, tm, el, tn float64
	var cF, em, cG, mb, to, mc, cH, en, tp, eo, tq, cI, ep, md, tr, ts float64
	var tt, cJ, me, tu, mf, cK, eq float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mL, m4, m9, ne, nj, ny, nD, nI, nN, n0, n7, oR, oW, o1, o6, pq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pv, py, pD, pU, pZ, qd, qt, qy, qP, qU, qX, q2, q7, rc, rz
	mg = 0
	mh = m.G0
	b = mh - 752
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(a2) < 2 {
		a3 = mg
		goto K
	}
	er = a2 + -1
	es = 3
	et = er & es
	mi = 0
	eu = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(a2+-2) < uint32(es) {
		ey = mi
		ez = 1
		goto bc
	}
	ev = 0
	ew = ev
	cL = ev
	ag = eu + 32
bd:
	r6 = *(*int64)(unsafe.Add(a, uint32(ag+-24)))
	co = 0
	r7 = *(*int64)(unsafe.Add(a, uint32(ag+-16)))
	r8 = *(*int64)(unsafe.Add(a, uint32(ag+-8)))
	r9 = *(*int64)(unsafe.Add(a, uint32(ag)))
	cM = ew + base.B2i32(r6 != co) + base.B2i32(r7 != co) + base.B2i32(r8 != co) + base.B2i32(r9 != co)
	ex = cL + 4
	if er&-4 != ex {
		ew = cM
		cL = ex
		ag = ag + 32
		goto bd
	}
	if et == 0 {
		a3 = cM
		goto K
	}
	ey = cM
	ez = cL + 5
bc:
	eA = ey
	eB = et
	cN = eu + ez<<3
be:
	sa = *(*int64)(unsafe.Add(a, uint32(cN)))
	eC = eA + base.B2i32(sa != 0)
	eD = eB + -1
	if eD != 0 {
		eA = eC
		eB = eD
		cN = cN + 8
		goto be
	}
	a3 = eC
K:
	mj = 0
	bq = *(*int32)(unsafe.Add(a, _consts[67]))
	if bq == mj {
		ai = a3
		goto L
	}
	eE = bq & 3
	mk = 0
	eF = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(bq) < 4 {
		eI = a3
		eJ = mk
		goto bf
	}
	eG = a3
	eH = 0
	ah = eF
bg:
	sb = *(*int64)(unsafe.Add(a, uint32(ah)))
	cp = 0
	sc = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	sd = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	se = *(*int64)(unsafe.Add(a, uint32(ah+24)))
	cO = eG + base.B2i32(sb != cp) + base.B2i32(sc != cp) + base.B2i32(sd != cp) + base.B2i32(se != cp)
	cP = eH + 4
	if bq&-4 != cP {
		eG = cO
		eH = cP
		ah = ah + 32
		goto bg
	}
	if eE == 0 {
		ai = cO
		goto L
	}
	eI = cO
	eJ = cP
bf:
	eK = eI
	eL = eE
	cQ = eF + eJ<<3
bh:
	sf = *(*int64)(unsafe.Add(a, uint32(cQ)))
	eM = eK + base.B2i32(sf != 0)
	eN = eL + -1
	if eN != 0 {
		eK = eM
		eL = eN
		cQ = cQ + 8
		goto bh
	}
	ai = eM
L:
	ml = 0
	br = *(*int32)(unsafe.Add(a, _consts[69]))
	base.MemoryCopy(m, b+224, int32(33846320), int32(512))
	if uint32(a2) < 2 {
		a7 = ml
		goto M
	}
	cR = 0
	eO = a2
	a4 = cR
	bs = cR
	bt = 1
	a5 = cR
bi:
	mm = *(*int32)(unsafe.Add(a, _consts[70]))
	eP = mm + bt
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if eQ&6 != 2 {
		cT = eO
		bu = a4
		a6 = bs
		eT = a5
		goto bj
	}
	mn = eQ | 4
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(mn)
	if a4 != a5 {
		cS = bs
		eS = a5
		goto bk
	}
	eR = a5<<1 + 64
	mo = Fn933(m, bs, eR<<2)
	a = m.M
	cS = mo
	eS = eR
bk:
	*(*int32)(unsafe.Add(a, uint32(cS+a4<<2))) = bt
	mp = *(*int32)(unsafe.Add(a, _consts[65]))
	cT = mp
	bu = a4 + 1
	a6 = cS
	eT = eS
bj:
	eU = bt + 1
	if uint32(eU) < uint32(cT) {
		eO = cT
		a4 = bu
		bs = a6
		bt = eU
		a5 = eT
		goto bi
	}
	if bu == 0 {
		a7 = a6
		goto M
	}
	lh = 3
	*(*int64)(unsafe.Add(a, _consts[71])) = lh
	*(*int64)(unsafe.Add(a, _consts[72])) = lh
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(bu)
	*(*float64)(unsafe.Add(a, _consts[74])) = base.F64_convert_i32_u(a6)
	m.Host.Op(m, int32(13), int32(2))
	a = m.M
	a7 = a6
M:
	if a7 == 0 {
		goto N
	}
	li = *(*int64)(unsafe.Add(a, uint32(a7+-8)))
	eV = int32(1) << (uint(base.I32_wrap_i64(li)) % 32)
	bv = a7 - eV
	cU = int32(int64(base.I32_wrap_i64(int64(uint64(li)>>5))) + int64(eV))
	if 32768 < uint32(cU+4) {
		goto bl
	}
	eW = 32 - base.I32_clz(cU+3)
	eX = eW & 65535 << 2
	mq = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eW)&65535)%64))+-4))) = mq
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[75]))) = bv
bm:
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[76]))
	if mt == ms {
		goto bn
	}
	e1 = 0
	bw = b + 224
bo:
	s4 = *(*float64)(unsafe.Add(a, uint32(bw+8)))
	cV = base.I32_trunc_sat_f64_u(s4)
	e2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	switch e2 + -6 {
	case 0, 1, 4:
		goto bp
	case 2:
		goto O
	default:
	}
d:
	fh = e1 + 1
	mD = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(fh) < uint32(mD) {
		e1 = fh
		bw = bw + 16
		goto bo
	}
bn:
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[77]))
	if mF == mE {
		goto bq
	}
	fi = 0
	fj = fi
	cW = fi
br:
	mG = *(*int32)(unsafe.Add(a, _consts[78]))
	l = *(*int64)(unsafe.Add(a, uint32(mG+cW)))
	if l == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(l) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
Q:
	sm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sn
	fl = b + 144
	cv = *(*float64)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if fm != 4 {
		l0 = cv
		goto bt
	}
	if base.F64_lt(cv, float64(2.251799813685248e+15)) != 0 {
		goto R
	}
	l0 = base.F64_add(cv, float64(-2.251799813685248e+15))
bt:
	fn = 1
	fo = base.I32_trunc_sat_f64_s(l0)
	if fo < fn {
		goto R
	}
	mH = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(fo) < uint32(mH) {
		fp = fn
		goto bu
	}
R:
	mI = Fn2577(m, cv, fm)
	a = m.M
	fp = mI
bu:
	if fp != 0 {
		goto P
	}
	mJ = m.G0
	al = mJ - 16
	m.G0 = al
	if uint64(l) < 18444492273895866368 {
		goto S
	}
	if l&4398046511104 == 0 {
		goto bv
	}
	Fn2519(m, al, l)
	a = m.M
	so = *(*int64)(unsafe.Add(a, uint32(al)+8))
	ll = so
bw:
	fq = base.I32_wrap_i64(ll)
	if uint32(fq) < 3 {
		goto S
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(al)))
	Fn2550(m, s7, fq)
	a = m.M
S:
	m.G0 = al + 16
P:
	fr = fj + 1
	mK = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(fr) < uint32(mK) {
		fj = fr
		cW = cW + 8
		goto br
	}
bq:
	mL = base.B2i32(uint32(br) <= uint32(ai))
	if uint32(br) <= uint32(ai) {
		goto T
	}
	mM = 0
	mN = *(*int32)(unsafe.Add(a, _consts[67]))
	if mN == mM {
		goto T
	}
	fs = 0
	cX = fs
	ft = fs
bx:
	mO = *(*int32)(unsafe.Add(a, _consts[68]))
	n = *(*int64)(unsafe.Add(a, uint32(mO+cX)))
	if n == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(n) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
V:
	sp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sq
	fv = b + 128
	cw = *(*float64)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if fw != 4 {
		l1 = cw
		goto bz
	}
	if base.F64_lt(cw, float64(2.251799813685248e+15)) != 0 {
		goto W
	}
	l1 = base.F64_add(cw, float64(-2.251799813685248e+15))
bz:
	fx = 1
	fy = base.I32_trunc_sat_f64_s(l1)
	if fy < fx {
		goto W
	}
	mP = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(fy) < uint32(mP) {
		fz = fx
		goto bA
	}
W:
	mQ = Fn2577(m, cw, fw)
	a = m.M
	fz = mQ
bA:
	if fz != 0 {
		goto U
	}
	mR = m.G0
	am = mR - 16
	m.G0 = am
	if uint64(n) < 18444492273895866368 {
		goto X
	}
	if n&4398046511104 == 0 {
		goto bB
	}
	Fn2519(m, am, n)
	a = m.M
	sr = *(*int64)(unsafe.Add(a, uint32(am)+8))
	lm = sr
bC:
	fA = base.I32_wrap_i64(lm)
	if uint32(fA) < 3 {
		goto X
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(am)))
	Fn2550(m, s8, fA)
	a = m.M
X:
	m.G0 = am + 16
U:
	fB = ft + 1
	mS = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(fB) < uint32(mS) {
		cX = cX + 8
		ft = fB
		goto bx
	}
T:
	mT = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(mT) < 2 {
		goto l
	}
	cY = 1
	cZ = 4
	c0 = 8
bD:
	if uint32(br) <= uint32(ai) {
		goto e
	}
	mU = *(*int32)(unsafe.Add(a, _consts[70]))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU+cY))))
	if mV != 0 {
		goto bE
	}
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[79]))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+cZ)))
	if mY == mW {
		goto e
	}
bE:
	mZ = *(*int32)(unsafe.Add(a, _consts[66]))
	o = *(*int64)(unsafe.Add(a, uint32(mZ+c0)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
Y:
	ss = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = st
	fD = b + 112
	cx = *(*float64)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	if fE != 4 {
		l2 = cx
		goto bG
	}
	if base.F64_lt(cx, float64(2.251799813685248e+15)) != 0 {
		goto Z
	}
	l2 = base.F64_add(cx, float64(-2.251799813685248e+15))
bG:
	fF = 1
	fG = base.I32_trunc_sat_f64_s(l2)
	if fG < fF {
		goto Z
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(fG) < uint32(m0) {
		fH = fF
		goto bH
	}
Z:
	m1 = Fn2577(m, cx, fE)
	a = m.M
	fH = m1
bH:
	if fH != 0 {
		goto e
	}
	m2 = m.G0
	an = m2 - 16
	m.G0 = an
	if uint64(o) < 18444492273895866368 {
		goto aa
	}
	if o&4398046511104 == 0 {
		goto bI
	}
	Fn2519(m, an, o)
	a = m.M
	su = *(*int64)(unsafe.Add(a, uint32(an)+8))
	ln = su
bJ:
	fI = base.I32_wrap_i64(ln)
	if uint32(fI) < 3 {
		goto aa
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(an)))
	Fn2550(m, s9, fI)
	a = m.M
aa:
	m.G0 = an + 16
e:
	fJ = cY + 1
	m3 = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(fJ) < uint32(m3) {
		cY = fJ
		cZ = cZ + 4
		c0 = c0 + 8
		goto bD
	}
l:
	fK = *(*int32)(unsafe.Add(a, _consts[80]))
	if fK < 1 {
		goto bK
	}
	m4 = 0
	fL = fK + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = fL
	m5 = *(*int32)(unsafe.Add(a, _consts[81]))
	fM = m5 + fL<<3
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	Fn2552(m, m6, m7)
	a = m.M
	goto l
N:
	goto bm
bl:
	eY = 16
	eZ = 32 - base.I32_clz(int32(uint32(cU+65543)>>(uint(eY)%32))+-1)
	e0 = eZ & 65535 << 2
	mr = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eZ)&65535)%64))<<(uint(eY)%32)+-4))) = mr
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[82]))) = bv
	goto N
O:
	mz = *(*int32)(unsafe.Add(a, _consts[68]))
	k = *(*int64)(unsafe.Add(a, uint32(mz+cV<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
ab:
	sj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sk
	fb = b + 160
	cu = *(*float64)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if fc != 4 {
		lZ = cu
		goto bM
	}
	if base.F64_lt(cu, float64(2.251799813685248e+15)) != 0 {
		goto ac
	}
	lZ = base.F64_add(cu, float64(-2.251799813685248e+15))
bM:
	fd = 1
	fe = base.I32_trunc_sat_f64_s(lZ)
	if fe < fd {
		goto ac
	}
	mA = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(fe) < uint32(mA) {
		ff = fd
		goto bN
	}
ac:
	mB = Fn2577(m, cu, fc)
	a = m.M
	ff = mB
bN:
	if ff != 0 {
		goto d
	}
	mC = m.G0
	ak = mC - 16
	m.G0 = ak
	if uint64(k) < 18444492273895866368 {
		goto ad
	}
	if k&4398046511104 == 0 {
		goto bO
	}
	Fn2519(m, ak, k)
	a = m.M
	sl = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	lk = sl
bP:
	fg = base.I32_wrap_i64(lk)
	if uint32(fg) < 3 {
		goto ad
	}
	s6 = *(*float64)(unsafe.Add(a, uint32(ak)))
	Fn2550(m, s6, fg)
	a = m.M
ad:
	m.G0 = ak + 16
	goto d
bp:
	mu = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(mu) <= uint32(cV) {
		goto m
	}
	mv = *(*int32)(unsafe.Add(a, _consts[66]))
	j = *(*int64)(unsafe.Add(a, uint32(mv+cV<<3)))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
ae:
	sg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sh
	e4 = b + 176
	ct = *(*float64)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if e5 != 4 {
		lY = ct
		goto bR
	}
	if base.F64_lt(ct, float64(2.251799813685248e+15)) != 0 {
		goto af
	}
	lY = base.F64_add(ct, float64(-2.251799813685248e+15))
bR:
	e6 = 1
	e7 = base.I32_trunc_sat_f64_s(lY)
	if e7 < e6 {
		goto af
	}
	mw = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(e7) < uint32(mw) {
		e8 = e6
		goto bS
	}
af:
	mx = Fn2577(m, ct, e5)
	a = m.M
	e8 = mx
bS:
	if e8 != 0 {
		goto m
	}
	my = m.G0
	aj = my - 16
	m.G0 = aj
	if uint64(j) < 18444492273895866368 {
		goto ag
	}
	if j&4398046511104 == 0 {
		goto bT
	}
	Fn2519(m, aj, j)
	a = m.M
	si = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	lj = si
bU:
	e9 = base.I32_wrap_i64(lj)
	if uint32(e9) < 3 {
		goto ag
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(aj)))
	Fn2550(m, s5, e9)
	a = m.M
ag:
	m.G0 = aj + 16
m:
	if e2 != 8 {
		goto d
	}
	goto O
bQ:
	if j&4398046511104 != 0 {
		e3 = b + 736
		*(*int64)(unsafe.Add(a, uint32(e3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ae
bT:
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	lj = int64(uint64(j)>>43) & 255
	goto bU
bL:
	if k&4398046511104 != 0 {
		fa = b + 736
		*(*int64)(unsafe.Add(a, uint32(fa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ab
bO:
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	lk = int64(uint64(k)>>43) & 255
	goto bP
bs:
	if l&4398046511104 != 0 {
		fk = b + 736
		*(*int64)(unsafe.Add(a, uint32(fk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto Q
bv:
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	ll = int64(uint64(l)>>43) & 255
	goto bw
by:
	if n&4398046511104 != 0 {
		fu = b + 736
		*(*int64)(unsafe.Add(a, uint32(fu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto V
bB:
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	lm = int64(uint64(n)>>43) & 255
	goto bC
bF:
	if o&4398046511104 != 0 {
		fC = b + 736
		*(*int64)(unsafe.Add(a, uint32(fC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto Y
bI:
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ln = int64(uint64(o)>>43) & 255
	goto bJ
bV:
	nb = Fn2598(m)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, _consts[83]))
	nd = Fn2591(m, nc)
	a = m.M
	if nb|nd == 0 {
		goto ah
	}
n:
	fQ = *(*int32)(unsafe.Add(a, _consts[80]))
	if fQ < 1 {
		goto bW
	}
	ne = 0
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = fR
	nf = *(*int32)(unsafe.Add(a, _consts[81]))
	fS = nf + fR<<3
	ng = *(*int32)(unsafe.Add(a, uint32(fS)))
	nh = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	Fn2552(m, ng, nh)
	a = m.M
	goto n
bK:
	m8 = 0
	fN = *(*int32)(unsafe.Add(a, _consts[84]))
	if fN == m8 {
		goto bV
	}
	m9 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = fN + -1
	fO = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (fO + 1) & 15
	fP = fO << 4
	ta = *(*float64)(unsafe.Add(a, uint32(fP)+uint32(_consts[86])))
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[87])))
	Fn2553(m, ta, na)
	a = m.M
	goto l
ah:
	O = *(*int32)(unsafe.Add(a, _consts[65]))
	lo = base.I64_extend_i32_u(O) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lo)>>32)) != 0 {
		goto bX
	}
	ao = base.I32_wrap_i64(lo)
	c1 = Fn931(m, ao+16, 4)
	a = m.M
	if c1 != 0 {
		goto bY
	}
bX:
	no = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = 48
	f = no
o:
	if uint32(br) <= uint32(ai) {
		goto bZ
	}
	nq = Fn1002(m, f)
	a = m.M
	if nq == 0 {
		goto ai
	}
b0:
	nr = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(nr) < 2 {
		goto p
	}
	c4 = 1
	c5 = 8
b1:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f+c4))))
	if ns == 0 {
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, _consts[66]))
	p = *(*int64)(unsafe.Add(a, uint32(nt+c5)))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
aj:
	sv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = sw
	cy = *(*float64)(unsafe.Add(a, uint32(b)))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f3 != 4 {
		l3 = cy
		goto b3
	}
	if base.F64_lt(cy, float64(2.251799813685248e+15)) != 0 {
		goto ak
	}
	l3 = base.F64_add(cy, float64(-2.251799813685248e+15))
b3:
	f4 = 1
	f5 = base.I32_trunc_sat_f64_s(l3)
	if f5 < f4 {
		goto ak
	}
	nu = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f5) < uint32(nu) {
		f6 = f4
		goto b4
	}
ak:
	nv = Fn2577(m, cy, f3)
	a = m.M
	f6 = nv
b4:
	if f6 != 0 {
		goto q
	}
	nw = m.G0
	aq = nw - 16
	m.G0 = aq
	if uint64(p) < 18444492273895866368 {
		goto al
	}
	if p&4398046511104 == 0 {
		goto b5
	}
	Fn2519(m, aq, p)
	a = m.M
	sx = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	lp = sx
b6:
	f7 = base.I32_wrap_i64(lp)
	if uint32(f7) < 3 {
		goto al
	}
	tc = *(*float64)(unsafe.Add(a, uint32(aq)))
	Fn2550(m, tc, f7)
	a = m.M
al:
	m.G0 = aq + 16
q:
	f8 = c4 + 1
	nx = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(f8) < uint32(nx) {
		c4 = f8
		c5 = c5 + 8
		goto b1
	}
p:
	f9 = *(*int32)(unsafe.Add(a, _consts[80]))
	if f9 < 1 {
		goto b7
	}
	ny = 0
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = ga
	nz = *(*int32)(unsafe.Add(a, _consts[81]))
	gb = nz + ga<<3
	nA = *(*int32)(unsafe.Add(a, uint32(gb)))
	nB = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	Fn2552(m, nA, nB)
	a = m.M
	goto p
b8:
	nl = Fn2598(m)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, _consts[83]))
	nn = Fn2591(m, nm)
	a = m.M
	if nl|nn != 0 {
		goto n
	}
	goto ah
bW:
	ni = 0
	fT = *(*int32)(unsafe.Add(a, _consts[84]))
	if fT == ni {
		goto b8
	}
	nj = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = fT + -1
	fU = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (fU + 1) & 15
	fV = fU << 4
	tb = *(*float64)(unsafe.Add(a, uint32(fV)+uint32(_consts[86])))
	nk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[87])))
	Fn2553(m, tb, nk)
	a = m.M
	goto n
bY:
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = base.I64_extend_i32_u(ao)<<5 | 4
	ap = c1 + 16
	if ao == 0 {
		f = ap
		goto o
	}
	fW = ao & 7
	if fW == 0 {
		f0 = ap
		goto b9
	}
	fX = fW
	c2 = ap
ca:
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(np)
	fY = c2 + 1
	fZ = fX + -1
	if fZ != 0 {
		fX = fZ
		c2 = fY
		goto ca
	}
	f0 = fY
b9:
	if uint32(ao) < 8 {
		f = ap
		goto o
	}
	c3 = f0
cb:
	*(*int64)(unsafe.Add(a, uint32(c3))) = 0
	f1 = c3 + 8
	if f1 != ap+ao {
		c3 = f1
		goto cb
	}
	f = ap
	goto o
am:
	m.G0 = b + 752
	return
bZ:
	gy = O << 2
	c9 = Fn931(m, gy+16, 4)
	a = m.M
	if c9 == 0 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = base.I64_extend_i32_u(gy)<<5 | 4
	g = c9 + 16
cd:
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -4
	gz = 1
	if O == gz {
		goto r
	}
	n0 = 0
	gA = *(*int32)(unsafe.Add(a, _consts[66]))
	gB = *(*int32)(unsafe.Add(a, _consts[70]))
	if O == 2 {
		bB = gz
		goto ce
	}
	gC = O + -1
	gD = 1
	bz = g + 8
	bA = gA + 16
	da = gD
cf:
	gE = -4
	gF = gB + da
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if n1&2 != 0 {
		gH = gE
		goto cg
	}
	sy = *(*int64)(unsafe.Add(a, uint32(bA+-8)))
	if sy == 0 {
		goto ch
	}
	gG = 0
ci:
	gH = gG
cg:
	*(*int32)(unsafe.Add(a, uint32(bz+-4))) = gH
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(gF+1))))
	if n2&2 != 0 {
		gJ = gE
		goto cj
	}
	sz = *(*int64)(unsafe.Add(a, uint32(bA)))
	if sz == 0 {
		goto ck
	}
	gI = 0
cl:
	gJ = gI
cj:
	*(*int32)(unsafe.Add(a, uint32(bz))) = gJ
	db = da + 2
	if 0-gC&-2+db != 1 {
		bz = bz + 8
		bA = bA + 16
		da = db
		goto cf
	}
	if gC&gD == 0 {
		goto r
	}
	bB = db
ce:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gB+bB))))
	if n3&2 != 0 {
		gL = -4
		goto cm
	}
	sA = *(*int64)(unsafe.Add(a, uint32(gA+bB<<3)))
	if sA == 0 {
		goto cn
	}
	gK = 0
co:
	gL = gK
cm:
	*(*int32)(unsafe.Add(a, uint32(g+bB<<2))) = gL
r:
	cz = base.F64_convert_i32_u(O)
	gM = 0
	bC = *(*int32)(unsafe.Add(a, _consts[76]))
	if bC == gM {
		goto b
	}
	if bC == 1 {
		gS = gM
		goto cp
	}
	ar = b + 224
	gN = 0
cq:
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 10 < uint32(gO) {
		goto f
	}
	if int32(1)<<(uint(gO)%32)&1216 == 0 {
		goto f
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(ar+8)))
	if base.F64_lt(l4, cz) == 0 {
		goto f
	}
	gP = g + base.I32_trunc_sat_f64_u(l4)<<2
	n4 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if n4 != -2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = -4
f:
	gQ = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	if 10 < uint32(gQ) {
		goto g
	}
	if int32(1)<<(uint(gQ)%32)&1216 == 0 {
		goto g
	}
	l5 = *(*float64)(unsafe.Add(a, uint32(ar+24)))
	if base.F64_lt(l5, cz) == 0 {
		goto g
	}
	gR = g + base.I32_trunc_sat_f64_u(l5)<<2
	n5 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if n5 != -2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = -4
g:
	dc = gN + 2
	if bC&-2 != dc {
		ar = ar + 32
		gN = dc
		goto cq
	}
	if bC&1 == 0 {
		goto b
	}
	gS = dc
cp:
	gT = b + 224 + gS<<4
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 10 < uint32(gU) {
		goto b
	}
	if int32(1)<<(uint(gU)%32)&1216 == 0 {
		goto b
	}
	l6 = *(*float64)(unsafe.Add(a, uint32(gT)+8))
	if base.F64_lt(l6, cz) == 0 {
		goto b
	}
	gV = g + base.I32_trunc_sat_f64_u(l6)<<2
	n6 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if n6 != -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = -4
b:
	*(*float64)(unsafe.Add(a, _consts[73])) = cz
	ls = 3
	*(*int64)(unsafe.Add(a, _consts[71])) = ls
	n7 = 0
	*(*int64)(unsafe.Add(a, _consts[72])) = ls
	*(*float64)(unsafe.Add(a, _consts[74])) = base.F64_convert_i32_u(g)
	gW = 2
	m.Host.Op(m, int32(14), gW)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(dd) < uint32(gW) {
		dg = dd
		goto cr
	}
	de = g + 4
	gX = dd
	as = 1
cs:
	n8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if n8 != -3 {
		bE = gX
		goto ct
	}
	gY = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(n9+as<<3))) = 0
	oa = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*uint8)(unsafe.Add(a, uint32(oa+as))) = uint8(gY)
	ob = *(*int32)(unsafe.Add(a, _consts[79]))
	gZ = ob + as<<2
	oc = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if oc == gY {
		goto cu
	}
	od = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[67]))
	if g0 == od {
		goto cv
	}
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[89]))
	g1 = g0
	bD = of
	g2 = oe
cw:
	og = *(*int32)(unsafe.Add(a, uint32(bD)))
	if og != as {
		df = g1
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = -1
	oh = *(*int32)(unsafe.Add(a, _consts[67]))
	df = oh
cx:
	g3 = g2 + 1
	if uint32(g3) < uint32(df) {
		g1 = df
		bD = bD + 4
		g2 = g3
		goto cw
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
cu:
	oi = *(*int32)(unsafe.Add(a, _consts[65]))
	bE = oi
ct:
	g4 = as + 1
	if uint32(g4) < uint32(bE) {
		de = de + 4
		gX = bE
		as = g4
		goto cs
	}
	dg = bE
cr:
	g5 = 4
	lt = base.I64_extend_i32_u(dg+1) * base.I64_extend_i32_u(g5)
	if base.I32_wrap_i64(int64(uint64(lt)>>32)) != 0 {
		goto cy
	}
	at = base.I32_wrap_i64(lt)
	dh = Fn931(m, at+16, 4)
	a = m.M
	if dh != 0 {
		goto cz
	}
cy:
	oj = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = 48
	i = oj
s:
	lu = base.I64_extend_i32_u(dg) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lu)>>32)) != 0 {
		goto cA
	}
	av = base.I32_wrap_i64(lu)
	dk = Fn931(m, av+16, 4)
	a = m.M
	if dk != 0 {
		goto cB
	}
cA:
	ol = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = 48
	s = ol
h:
	hi = Fn1002(m, f)
	a = m.M
	on = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(on) < 2 {
		bK = hi
		goto an
	}
	bF = g + g5
	hj = 1
	dn = 8
	bG = hi
cC:
	hk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hk < 1 {
		ax = bG
		goto t
	}
	oo = *(*int32)(unsafe.Add(a, uint32(i+hk<<2)))
	if oo != 0 {
		ax = bG
		goto t
	}
	op = *(*int32)(unsafe.Add(a, _consts[66]))
	a0 = *(*int64)(unsafe.Add(a, uint32(op+dn)))
	if 18444492273895866367 < uint64(a0) {
		goto cD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
ao:
	sB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sC
	hm = b + 96
	cA = *(*float64)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	if hn != 4 {
		l7 = cA
		goto cE
	}
	if base.F64_lt(cA, float64(2.251799813685248e+15)) != 0 {
		goto ap
	}
	l7 = base.F64_add(cA, float64(-2.251799813685248e+15))
cE:
	ho = 1
	hp = base.I32_trunc_sat_f64_s(l7)
	if hp < ho {
		goto ap
	}
	oq = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(hp) < uint32(oq) {
		hq = ho
		goto cF
	}
ap:
	or = Fn2577(m, cA, hn)
	a = m.M
	hq = or
cF:
	if hq == 0 {
		ax = bG
		goto t
	}
	hr = 1
	os = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i+os<<2))) = hr
	ax = hr
t:
	hs = hj + 1
	ht = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(hs) < uint32(ht) {
		bF = bF + 4
		hj = hs
		dn = dn + 8
		bG = ax
		goto cC
	}
	if uint32(ht) < 2 {
		bK = ax
		goto an
	}
	bH = 4
	bI = 8
	a8 = 1
	ay = ax
cG:
	hu = g + bH
	ot = *(*int32)(unsafe.Add(a, uint32(hu)))
	if ot < -1 {
		w = ay
		goto a
	}
	hv = s + a8
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if ou != 0 {
		w = ay
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, _consts[66]))
	a1 = *(*int64)(unsafe.Add(a, uint32(ov+bI)))
	if 18444492273895866367 < uint64(a1) {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
aq:
	sD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sE
	hx = b + 80
	cB = *(*float64)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	if hy != 4 {
		l8 = cB
		goto cI
	}
	if base.F64_lt(cB, float64(2.251799813685248e+15)) != 0 {
		goto ar
	}
	l8 = base.F64_add(cB, float64(-2.251799813685248e+15))
cI:
	hz = 1
	hA = base.I32_trunc_sat_f64_s(l8)
	if hA < hz {
		goto ar
	}
	ow = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(hA) < uint32(ow) {
		hB = hz
		goto cJ
	}
ar:
	ox = Fn2577(m, cB, hy)
	a = m.M
	hB = ox
cJ:
	if hB != 0 {
		goto as
	}
	oy = *(*int32)(unsafe.Add(a, _consts[70]))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+a8))))
	if oz&1 != 0 {
		goto at
	}
	oA = *(*int32)(unsafe.Add(a, _consts[79]))
	oB = *(*int32)(unsafe.Add(a, uint32(oA+bH)))
	if oB != 0 {
		goto at
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(f+a8))))
	if oC == 0 {
		w = ay
		goto a
	}
at:
	do = *(*int32)(unsafe.Add(a, uint32(hu)))
	if do == 0 {
		goto as
	}
	if do < 1 {
		w = ay
		goto a
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i+do<<2)))
	if oD == 0 {
		w = ay
		goto a
	}
as:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(bJ)
	oE = *(*int32)(unsafe.Add(a, _consts[66]))
	q = *(*int64)(unsafe.Add(a, uint32(oE+bI)))
	if q == 0 {
		w = bJ
		goto a
	}
	if 18444492273895866367 < uint64(q) {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
au:
	sF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sG
	hD = b + 64
	cC = *(*float64)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if hE != 4 {
		l9 = cC
		goto cL
	}
	if base.F64_lt(cC, float64(2.251799813685248e+15)) != 0 {
		goto av
	}
	l9 = base.F64_add(cC, float64(-2.251799813685248e+15))
cL:
	hF = 1
	hG = base.I32_trunc_sat_f64_s(l9)
	if hG < hF {
		goto av
	}
	oF = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(hG) < uint32(oF) {
		hH = hF
		goto cM
	}
av:
	oG = Fn2577(m, cC, hE)
	a = m.M
	hH = oG
cM:
	if hH != 0 {
		w = bJ
		goto a
	}
	oH = m.G0
	az = oH - 16
	m.G0 = az
	if uint64(q) < 18444492273895866368 {
		goto aw
	}
	if q&4398046511104 == 0 {
		goto cN
	}
	Fn2519(m, az, q)
	a = m.M
	sH = *(*int64)(unsafe.Add(a, uint32(az)+8))
	lv = sH
cO:
	hI = base.I32_wrap_i64(lv)
	if uint32(hI) < 3 {
		goto aw
	}
	tf = *(*float64)(unsafe.Add(a, uint32(az)))
	Fn2550(m, tf, hI)
	a = m.M
aw:
	m.G0 = az + 16
	w = bJ
a:
	hJ = a8 + 1
	oI = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(hJ) < uint32(oI) {
		bH = bH + 4
		bI = bI + 8
		a8 = hJ
		ay = w
		goto cG
	}
	bK = w
an:
	oJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[67]))
	if hK == oJ {
		hW = bK
		goto u
	}
	dp = 0
	dq = dp
	bL = hK
	hL = dp
	dr = dp
	a9 = bK
cP:
	oK = *(*int32)(unsafe.Add(a, _consts[68]))
	r = *(*int64)(unsafe.Add(a, uint32(oK+dq)))
	if r == 0 {
		ba = bL
		bb = a9
		goto v
	}
	oL = *(*int32)(unsafe.Add(a, _consts[89]))
	hM = *(*int32)(unsafe.Add(a, uint32(oL+dr)))
	if hM < 1 {
		ba = bL
		bb = a9
		goto v
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(s+hM))))
	if oM == 0 {
		ba = bL
		bb = a9
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
ax:
	sI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sJ
	hO = b + 48
	cD = *(*float64)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	if hP != 4 {
		ma = cD
		goto cR
	}
	if base.F64_lt(cD, float64(2.251799813685248e+15)) != 0 {
		goto ay
	}
	ma = base.F64_add(cD, float64(-2.251799813685248e+15))
cR:
	hQ = 1
	hR = base.I32_trunc_sat_f64_s(ma)
	if hR < hQ {
		goto ay
	}
	oN = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(hR) < uint32(oN) {
		hS = hQ
		goto cS
	}
ay:
	oO = Fn2577(m, cD, hP)
	a = m.M
	hS = oO
cS:
	if hS != 0 {
		hU = a9
		goto cT
	}
	oP = m.G0
	aA = oP - 16
	m.G0 = aA
	if uint64(r) < 18444492273895866368 {
		goto az
	}
	if r&4398046511104 == 0 {
		goto cU
	}
	Fn2519(m, aA, r)
	a = m.M
	sK = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	lw = sK
cV:
	hT = base.I32_wrap_i64(lw)
	if uint32(hT) < 3 {
		goto az
	}
	tg = *(*float64)(unsafe.Add(a, uint32(aA)))
	Fn2550(m, tg, hT)
	a = m.M
az:
	m.G0 = aA + 16
	hU = 1
cT:
	oQ = *(*int32)(unsafe.Add(a, _consts[67]))
	ba = oQ
	bb = hU
v:
	hV = hL + 1
	if uint32(hV) < uint32(ba) {
		dq = dq + 8
		bL = ba
		hL = hV
		dr = dr + 4
		a9 = bb
		goto cP
	}
	hW = bb
u:
	hX = *(*int32)(unsafe.Add(a, _consts[80]))
	if hX < 1 {
		goto cW
	}
	oR = 0
	hY = hX + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = hY
	oS = *(*int32)(unsafe.Add(a, _consts[81]))
	hZ = oS + hY<<3
	oT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	oU = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	Fn2552(m, oT, oU)
	a = m.M
	goto u
ai:
	if f == 0 {
		goto aA
	}
	lq = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	gl = int32(1) << (uint(base.I32_wrap_i64(lq)) % 32)
	bx = f - gl
	c6 = int32(int64(base.I32_wrap_i64(int64(uint64(lq)>>5))) + int64(gl))
	if 32768 < uint32(c6+4) {
		goto cX
	}
	gm = 32 - base.I32_clz(c6+3)
	gn = gm & 65535 << 2
	nT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gm)&65535)%64))+-4))) = nT
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[75]))) = bx
cY:
	nV = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[90]))
	if c7 == nV {
		goto aB
	}
	lr = *(*int64)(unsafe.Add(a, uint32(c7+-8)))
	gs = int32(1) << (uint(base.I32_wrap_i64(lr)) % 32)
	by = c7 - gs
	c8 = int32(int64(base.I32_wrap_i64(int64(uint64(lr)>>5))) + int64(gs))
	if 32768 < uint32(c8+4) {
		goto cZ
	}
	gt = 32 - base.I32_clz(c8+3)
	gu = gt & 65535 << 2
	nW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gt)&65535)%64))+-4))) = nW
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[75]))) = by
c0:
	nY = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = nY
	goto am
b2:
	if p&4398046511104 != 0 {
		f2 = b + 736
		*(*int64)(unsafe.Add(a, uint32(f2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(f2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aj
b5:
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	lp = int64(uint64(p)>>43) & 255
	goto b6
c1:
	nF = Fn2598(m)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, _consts[83]))
	nH = Fn2591(m, nG)
	a = m.M
	if nF|nH == 0 {
		goto aC
	}
w:
	gf = *(*int32)(unsafe.Add(a, _consts[80]))
	if gf < 1 {
		goto c2
	}
	nI = 0
	gg = gf + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = gg
	nJ = *(*int32)(unsafe.Add(a, _consts[81]))
	gh = nJ + gg<<3
	nK = *(*int32)(unsafe.Add(a, uint32(gh)))
	nL = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	Fn2552(m, nK, nL)
	a = m.M
	goto w
b7:
	nC = 0
	gc = *(*int32)(unsafe.Add(a, _consts[84]))
	if gc == nC {
		goto c1
	}
	nD = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = gc + -1
	gd = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (gd + 1) & 15
	ge = gd << 4
	td = *(*float64)(unsafe.Add(a, uint32(ge)+uint32(_consts[86])))
	nE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[87])))
	Fn2553(m, td, nE)
	a = m.M
	goto p
aC:
	nS = Fn1002(m, f)
	a = m.M
	if nS != 0 {
		goto b0
	}
	goto ai
c3:
	nP = Fn2598(m)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, _consts[83]))
	nR = Fn2591(m, nQ)
	a = m.M
	if nP|nR != 0 {
		goto w
	}
	goto aC
c2:
	nM = 0
	gi = *(*int32)(unsafe.Add(a, _consts[84]))
	if gi == nM {
		goto c3
	}
	nN = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = gi + -1
	gj = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (gj + 1) & 15
	gk = gj << 4
	te = *(*float64)(unsafe.Add(a, uint32(gk)+uint32(_consts[86])))
	nO = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[87])))
	Fn2553(m, te, nO)
	a = m.M
	goto w
aA:
	goto cY
cX:
	gp = 16
	gq = 32 - base.I32_clz(int32(uint32(c6+65543)>>(uint(gp)%32))+-1)
	gr = gq & 65535 << 2
	nU = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gq)&65535)%64))<<(uint(gp)%32)+-4))) = nU
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[82]))) = bx
	goto aA
aB:
	goto c0
cZ:
	gv = 16
	gw = 32 - base.I32_clz(int32(uint32(c8+65543)>>(uint(gv)%32))+-1)
	gx = gw & 65535 << 2
	nX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gw)&65535)%64))<<(uint(gv)%32)+-4))) = nX
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[82]))) = by
	goto aB
cc:
	nZ = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = 48
	g = nZ
	goto cd
ch:
	gG = -2
	goto ci
ck:
	gI = -2
	goto cl
cn:
	gK = -2
	goto co
cz:
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = base.I64_extend_i32_u(at)<<5 | 4
	au = dh + 16
	if at == 0 {
		i = au
		goto s
	}
	g6 = at & 7
	if g6 == 0 {
		ha = au
		goto c4
	}
	g7 = g6
	di = au
c5:
	ok = 0
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ok)
	g8 = di + 1
	g9 = g7 + -1
	if g9 != 0 {
		g7 = g9
		di = g8
		goto c5
	}
	ha = g8
c4:
	if uint32(at) < 8 {
		i = au
		goto s
	}
	dj = ha
c6:
	*(*int64)(unsafe.Add(a, uint32(dj))) = 0
	hb = dj + 8
	if hb != au+at {
		dj = hb
		goto c6
	}
	i = au
	goto s
cB:
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = base.I64_extend_i32_u(av)<<5 | 4
	aw = dk + 16
	if av == 0 {
		s = aw
		goto h
	}
	hc = av & 7
	if hc == 0 {
		hg = aw
		goto c7
	}
	hd = hc
	dl = aw
c8:
	om = 0
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(om)
	he = dl + 1
	hf = hd + -1
	if hf != 0 {
		hd = hf
		dl = he
		goto c8
	}
	hg = he
c7:
	if uint32(av) < 8 {
		s = aw
		goto h
	}
	dm = hg
c9:
	*(*int64)(unsafe.Add(a, uint32(dm))) = 0
	hh = dm + 8
	if hh != aw+av {
		dm = hh
		goto c9
	}
	s = aw
	goto h
da:
	pb = 0
	pc = *(*int32)(unsafe.Add(a, _consts[91]))
	lx = base.I64_extend_i32_u(int32(uint32(pc)>>4)+1) * base.I64_extend_i32_u(int32(2))
	if base.I32_wrap_i64(int64(uint64(lx)>>32)) != 0 {
		goto db
	}
	aB = base.I32_wrap_i64(lx)
	ds = Fn931(m, aB+16, 4)
	a = m.M
	if ds != 0 {
		goto dc
	}
db:
	pd = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = 48
	bM = pd
x:
	*(*int32)(unsafe.Add(a, _consts[92])) = bM
	ly = base.I64_extend_i32_u(int32(65001)) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(ly)>>32)) != 0 {
		goto dd
	}
	aD = base.I32_wrap_i64(ly)
	dv = Fn931(m, aD+16, 4)
	a = m.M
	if dv != 0 {
		goto de
	}
dd:
	pf = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = 48
	bN = pf
y:
	*(*int32)(unsafe.Add(a, _consts[93])) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[65]))
	lz = base.I64_extend_i32_u(bO) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(lz)>>32)) != 0 {
		goto df
	}
	aF = base.I32_wrap_i64(lz)
	dy = Fn931(m, aF+16, 4)
	a = m.M
	if dy != 0 {
		goto dg
	}
df:
	ph = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = 48
	D = ph
z:
	is = bO<<2 + 4
	if is == 0 {
		goto dh
	}
	base.MemoryFill(m, i, int32(0), is)
dh:
	bP = 0
	if uint32(bO) < 2 {
		dP = bP
		dQ = bP
		dR = bP
		aT = pb
		aU = bP
		goto A
	}
	P = 0
	bc = 4
	bQ = bO
	dB = 8
	aH = 1
	Q = P
	R = P
	S = P
	aI = P
	aJ = P
	T = P
	U = P
di:
	dC = g + bc
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD < -1 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(s+aH))))
	if pj != 0 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, _consts[70]))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+aH))))
	if pl&1 != 0 {
		goto aD
	}
	pm = *(*int32)(unsafe.Add(a, _consts[79]))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+bc)))
	if pn != 0 {
		goto aD
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(f+aH))))
	if po == 0 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
aD:
	if dD < 1 {
		goto j
	}
	pp = *(*int32)(unsafe.Add(a, uint32(i+dD<<2)))
	if pp == 0 {
		goto j
	}
aE:
	it = *(*int32)(unsafe.Add(a, _consts[80]))
	if it < 1 {
		goto dj
	}
	pq = 0
	iu = it + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = iu
	pr = *(*int32)(unsafe.Add(a, _consts[81]))
	iv = pr + iu<<3
	ps = *(*int32)(unsafe.Add(a, uint32(iv)))
	pt = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	Fn2552(m, ps, pt)
	a = m.M
	goto aE
cD:
	if a0&4398046511104 != 0 {
		hl = b + 736
		*(*int64)(unsafe.Add(a, uint32(hl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(a0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(a0))
	goto ao
cH:
	if a1&4398046511104 != 0 {
		hw = b + 736
		*(*int64)(unsafe.Add(a, uint32(hw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(a1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(a1))
	goto aq
cK:
	if q&4398046511104 != 0 {
		hC = b + 736
		*(*int64)(unsafe.Add(a, uint32(hC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto au
cN:
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	lv = int64(uint64(q)>>43) & 255
	goto cO
cQ:
	if r&4398046511104 != 0 {
		hN = b + 736
		*(*int64)(unsafe.Add(a, uint32(hN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto ax
cU:
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	lw = int64(uint64(r)>>43) & 255
	goto cV
dk:
	oY = Fn2598(m)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, _consts[83]))
	o0 = Fn2591(m, oZ)
	a = m.M
	if oY|o0 == 0 {
		goto aF
	}
B:
	h3 = *(*int32)(unsafe.Add(a, _consts[80]))
	if h3 < 1 {
		goto dl
	}
	o1 = 0
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = h4
	o2 = *(*int32)(unsafe.Add(a, _consts[81]))
	h5 = o2 + h4<<3
	o3 = *(*int32)(unsafe.Add(a, uint32(h5)))
	o4 = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Fn2552(m, o3, o4)
	a = m.M
	goto B
cW:
	oV = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[84]))
	if h0 == oV {
		goto dk
	}
	oW = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = h0 + -1
	h1 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (h1 + 1) & 15
	h2 = h1 << 4
	th = *(*float64)(unsafe.Add(a, uint32(h2)+uint32(_consts[86])))
	oX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[87])))
	Fn2553(m, th, oX)
	a = m.M
	goto u
aF:
	if hW != 0 {
		goto h
	}
	goto da
dm:
	o8 = Fn2598(m)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, _consts[83]))
	pa = Fn2591(m, o9)
	a = m.M
	if o8|pa != 0 {
		goto B
	}
	goto aF
dl:
	o5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[84]))
	if h6 == o5 {
		goto dm
	}
	o6 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = h6 + -1
	h7 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (h7 + 1) & 15
	h8 = h7 << 4
	ti = *(*float64)(unsafe.Add(a, uint32(h8)+uint32(_consts[86])))
	o7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[87])))
	Fn2553(m, ti, o7)
	a = m.M
	goto B
dc:
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = base.I64_extend_i32_u(aB)<<5 | 4
	aC = ds + 16
	if aB == 0 {
		bM = aC
		goto x
	}
	h9 = aB & 7
	if h9 == 0 {
		id = aC
		goto dn
	}
	ia = h9
	dt = aC
do:
	pe = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(pe)
	ib = dt + 1
	ic = ia + -1
	if ic != 0 {
		ia = ic
		dt = ib
		goto do
	}
	id = ib
dn:
	if uint32(aB) < 8 {
		bM = aC
		goto x
	}
	du = id
dp:
	*(*int64)(unsafe.Add(a, uint32(du))) = 0
	ie = du + 8
	if ie != aC+aB {
		du = ie
		goto dp
	}
	bM = aC
	goto x
de:
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = base.I64_extend_i32_u(aD)<<5 | 4
	aE = dv + 16
	if aD == 0 {
		bN = aE
		goto y
	}
	ig = aD & 7
	if ig == 0 {
		ik = aE
		goto dq
	}
	ih = ig
	dw = aE
dr:
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(pg)
	ii = dw + 1
	ij = ih + -1
	if ij != 0 {
		ih = ij
		dw = ii
		goto dr
	}
	ik = ii
dq:
	if uint32(aD) < 8 {
		bN = aE
		goto y
	}
	dx = ik
ds:
	*(*int64)(unsafe.Add(a, uint32(dx))) = 0
	il = dx + 8
	if il != aE+aD {
		dx = il
		goto ds
	}
	bN = aE
	goto y
dg:
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = base.I64_extend_i32_u(aF)<<5 | 4
	aG = dy + 16
	if aF == 0 {
		D = aG
		goto z
	}
	im = aF & 7
	if im == 0 {
		iq = aG
		goto dt
	}
	in = im
	dz = aG
du:
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(pi)
	io = dz + 1
	ip = in + -1
	if ip != 0 {
		in = ip
		dz = io
		goto du
	}
	iq = io
dt:
	if uint32(aF) < 8 {
		D = aG
		goto z
	}
	dA = iq
dv:
	*(*int64)(unsafe.Add(a, uint32(dA))) = 0
	ir = dA + 8
	if ir != aG+aF {
		dA = ir
		goto dv
	}
	D = aG
	goto z
A:
	qg = *(*int32)(unsafe.Add(a, _consts[67]))
	if qg != 0 {
		goto dw
	}
	dS = 0
	b5 = dS
	md = float64(0)
	bk = dS
	bl = dS
C:
	jn = *(*int32)(unsafe.Add(a, _consts[80]))
	if jn < 1 {
		goto dx
	}
	qP = 0
	jo = jn + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = jo
	qQ = *(*int32)(unsafe.Add(a, _consts[81]))
	jp = qQ + jo<<3
	qR = *(*int32)(unsafe.Add(a, uint32(jp)))
	qS = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	Fn2552(m, qR, qS)
	a = m.M
	goto C
dy:
	if uint32(V) < 2 {
		dP = aK
		dQ = aL
		dR = aM
		aT = aN
		aU = aO
		goto A
	}
	pR = *(*int32)(unsafe.Add(a, _consts[70]))
	bT = 1
	dI = V
	bU = pR
	bV = 8
	bf = aK
	aP = aL
	aQ = aM
	bg = aN
	bh = aO
	aR = bd
	aS = be
dz:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bU+bT))))
	if pS&2 == 0 {
		bX = dI
		dM = bU
		bY = bf
		bZ = aP
		b0 = aQ
		b1 = bg
		b2 = bh
		dN = aR
		dO = aS
		goto D
	}
	pT = *(*int32)(unsafe.Add(a, _consts[66]))
	sP = *(*int64)(unsafe.Add(a, uint32(pT+bV)))
	if sP == 0 {
		bX = dI
		dM = bU
		bY = bf
		bZ = aP
		b0 = aQ
		b1 = bg
		b2 = bh
		dN = aR
		dO = aS
		goto D
	}
aG:
	iO = *(*int32)(unsafe.Add(a, _consts[80]))
	if iO < 1 {
		goto dA
	}
	pU = 0
	iP = iO + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = iP
	pV = *(*int32)(unsafe.Add(a, _consts[81]))
	iQ = pV + iP<<3
	pW = *(*int32)(unsafe.Add(a, uint32(iQ)))
	pX = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	Fn2552(m, pW, pX)
	a = m.M
	goto aG
i:
	iN = aH + 1
	if uint32(iN) < uint32(V) {
		bc = bc + 4
		bQ = V
		dB = dB + 8
		aH = iN
		Q = aK
		R = aL
		S = aM
		aI = aN
		aJ = aO
		T = bd
		U = be
		goto di
	}
	goto dy
aH:
	*(*int32)(unsafe.Add(a, uint32(D+bc))) = dE
	if R != U {
		dF = aI
		iJ = U
		goto dB
	}
	iI = U<<1 + 64
	pF = Fn933(m, aI, iI<<2)
	a = m.M
	dF = pF
	iJ = iI
dB:
	*(*int32)(unsafe.Add(a, uint32(dF+R<<2))) = aH
	if S != T {
		dG = aJ
		iL = T
		goto dC
	}
	iK = T<<1 + 64
	pG = Fn933(m, aJ, iK<<2)
	a = m.M
	dG = pG
	iL = iK
dC:
	*(*int32)(unsafe.Add(a, uint32(dG+S<<2))) = dE
	pH = *(*int32)(unsafe.Add(a, _consts[66]))
	t = *(*int64)(unsafe.Add(a, uint32(pH+dB)))
	pI = m.G0
	c = pI - 80
	m.G0 = c
	if uint64(t) < 18444492273895866368 {
		goto dD
	}
	if t&4398046511104 != 0 {
		goto dE
	}
	ej = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ej
	cq = int64(uint64(t)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cq
	sL = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = sL
	pJ = Fn2597(m, c)
	a = m.M
	if pJ == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cq
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ej
	cE = ej
	lB = cq
dF:
	if lB != 4 {
		ek = cE
		goto aI
	}
	if base.F64_lt(cE, float64(2.251799813685248e+15)) != 0 {
		bS = 0
		goto dG
	}
	ek = base.F64_add(cE, float64(-2.251799813685248e+15))
aI:
	bS = base.I32_trunc_sat_f64_s(ek)
dG:
	iM = 0
	pM = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bS) < uint32(pM) {
		dH = iM
		goto aJ
	}
	pN = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(pN) <= uint32(bS) {
		dH = iM
		goto aJ
	}
	pO = *(*int32)(unsafe.Add(a, _consts[92]))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO+int32(uint32(bS)>>3)&536870910))))
	dH = pP
aJ:
	Fn998(m, dH)
	a = m.M
dH:
	m.G0 = c + 80
	pQ = *(*int32)(unsafe.Add(a, _consts[65]))
	V = pQ
	aK = iH
	aL = R + 1
	aM = S + 1
	aN = dF
	aO = dG
	bd = iL
	be = iJ
	goto i
j:
	iA = *(*int32)(unsafe.Add(a, _consts[80]))
	if iA < 1 {
		goto dI
	}
	py = 0
	iB = iA + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = iB
	pz = *(*int32)(unsafe.Add(a, _consts[81]))
	iC = pz + iB<<3
	pA = *(*int32)(unsafe.Add(a, uint32(iC)))
	pB = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	Fn2552(m, pA, pB)
	a = m.M
	goto j
dJ:
	px = *(*int32)(unsafe.Add(a, uint32(dC)))
	iz = *(*int32)(unsafe.Add(a, uint32(i+px<<2)))
	*(*int32)(unsafe.Add(a, _consts[94])) = iz
	dE = iz
	iH = Q
	goto aH
dj:
	pu = 0
	iw = *(*int32)(unsafe.Add(a, _consts[84]))
	if iw == pu {
		goto dJ
	}
	pv = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = iw + -1
	ix = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (ix + 1) & 15
	iy = ix << 4
	tj = *(*float64)(unsafe.Add(a, uint32(iy)+uint32(_consts[86])))
	pw = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[87])))
	Fn2553(m, tj, pw)
	a = m.M
	goto aE
dK:
	bR = Q + base.B2i32(uint32(Q) < 65000)
	*(*int32)(unsafe.Add(a, _consts[94])) = bR
	iG = *(*int32)(unsafe.Add(a, uint32(dC)))
	if iG < 1 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(i+iG<<2))) = bR
dL:
	dE = bR
	iH = bR
	goto aH
dI:
	pC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[84]))
	if iD == pC {
		goto dK
	}
	pD = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = iD + -1
	iE = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (iE + 1) & 15
	iF = iE << 4
	tk = *(*float64)(unsafe.Add(a, uint32(iF)+uint32(_consts[86])))
	pE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[87])))
	Fn2553(m, tk, pE)
	a = m.M
	goto j
dM:
	Fn2519(m, c+48, t)
	a = m.M
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	tl = *(*float64)(unsafe.Add(a, uint32(c)+48))
	cE = tl
	lB = sO
	goto dF
E:
	Fn2579(m, t)
	a = m.M
	goto dH
dE:
	Fn2519(m, c+64, t)
	a = m.M
	sM = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = sN
	pL = Fn2597(m, c+16)
	a = m.M
	if pL != 0 {
		goto dM
	}
	goto E
dD:
	lA = 1
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = lA
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = lA
	pK = Fn2597(m, c+32)
	a = m.M
	if pK == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	ek = base.F64_reinterpret_i64(t)
	goto aI
dN:
	dP = bY
	dQ = bZ
	dR = b0
	aT = b1
	aU = b2
	goto A
D:
	i0 = bT + 1
	if uint32(i0) < uint32(bX) {
		bT = i0
		dI = bX
		bU = dM
		bV = bV + 8
		bf = bY
		aP = bZ
		aQ = b0
		bg = b1
		bh = b2
		aR = dN
		aS = dO
		goto dz
	}
	goto dN
dO:
	iU = bf + base.B2i32(uint32(bf) < 65000)
	*(*int32)(unsafe.Add(a, _consts[94])) = iU
	if aP != aS {
		dJ = bg
		iW = aS
		goto dP
	}
	iV = aS<<1 + 64
	p1 = Fn933(m, bg, iV<<2)
	a = m.M
	dJ = p1
	iW = iV
dP:
	*(*int32)(unsafe.Add(a, uint32(dJ+aP<<2))) = bT
	p2 = *(*int32)(unsafe.Add(a, _consts[94]))
	if aQ != aR {
		dK = bh
		iY = aR
		goto dQ
	}
	iX = aR<<1 + 64
	p3 = Fn933(m, bh, iX<<2)
	a = m.M
	dK = p3
	iY = iX
dQ:
	*(*int32)(unsafe.Add(a, uint32(dK+aQ<<2))) = p2
	p4 = *(*int32)(unsafe.Add(a, _consts[66]))
	u = *(*int64)(unsafe.Add(a, uint32(p4+bV)))
	p5 = m.G0
	d = p5 - 80
	m.G0 = d
	if uint64(u) < 18444492273895866368 {
		goto dR
	}
	if u&4398046511104 != 0 {
		goto dS
	}
	el = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = el
	cr = int64(uint64(u)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cr
	sQ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d))) = sQ
	p6 = Fn2597(m, d)
	a = m.M
	if p6 == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cr
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = el
	cF = el
	lD = cr
dT:
	if lD != 4 {
		em = cF
		goto aK
	}
	if base.F64_lt(cF, float64(2.251799813685248e+15)) != 0 {
		bW = 0
		goto dU
	}
	em = base.F64_add(cF, float64(-2.251799813685248e+15))
aK:
	bW = base.I32_trunc_sat_f64_s(em)
dU:
	iZ = 0
	p9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bW) < uint32(p9) {
		dL = iZ
		goto aL
	}
	qa = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(qa) <= uint32(bW) {
		dL = iZ
		goto aL
	}
	qb = *(*int32)(unsafe.Add(a, _consts[92]))
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(qb+int32(uint32(bW)>>3)&536870910))))
	dL = qc
aL:
	Fn998(m, dL)
	a = m.M
dV:
	m.G0 = d + 80
	qd = 0
	qe = *(*int32)(unsafe.Add(a, _consts[65]))
	qf = *(*int32)(unsafe.Add(a, _consts[70]))
	bX = qe
	dM = qf
	bY = iU
	bZ = aP + 1
	b0 = aQ + 1
	b1 = dJ
	b2 = dK
	dN = iY
	dO = iW
	goto D
dA:
	pY = 0
	iR = *(*int32)(unsafe.Add(a, _consts[84]))
	if iR == pY {
		goto dO
	}
	pZ = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = iR + -1
	iS = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (iS + 1) & 15
	iT = iS << 4
	tm = *(*float64)(unsafe.Add(a, uint32(iT)+uint32(_consts[86])))
	p0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[87])))
	Fn2553(m, tm, p0)
	a = m.M
	goto aG
dW:
	Fn2519(m, d+48, u)
	a = m.M
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	tn = *(*float64)(unsafe.Add(a, uint32(d)+48))
	cF = tn
	lD = sT
	goto dT
F:
	Fn2579(m, u)
	a = m.M
	goto dV
dS:
	Fn2519(m, d+64, u)
	a = m.M
	sR = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sS
	p8 = Fn2597(m, d+16)
	a = m.M
	if p8 != 0 {
		goto dW
	}
	goto F
dR:
	lC = 1
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = lC
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = lC
	p7 = Fn2597(m, d+32)
	a = m.M
	if p7 == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	em = base.F64_reinterpret_i64(u)
	goto aK
dw:
	x = 0
	bi = x
	y = x
	z = x
	dT = x
	bj = x
	A = dP
	E = x
	F = x
	B = x
	C = x
dX:
	qh = *(*int32)(unsafe.Add(a, _consts[68]))
	ac = *(*int64)(unsafe.Add(a, uint32(qh+bi)))
	if ac == 0 {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qi = *(*int32)(unsafe.Add(a, _consts[89]))
	i1 = *(*int32)(unsafe.Add(a, uint32(qi+bj)))
	if -1 < i1 {
		goto dY
	}
	if 18444492273895866367 < uint64(ac) {
		goto dZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
aM:
	sU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sV
	i3 = b + 32
	cG = *(*float64)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i4 != 4 {
		mb = cG
		goto d0
	}
	if base.F64_lt(cG, float64(2.251799813685248e+15)) != 0 {
		goto aN
	}
	mb = base.F64_add(cG, float64(-2.251799813685248e+15))
d0:
	i5 = 1
	i6 = base.I32_trunc_sat_f64_s(mb)
	if i6 < i5 {
		goto aN
	}
	qj = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(i6) < uint32(qj) {
		i7 = i5
		goto d1
	}
aN:
	qk = Fn2577(m, cG, i4)
	a = m.M
	i7 = qk
d1:
	if i7 == 0 {
		goto G
	}
	ql = *(*int32)(unsafe.Add(a, _consts[68]))
	ad = *(*int64)(unsafe.Add(a, uint32(ql+bi)))
	if 18444492273895866367 < uint64(ad) {
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	en = base.F64_reinterpret_i64(ad)
aO:
	b3 = base.I32_trunc_sat_f64_s(en)
d3:
	qm = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b3) < uint32(qm) {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qn = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(qn) <= uint32(b3) {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qo = *(*int32)(unsafe.Add(a, _consts[92]))
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(qo+int32(uint32(b3)>>3)&536870910))))
	if qp != 0 {
		goto G
	}
	W = y
	X = z
	aV = A
	Y = E
	Z = F
	aW = B
	aX = C
c:
	jm = dT + 1
	qO = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(jm) < uint32(qO) {
		bi = bi + 8
		y = W
		z = X
		dT = jm
		bj = bj + 4
		A = aV
		E = Y
		F = Z
		B = aW
		C = aX
		goto dX
	}
	b5 = W
	md = base.F64_convert_i32_u(X)
	bk = Y
	bl = Z
	goto C
G:
	qr = *(*int32)(unsafe.Add(a, _consts[89]))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+bj)))
aP:
	i9 = *(*int32)(unsafe.Add(a, _consts[80]))
	if i9 < 1 {
		goto d4
	}
	qt = 0
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = ja
	qu = *(*int32)(unsafe.Add(a, _consts[81]))
	jb = qu + ja<<3
	qv = *(*int32)(unsafe.Add(a, uint32(jb)))
	qw = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	Fn2552(m, qv, qw)
	a = m.M
	goto aP
dY:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(s+i1))))
	if qq != 0 {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	goto G
dZ:
	if ac&4398046511104 != 0 {
		i2 = b + 736
		*(*int64)(unsafe.Add(a, uint32(i2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto aM
d2:
	if ad&4398046511104 == 0 {
		goto d5
	}
	i8 = b + 208
	*(*int64)(unsafe.Add(a, uint32(i8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
	sW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+216)))
	to = *(*float64)(unsafe.Add(a, uint32(b)+208))
	cH = to
	lF = sW
d6:
	if lF != 4 {
		en = cH
		goto aO
	}
	if base.F64_lt(cH, float64(2.251799813685248e+15)) != 0 {
		b3 = 0
		goto d3
	}
	en = base.F64_add(cH, float64(-2.251799813685248e+15))
	goto aO
d5:
	lE = int64(uint64(ad)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lE
	mc = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = mc
	cH = mc
	lF = lE
	goto d6
d7:
	if -1 < qs {
		goto d8
	}
	jf = A + base.B2i32(uint32(A) < 65000)
	jg = jf
	dU = jf
d9:
	*(*int32)(unsafe.Add(a, _consts[94])) = dU
	if y != C {
		dV = E
		ji = C
		goto ea
	}
	jh = C<<1 + 64
	qD = Fn933(m, E, jh<<2)
	a = m.M
	dV = qD
	ji = jh
ea:
	*(*int32)(unsafe.Add(a, uint32(dV+y<<2))) = dT
	if z != B {
		dW = F
		jk = B
		goto eb
	}
	jj = B<<1 + 64
	qE = Fn933(m, F, jj<<2)
	a = m.M
	dW = qE
	jk = jj
eb:
	*(*int32)(unsafe.Add(a, uint32(dW+z<<2))) = dU
	qF = *(*int32)(unsafe.Add(a, _consts[68]))
	v = *(*int64)(unsafe.Add(a, uint32(qF+bi)))
	qG = m.G0
	e = qG - 80
	m.G0 = e
	if uint64(v) < 18444492273895866368 {
		goto ec
	}
	if v&4398046511104 != 0 {
		goto ed
	}
	eo = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = eo
	cs = int64(uint64(v)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cs
	sX = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = sX
	qH = Fn2597(m, e)
	a = m.M
	if qH == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cs
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = eo
	cI = eo
	lH = cs
ee:
	if lH != 4 {
		ep = cI
		goto aQ
	}
	if base.F64_lt(cI, float64(2.251799813685248e+15)) != 0 {
		b4 = 0
		goto ef
	}
	ep = base.F64_add(cI, float64(-2.251799813685248e+15))
aQ:
	b4 = base.I32_trunc_sat_f64_s(ep)
ef:
	jl = 0
	qK = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b4) < uint32(qK) {
		dX = jl
		goto aR
	}
	qL = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(qL) <= uint32(b4) {
		dX = jl
		goto aR
	}
	qM = *(*int32)(unsafe.Add(a, _consts[92]))
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(qM+int32(uint32(b4)>>3)&536870910))))
	dX = qN
aR:
	Fn998(m, dX)
	a = m.M
eg:
	m.G0 = e + 80
	W = y + 1
	X = z + 1
	aV = jg
	Y = dV
	Z = dW
	aW = jk
	aX = ji
	goto c
d4:
	qx = 0
	jc = *(*int32)(unsafe.Add(a, _consts[84]))
	if jc == qx {
		goto d7
	}
	qy = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = jc + -1
	jd = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (jd + 1) & 15
	je = jd << 4
	tp = *(*float64)(unsafe.Add(a, uint32(je)+uint32(_consts[86])))
	qz = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[87])))
	Fn2553(m, tp, qz)
	a = m.M
	goto aP
d8:
	qA = *(*int32)(unsafe.Add(a, _consts[89]))
	qB = *(*int32)(unsafe.Add(a, uint32(qA+bj)))
	qC = *(*int32)(unsafe.Add(a, uint32(D+qB<<2)))
	jg = A
	dU = qC
	goto d9
eh:
	Fn2519(m, e+48, v)
	a = m.M
	s0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	tq = *(*float64)(unsafe.Add(a, uint32(e)+48))
	cI = tq
	lH = s0
	goto ee
H:
	Fn2579(m, v)
	a = m.M
	goto eg
ed:
	Fn2519(m, e+64, v)
	a = m.M
	sY = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = sZ
	qJ = Fn2597(m, e+16)
	a = m.M
	if qJ != 0 {
		goto eh
	}
	goto H
ec:
	lG = 1
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = lG
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = lG
	qI = Fn2597(m, e+32)
	a = m.M
	if qI == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = v
	ep = base.F64_reinterpret_i64(v)
	goto aQ
ei:
	qW = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = qW
I:
	jt = *(*int32)(unsafe.Add(a, _consts[80]))
	if jt < 1 {
		goto ej
	}
	qX = 0
	ju = jt + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = ju
	qY = *(*int32)(unsafe.Add(a, _consts[81]))
	jv = qY + ju<<3
	qZ = *(*int32)(unsafe.Add(a, uint32(jv)))
	q0 = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	Fn2552(m, qZ, q0)
	a = m.M
	goto I
dx:
	qT = 0
	jq = *(*int32)(unsafe.Add(a, _consts[84]))
	if jq == qT {
		goto ei
	}
	qU = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = jq + -1
	jr = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (jr + 1) & 15
	js = jr << 4
	tr = *(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[86])))
	qV = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[87])))
	Fn2553(m, tr, qV)
	a = m.M
	goto C
ek:
	ri = 0
	rj = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1 < uint32(rj) {
		goto el
	}
	rk = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = b5
	bo = ri
	bp = rk
aS:
	rC = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if d2 == rC {
		goto aT
	}
	lK = *(*int64)(unsafe.Add(a, uint32(d2+-8)))
	jT = int32(1) << (uint(base.I32_wrap_i64(lK)) % 32)
	b9 = d2 - jT
	d3 = int32(int64(base.I32_wrap_i64(int64(uint64(lK)>>5))) + int64(jT))
	if 32768 < uint32(d3+4) {
		goto em
	}
	jU = 32 - base.I32_clz(d3+3)
	jV = jU & 65535 << 2
	rD = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jU)&65535)%64))+-4))) = rD
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[75]))) = b9
en:
	jZ = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = jZ
	d4 = *(*int32)(unsafe.Add(a, _consts[93]))
	if d4 == jZ {
		goto aU
	}
	lL = *(*int64)(unsafe.Add(a, uint32(d4+-8)))
	j0 = int32(1) << (uint(base.I32_wrap_i64(lL)) % 32)
	ca = d4 - j0
	d5 = int32(int64(base.I32_wrap_i64(int64(uint64(lL)>>5))) + int64(j0))
	if 32768 < uint32(d5+4) {
		goto eo
	}
	j1 = 32 - base.I32_clz(d5+3)
	j2 = j1 & 65535 << 2
	rF = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j1)&65535)%64))+-4))) = rF
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[75]))) = ca
ep:
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = cb
	*(*int32)(unsafe.Add(a, _consts[97])) = cb
	*(*int32)(unsafe.Add(a, _consts[94])) = cb
	if bp == cb {
		goto aV
	}
	lM = *(*int64)(unsafe.Add(a, uint32(bp+-8)))
	j6 = int32(1) << (uint(base.I32_wrap_i64(lM)) % 32)
	cc = bp - j6
	d6 = int32(int64(base.I32_wrap_i64(int64(uint64(lM)>>5))) + int64(j6))
	if 32768 < uint32(d6+4) {
		goto eq
	}
	j7 = 32 - base.I32_clz(d6+3)
	j8 = j7 & 65535 << 2
	rH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j7)&65535)%64))+-4))) = rH
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[75]))) = cc
er:
	if bo == 0 {
		goto aW
	}
	lN = *(*int64)(unsafe.Add(a, uint32(bo+-8)))
	kc = int32(1) << (uint(base.I32_wrap_i64(lN)) % 32)
	cd = bo - kc
	d7 = int32(int64(base.I32_wrap_i64(int64(uint64(lN)>>5))) + int64(kc))
	if 32768 < uint32(d7+4) {
		goto es
	}
	kd = 32 - base.I32_clz(d7+3)
	ke = kd & 65535 << 2
	rJ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kd)&65535)%64))+-4))) = rJ
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[75]))) = cd
et:
	if aT == 0 {
		goto aX
	}
	lO = *(*int64)(unsafe.Add(a, uint32(aT+-8)))
	ki = int32(1) << (uint(base.I32_wrap_i64(lO)) % 32)
	ce = aT - ki
	d8 = int32(int64(base.I32_wrap_i64(int64(uint64(lO)>>5))) + int64(ki))
	if 32768 < uint32(d8+4) {
		goto eu
	}
	kj = 32 - base.I32_clz(d8+3)
	kk = kj & 65535 << 2
	rL = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kj)&65535)%64))+-4))) = rL
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[75]))) = ce
ev:
	if aU == 0 {
		goto aY
	}
	lP = *(*int64)(unsafe.Add(a, uint32(aU+-8)))
	ko = int32(1) << (uint(base.I32_wrap_i64(lP)) % 32)
	cf = aU - ko
	d9 = int32(int64(base.I32_wrap_i64(int64(uint64(lP)>>5))) + int64(ko))
	if 32768 < uint32(d9+4) {
		goto ew
	}
	kp = 32 - base.I32_clz(d9+3)
	kq = kp & 65535 << 2
	rN = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kp)&65535)%64))+-4))) = rN
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[75]))) = cf
ex:
	if bk == 0 {
		goto aZ
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(bk+-8)))
	ku = int32(1) << (uint(base.I32_wrap_i64(lQ)) % 32)
	cg = bk - ku
	ea = int32(int64(base.I32_wrap_i64(int64(uint64(lQ)>>5))) + int64(ku))
	if 32768 < uint32(ea+4) {
		goto ey
	}
	kv = 32 - base.I32_clz(ea+3)
	kw = kv & 65535 << 2
	rP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kv)&65535)%64))+-4))) = rP
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[75]))) = cg
ez:
	if bl == 0 {
		goto a0
	}
	lR = *(*int64)(unsafe.Add(a, uint32(bl+-8)))
	kA = int32(1) << (uint(base.I32_wrap_i64(lR)) % 32)
	ch = bl - kA
	eb = int32(int64(base.I32_wrap_i64(int64(uint64(lR)>>5))) + int64(kA))
	if 32768 < uint32(eb+4) {
		goto eA
	}
	kB = 32 - base.I32_clz(eb+3)
	kC = kB & 65535 << 2
	rR = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kB)&65535)%64))+-4))) = rR
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[75]))) = ch
eB:
	if f == 0 {
		goto a1
	}
	lS = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	kG = int32(1) << (uint(base.I32_wrap_i64(lS)) % 32)
	ci = f - kG
	ec = int32(int64(base.I32_wrap_i64(int64(uint64(lS)>>5))) + int64(kG))
	if 32768 < uint32(ec+4) {
		goto eC
	}
	kH = 32 - base.I32_clz(ec+3)
	kI = kH & 65535 << 2
	rT = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kH)&65535)%64))+-4))) = rT
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[75]))) = ci
eD:
	rV = 0
	ed = *(*int32)(unsafe.Add(a, _consts[90]))
	if ed == rV {
		goto a2
	}
	lT = *(*int64)(unsafe.Add(a, uint32(ed+-8)))
	kM = int32(1) << (uint(base.I32_wrap_i64(lT)) % 32)
	cj = ed - kM
	ee = int32(int64(base.I32_wrap_i64(int64(uint64(lT)>>5))) + int64(kM))
	if 32768 < uint32(ee+4) {
		goto eE
	}
	kN = 32 - base.I32_clz(ee+3)
	kO = kN & 65535 << 2
	rW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kN)&65535)%64))+-4))) = rW
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[75]))) = cj
eF:
	kS = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = kS
	if g == kS {
		goto a3
	}
	lU = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	kT = int32(1) << (uint(base.I32_wrap_i64(lU)) % 32)
	ck = g - kT
	ef = int32(int64(base.I32_wrap_i64(int64(uint64(lU)>>5))) + int64(kT))
	if 32768 < uint32(ef+4) {
		goto eG
	}
	kU = 32 - base.I32_clz(ef+3)
	kV = kU & 65535 << 2
	rY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kU)&65535)%64))+-4))) = rY
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[75]))) = ck
eH:
	if i == 0 {
		goto a4
	}
	lV = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	kZ = int32(1) << (uint(base.I32_wrap_i64(lV)) % 32)
	cl = i - kZ
	eg = int32(int64(base.I32_wrap_i64(int64(uint64(lV)>>5))) + int64(kZ))
	if 32768 < uint32(eg+4) {
		goto eI
	}
	k0 = 32 - base.I32_clz(eg+3)
	k1 = k0 & 65535 << 2
	r0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k0)&65535)%64))+-4))) = r0
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[75]))) = cl
eJ:
	if s == 0 {
		goto a5
	}
	lW = *(*int64)(unsafe.Add(a, uint32(s+-8)))
	k5 = int32(1) << (uint(base.I32_wrap_i64(lW)) % 32)
	cm = s - k5
	eh = int32(int64(base.I32_wrap_i64(int64(uint64(lW)>>5))) + int64(k5))
	if 32768 < uint32(eh+4) {
		goto eK
	}
	k6 = 32 - base.I32_clz(eh+3)
	k7 = k6 & 65535 << 2
	r2 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k6)&65535)%64))+-4))) = r2
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[75]))) = cm
eL:
	if D == 0 {
		goto a6
	}
	lX = *(*int64)(unsafe.Add(a, uint32(D+-8)))
	lb = int32(1) << (uint(base.I32_wrap_i64(lX)) % 32)
	cn = D - lb
	ei = int32(int64(base.I32_wrap_i64(int64(uint64(lX)>>5))) + int64(lb))
	if 32768 < uint32(ei+4) {
		goto eM
	}
	lc = 32 - base.I32_clz(ei+3)
	ld = lc & 65535 << 2
	r4 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lc)&65535)%64))+-4))) = r4
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[75]))) = cn
eN:
	base.MemoryCopy(m, int32(33846320), b+224, int32(512))
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	goto am
eO:
	q4 = Fn2598(m)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, _consts[83]))
	q6 = Fn2591(m, q5)
	a = m.M
	if q4|q6 == 0 {
		goto a7
	}
J:
	jz = *(*int32)(unsafe.Add(a, _consts[80]))
	if jz < 1 {
		goto eP
	}
	q7 = 0
	jA = jz + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = jA
	q8 = *(*int32)(unsafe.Add(a, _consts[81]))
	jB = q8 + jA<<3
	q9 = *(*int32)(unsafe.Add(a, uint32(jB)))
	ra = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	Fn2552(m, q9, ra)
	a = m.M
	goto J
ej:
	q1 = 0
	jw = *(*int32)(unsafe.Add(a, _consts[84]))
	if jw == q1 {
		goto eO
	}
	q2 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = jw + -1
	jx = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (jx + 1) & 15
	jy = jx << 4
	ts = *(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[86])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[87])))
	Fn2553(m, ts, q3)
	a = m.M
	goto I
a7:
	rh = Fn1002(m, f)
	a = m.M
	if rh != 0 {
		goto I
	}
	goto ek
eQ:
	re = Fn2598(m)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, _consts[83]))
	rg = Fn2591(m, rf)
	a = m.M
	if re|rg != 0 {
		goto J
	}
	goto a7
eP:
	rb = 0
	jC = *(*int32)(unsafe.Add(a, _consts[84]))
	if jC == rb {
		goto eQ
	}
	rc = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = jC + -1
	jD = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = (jD + 1) & 15
	jE = jD << 4
	tt = *(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[86])))
	rd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[87])))
	Fn2553(m, tt, rd)
	a = m.M
	goto J
el:
	aY = 0
	dY = g + 4
	G = aY
	b6 = 8
	b7 = 1
	H = aY
	aa = aY
	ab = aY
	I = aY
	J = aY
eR:
	rl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if rl < -1 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(s+b7))))
	if rm != 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	rn = *(*int32)(unsafe.Add(a, _consts[66]))
	ae = *(*int64)(unsafe.Add(a, uint32(rn+b6)))
	if ae == 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	if 18444492273895866367 < uint64(ae) {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ae
a8:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s2
	jG = b + 16
	cJ = *(*float64)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	if jH != 4 {
		me = cJ
		goto eT
	}
	if base.F64_lt(cJ, float64(2.251799813685248e+15)) != 0 {
		goto a9
	}
	me = base.F64_add(cJ, float64(-2.251799813685248e+15))
eT:
	jI = 1
	jJ = base.I32_trunc_sat_f64_s(me)
	if jJ < jI {
		goto a9
	}
	ro = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(jJ) < uint32(ro) {
		jK = jI
		goto eU
	}
a9:
	rp = Fn2577(m, cJ, jH)
	a = m.M
	jK = rp
eU:
	if jK == 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	if G != J {
		dZ = ab
		jM = J
		goto eV
	}
	jL = J<<1 + 64
	rq = Fn933(m, ab, jL<<2)
	a = m.M
	dZ = rq
	jM = jL
eV:
	*(*int32)(unsafe.Add(a, uint32(dZ+G<<2))) = b7
	rr = *(*int32)(unsafe.Add(a, _consts[66]))
	af = *(*int64)(unsafe.Add(a, uint32(rr+b6)))
	if 18444492273895866367 < uint64(af) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	eq = base.F64_reinterpret_i64(af)
ba:
	b8 = base.I32_trunc_sat_f64_s(eq)
eX:
	jO = 0
	rs = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b8) < uint32(rs) {
		d0 = jO
		goto bb
	}
	rt = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(rt) <= uint32(b8) {
		d0 = jO
		goto bb
	}
	ru = *(*int32)(unsafe.Add(a, _consts[92]))
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(ru+int32(uint32(b8)>>3)&536870910))))
	d0 = rv
bb:
	if H != I {
		d1 = aa
		jQ = I
		goto eY
	}
	jP = I<<1 + 64
	rw = Fn933(m, aa, jP<<2)
	a = m.M
	d1 = rw
	jQ = jP
eY:
	jR = 1
	*(*int32)(unsafe.Add(a, uint32(d1+H<<2))) = d0
	K = G + jR
	aZ = H + jR
	L = d1
	N = dZ
	bm = jQ
	bn = jM
k:
	jS = b7 + 1
	rx = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(jS) < uint32(rx) {
		dY = dY + 4
		G = K
		b6 = b6 + 8
		b7 = jS
		H = aZ
		aa = L
		ab = N
		I = bm
		J = bn
		goto eR
	}
	ry = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = K + b5
	if K == ry {
		bo = L
		bp = N
		goto aS
	}
	h = 3
	*(*int64)(unsafe.Add(a, _consts[99])) = h
	*(*int64)(unsafe.Add(a, _consts[100])) = h
	*(*float64)(unsafe.Add(a, _consts[101])) = md
	*(*int64)(unsafe.Add(a, _consts[102])) = h
	*(*int64)(unsafe.Add(a, _consts[103])) = h
	*(*int64)(unsafe.Add(a, _consts[104])) = h
	*(*int64)(unsafe.Add(a, _consts[105])) = h
	*(*int64)(unsafe.Add(a, _consts[106])) = h
	*(*int64)(unsafe.Add(a, _consts[107])) = h
	*(*int64)(unsafe.Add(a, _consts[108])) = h
	*(*int64)(unsafe.Add(a, _consts[109])) = h
	*(*int64)(unsafe.Add(a, _consts[110])) = h
	*(*int64)(unsafe.Add(a, _consts[111])) = h
	*(*int64)(unsafe.Add(a, _consts[71])) = h
	rz = 0
	*(*int64)(unsafe.Add(a, _consts[72])) = h
	*(*float64)(unsafe.Add(a, _consts[112])) = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, _consts[113])) = base.F64_convert_i32_u(b5)
	*(*float64)(unsafe.Add(a, _consts[114])) = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, _consts[115])) = base.F64_convert_i32_u(dR)
	*(*float64)(unsafe.Add(a, _consts[116])) = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, _consts[117])) = base.F64_convert_i32_u(dQ)
	*(*float64)(unsafe.Add(a, _consts[118])) = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, _consts[119])) = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, _consts[74])) = base.F64_convert_i32_u(N)
	rA = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*float64)(unsafe.Add(a, _consts[121])) = base.F64_convert_i32_u(rA)
	rB = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*float64)(unsafe.Add(a, _consts[123])) = base.F64_convert_i32_u(rB)
	m.Host.Op(m, int32(15), int32(14))
	a = m.M
	bo = L
	bp = N
	goto aS
eS:
	if ae&4398046511104 != 0 {
		jF = b + 736
		*(*int64)(unsafe.Add(a, uint32(jF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto a8
eW:
	if af&4398046511104 == 0 {
		goto eZ
	}
	jN = b + 192
	*(*int64)(unsafe.Add(a, uint32(jN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+200)))
	tu = *(*float64)(unsafe.Add(a, uint32(b)+192))
	cK = tu
	lJ = s3
e0:
	if lJ != 4 {
		eq = cK
		goto ba
	}
	if base.F64_lt(cK, float64(2.251799813685248e+15)) != 0 {
		b8 = 0
		goto eX
	}
	eq = base.F64_add(cK, float64(-2.251799813685248e+15))
	goto ba
eZ:
	lI = int64(uint64(af)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lI
	mf = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = mf
	cK = mf
	lJ = lI
	goto e0
aT:
	goto en
em:
	jW = 16
	jX = 32 - base.I32_clz(int32(uint32(d3+65543)>>(uint(jW)%32))+-1)
	jY = jX & 65535 << 2
	rE = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jX)&65535)%64))<<(uint(jW)%32)+-4))) = rE
	*(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[82]))) = b9
	goto aT
aU:
	goto ep
eo:
	j3 = 16
	j4 = 32 - base.I32_clz(int32(uint32(d5+65543)>>(uint(j3)%32))+-1)
	j5 = j4 & 65535 << 2
	rG = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j4)&65535)%64))<<(uint(j3)%32)+-4))) = rG
	*(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[82]))) = ca
	goto aU
aV:
	goto er
eq:
	j9 = 16
	ka = 32 - base.I32_clz(int32(uint32(d6+65543)>>(uint(j9)%32))+-1)
	kb = ka & 65535 << 2
	rI = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ka)&65535)%64))<<(uint(j9)%32)+-4))) = rI
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[82]))) = cc
	goto aV
aW:
	goto et
es:
	kf = 16
	kg = 32 - base.I32_clz(int32(uint32(d7+65543)>>(uint(kf)%32))+-1)
	kh = kg & 65535 << 2
	rK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kg)&65535)%64))<<(uint(kf)%32)+-4))) = rK
	*(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[82]))) = cd
	goto aW
aX:
	goto ev
eu:
	kl = 16
	km = 32 - base.I32_clz(int32(uint32(d8+65543)>>(uint(kl)%32))+-1)
	kn = km & 65535 << 2
	rM = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(km)&65535)%64))<<(uint(kl)%32)+-4))) = rM
	*(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[82]))) = ce
	goto aX
aY:
	goto ex
ew:
	kr = 16
	ks = 32 - base.I32_clz(int32(uint32(d9+65543)>>(uint(kr)%32))+-1)
	kt = ks & 65535 << 2
	rO = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ks)&65535)%64))<<(uint(kr)%32)+-4))) = rO
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[82]))) = cf
	goto aY
aZ:
	goto ez
ey:
	kx = 16
	ky = 32 - base.I32_clz(int32(uint32(ea+65543)>>(uint(kx)%32))+-1)
	kz = ky & 65535 << 2
	rQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ky)&65535)%64))<<(uint(kx)%32)+-4))) = rQ
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[82]))) = cg
	goto aZ
a0:
	goto eB
eA:
	kD = 16
	kE = 32 - base.I32_clz(int32(uint32(eb+65543)>>(uint(kD)%32))+-1)
	kF = kE & 65535 << 2
	rS = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kE)&65535)%64))<<(uint(kD)%32)+-4))) = rS
	*(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[82]))) = ch
	goto a0
a1:
	goto eD
eC:
	kJ = 16
	kK = 32 - base.I32_clz(int32(uint32(ec+65543)>>(uint(kJ)%32))+-1)
	kL = kK & 65535 << 2
	rU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kK)&65535)%64))<<(uint(kJ)%32)+-4))) = rU
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[82]))) = ci
	goto a1
a2:
	goto eF
eE:
	kP = 16
	kQ = 32 - base.I32_clz(int32(uint32(ee+65543)>>(uint(kP)%32))+-1)
	kR = kQ & 65535 << 2
	rX = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kQ)&65535)%64))<<(uint(kP)%32)+-4))) = rX
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[82]))) = cj
	goto a2
a3:
	goto eH
eG:
	kW = 16
	kX = 32 - base.I32_clz(int32(uint32(ef+65543)>>(uint(kW)%32))+-1)
	kY = kX & 65535 << 2
	rZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kX)&65535)%64))<<(uint(kW)%32)+-4))) = rZ
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[82]))) = ck
	goto a3
a4:
	goto eJ
eI:
	k2 = 16
	k3 = 32 - base.I32_clz(int32(uint32(eg+65543)>>(uint(k2)%32))+-1)
	k4 = k3 & 65535 << 2
	r1 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k3)&65535)%64))<<(uint(k2)%32)+-4))) = r1
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[82]))) = cl
	goto a4
a5:
	goto eL
eK:
	k8 = 16
	k9 = 32 - base.I32_clz(int32(uint32(eh+65543)>>(uint(k8)%32))+-1)
	la = k9 & 65535 << 2
	r3 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k9)&65535)%64))<<(uint(k8)%32)+-4))) = r3
	*(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[82]))) = cm
	goto a5
a6:
	goto eN
eM:
	le = 16
	lf = 32 - base.I32_clz(int32(uint32(ei+65543)>>(uint(le)%32))+-1)
	lg = lf & 65535 << 2
	r5 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lf)&65535)%64))<<(uint(le)%32)+-4))) = r5
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[82]))) = cn
	goto a6
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ab, eU, b, J, b0, ac, ad, ae, eV, eW, eX, eY, eZ, n, K int32
	var e0, e1, e2, aO, e3, af, aP, o, e4, e5, e6, e7, e8, aQ, e9, fa int32
	var fb, fc, fd, b1, ag, aR, p, fe, ff, fg, fh, fi, fj, b2, aS, aT int32
	var fk, c, b3, b4, b5, b6, b7, b8, b9, ca, fl, q, cb, r, cc, i int32
	var ah, L, fm, fn, fo, cd, ce, fp, fq, fr, fs, ft, j, k, s, cf int32
	var cg, ch, ci, cj, fu, ck, fv, fw, cl, cm, ai, fx, aU, cn, fy, co int32
	var fz, cp, aV, cq, aj, cr, fA, cs, ct, aW, aX, fB, cu, aY, cv, cw int32
	var N, l, cx, ak, cy, fC, cz, O, aZ, fD, cA, fE, cB, cC, fF, cD int32
	var al, fG, a0, a1, am, cE, cF, fH, an, a2, ao, fI, cG, P, cH, cI int32
	var fJ, cJ, cK, fK, cL, a3, fL, fM, cM, a4, cN, cO, Q, cP, fN, fO int32
	var a5, a6, a7, fP, cQ, fQ, R, fR, cR, cS, cT, cU, ap, fS, a8, a9 int32
	var fT, cV, cW, fU, cX, cY, fV, cZ, c0, fW, c1, c2, c3, c4, fX, fY int32
	var c5, fZ, c6, c7, f0, ba, f1, t, S, f2, f3, f4, bb, f5, aq, bc int32
	var u, f6, f7, f8, f9, ga, bd, gb, gc, gd, ge, c8, ar, be, v, gf int32
	var gg, gh, gi, gj, w, T, gk, gl, gm, bf, gn, as, bg, x, gp, gq int32
	var gr, gs, gt, bh, gu, gv, gw, gx, U, c9, at, gy, gz, da, gA, gB int32
	var gC, gD, db, f, dc, dd, de, g, gE, bi, h, df, gF, gG, gH, dg int32
	var gI, bj, bk, gJ, gK, dh, di, bl, dj, gL, y, V, gM, gN, gO, bm int32
	var gP, au, bn, z, gQ, gR, gS, gT, gU, av, gV, gW, gX, gY, dk, dl int32
	var dm, aw, bo, A, gZ, g0, g1, g2, g3, B, W, g4, g5, g6, bp, g7 int32
	var ax, bq, C, g8, g9, ha, hb, hc, br, hd, he, hf, hg, ay, dn, bs int32
	var az, do, dp, aA, bt, dq, dr, aB, hh, hi, bu, bv, hj, D, X, hk int32
	var hl, hm, bw, hn, aC, bx, E, ho, hp, hq, hr, hs, by, ht, hu, hv int32
	var hw, ds, aD, bz, F, hx, hy, hz, hA, hB, G, Y, hC, hD, hE, bA int32
	var hF, aE, bB, H, hG, hH, hI, hJ, hK, bC, hL, hM, hN, hO, Z, hP int32
	var dt, du, hQ, hR, dv, hS, aF, bD, hT, dw, hU, hV, dx, dy, dz, dA int32
	var dB, hW, dC, dD, dE, dF, hX, dG, dH, d int32
	var bE, hY, aa, I float64
	var aG, hZ, h0, dI, bF, h1, h2, dJ, dK, bG, dL, bH, dM, dN, aH, dO int64
	var dP, dQ, h3, dR, h4, h5, dS, dT, dU, h6, h7, h8, dV, dW, dX, dY int64
	var h9, dZ, d0, d1, ia, ib, ic, d2, bI, id, ie, d3, d4, bJ, d5, bK int64
	var d6, d7, aI, d8, d9, ea, ig, ih, ii, eb, bL, ij, ik, ec, ed, bM int64
	var ee, bN, ef, eg, aJ, eh, ei, ej, il, im, in, io, ip, ek, bO, iq int64
	var ir, el, em, bP, en, bQ, eo, ep, aK, eq, er, es, is, it, iu, et int64
	var bR, iv, iw, eu, ev, bS, ew, bT, ex, ey, aL, ez, eA, eB, ix, iy int64
	var iz, eC, bU, iA, iB, eD, eE, bV, eF, bW, eG, eH, aM, eI, eJ, eK int64
	var iC, iD, iE, eL, bX, iF, iG, eM, eN, bY, eO, bZ, eP, eQ, aN, eR int64
	var eS, eT, iH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e1, e9, fc, fq, fZ, f3, gb, ge, gl, gu, gx, gB, gN, gV, gY, g5
	_, _, _, _, _, _, _, _, _, _, _ = hd, hg, hh, hl, ht, hw, hD, hL, hO, hP, hQ
	e = l0
	ab = l3
	eU = m.G0
	b = eU - 208
	m.G0 = b
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(bE)
	b0 = 2147483647
	if uint32(J) < uint32(b0) {
		goto K
	}
	ac = b0
L:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = base.I32_wrap_i64(aG)
	if ad == 5 {
		goto M
	}
	ae = l2
N:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[124]))
	if eW == eV {
		goto O
	}
	eX = *(*int32)(unsafe.Add(a, _consts[125]))
	aT = eX
P:
	fk = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*int32)(unsafe.Add(a, _consts[126]))
	b4 = 16
	b5 = ab<<8 ^ e<<(uint(b4)%32) ^ ae
	b6 = (int32(uint32(b5)>>15) ^ b5) * -2048144777
	b7 = (int32(uint32(b6)>>13) ^ b6) * -1028477379
	b8 = (b3 + -1) & (int32(uint32(b7)>>(uint(b4)%32)) ^ b7)
	b9 = b8 << 1
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+aT+b9))))
	if ca == fk {
		cj = b9
		goto Q
	}
	fl = *(*int32)(unsafe.Add(a, _consts[124]))
	q = aT
	cb = ca
	r = b3
	cc = b8
	i = fl
R:
	ah = cb & 65535
	L = c + i + ah*24
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if e != fm {
		j = q
		k = r
		s = i
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if fn != ae {
		j = q
		k = r
		s = i
		goto d
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(L)+20)))
	if ab != fo {
		j = q
		k = r
		s = i
		goto d
	}
	if e&-2 == 2 {
		d = ah
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cd == J {
		d = ah
		goto a
	}
	if ad == 5 {
		j = q
		k = r
		s = i
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L)+21)))
	if ce&255 == 5 {
		j = q
		k = r
		s = i
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	dR = base.I64_extend_i32_u(ce) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h5
	fp = Fn2631(m, b+144, b+128)
	a = m.M
	if fp != 0 {
		d = ah
		goto a
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[125]))
	fs = *(*int32)(unsafe.Add(a, _consts[126]))
	ft = *(*int32)(unsafe.Add(a, _consts[124]))
	j = fr
	k = fs
	s = ft
d:
	cf = 1
	cg = (k + -1) & (cc + cf)
	ch = cg << (uint(cf) % 32)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+j+ch))))
	if ci != 0 {
		q = j
		cb = ci
		r = k
		cc = cg
		i = s
		goto R
	}
	cj = ch
Q:
	fu = *(*int32)(unsafe.Add(a, _consts[127]))
	if fu <= 65534 {
		goto S
	}
	d = 0
a:
	m.G0 = b + 208
	return d
K:
	ac = J
	goto L
M:
	ae = ac
	goto N
O:
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = 4
	*(*int32)(unsafe.Add(a, _consts[128])) = 1024
	eZ = m.G0
	n = eZ - 32
	m.G0 = n
	K = 24576
p:
	e0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if e0 != 0 {
		goto T
	}
	Fn2542(m)
	a = m.M
	goto p
U:
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = 4096
	*(*int32)(unsafe.Add(a, _consts[124])) = aQ
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[20]))))
	aR = b1 * 12
	p = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
	fe = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	if uint32(fe) <= uint32(p) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21]))) = p + ag
	ff = *(*int32)(unsafe.Add(a, _consts[23]))
	fg = -2
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(p)>>4)))) = uint8(fg)
	if ag == 0 {
		b2 = p
		goto q
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fi+p, fh, ag)
	aS = p
W:
	*(*int32)(unsafe.Add(a, _consts[125])) = aS
	aT = aS
	goto P
X:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = fa
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	h3 = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(h3) >> 20)
	fb = *(*int32)(unsafe.Add(a, _consts[131]))
	fc = Fn2512(m, fb, 33561962, n)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = n + 32
	goto U
Y:
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[21]))) = o + af
	e5 = *(*int32)(unsafe.Add(a, _consts[23]))
	e6 = -2
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(o)>>4)))) = uint8(e6)
	if af == 0 {
		aQ = o
		goto h
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, e8+o, e7, af)
	aQ = o
	goto h
T:
	e1 = 0
	hZ = *(*int64)(unsafe.Add(a, _consts[132]))
	h0 = *(*int64)(unsafe.Add(a, _consts[133]))
	dI = hZ + h0
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	h1 = *(*int64)(unsafe.Add(a, _consts[135]))
	if h1 < 51 {
		bH = bF
		goto Z
	}
	h2 = *(*int64)(unsafe.Add(a, _consts[136]))
	dJ = h2 << 1
	dK = 134217728
	if dJ < dK {
		goto aa
	}
	bG = dK
ab:
	if bF < bG {
		goto ac
	}
	dL = bF
ad:
	bH = dL
Z:
	dM = 134217728
	dN = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	if uint64(dN) < uint64(dM) {
		goto ae
	}
	aH = 0
af:
	dO = 1048576
	if uint64(dO) < uint64(aH) {
		goto ag
	}
	dP = dO
ah:
	if uint64(aH) < uint64(bH) {
		goto ai
	}
	dQ = bH
aj:
	if dI < dQ {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn2561(m, dI)
	a = m.M
ak:
	if uint32(K) < 8193 {
		goto al
	}
	e2 = Fn2562(m, K, eY)
	a = m.M
	aQ = e2
	goto h
aa:
	bG = dJ
	goto ab
ac:
	dL = bG
	goto ad
ae:
	aH = int64(uint64(dM-dN) >> 2)
	goto af
ag:
	dP = aH
	goto ah
ai:
	dQ = dP
	goto aj
al:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[137]))))
	e3 = Fn2560(m, aO)
	a = m.M
	if e3 == 0 {
		goto X
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[20]))))
	aP = aO * 12
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[22])))
	if uint32(e4) <= uint32(o) {
		K = af
		goto p
	}
	goto Y
q:
	aS = b2
	goto W
V:
	fj = Fn2540(m, ag, fd)
	a = m.M
	b2 = fj
	goto q
S:
	ck = e + -4
	if 4294967293 < uint32(ck) {
		goto r
	}
	if e == 1 {
		goto b
	}
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[124]))
	cl = fw + e*24
	cm = c + cl
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+6)))
	if 11 < uint32(ai) {
		goto am
	}
	if ai == 0 {
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	aU = c + fx + 8
	cn = ai
an:
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fy == l2 {
		goto ao
	}
	co = cn + -1
	if co == 0 {
		goto r
	}
	aU = aU + 12
	cn = co
	goto an
b:
	fZ = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[127]))
	c7 = *(*int32)(unsafe.Add(a, _consts[128]))
	if c7 <= c6 {
		goto ap
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[124]))
	db = f0
	f = c6
aq:
	dc = f + 1
	if dc < f {
		goto ar
	}
	dd = dc
as:
	*(*int32)(unsafe.Add(a, _consts[127])) = dd
	de = c + db
	g = de + f*24
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(e)
	gE = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*uint16)(unsafe.Add(a, uint32(c+gE+cj))) = uint16(f)
	if 4294967293 < uint32(ck) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ac
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(ad)
	bi = de + e*24
	h = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+6)))
	df = h + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(df)
	im = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	gF = Fn1117(m, b)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto at
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+22)))
	dg = 0
	gI = base.B2i32(gF != -1) | base.B2i32(gH != dg)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(gI)
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bk = c + bj
	if bj == dg {
		goto t
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gJ != h {
		goto t
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if gK != h {
		bt = bj
		goto u
	}
t:
	dh = h << 1
	di = 4
	if uint32(di) < uint32(dh) {
		goto au
	}
	bl = di
av:
	dj = bl * 12
	if uint32(h) < 342 {
		goto aw
	}
	gL = m.G0
	y = gL - 32
	m.G0 = y
	V = dj + 8
v:
	gM = *(*int32)(unsafe.Add(a, _consts[2]))
	if gM != 0 {
		goto ax
	}
	Fn2542(m)
	a = m.M
	goto v
r:
	if e != 2 {
		goto b
	}
	if J == 0 {
		goto b
	}
	cp = 16
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = aV + cp
	if aV < 4 {
		aW = cp
		aX = 374761393
		goto ay
	}
	aj = 20
	cr = 374761393
az:
	fA = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	cs = base.I32_rotl(fA*-1028477379+cr, int32(17)) * 668265263
	ct = aj + 4
	if ct <= cq {
		aj = ct
		cr = cs
		goto az
	}
	aW = aj + 0
	aX = cs
ay:
	if aW == cq {
		aY = aX
		goto aA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+aW)+4))
	cu = -1
	aY = base.I32_rotl(fB&int32(int64(cu<<(uint(aV<<3)%32))^int64(cu))*-1028477379+aX, int32(17)) * 668265263
aA:
	cv = (int32(uint32(aY)>>15) ^ aY) * -2048144777
	cw = (int32(uint32(cv)>>13) ^ cv) * -1028477379
	N = int32(uint32(cw)>>16) ^ cw
	l = c + J
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	switch cx {
	case 0:
		goto aB
	case 1:
		goto c
	default:
	}
	cR = *(*int32)(unsafe.Add(a, _consts[124]))
	cS = cx * 24
	cT = cR + cS
	cU = c + cT
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+6)))
	if 11 < uint32(ap) {
		goto aC
	}
	if ap == 0 {
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	a8 = c + fS + 8
	a9 = 0
aD:
	fT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fT == N {
		goto aE
	}
	cV = a9 + 1
	if ap != cV {
		a8 = a8 + 12
		a9 = cV
		goto aD
	}
c:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if c4&64 != 0 {
		goto aF
	}
	fX = c4 | 64
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(fX)
	d = 0
	goto a
am:
	fz = Fn1619(m, cl, ai, l2)
	a = m.M
	if fz == 0 {
		goto b
	}
	d = fv
	goto a
ao:
	d = 0
	goto a
w:
	if c3 != 0 {
		goto b
	}
	goto c
x:
	if base.F64_lt(I, float64(0)) != 0 {
		goto aG
	}
	c1 = 2147483647
aH:
	if base.F64_ne(I, I) != 0 {
		goto aI
	}
	c2 = c1
aJ:
	c3 = c2
	goto w
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = bE
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cy&8 != 0 {
		goto aK
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	cz = fC * 20
	if cz < 1 {
		goto c
	}
	O = ak
aL:
	aZ = c + O
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fD != N {
		goto aM
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if cA == 16 {
		R = O
		goto e
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cA)
	dT = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dS
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h6
	fE = Fn2631(m, b+64, b+48)
	a = m.M
	if fE != 0 {
		R = O
		goto e
	}
aM:
	cB = O + 20
	if cB < cz+ak {
		O = cB
		goto aL
	}
	goto c
e:
	if R == 0 {
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(R-fR), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto x
	}
	c3 = base.I32_trunc_sat_f64_s(I)
	goto w
aK:
	if cy&32 == 0 {
		goto aN
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h8
	cC = b + 192
	fF = 0
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	hY = *(*float64)(unsafe.Add(a, uint32(b+112)))
	al = cD + base.I32_trunc_sat_f64_u(hY)
	fG = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a0 = cD + fG
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+19)))
	am = a1 & 31
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	cF = int32(1) << (uint(a1) % 32)
	if cF < 16 {
		an = fF
		goto y
	}
	if 15 < uint32(am) {
		goto aO
	}
	aa = base.F64_convert_i32_u(int32(5) << (uint(am) % 32))
aP:
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto z
	}
	an = base.I32_trunc_sat_f64_s(aa)
y:
	a2 = int32(int64(a0) + int64(int32(20)<<(uint(a1)%32)))
	if an == 0 {
		goto aQ
	}
	base.MemoryFill(m, a2, int32(0), an)
aQ:
	if cE < 1 {
		goto aR
	}
	ao = 0
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(a0+ao*20)))
	cG = fI
aT:
	P = cG & int32(int64(int32(2)<<(uint(am)%32))+int64(int32(-1)))
	if cF < 32769 {
		goto aU
	}
	cH = 2
	cI = a2 + int32(uint32(P)>>(uint(cH)%32))*20 + P<<(uint(cH)%32)&12
	fJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if fJ != 0 {
		goto A
	}
	cJ = ao + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	a3 = cJ
aV:
	if a3 != cE {
		ao = a3
		goto aS
	}
aR:
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(cC))) = dV
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = dV
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	fM = fL & 223
	*(*uint8)(unsafe.Add(a, uint32(al)+4)) = uint8(fM)
aN:
	cM = c + ak
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+19)))
	cN = int32(int64(cM) + int64(int32(20)<<(uint(a4)%32)))
	cO = N
aW:
	Q = cO & int32(int64(int32(2)<<(uint(a4)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a4)%32) < 32769 {
		goto aX
	}
	cP = 2
	fN = *(*int32)(unsafe.Add(a, uint32(cN+int32(uint32(Q)>>(uint(cP)%32))*20+Q<<(uint(cP)%32)&12)))
	a5 = fN
aY:
	if a5 == 0 {
		goto c
	}
	a6 = ak + -20 + a5*20
	a7 = c + a6
	fP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fP != N {
		goto aZ
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cQ == 16 {
		R = a6
		goto e
	}
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cQ)
	dX = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h9
	fQ = Fn2631(m, b+96, b+80)
	a = m.M
	if fQ != 0 {
		R = a6
		goto e
	}
aZ:
	cO = Q + 1
	goto aW
z:
	fH = Fn2527(m, aa)
	a = m.M
	an = fH
	goto y
aO:
	aa = base.F64_convert_i32_s(int32(10) << (uint(am) % 32))
	goto aP
a0:
	cL = ao + 1
	*(*uint16)(unsafe.Add(a, uint32(cK))) = uint16(cL)
	a3 = cL
	goto aV
A:
	cG = P + 1
	goto aT
aU:
	cK = a2 + P>>3*20 + P<<1&14
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	if fK == 0 {
		goto a0
	}
	goto A
aX:
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(cN+Q>>3*20+Q<<1&14))))
	a5 = fO
	goto aY
B:
	fV = *(*int32)(unsafe.Add(a, uint32(c+cX+cS)+8))
	cZ = c + fV + cY*12
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == 16 {
		goto b
	}
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(cZ+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(c0)
	d0 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dZ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ia
	fW = Fn2631(m, b+32, b+16)
	a = m.M
	if fW == 0 {
		goto c
	}
	goto b
aE:
	cX = cR
	cY = a9 + 1
	goto B
aC:
	cW = Fn1619(m, cT, ap, N)
	a = m.M
	if cW == 0 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, _consts[124]))
	cX = fU
	cY = cW
	goto B
aG:
	c1 = -2147483648
	goto aH
aI:
	c2 = 0
	goto aJ
aF:
	fY = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[138]))
	if 2047 < c5 {
		d = fY
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = c5 + 1
	goto b
ap:
	ba = c7 * 48
	if uint32(ba) < 8193 {
		goto a1
	}
	f1 = m.G0
	t = f1 - 32
	m.G0 = t
	S = ba
C:
	f2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if f2 != 0 {
		goto a2
	}
	Fn2542(m)
	a = m.M
	goto C
f:
	c9 = 2147483647
	if uint32(U) < uint32(c9) {
		goto a3
	}
	at = c9
a4:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[128]))
	da = gz * 24
	if da == gy {
		goto a5
	}
	gA = *(*int32)(unsafe.Add(a, _consts[124]))
	base.MemoryCopy(m, c+at, c+gA, da)
a5:
	gB = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = at
	gC = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[128])) = gC << 1
	gD = *(*int32)(unsafe.Add(a, _consts[127]))
	db = at
	f = gD
	goto aq
a1:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>3))+uint32(_consts[137]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1)+uint32(_consts[20]))))
	be = c8 * 12
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[21])))
	gf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[22])))
	if uint32(gf) <= uint32(v) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[21]))) = v + ar
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[23]))
	gi = 254
	*(*uint8)(unsafe.Add(a, uint32(gh+int32(uint32(v)>>4)))) = uint8(gi)
	if ar == gg {
		U = v
		goto f
	}
	base.MemoryFill(m, c+v, int32(0), ar)
	U = v
	goto f
a7:
	U = bd
	goto f
a8:
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = gc
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	ig = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(ig) >> 20)
	gd = *(*int32)(unsafe.Add(a, _consts[131]))
	ge = Fn2512(m, gd, 33561962, t)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = t + 32
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[21]))) = u + aq
	f7 = *(*int32)(unsafe.Add(a, _consts[23]))
	f8 = -2
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(u)>>4)))) = uint8(f8)
	if aq == 0 {
		bd = u
		goto i
	}
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ga+u, f9, aq)
	bd = u
	goto i
a2:
	f3 = 0
	ib = *(*int64)(unsafe.Add(a, _consts[132]))
	ic = *(*int64)(unsafe.Add(a, _consts[133]))
	d2 = ib + ic
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	id = *(*int64)(unsafe.Add(a, _consts[135]))
	if id < 51 {
		bK = bI
		goto ba
	}
	ie = *(*int64)(unsafe.Add(a, _consts[136]))
	d3 = ie << 1
	d4 = 134217728
	if d3 < d4 {
		goto bb
	}
	bJ = d4
bc:
	if bI < bJ {
		goto bd
	}
	d5 = bI
be:
	bK = d5
ba:
	d6 = 134217728
	d7 = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	if uint64(d7) < uint64(d6) {
		goto bf
	}
	aI = 0
bg:
	d8 = 1048576
	if uint64(d8) < uint64(aI) {
		goto bh
	}
	d9 = d8
bi:
	if uint64(aI) < uint64(bK) {
		goto bj
	}
	ea = bK
bk:
	if d2 < ea {
		goto bl
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn2561(m, d2)
	a = m.M
bl:
	if uint32(S) < 8193 {
		goto bm
	}
	f4 = Fn2562(m, S, 0)
	a = m.M
	bd = f4
	goto i
bb:
	bJ = d3
	goto bc
bd:
	d5 = bJ
	goto be
bf:
	aI = int64(uint64(d6-d7) >> 2)
	goto bg
bh:
	d9 = aI
	goto bi
bj:
	ea = d9
	goto bk
bm:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[137]))))
	f5 = Fn2560(m, bb)
	a = m.M
	if f5 == 0 {
		goto a8
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[20]))))
	bc = bb * 12
	u = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[21])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[22])))
	if uint32(f6) <= uint32(u) {
		S = aq
		goto C
	}
	goto a9
a6:
	gj = m.G0
	w = gj - 32
	m.G0 = w
	T = ar
D:
	gk = *(*int32)(unsafe.Add(a, _consts[2]))
	if gk != 0 {
		goto bn
	}
	Fn2542(m)
	a = m.M
	goto D
bo:
	U = bh
	goto f
bp:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gv
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	il = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(il) >> 20)
	gw = *(*int32)(unsafe.Add(a, _consts[131]))
	gx = Fn2512(m, gw, 33561962, w)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = w + 32
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21]))) = x + as
	gq = *(*int32)(unsafe.Add(a, _consts[23]))
	gr = -2
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(x)>>4)))) = uint8(gr)
	if as == 0 {
		bh = x
		goto j
	}
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gt+x, gs, as)
	bh = x
	goto j
bn:
	gl = 0
	ih = *(*int64)(unsafe.Add(a, _consts[132]))
	ii = *(*int64)(unsafe.Add(a, _consts[133]))
	eb = ih + ii
	bL = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	ij = *(*int64)(unsafe.Add(a, _consts[135]))
	if ij < 51 {
		bN = bL
		goto br
	}
	ik = *(*int64)(unsafe.Add(a, _consts[136]))
	ec = ik << 1
	ed = 134217728
	if ec < ed {
		goto bs
	}
	bM = ed
bt:
	if bL < bM {
		goto bu
	}
	ee = bL
bv:
	bN = ee
br:
	ef = 134217728
	eg = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	if uint64(eg) < uint64(ef) {
		goto bw
	}
	aJ = 0
bx:
	eh = 1048576
	if uint64(eh) < uint64(aJ) {
		goto by
	}
	ei = eh
bz:
	if uint64(aJ) < uint64(bN) {
		goto bA
	}
	ej = bN
bB:
	if eb < ej {
		goto bC
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn2561(m, eb)
	a = m.M
bC:
	if uint32(T) < 8193 {
		goto bD
	}
	gm = Fn2562(m, T, 0)
	a = m.M
	bh = gm
	goto j
bs:
	bM = ec
	goto bt
bu:
	ee = bM
	goto bv
bw:
	aJ = int64(uint64(ef-eg) >> 2)
	goto bx
by:
	ei = aJ
	goto bz
bA:
	ej = ei
	goto bB
bD:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[137]))))
	gn = Fn2560(m, bf)
	a = m.M
	if gn == 0 {
		goto bp
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[20]))))
	bg = bf * 12
	x = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	gp = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	if uint32(gp) <= uint32(x) {
		T = as
		goto D
	}
	goto bq
a3:
	at = U
	goto a4
ar:
	dd = 2147483647
	goto as
s:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[127]))
	bu = *(*int32)(unsafe.Add(a, _consts[126]))
	if hi<<1 <= bu {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = bu << 1
	bv = bu << 2
	if uint32(bv) < 8193 {
		goto bE
	}
	hj = m.G0
	D = hj - 32
	m.G0 = D
	X = bv
E:
	hk = *(*int32)(unsafe.Add(a, _consts[2]))
	if hk != 0 {
		goto bF
	}
	Fn2542(m)
	a = m.M
	goto E
at:
	return 0
u:
	dq = c + bt
	*(*int32)(unsafe.Add(a, uint32(dq))) = df
	dr = 12
	aB = dq + h*dr
	*(*uint8)(unsafe.Add(a, uint32(aB+17))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(aB+16))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(aB+dr))) = ac
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bt
	goto s
au:
	bl = dh
	goto av
k:
	*(*int32)(unsafe.Add(a, uint32(c+aA)+4)) = bl
	bt = aA
	goto u
F:
	do = h * 12
	if do == 0 {
		aA = az
		goto k
	}
	dp = 8
	base.MemoryCopy(m, c+az+dp, bk+dp, do)
	aA = az
	goto k
aw:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dj+15)>>3))+uint32(_consts[137]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dm<<1)+uint32(_consts[20]))))
	bo = dm * 12
	A = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[21])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[22])))
	if uint32(gZ) <= uint32(A) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[21]))) = A + aw
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[23]))
	g2 = 254
	*(*uint8)(unsafe.Add(a, uint32(g1+int32(uint32(A)>>4)))) = uint8(g2)
	if aw == g0 {
		ay = A
		goto G
	}
	base.MemoryFill(m, c+A, int32(0), aw)
	ay = A
G:
	dn = 2147483647
	if uint32(ay) < uint32(dn) {
		goto bH
	}
	bs = dn
bI:
	if h == 0 {
		aA = bs
		goto k
	}
	az = bs
	goto F
bJ:
	dk = 2147483647
	if uint32(av) < uint32(dk) {
		goto bK
	}
	dl = dk
bL:
	az = dl
	goto F
bM:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = gW
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	is = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(is) >> 20)
	gX = *(*int32)(unsafe.Add(a, _consts[131]))
	gY = Fn2512(m, gX, 33561962, y)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = y + 32
	goto bJ
bN:
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[21]))) = z + au
	gR = *(*int32)(unsafe.Add(a, _consts[23]))
	gS = -2
	*(*uint8)(unsafe.Add(a, uint32(gR+int32(uint32(z)>>4)))) = uint8(gS)
	if au == 0 {
		av = z
		goto l
	}
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gU+z, gT, au)
	av = z
	goto l
ax:
	gN = 0
	io = *(*int64)(unsafe.Add(a, _consts[132]))
	ip = *(*int64)(unsafe.Add(a, _consts[133]))
	ek = io + ip
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	iq = *(*int64)(unsafe.Add(a, _consts[135]))
	if iq < 51 {
		bQ = bO
		goto bO
	}
	ir = *(*int64)(unsafe.Add(a, _consts[136]))
	el = ir << 1
	em = 134217728
	if el < em {
		goto bP
	}
	bP = em
bQ:
	if bO < bP {
		goto bR
	}
	en = bO
bS:
	bQ = en
bO:
	eo = 134217728
	ep = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	if uint64(ep) < uint64(eo) {
		goto bT
	}
	aK = 0
bU:
	eq = 1048576
	if uint64(eq) < uint64(aK) {
		goto bV
	}
	er = eq
bW:
	if uint64(aK) < uint64(bQ) {
		goto bX
	}
	es = bQ
bY:
	if ek < es {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn2561(m, ek)
	a = m.M
bZ:
	if uint32(V) < 8193 {
		goto b0
	}
	gO = Fn2562(m, V, 0)
	a = m.M
	av = gO
	goto l
bP:
	bP = el
	goto bQ
bR:
	en = bP
	goto bS
bT:
	aK = int64(uint64(eo-ep) >> 2)
	goto bU
bV:
	er = aK
	goto bW
bX:
	es = er
	goto bY
b0:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[137]))))
	gP = Fn2560(m, bm)
	a = m.M
	if gP == 0 {
		goto bM
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[20]))))
	bn = bm * 12
	z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[21])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[22])))
	if uint32(gQ) <= uint32(z) {
		V = au
		goto v
	}
	goto bN
bK:
	dl = av
	goto bL
bG:
	g3 = m.G0
	B = g3 - 32
	m.G0 = B
	W = aw
H:
	g4 = *(*int32)(unsafe.Add(a, _consts[2]))
	if g4 != 0 {
		goto b1
	}
	Fn2542(m)
	a = m.M
	goto H
b2:
	ay = br
	goto G
b3:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = he
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	ix = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(ix) >> 20)
	hf = *(*int32)(unsafe.Add(a, _consts[131]))
	hg = Fn2512(m, hf, 33561962, B)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = B + 32
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[21]))) = C + ax
	g9 = *(*int32)(unsafe.Add(a, _consts[23]))
	ha = -2
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(C)>>4)))) = uint8(ha)
	if ax == 0 {
		br = C
		goto m
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hc+C, hb, ax)
	br = C
	goto m
b1:
	g5 = 0
	it = *(*int64)(unsafe.Add(a, _consts[132]))
	iu = *(*int64)(unsafe.Add(a, _consts[133]))
	et = it + iu
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	iv = *(*int64)(unsafe.Add(a, _consts[135]))
	if iv < 51 {
		bT = bR
		goto b5
	}
	iw = *(*int64)(unsafe.Add(a, _consts[136]))
	eu = iw << 1
	ev = 134217728
	if eu < ev {
		goto b6
	}
	bS = ev
b7:
	if bR < bS {
		goto b8
	}
	ew = bR
b9:
	bT = ew
b5:
	ex = 134217728
	ey = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	if uint64(ey) < uint64(ex) {
		goto ca
	}
	aL = 0
cb:
	ez = 1048576
	if uint64(ez) < uint64(aL) {
		goto cc
	}
	eA = ez
cd:
	if uint64(aL) < uint64(bT) {
		goto ce
	}
	eB = bT
cf:
	if et < eB {
		goto cg
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn2561(m, et)
	a = m.M
cg:
	if uint32(W) < 8193 {
		goto ch
	}
	g6 = Fn2562(m, W, 0)
	a = m.M
	br = g6
	goto m
b6:
	bS = eu
	goto b7
b8:
	ew = bS
	goto b9
ca:
	aL = int64(uint64(ex-ey) >> 2)
	goto cb
cc:
	eA = aL
	goto cd
ce:
	eB = eA
	goto cf
ch:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[137]))))
	g7 = Fn2560(m, bp)
	a = m.M
	if g7 == 0 {
		goto b3
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[20]))))
	bq = bp * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[21])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[22])))
	if uint32(g8) <= uint32(C) {
		W = ax
		goto H
	}
	goto b4
bH:
	bs = ay
	goto bI
g:
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = Z
	dt = *(*int32)(unsafe.Add(a, _consts[127]))
	if dt < 5 {
		d = f
		goto a
	}
	du = c + Z
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, _consts[126]))
	dv = hR + -1
	hS = *(*int32)(unsafe.Add(a, _consts[124]))
	aF = 4
ci:
	bD = c + hS + aF*24
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+4)))
	dw = 16
	hU = *(*int32)(unsafe.Add(a, uint32(bD)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+20)))
	dx = hT<<(uint(dw)%32) ^ hU ^ hV<<8
	dy = (int32(uint32(dx)>>15) ^ dx) * -2048144777
	dz = (int32(uint32(dy)>>13) ^ dy) * -1028477379
	dA = (int32(uint32(dz)>>(uint(dw)%32)) ^ dz) & dv
	dB = du + dA<<1
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(dB))))
	if hW == 0 {
		dG = dB
		goto cj
	}
	dC = dA
ck:
	dD = 1
	dE = (dC + dD) & dv
	dF = du + dE<<(uint(dD)%32)
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if hX != 0 {
		dC = dE
		goto ck
	}
	dG = dF
cj:
	*(*uint16)(unsafe.Add(a, uint32(dG))) = uint16(aF)
	dH = aF + 1
	if dH < dt {
		aF = dH
		goto ci
	}
	d = f
	goto a
bE:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bv+7)>>3))+uint32(_consts[137]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<1)+uint32(_consts[20]))))
	bz = ds * 12
	F = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[21])))
	hx = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[22])))
	if uint32(hx) <= uint32(F) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[21]))) = F + aD
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[23]))
	hA = 254
	*(*uint8)(unsafe.Add(a, uint32(hz+int32(uint32(F)>>4)))) = uint8(hA)
	if aD == hy {
		Z = F
		goto g
	}
	base.MemoryFill(m, c+F, int32(0), aD)
	Z = F
	goto g
cm:
	Z = by
	goto g
cn:
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hu
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	iC = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(iC) >> 20)
	hv = *(*int32)(unsafe.Add(a, _consts[131]))
	hw = Fn2512(m, hv, 33561962, D)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = D + 32
	goto cm
co:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21]))) = E + aC
	hp = *(*int32)(unsafe.Add(a, _consts[23]))
	hq = -2
	*(*uint8)(unsafe.Add(a, uint32(hp+int32(uint32(E)>>4)))) = uint8(hq)
	if aC == 0 {
		by = E
		goto n
	}
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hs+E, hr, aC)
	by = E
	goto n
bF:
	hl = 0
	iy = *(*int64)(unsafe.Add(a, _consts[132]))
	iz = *(*int64)(unsafe.Add(a, _consts[133]))
	eC = iy + iz
	bU = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	iA = *(*int64)(unsafe.Add(a, _consts[135]))
	if iA < 51 {
		bW = bU
		goto cp
	}
	iB = *(*int64)(unsafe.Add(a, _consts[136]))
	eD = iB << 1
	eE = 134217728
	if eD < eE {
		goto cq
	}
	bV = eE
cr:
	if bU < bV {
		goto cs
	}
	eF = bU
ct:
	bW = eF
cp:
	eG = 134217728
	eH = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	if uint64(eH) < uint64(eG) {
		goto cu
	}
	aM = 0
cv:
	eI = 1048576
	if uint64(eI) < uint64(aM) {
		goto cw
	}
	eJ = eI
cx:
	if uint64(aM) < uint64(bW) {
		goto cy
	}
	eK = bW
cz:
	if eC < eK {
		goto cA
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn2561(m, eC)
	a = m.M
cA:
	if uint32(X) < 8193 {
		goto cB
	}
	hm = Fn2562(m, X, 0)
	a = m.M
	by = hm
	goto n
cq:
	bV = eD
	goto cr
cs:
	eF = bV
	goto ct
cu:
	aM = int64(uint64(eG-eH) >> 2)
	goto cv
cw:
	eJ = aM
	goto cx
cy:
	eK = eJ
	goto cz
cB:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[137]))))
	hn = Fn2560(m, bw)
	a = m.M
	if hn == 0 {
		goto cn
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[20]))))
	bx = bw * 12
	E = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	ho = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[22])))
	if uint32(ho) <= uint32(E) {
		X = aC
		goto E
	}
	goto co
cl:
	hB = m.G0
	G = hB - 32
	m.G0 = G
	Y = aD
I:
	hC = *(*int32)(unsafe.Add(a, _consts[2]))
	if hC != 0 {
		goto cC
	}
	Fn2542(m)
	a = m.M
	goto I
cD:
	Z = bC
	goto g
cE:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = hM
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	iH = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(iH) >> 20)
	hN = *(*int32)(unsafe.Add(a, _consts[131]))
	hO = Fn2512(m, hN, 33561962, G)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = G + 32
	goto cD
J:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[21]))) = H + aE
	hH = *(*int32)(unsafe.Add(a, _consts[23]))
	hI = -2
	*(*uint8)(unsafe.Add(a, uint32(hH+int32(uint32(H)>>4)))) = uint8(hI)
	if aE == 0 {
		bC = H
		goto o
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hK+H, hJ, aE)
	bC = H
	goto o
cC:
	hD = 0
	iD = *(*int64)(unsafe.Add(a, _consts[132]))
	iE = *(*int64)(unsafe.Add(a, _consts[133]))
	eL = iD + iE
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[134])))
	iF = *(*int64)(unsafe.Add(a, _consts[135]))
	if iF < 51 {
		bZ = bX
		goto cF
	}
	iG = *(*int64)(unsafe.Add(a, _consts[136]))
	eM = iG << 1
	eN = 134217728
	if eM < eN {
		goto cG
	}
	bY = eN
cH:
	if bX < bY {
		goto cI
	}
	eO = bX
cJ:
	bZ = eO
cF:
	eP = 134217728
	eQ = int64(*(*uint32)(unsafe.Add(a, _consts[91])))
	if uint64(eQ) < uint64(eP) {
		goto cK
	}
	aN = 0
cL:
	eR = 1048576
	if uint64(eR) < uint64(aN) {
		goto cM
	}
	eS = eR
cN:
	if uint64(aN) < uint64(bZ) {
		goto cO
	}
	eT = bZ
cP:
	if eL < eT {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	Fn2561(m, eL)
	a = m.M
cQ:
	if uint32(Y) < 8193 {
		goto cR
	}
	hE = Fn2562(m, Y, 0)
	a = m.M
	bC = hE
	goto o
cG:
	bY = eM
	goto cH
cI:
	eO = bY
	goto cJ
cK:
	aN = int64(uint64(eP-eQ) >> 2)
	goto cL
cM:
	eS = aN
	goto cN
cO:
	eT = eS
	goto cP
cR:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[137]))))
	hF = Fn2560(m, bA)
	a = m.M
	if hF == 0 {
		goto cE
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[20]))))
	bB = bA * 12
	H = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[21])))
	hG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[22])))
	if uint32(hG) <= uint32(H) {
		Y = aE
		goto I
	}
	goto J
	goto J
}
func Fn1712(m *base.Module, l0 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	b = y + l0
	z = m.G0
	c = z - 16
	m.G0 = c
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2550(m, Q, A)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2550(m, R, B)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2550(m, S, C)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2550(m, T, D)
	a = m.M
	U = *(*float64)(unsafe.Add(a, uint32(b)+64))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2550(m, U, E)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2550(m, V, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G != 1 {
		goto f
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+96))
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2550(m, W, H)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(o) < 2 {
		goto g
	}
	Fn2550(m, base.F64_convert_i32_u(o), 72)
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
	Fn2519(m, c, d)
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
	Fn2550(m, X, r)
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
	Fn2605(m, j, j+L)
	a = m.M
l:
	m.G0 = c + 16
b:
	return
d:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	e = w + int32(uint32(l0)>>5)&67108832
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	h = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if N&h == 0 {
		f = v
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[139]))
	if x == i {
		goto m
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if O&h == 0 {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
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
func Fn1713(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, c, r, s, t, u, v, w, x, y, i, f, j, z int32
	var g, h, k, l, A, e, n, B, C int32
	var D, E, F, G, H, I, J, K float64
	var d, L, o int64
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	b = p + l0
	q = m.G0
	c = q - 16
	m.G0 = c
	D = *(*float64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2550(m, D, r)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2550(m, E, s)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2550(m, F, t)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+48))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2550(m, G, u)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(b)+64))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2550(m, H, v)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2550(m, I, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x != 1 {
	} else {
		J = *(*float64)(unsafe.Add(a, uint32(b)+96))
		y = *(*int32)(unsafe.Add(a, uint32(b)+104))
		Fn2550(m, J, y)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(i) < 2 {
	} else {
		Fn2550(m, base.F64_convert_i32_u(i), 72)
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
					Fn2519(m, c, d)
					a = m.M
					L = *(*int64)(unsafe.Add(a, uint32(c)+8))
					o = L
				}
				l = base.I32_wrap_i64(o)
				if uint32(l) < 3 {
					e = h
				} else {
					K = *(*float64)(unsafe.Add(a, uint32(c)))
					Fn2550(m, K, l)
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
		Fn2605(m, f, f+C)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn2496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, k, c int32
	a = l1
	if l0 == 0 {
		return 0
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	if 127 < uint32(a) {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
a:
	return c
b:
	c = k
	goto a
c:
	f = *(*int32)(unsafe.Add(b, _consts[141]))
	if f != 0 {
		h = f
		goto d
	}
	g = 33776228
	*(*int32)(unsafe.Add(b, _consts[141])) = g
	h = g
d:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l != 0 {
		goto e
	}
	if a&-128 == 57216 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[88])) = 25
g:
	k = -1
	goto b
e:
	if 2047 < uint32(a) {
		goto h
	}
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
f:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
h:
	if uint32(a) < 55296 {
		goto i
	}
	if a&-8192 != 57344 {
		goto j
	}
i:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
j:
	if !(1048575 < uint32(a+-65536)) {
		d = 63
		e = 128
		s = a&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
		t = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
		u = int32(uint32(a)>>6)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
		v = int32(uint32(a)>>12)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
		c = 4
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[88])) = 25
	goto g
}
func Fn2552(m *base.Module, l0 int32, l1 int32) {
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
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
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
	gH = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = gH + int32(uint32(bW)>>5)&67108832
	hl = *(*int64)(unsafe.Add(a, uint32(ak)))
	aC = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bW)>>4))) % 64)
	if hl&aC == 0 {
		goto a
	}
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[139]))
	if gJ == gI {
		goto ai
	}
	hm = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if hm&aC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
ai:
	dn = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if dn&aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dn | aC
	goto a
X:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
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
	gf = *(*int32)(unsafe.Add(a, _consts[1]))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+l0)))
	as = base.F64_convert_i32_u(gg)
	bM = 195
	gh = *(*int32)(unsafe.Add(a, _consts[142]))
	if gh != 0 {
		goto al
	}
	Fn2553(m, as, bM)
	a = m.M
x:
	gm = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(c5+l0)+12))
	if ah == gm {
		c6 = c5
		goto am
	}
	if 1 <= ah {
		goto an
	}
ao:
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = gr
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+l0)+16))
	if c7 == 0 {
		goto a
	}
	at = base.F64_convert_i32_s(c7)
	bQ = 72
	gs = *(*int32)(unsafe.Add(a, _consts[142]))
	if gs != 0 {
		goto ap
	}
	Fn2553(m, at, bQ)
	a = m.M
y:
	goto a
ae:
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int64)(unsafe.Add(a, uint32(f8+l0)))
	if 18444492273895866367 < uint64(s) {
		goto aq
	}
	bY = 1
	q = base.F64_reinterpret_i64(s)
z:
	D = base.I32_wrap_i64(bY)
	f9 = *(*int32)(unsafe.Add(a, _consts[142]))
	if f9 != 0 {
		goto ar
	}
	Fn2553(m, q, D)
	a = m.M
A:
	goto a
S:
	f2 = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int64)(unsafe.Add(a, uint32(f2+l0)))
	if 18444492273895866367 < uint64(r) {
		goto as
	}
	bX = 1
	p = base.F64_reinterpret_i64(r)
B:
	B = base.I32_wrap_i64(bX)
	f3 = *(*int32)(unsafe.Add(a, _consts[142]))
	if f3 != 0 {
		goto at
	}
	Fn2553(m, p, B)
	a = m.M
C:
	goto a
Z:
	Fn2588(m, l0)
	a = m.M
	goto a
Y:
	fY = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[144]))
	ad = *(*int32)(unsafe.Add(a, _consts[145]))
	fZ = *(*int32)(unsafe.Add(a, _consts[146]))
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
	*(*int32)(unsafe.Add(a, _consts[146])) = bD
	f0 = 0
	bE = Fn933(m, c0, bD<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[144])) = bE
	if bE == f0 {
		goto w
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[145]))
	bF = f1
	c1 = bE
au:
	*(*int32)(unsafe.Add(a, _consts[145])) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(c1+bF<<2))) = l0
	goto a
aa:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = eW + l0
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	f = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	cS = *(*int32)(unsafe.Add(a, _consts[147]))
	Z = *(*int32)(unsafe.Add(a, _consts[148]))
	eX = *(*int32)(unsafe.Add(a, _consts[149]))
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
	*(*int32)(unsafe.Add(a, _consts[149])) = bs
	eY = 0
	bt = Fn933(m, cS, bs<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[147])) = bt
	if bt == eY {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[148]))
	bu = eZ
	cT = bt
ax:
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(cT+bu<<2))) = l0
	if g == e0 {
		goto b
	}
	if g < 1 {
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = e1 + int32(uint32(g)>>5)&67108832
	g9 = *(*int64)(unsafe.Add(a, uint32(aa)))
	cU = int32(uint32(g) >> 4)
	ax = int64(1) << (uint(base.I64_extend_i32_u(cU)) % 64)
	if g9&ax == 0 {
		goto j
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[139]))
	if e3 == e2 {
		goto aA
	}
	ha = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if ha&ax == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
aA:
	di = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if di&ax != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = di | ax
j:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if e5 == e4 {
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[150]))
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
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(fg+g)+4))
	if n == g+16 {
		goto b
	}
	if n < 1 {
		goto b
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[2]))
	if fi == fh {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, _consts[150]))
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
	ft = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = ft + int32(uint32(f)>>5)&67108832
	hb = *(*int64)(unsafe.Add(a, uint32(ab)))
	cX = int32(uint32(f) >> 4)
	ay = int64(1) << (uint(base.I64_extend_i32_u(cX)) % 64)
	if hb&ay == 0 {
		goto k
	}
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[139]))
	if fv == fu {
		goto aF
	}
	hc = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if hc&ay == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
aF:
	dj = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if dj&ay != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = dj | ay
k:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[2]))
	if fx == fw {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, _consts[150]))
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
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(fI+f)+4))
	if o == f+16 {
		goto c
	}
	if o < 1 {
		goto c
	}
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[2]))
	if fK == fJ {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[150]))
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
	fV = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = fV + int32(uint32(br)>>5)&67108832
	hd = *(*int64)(unsafe.Add(a, uint32(ac)))
	az = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(br)>>4))) % 64)
	if hd&az == 0 {
		goto a
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[139]))
	if fX == fW {
		goto aK
	}
	he = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if he&az == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
aK:
	dk = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if dk&az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dk | az
	goto a
W:
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	be = eF + l0
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	if cR == eE {
		goto l
	}
	aq = base.F64_convert_i32_s(cR)
	bg = 72
	eG = *(*int32)(unsafe.Add(a, _consts[142]))
	if eG != 0 {
		goto aL
	}
	Fn2553(m, aq, bg)
	a = m.M
l:
	if cQ == 0 {
		goto m
	}
	ar = base.F64_convert_i32_s(cQ)
	bl = 72
	eM = *(*int32)(unsafe.Add(a, _consts[142]))
	if eM != 0 {
		goto aM
	}
	Fn2553(m, ar, bl)
	a = m.M
m:
	if bf < 1 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = eS + int32(uint32(bf)>>5)&67108832
	g7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	aw = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bf)>>4))) % 64)
	if g7&aw == 0 {
		goto a
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[139]))
	if eU == eT {
		goto aN
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if g8&aw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
aN:
	dh = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if dh&aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dh | aw
	goto a
T:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = *(*int32)(unsafe.Add(a, uint32(ex+l0)+4))
	if cP == ew {
		goto a
	}
	ap = base.F64_convert_i32_s(cP)
	a9 = 37
	ey = *(*int32)(unsafe.Add(a, _consts[142]))
	if ey != 0 {
		goto aO
	}
	Fn2553(m, ap, a9)
	a = m.M
D:
	goto a
ad:
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn2658(m, ev+l0)
	a = m.M
	goto a
ab:
	ep = m.G0
	e = ep - 16
	m.G0 = e
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int64)(unsafe.Add(a, uint32(a5+l0)))
	if uint64(H) < 18444492273895866368 {
		X = a5
		goto E
	}
	if H&4398046511104 == 0 {
		goto aP
	}
	Fn2519(m, e, H)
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
	Fn2550(m, gP, cI)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	X = eq
E:
	cJ = *(*int32)(unsafe.Add(a, uint32(X+l0)+8))
	if cJ == 0 {
		a7 = X
		goto aR
	}
	a6 = cJ
aS:
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*int32)(unsafe.Add(a, uint32(er+a6)+24))
	Fn2580(m, a6)
	a = m.M
	if cK != 0 {
		a6 = cK
		goto aS
	}
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = es
aR:
	cL = *(*int32)(unsafe.Add(a, uint32(a7+l0)+16))
	if cL == 0 {
		cN = a7
		goto aT
	}
	a8 = cL
aU:
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = *(*int32)(unsafe.Add(a, uint32(et+a8)+24))
	Fn2580(m, a8)
	a = m.M
	if cM != 0 {
		a8 = cM
		goto aU
	}
	eu = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = eu
aT:
	I = *(*int64)(unsafe.Add(a, uint32(cN+l0)+24))
	if uint64(I) < 18444492273895866368 {
		goto F
	}
	if I&4398046511104 == 0 {
		goto aV
	}
	Fn2519(m, e, I)
	a = m.M
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dg = g6
aW:
	cO = base.I32_wrap_i64(dg)
	if uint32(cO) < 3 {
		goto F
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn2550(m, gQ, cO)
	a = m.M
F:
	m.G0 = e + 16
	goto a
af:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = cE + l0
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	U = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if U < 1 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, _consts[3]))
	V = eg + int32(uint32(U)>>5)&67108832
	g3 = *(*int64)(unsafe.Add(a, uint32(V)))
	av = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(U)>>4))) % 64)
	if g3&av == 0 {
		goto g
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[139]))
	if ei == eh {
		goto aX
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if g4&av == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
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
	ek = *(*int32)(unsafe.Add(a, _consts[142]))
	if ek != 0 {
		goto a0
	}
	Fn2553(m, ao, l)
	a = m.M
G:
	goto a
ag:
	Fn2578(m, l0)
	a = m.M
	goto a
U:
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dD = *(*int32)(unsafe.Add(a, _consts[142]))
	if dD != 0 {
		goto a3
	}
	Fn2553(m, an, j)
	a = m.M
H:
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dP = *(*int32)(unsafe.Add(a, _consts[2]))
	if dP == dO {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[150]))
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
	dZ = *(*int32)(unsafe.Add(a, _consts[3]))
	ce = int32(uint32(b) >> 5)
	g2 = *(*int64)(unsafe.Add(a, uint32(dZ+ce&67108608+ce&224)))
	if int64(uint64(g2)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		d = h
		goto h
	}
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[150]))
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
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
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
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = eb + aW + aZ
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if cr == ea {
		goto bu
	}
	Fn2550(m, base.F64_convert_i32_u(cr), 6)
	a = m.M
bu:
	if cq == 0 {
		goto i
	}
	Fn2550(m, base.F64_convert_i32_u(cq), 6)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+l0)))
	if b0 == dp {
		aI = bZ
		goto bv
	}
	al = base.F64_convert_i32_u(b0)
	aD = 37
	dq = *(*int32)(unsafe.Add(a, _consts[142]))
	if dq != 0 {
		goto bw
	}
	Fn2553(m, al, aD)
	a = m.M
J:
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dx = *(*int32)(unsafe.Add(a, _consts[142]))
	if dx != 0 {
		goto bz
	}
	Fn2553(m, am, i)
	a = m.M
K:
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dr = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE < 1 {
		goto bC
	}
	if !(uint32(aE) < uint32(dr)) {
	}
bC:
	ds = 0
	aF = *(*int32)(unsafe.Add(a, _consts[85]))
	aG = *(*int32)(unsafe.Add(a, _consts[84]))
	if aG == 16 {
		t = aF << 4
		dt = 0
		*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143]))) = dt
		du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87]))) = aD
		gK = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))) = al
		*(*int32)(unsafe.Add(a, _consts[85])) = (aF + 1) & 15
		Fn2553(m, gK, du)
		a = m.M
		goto J
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = aG + 1
	aH = (aF + aG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[143]))) = dv
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[87]))) = aD
	*(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[86]))) = al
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
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[85]))
	aM = *(*int32)(unsafe.Add(a, _consts[84]))
	if aM != 16 {
		goto bG
	}
	u = aL << 4
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143]))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87]))) = i
	gL = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[86]))) = am
	*(*int32)(unsafe.Add(a, _consts[85])) = (aL + 1) & 15
	Fn2553(m, gL, dA)
	a = m.M
	goto K
n:
	goto K
bG:
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = aM + 1
	aN = (aL + aM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[143]))) = dB
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[87]))) = i
	*(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[86]))) = am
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
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aO = *(*int32)(unsafe.Add(a, _consts[85]))
	aP = *(*int32)(unsafe.Add(a, _consts[84]))
	if aP != 16 {
		goto bK
	}
	v = aO << 4
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143]))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87]))) = j
	gM = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[86]))) = an
	*(*int32)(unsafe.Add(a, _consts[85])) = (aO + 1) & 15
	Fn2553(m, gM, dG)
	a = m.M
	goto H
o:
	goto H
bK:
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = aP + 1
	aQ = (aO + aP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[143]))) = dH
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[87]))) = j
	*(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[86]))) = an
	goto o
a4:
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	h = dK
	goto a5
a6:
	dL = *(*int32)(unsafe.Add(a, _consts[3]))
	O = dL + int32(uint32(b)>>5)&67108832
	g0 = *(*int64)(unsafe.Add(a, uint32(O)))
	au = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if g0&au == 0 {
		goto p
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[139]))
	if dN == dM {
		goto bL
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if g1&au == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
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
	dY = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(dY+int32(uint32(b)>>4)))) = uint8(cc)
	goto f
bb:
	if b&8191 != 0 {
		goto f
	}
	goto L
ba:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[151]))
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
	d5 = *(*int32)(unsafe.Add(a, _consts[151]))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+aT*12)+8))
	cf = d6 << 13
	goto be
bc:
	d3 = *(*int32)(unsafe.Add(a, _consts[151]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = a0 + T
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	ed = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(cy) < uint32(ed) {
		a1 = a0
		goto M
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cx+18))))
	if uint32(cz) < 3 {
		a1 = a0
		goto M
	}
	Fn2550(m, base.F64_convert_i32_u(cy), cz)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2550(m, base.F64_convert_i32_u(cB), 6)
	a = m.M
bQ:
	if cA == 0 {
		goto q
	}
	Fn2550(m, base.F64_convert_i32_u(cA), 6)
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
	Fn2550(m, dc, S)
	a = m.M
	goto i
bP:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(w+17))))
	if uint32(cC) < 3 {
		goto q
	}
	gN = *(*float64)(unsafe.Add(a, uint32(w+8)))
	Fn2550(m, gN, cC)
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
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[85]))
	a3 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a3 != 16 {
		goto bV
	}
	x = a2 << 4
	em = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143]))) = em
	en = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87]))) = l
	gO = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[86]))) = ao
	*(*int32)(unsafe.Add(a, _consts[85])) = (a2 + 1) & 15
	Fn2553(m, gO, en)
	a = m.M
	goto G
r:
	goto G
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = a3 + 1
	a4 = (a2 + a3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[143]))) = eo
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[87]))) = l
	*(*float64)(unsafe.Add(a, uint32(a4)+uint32(_consts[86]))) = ao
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
	ez = *(*int32)(unsafe.Add(a, _consts[2]))
	if ba < 1 {
		goto bY
	}
	if !(uint32(ba) < uint32(ez)) {
	}
bY:
	eA = 0
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	bc = *(*int32)(unsafe.Add(a, _consts[84]))
	if bc == 16 {
		y = bb << 4
		eB = 0
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143]))) = eB
		eC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87]))) = a9
		gR = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[86]))) = ap
		*(*int32)(unsafe.Add(a, _consts[85])) = (bb + 1) & 15
		Fn2553(m, gR, eC)
		a = m.M
		goto D
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bc + 1
	bd = (bb + bc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[143]))) = eD
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[87]))) = a9
	*(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[86]))) = ap
	goto bX
aL:
	bh = base.I32_trunc_sat_f64_s(aq)
	if bh != 0 {
		goto bZ
	}
b0:
	goto l
bZ:
	eH = *(*int32)(unsafe.Add(a, _consts[2]))
	if bh < 1 {
		goto b1
	}
	if !(uint32(bh) < uint32(eH)) {
	}
b1:
	eI = 0
	bi = *(*int32)(unsafe.Add(a, _consts[85]))
	bj = *(*int32)(unsafe.Add(a, _consts[84]))
	if bj == 16 {
		z = bi << 4
		eJ = 0
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87]))) = bg
		gS = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[86]))) = aq
		*(*int32)(unsafe.Add(a, _consts[85])) = (bi + 1) & 15
		Fn2553(m, gS, eK)
		a = m.M
		goto l
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bj + 1
	bk = (bi + bj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[143]))) = eL
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[87]))) = bg
	*(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[86]))) = aq
	goto b0
aM:
	bm = base.I32_trunc_sat_f64_s(ar)
	if bm != 0 {
		goto b2
	}
b3:
	goto m
b2:
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	if bm < 1 {
		goto b4
	}
	if !(uint32(bm) < uint32(eN)) {
	}
b4:
	eO = 0
	bn = *(*int32)(unsafe.Add(a, _consts[85]))
	bo = *(*int32)(unsafe.Add(a, _consts[84]))
	if bo == 16 {
		A = bn << 4
		eP = 0
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143]))) = eP
		eQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87]))) = bl
		gT = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[86]))) = ar
		*(*int32)(unsafe.Add(a, _consts[85])) = (bn + 1) & 15
		Fn2553(m, gT, eQ)
		a = m.M
		goto m
	}
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bo + 1
	bp = (bn + bo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[143]))) = eR
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[87]))) = bl
	*(*float64)(unsafe.Add(a, uint32(bp)+uint32(_consts[86]))) = ar
	goto b3
ay:
	bs = Z << 1
	goto az
N:
	fe = *(*int32)(unsafe.Add(a, _consts[23]))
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
	e9 = *(*int32)(unsafe.Add(a, _consts[151]))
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
	fr = *(*int32)(unsafe.Add(a, _consts[23]))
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
	fm = *(*int32)(unsafe.Add(a, _consts[151]))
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
	fG = *(*int32)(unsafe.Add(a, _consts[23]))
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
	fB = *(*int32)(unsafe.Add(a, _consts[151]))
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
	fT = *(*int32)(unsafe.Add(a, _consts[23]))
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
	fO = *(*int32)(unsafe.Add(a, _consts[151]))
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
	c2 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bG = *(*int32)(unsafe.Add(a, _consts[85]))
	bH = *(*int32)(unsafe.Add(a, _consts[84]))
	if bH != 16 {
		goto cc
	}
	C = bG << 4
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143]))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[87]))) = B
	gV = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[86]))) = p
	*(*int32)(unsafe.Add(a, _consts[85])) = (bG + 1) & 15
	Fn2553(m, gV, f6)
	a = m.M
	goto C
s:
	goto C
cc:
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bH + 1
	bI = (bG + bH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[143]))) = f7
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[87]))) = B
	*(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[86]))) = p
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
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bJ = *(*int32)(unsafe.Add(a, _consts[85]))
	bK = *(*int32)(unsafe.Add(a, _consts[84]))
	if bK != 16 {
		goto cg
	}
	E = bJ << 4
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143]))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87]))) = D
	gX = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[86]))) = q
	*(*int32)(unsafe.Add(a, _consts[85])) = (bJ + 1) & 15
	Fn2553(m, gX, gc)
	a = m.M
	goto A
t:
	goto A
cg:
	gd = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bK + 1
	bL = (bJ + bK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[143]))) = gd
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[87]))) = D
	*(*float64)(unsafe.Add(a, uint32(bL)+uint32(_consts[86]))) = q
	goto t
al:
	ag = base.I32_trunc_sat_f64_s(as)
	if ag != 0 {
		goto ch
	}
R:
	goto x
ch:
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[85]))
	bO = *(*int32)(unsafe.Add(a, _consts[84]))
	if bO == 16 {
		F = bN << 4
		gj = 0
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[143]))) = gj
		gk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87]))) = bM
		gY = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[86]))) = as
		*(*int32)(unsafe.Add(a, _consts[85])) = (bN + 1) & 15
		Fn2553(m, gY, gk)
		a = m.M
		goto x
	}
	gl = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bO + 1
	bP = (bN + bO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[143]))) = gl
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[87]))) = bM
	*(*float64)(unsafe.Add(a, uint32(bP)+uint32(_consts[86]))) = as
	goto R
an:
	gn = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = gn + int32(uint32(ah)>>5)&67108832
	hh = *(*int64)(unsafe.Add(a, uint32(ai)))
	aA = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(ah)>>4))) % 64)
	if hh&aA == 0 {
		goto u
	}
	gp = 0
	gq = *(*int32)(unsafe.Add(a, _consts[139]))
	if gq == gp {
		goto cj
	}
	hi = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if hi&aA == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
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
	gt = *(*int32)(unsafe.Add(a, _consts[2]))
	if bR < 1 {
		goto cm
	}
	if !(uint32(bR) < uint32(gt)) {
	}
cm:
	gu = 0
	bS = *(*int32)(unsafe.Add(a, _consts[85]))
	bT = *(*int32)(unsafe.Add(a, _consts[84]))
	if bT == 16 {
		G = bS << 4
		gv = 0
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[143]))) = gv
		gw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[87]))) = bQ
		gZ = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[86]))) = at
		*(*int32)(unsafe.Add(a, _consts[85])) = (bS + 1) & 15
		Fn2553(m, gZ, gw)
		a = m.M
		goto y
	}
	gx = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = bT + 1
	bU = (bS + bT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[143]))) = gx
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[87]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[86]))) = at
	goto cl
aj:
	gB = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = gB + int32(uint32(bV)>>5)&67108832
	hj = *(*int64)(unsafe.Add(a, uint32(aj)))
	aB = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bV)>>4))) % 64)
	if hj&aB == 0 {
		goto v
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[139]))
	if gD == gC {
		goto cn
	}
	hk = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if hk&aB == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
cn:
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if dm&aB != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = dm | aB
v:
	goto ak
}
func Fn2580(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, c, k, l, n, o, p, q, r, e, s, t, u, f int32
	var v, w, i, x, y, z, A int32
	var B, b, C, D, j int64
	if l0 < 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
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
	l = *(*int32)(unsafe.Add(a, _consts[139]))
	if l == k {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if D&b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
e:
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j&b != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j | b
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == p {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2581(m, l0)
	a = m.M
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	if o == 248 {
		goto b
	}
	goto f
d:
	z = *(*int32)(unsafe.Add(a, _consts[23]))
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
	u = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn2581(m *base.Module, l0 int32) {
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
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aa = Fn2573(m, y)
	a = m.M
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn2658(m, ab+y)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ah = *(*int32)(unsafe.Add(a, _consts[142]))
	if ah != 0 {
		goto o
	}
	Fn2553(m, v, d)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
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
	an = *(*int32)(unsafe.Add(a, _consts[142]))
	if an != 0 {
		goto r
	}
	Fn2553(m, w, e)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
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
	at = *(*int32)(unsafe.Add(a, _consts[142]))
	if at != 0 {
		goto u
	}
	Fn2553(m, x, f)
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
	ac = *(*int32)(unsafe.Add(a, _consts[142]))
	if ac != 0 {
		goto x
	}
	Fn2553(m, u, c)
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
	P = *(*int32)(unsafe.Add(a, _consts[2]))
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
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	A = *(*int32)(unsafe.Add(a, _consts[84]))
	if A != 16 {
		goto B
	}
	h = z << 4
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = c
	aC = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = u
	*(*int32)(unsafe.Add(a, _consts[85])) = (z + 1) & 15
	Fn2553(m, aC, af)
	a = m.M
	goto k
c:
	goto k
B:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143]))) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87]))) = c
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[86]))) = u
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	E = *(*int32)(unsafe.Add(a, _consts[84]))
	if E != 16 {
		goto F
	}
	i = D << 4
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = d
	aD = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = v
	*(*int32)(unsafe.Add(a, _consts[85])) = (D + 1) & 15
	Fn2553(m, aD, ak)
	a = m.M
	goto h
d:
	goto h
F:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = E + 1
	F = (D + E) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[143]))) = al
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87]))) = d
	*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[86]))) = v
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
	R = *(*int32)(unsafe.Add(a, _consts[2]))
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
	G = *(*int32)(unsafe.Add(a, _consts[85]))
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if H != 16 {
		goto J
	}
	k = G << 4
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = e
	aE = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = w
	*(*int32)(unsafe.Add(a, _consts[85])) = (G + 1) & 15
	Fn2553(m, aE, aq)
	a = m.M
	goto j
e:
	goto j
J:
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = H + 1
	I = (G + H) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143]))) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87]))) = e
	*(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[86]))) = w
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
	S = *(*int32)(unsafe.Add(a, _consts[2]))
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
	K = *(*int32)(unsafe.Add(a, _consts[85]))
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	if L != 16 {
		goto N
	}
	l = K << 4
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))) = f
	aF = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))) = x
	*(*int32)(unsafe.Add(a, _consts[85])) = (K + 1) & 15
	Fn2553(m, aF, aw)
	a = m.M
	goto b
f:
	goto b
N:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = L + 1
	N = (K + L) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143]))) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[87]))) = f
	*(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[86]))) = x
	goto f
}
func Fn2583(m *base.Module, l0 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[142]))
	if ab != 0 {
		goto p
	}
	Fn2553(m, s, e)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	o = ag
j:
	J = *(*int32)(unsafe.Add(a, uint32(o+l0)+8))
	if J == 0 {
		B = o
		goto q
	}
	c = J
r:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(ah+c)+24))
	if c < 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[139]))
	if aj == ai {
		goto s
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if aZ&j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
s:
	X = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if X&j != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = X | j
t:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if an == am {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2581(m, c)
	a = m.M
d:
	if K != 0 {
		c = K
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ay
q:
	P = *(*int32)(unsafe.Add(a, uint32(B+l0)+16))
	if P == 0 {
		U = B
		goto w
	}
	d = P
x:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(az+d)+24))
	if d < 1 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[139]))
	if aB == aA {
		goto y
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a2&k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
y:
	Y = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if Y&k != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Y | k
z:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	if aF == aE {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2581(m, d)
	a = m.M
f:
	if Q != 0 {
		d = Q
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[142]))
	if aR != 0 {
		goto E
	}
	Fn2553(m, t, f)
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
	I = *(*int32)(unsafe.Add(a, _consts[2]))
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
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	w = *(*int32)(unsafe.Add(a, _consts[84]))
	if w != 16 {
		goto I
	}
	g = v << 4
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = e
	a4 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = s
	*(*int32)(unsafe.Add(a, _consts[85])) = (v + 1) & 15
	Fn2553(m, a4, ae)
	a = m.M
	goto k
h:
	goto k
I:
	af = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = w + 1
	x = (v + w) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143]))) = af
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87]))) = e
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[86]))) = s
	goto h
e:
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+y))))
	if al == 248 {
		goto d
	}
	goto t
l:
	aw = *(*int32)(unsafe.Add(a, _consts[23]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[151]))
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
	aC = *(*int32)(unsafe.Add(a, _consts[23]))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+C))))
	if aD == 248 {
		goto f
	}
	goto z
m:
	aO = *(*int32)(unsafe.Add(a, _consts[23]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[151]))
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
	V = *(*int32)(unsafe.Add(a, _consts[2]))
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
	F = *(*int32)(unsafe.Add(a, _consts[85]))
	G = *(*int32)(unsafe.Add(a, _consts[84]))
	if G != 16 {
		goto O
	}
	h = F << 4
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = f
	a5 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = t
	*(*int32)(unsafe.Add(a, _consts[85])) = (F + 1) & 15
	Fn2553(m, a5, aU)
	a = m.M
	goto c
i:
	goto c
O:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[143]))) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87]))) = f
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[86]))) = t
	goto i
}
func Fn2595(m *base.Module, l0 int32) {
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
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = int32(uint32(l0) >> 5)
	bP = *(*int64)(unsafe.Add(a, uint32(aP+Z&67108608+Z&224)))
	aa = int32(uint32(l0) >> 4)
	if int64(uint64(bP)>>(uint(base.I64_extend_i32_u(aa))%64))&1 == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn2552(m, l0, w)
	a = m.M
a:
	return
p:
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn2658(m, bO+l0)
	a = m.M
	return
q:
	Fn2581(m, l0)
	a = m.M
	return
u:
	if l0 < 1 {
		goto h
	}
	d = l0
v:
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = int32(uint32(d) >> 5)
	bQ = *(*int64)(unsafe.Add(a, uint32(bE+aG&67108608+aG&224)))
	if int64(uint64(bQ)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto h
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+d)+4))
	aH = 195
	Fn2550(m, base.F64_convert_i32_u(bH), aH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+d)+8))
	Fn2550(m, base.F64_convert_i32_u(bJ), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = aI + d
	Y = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if Y < 1 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, _consts[3]))
	q = bK + int32(uint32(Y)>>5)&67108832
	bR = *(*int64)(unsafe.Add(a, uint32(q)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(Y)>>4))) % 64)
	if bR&s == 0 {
		goto c
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[139]))
	if bM == bL {
		goto w
	}
	bS = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if bS&s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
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
	Fn2550(m, base.F64_convert_i32_s(aK), 72)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*int32)(unsafe.Add(a, uint32(bx+l0)+4))
	if aF == bw {
		goto a
	}
	v = base.F64_convert_i32_s(aF)
	T = 37
	by = *(*int32)(unsafe.Add(a, _consts[142]))
	if by != 0 {
		goto y
	}
	Fn2553(m, v, T)
	a = m.M
i:
	return
s:
	bc = *(*int32)(unsafe.Add(a, _consts[150]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[150]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	at = bb + E + H
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	av = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if av == ba {
		goto K
	}
	Fn2550(m, base.F64_convert_i32_u(av), 6)
	a = m.M
K:
	if au == 0 {
		goto d
	}
	Fn2550(m, base.F64_convert_i32_u(au), 6)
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
	aS = *(*int32)(unsafe.Add(a, _consts[150]))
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
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = z + j
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(af) < uint32(aZ) {
		A = z
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae+18))))
	if uint32(ag) < 3 {
		A = z
		goto k
	}
	Fn2550(m, base.F64_convert_i32_u(af), ag)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2550(m, base.F64_convert_i32_u(ai), 6)
	a = m.M
Q:
	if ah == 0 {
		goto f
	}
	Fn2550(m, base.F64_convert_i32_u(ah), 6)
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
	aW = *(*int32)(unsafe.Add(a, _consts[151]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+x*12)+8))
	y = aX << 13
	goto j
L:
	aU = *(*int32)(unsafe.Add(a, _consts[151]))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+x*12))))
	y = aV
	goto j
P:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if uint32(aj) < 3 {
		goto f
	}
	bT = *(*float64)(unsafe.Add(a, uint32(e+8)))
	Fn2550(m, bT, aj)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[151]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+B*12)+8))
	f = a7 << 13
	goto l
B:
	a4 = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn2550(m, aO, n)
	a = m.M
	goto d
m:
	aA = int32(uint32(az) >> 3)
	if aA == 0 {
		goto a
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bl = *(*int32)(unsafe.Add(a, _consts[142]))
	if bl != 0 {
		goto V
	}
	Fn2553(m, t, K)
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
	bg = *(*int32)(unsafe.Add(a, _consts[151]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+I*12)+8))
	az = bh << 13
	goto m
z:
	be = *(*int32)(unsafe.Add(a, _consts[151]))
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
	br = *(*int32)(unsafe.Add(a, _consts[142]))
	if br != 0 {
		goto X
	}
	Fn2553(m, u, c)
	a = m.M
n:
	goto b
V:
	L = base.I32_trunc_sat_f64_s(t)
	if L == 0 {
	}
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	if L < 1 {
		goto Y
	}
	if !(uint32(L) < uint32(bm)) {
	}
Y:
	bn = 0
	N = *(*int32)(unsafe.Add(a, _consts[85]))
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	if O == 16 {
		g = N << 4
		bo = 0
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = bo
		bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = K
		bU = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = t
		*(*int32)(unsafe.Add(a, _consts[85])) = (N + 1) & 15
		Fn2553(m, bU, bp)
		a = m.M
		goto b
	}
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = O + 1
	P = (N + O) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[143]))) = bq
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87]))) = K
	*(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[86]))) = t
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
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[85]))
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	if R != 16 {
		goto ac
	}
	h = Q << 4
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = c
	bV = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = u
	*(*int32)(unsafe.Add(a, _consts[85])) = (Q + 1) & 15
	Fn2553(m, bV, bu)
	a = m.M
	goto n
g:
	goto n
ac:
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = R + 1
	S = (Q + R) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))) = bv
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[87]))) = c
	*(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[86]))) = u
	goto g
y:
	U = base.I32_trunc_sat_f64_s(v)
	if U != 0 {
		goto ad
	}
ae:
	goto i
ad:
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	if U < 1 {
		goto af
	}
	if !(uint32(U) < uint32(bz)) {
	}
af:
	bA = 0
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	if W == 16 {
		i = V << 4
		bB = 0
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143]))) = bB
		bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = T
		bW = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = v
		*(*int32)(unsafe.Add(a, _consts[85])) = (V + 1) & 15
		Fn2553(m, bW, bC)
		a = m.M
		goto i
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = W + 1
	X = (V + W) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[143]))) = bD
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87]))) = T
	*(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[86]))) = v
	goto ae
}
func Fn2603(m *base.Module, l0 float64) {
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
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	b = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l0))
	if uint32(b) < uint32(l) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(n) <= uint32(b) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[150]))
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
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	c = base.I32_trunc_sat_f64_u(base.F64_add(l0, float64(-2.251799813685248e+15)))
	if uint32(c) < uint32(y) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(z) <= uint32(c) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2604(m, g)
	a = m.M
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[151]))
	x = *(*int32)(unsafe.Add(a, uint32(w+d*12)+8))
	g = x << 13
	goto c
f:
	g = b & -8192
	goto c
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn2604(m, i)
	a = m.M
	goto b
j:
	I = *(*int32)(unsafe.Add(a, _consts[151]))
	J = *(*int32)(unsafe.Add(a, uint32(I+e*12)+8))
	i = J << 13
	goto d
i:
	i = c & -8192
	goto d
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn2604(m *base.Module, l0 int32) {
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
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	k = ar + int32(uint32(l0)>>5)&67108832
	bL = *(*int64)(unsafe.Add(a, uint32(k)))
	R = int32(uint32(l0) >> 4)
	x = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if bL&x == 0 {
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[139]))
	if at == as {
		goto o
	}
	bM = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if bM&x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
o:
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if am&x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = am | x
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+R))))
	if aw == au {
		goto p
	}
	Fn2595(m, l0)
	a = m.M
	return
a:
	return
p:
	ax = Fn2570(m, l0)
	a = m.M
	if ax == 0 {
		goto q
	}
	ay = 0
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	l = *(*int32)(unsafe.Add(a, _consts[80]))
	az = *(*int32)(unsafe.Add(a, _consts[152]))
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
	A = Fn933(m, S, z<<3)
	a = m.M
	if A == 0 {
		goto i
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = z
	*(*int32)(unsafe.Add(a, _consts[81])) = A
	aB = *(*int32)(unsafe.Add(a, _consts[80]))
	B = aB
	T = A
r:
	*(*int32)(unsafe.Add(a, _consts[80])) = B + 1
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
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
	if uint32(e) < uint32(bn) {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(bo) <= uint32(e) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, _consts[150]))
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
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	f = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
	if uint32(f) < uint32(bz) {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(bA) <= uint32(f) {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[150]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
	o = *(*int32)(unsafe.Add(a, _consts[80]))
	aU = *(*int32)(unsafe.Add(a, _consts[152]))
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
	G = Fn933(m, ag, F<<3)
	a = m.M
	if G == 0 {
		goto i
	}
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = F
	*(*int32)(unsafe.Add(a, _consts[81])) = G
	aW = *(*int32)(unsafe.Add(a, _consts[80]))
	H = aW
	ah = G
E:
	*(*int32)(unsafe.Add(a, _consts[80])) = H + 1
	ai = ah + H<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 72
	*(*int32)(unsafe.Add(a, uint32(ai))) = l0
	return
s:
	z = l << 1
	goto t
D:
	aX = *(*int32)(unsafe.Add(a, _consts[150]))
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
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = int32(uint32(l0) >> 5)
	bN = *(*int64)(unsafe.Add(a, uint32(V+W&67108608+W&224)))
	if int64(uint64(bN)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Y) <= uint32(l0) {
		af = aJ
		goto k
	}
	y = base.I64_extend_i32_u(Y) - base.I64_extend_i32_u(l0)
	goto j
L:
	aH = *(*int32)(unsafe.Add(a, _consts[151]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+C*12)+8))
	X = aI << 13
	goto M
K:
	aF = *(*int32)(unsafe.Add(a, _consts[151]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+C*12))))
	y = base.I64_extend_i32_u(aG)
	goto j
N:
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[150]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[151]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+E*12)+8))
	ad = aS << 13
	goto T
R:
	aP = *(*int32)(unsafe.Add(a, _consts[151]))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[91]))
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	a7 = *(*int32)(unsafe.Add(a, _consts[150]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[151]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+I*12)+8))
	g = a2 << 13
	goto n
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[151]))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+I*12))))
	g = a0
	goto n
f:
	Fn2604(m, K)
	a = m.M
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[91]))
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	r = bi
	s = bj
	t = bk
	goto e
ab:
	bf = *(*int32)(unsafe.Add(a, _consts[151]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+q*12)+8))
	K = bg << 13
	goto f
aa:
	K = d & -8192
	goto f
Z:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn2604(m, N)
	a = m.M
	goto b
y:
	bx = *(*int32)(unsafe.Add(a, _consts[151]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+v*12)+8))
	N = by << 13
	goto g
x:
	N = e & -8192
	goto g
w:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn2604(m, P)
	a = m.M
	goto c
B:
	bJ = *(*int32)(unsafe.Add(a, _consts[151]))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+w*12)+8))
	P = bK << 13
	goto h
A:
	P = f & -8192
	goto h
z:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn2605(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	L = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[150]))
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
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[1])))
	J = s - aT
	if 4294967295 < uint64(J) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	e = base.I32_wrap_i64(J)
	if uint32(e) < uint32(aj) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(ak) <= uint32(e) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[150]))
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
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b))
	if uint32(f) < uint32(av) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(aw) <= uint32(f) {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[150]))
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
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	g = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
	if uint32(g) < uint32(aH) {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(aI) <= uint32(g) {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[150]))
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
	Fn2604(m, u)
	a = m.M
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	l = X
	n = Y
	goto d
o:
	U = *(*int32)(unsafe.Add(a, _consts[151]))
	V = *(*int32)(unsafe.Add(a, uint32(U+k*12)+8))
	u = V << 13
	goto f
n:
	u = c & -8192
	goto f
m:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn2604(m, w)
	a = m.M
	goto e
r:
	ah = *(*int32)(unsafe.Add(a, _consts[151]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+o*12)+8))
	w = ai << 13
	goto g
q:
	w = d & -8192
	goto g
p:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn2604(m, y)
	a = m.M
	goto c
u:
	at = *(*int32)(unsafe.Add(a, _consts[151]))
	au = *(*int32)(unsafe.Add(a, uint32(at+p*12)+8))
	y = au << 13
	goto h
t:
	y = e & -8192
	goto h
s:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn2604(m, A)
	a = m.M
	goto b
x:
	aF = *(*int32)(unsafe.Add(a, _consts[151]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+q*12)+8))
	A = aG << 13
	goto i
w:
	A = f & -8192
	goto i
v:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[151]))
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
	Fn2604(m, C)
	a = m.M
	goto a
A:
	aR = *(*int32)(unsafe.Add(a, _consts[151]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+r*12)+8))
	C = aS << 13
	goto j
z:
	C = g & -8192
	goto j
y:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn2658(m *base.Module, l0 int32) {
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
	aI = *(*int32)(unsafe.Add(a, _consts[142]))
	if aI != 0 {
		goto s
	}
	Fn2553(m, E, d)
	a = m.M
k:
	F = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, _consts[142]))
	if aN != 0 {
		goto t
	}
	Fn2553(m, F, f)
	a = m.M
l:
	G = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, _consts[142]))
	if aS != 0 {
		goto u
	}
	Fn2553(m, G, h)
	a = m.M
m:
	H = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, _consts[142]))
	if aX != 0 {
		goto v
	}
	Fn2553(m, H, j)
	a = m.M
n:
	I = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a2 = *(*int32)(unsafe.Add(a, _consts[142]))
	if a2 != 0 {
		goto w
	}
	Fn2553(m, I, l)
	a = m.M
o:
	J = *(*float64)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, _consts[142]))
	if a7 != 0 {
		goto x
	}
	Fn2553(m, J, o)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bc != 1 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bd = *(*int32)(unsafe.Add(a, _consts[142]))
	if bd != 0 {
		goto y
	}
	Fn2553(m, K, q)
	a = m.M
a:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(aB) < 2 {
		goto b
	}
	L = base.F64_convert_i32_u(aB)
	aj = 72
	bi = *(*int32)(unsafe.Add(a, _consts[142]))
	if bi != 0 {
		goto z
	}
	Fn2553(m, L, aj)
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
	bp = *(*int32)(unsafe.Add(a, _consts[142]))
	if bp != 0 {
		goto E
	}
	Fn2553(m, N, c)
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
	Fn2605(m, ao, ao+bw)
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
	au = *(*int32)(unsafe.Add(a, _consts[2]))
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
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	if P != 16 {
		goto J
	}
	e = O << 4
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = d
	bx = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = E
	*(*int32)(unsafe.Add(a, _consts[85])) = (O + 1) & 15
	Fn2553(m, bx, aL)
	a = m.M
	goto k
c:
	goto k
J:
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = P + 1
	Q = (O + P) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143]))) = aM
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[87]))) = d
	*(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[86]))) = E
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
	av = *(*int32)(unsafe.Add(a, _consts[2]))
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
	R = *(*int32)(unsafe.Add(a, _consts[85]))
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	if S != 16 {
		goto N
	}
	g = R << 4
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = f
	by = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = F
	*(*int32)(unsafe.Add(a, _consts[85])) = (R + 1) & 15
	Fn2553(m, by, aQ)
	a = m.M
	goto l
d:
	goto l
N:
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[143]))) = aR
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87]))) = f
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[86]))) = F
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
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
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
	U = *(*int32)(unsafe.Add(a, _consts[85]))
	V = *(*int32)(unsafe.Add(a, _consts[84]))
	if V != 16 {
		goto R
	}
	i = U << 4
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = h
	bz = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = G
	*(*int32)(unsafe.Add(a, _consts[85])) = (U + 1) & 15
	Fn2553(m, bz, aV)
	a = m.M
	goto m
e:
	goto m
R:
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[143]))) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87]))) = h
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[86]))) = G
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
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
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
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	Y = *(*int32)(unsafe.Add(a, _consts[84]))
	if Y != 16 {
		goto V
	}
	k = X << 4
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = j
	bA = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = H
	*(*int32)(unsafe.Add(a, _consts[85])) = (X + 1) & 15
	Fn2553(m, bA, a0)
	a = m.M
	goto n
f:
	goto n
V:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = Y + 1
	Z = (X + Y) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[143]))) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[87]))) = j
	*(*float64)(unsafe.Add(a, uint32(Z)+uint32(_consts[86]))) = H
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
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
	if ab != 16 {
		goto Z
	}
	n = aa << 4
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87]))) = l
	bB = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[86]))) = I
	*(*int32)(unsafe.Add(a, _consts[85])) = (aa + 1) & 15
	Fn2553(m, bB, a5)
	a = m.M
	goto o
g:
	goto o
Z:
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = ab + 1
	ac = (aa + ab) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[143]))) = a6
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[87]))) = l
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[86]))) = I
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
	az = *(*int32)(unsafe.Add(a, _consts[2]))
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
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	ae = *(*int32)(unsafe.Add(a, _consts[84]))
	if ae != 16 {
		goto ad
	}
	p = ad << 4
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87]))) = o
	bC = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[86]))) = J
	*(*int32)(unsafe.Add(a, _consts[85])) = (ad + 1) & 15
	Fn2553(m, bC, ba)
	a = m.M
	goto p
h:
	goto p
ad:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[143]))) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87]))) = o
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[86]))) = J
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
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	ah = *(*int32)(unsafe.Add(a, _consts[84]))
	if ah != 16 {
		goto ah
	}
	r = ag << 4
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))) = q
	bD = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[86]))) = K
	*(*int32)(unsafe.Add(a, _consts[85])) = (ag + 1) & 15
	Fn2553(m, bD, bg)
	a = m.M
	goto a
i:
	goto a
ah:
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[143]))) = bh
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87]))) = q
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[86]))) = K
	goto i
z:
	ak = base.I32_trunc_sat_f64_s(L)
	if ak != 0 {
		goto ai
	}
aj:
	goto b
ai:
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak < 1 {
		goto ak
	}
	if !(uint32(ak) < uint32(bj)) {
	}
ak:
	bk = 0
	al = *(*int32)(unsafe.Add(a, _consts[85]))
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	if am == 16 {
		s = al << 4
		bl = 0
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143]))) = bl
		bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87]))) = aj
		bE = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
		*(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))) = L
		*(*int32)(unsafe.Add(a, _consts[85])) = (al + 1) & 15
		Fn2553(m, bE, bm)
		a = m.M
		goto b
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = am + 1
	an = (al + am) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[143]))) = bn
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[87]))) = aj
	*(*float64)(unsafe.Add(a, uint32(an)+uint32(_consts[86]))) = L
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
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[85]))
	as = *(*int32)(unsafe.Add(a, _consts[84]))
	if as != 16 {
		goto ao
	}
	t = ar << 4
	br = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87]))) = c
	bF = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))) = N
	*(*int32)(unsafe.Add(a, _consts[85])) = (ar + 1) & 15
	Fn2553(m, bF, bs)
	a = m.M
	goto r
j:
	goto r
ao:
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = as + 1
	at = (ar + as) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[143]))) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[87]))) = c
	*(*float64)(unsafe.Add(a, uint32(at)+uint32(_consts[86]))) = N
	goto j
}
