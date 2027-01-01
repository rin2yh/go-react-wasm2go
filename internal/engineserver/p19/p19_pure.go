package p19

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p18"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cf, b, cg, ch, j, d, K, L, ci, cj, ck, p, N, cl, cm, cn int32
	var q, co, cp, O, cq, cr, cs, r, P, ct, cu, cv, s, cw, cx, aF int32
	var aG, aH, Q, cy, R, S, cz, cA, cB, cC, cD, cE, k, cF, cG, cH int32
	var T, cI, cJ, cK, t, cL, cM, cN, cO, U, cP, cQ, cR, u, cS, cT int32
	var cU, cV, V, cW, cX, cY, v, cZ, aI, c0, aJ, aK, W, w, c1, c2 int32
	var c3, c4, x, c5, c6, y, aL, aM, aN, c7, c8, aO, aP, X, z, c9 int32
	var da, db, dc, l, dd, aQ, A, aR, de, aS, aT, Y, B, df, dg, dh int32
	var di, n, dj, aU, C, aV, dk, Z, dl, dm, dn, D, do, dp, dq, aW int32
	var aX, aa, E, dr, ds, dt, du, f, aY, dv, F, dw, dx, dy, dz, dA int32
	var dB, aZ, dC, a0, a1, ab, G, dD, dE, dF, dG, H, dH, dI, I, a2 int32
	var a3, a4, g, dJ, dK, a5, dL, dM, e, dN, o, ac, a6, ad, dO, dP int32
	var dQ, ae, af, ag, dR, dS, a7, a8, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1 int32
	var c, d2, d3, ah, d4, h, d5, d6, d7, ai, d8, d9, ea, eb, ec, ed int64
	var a9, ba, bb, ee, ef, aj, bc, eg, eh, ak, ei, ej, bd, ek, el, em int64
	var en, eo, be, bf, bg, ep, eq, al, am, bh, bi, er, es, et, eu, an int64
	var ev, ew, ex, ao, ey, ez, bj, eA, eB, bk, bl, eC, eD, eE, eF, eG int64
	var eH, ap, eI, eJ, eK, aq, eL, eM, eN, eO, eP, eQ, eR, eS, bm, bn int64
	var eT, eU, eV, eW, ar, eX, eY, eZ, as, e0, e1, bo, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, bp, fc, fd, fe, ff, fg, fh, fi, bq, br int64
	var fj, fk, bs, fl, fm, at, fn, fo, bt, fp, fq, fr, fs, ft, fu, fv int64
	var bu, bv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bw, bx int64
	var by, bz, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, bA, bB, fS, bC int64
	var fT, fU, fV, fW, fX, J, fY, fZ, f0, f1, bD, bE, f2, f3, f4, f5 int64
	var bF, bG, f6, f7, f8, f9, bH, ga, bI, bJ, gb, gc, gd, ge, gf, gg int64
	var gh, gi, bK int64
	var i, au, av, bL, bM, aw, gj, ax, bN, bO, bP, bQ, ay, bR, bS, bT float64
	var bU, az, bV, bW, bX, bY, aA, gk, bZ, b0, b1, b2, aB, b3, b4, b5 float64
	var b6, aC, b7, b8, b9, ca, aD, gl, cb, cc, cd, ce, aE, gm, gn, gp float64
	var gq, gr float64
	cf = m.G0
	b = cf - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cg-(b+1328)) < 131073 {
		goto p
	}
	Fn475(m, b+1328)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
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
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	au = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto E
	}
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto q
	}
	ax = av
	h = 7
r:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d5
	if 1 < uint64(h+-1) {
		goto F
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = i
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1840)))
	gr = *(*float64)(unsafe.Add(a, uint32(d)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ga
	Fn2112(m, b+1264, b+64, 76224, 1132344)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gg
	Fn1308(m, b+3376, b+48, b+32, b+16, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 0 {
		goto G
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gi
b:
	m.G0 = b + 3392
	return
a:
	return
u:
	ax = float64(0)
	h = 7
	goto r
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = i
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	gj = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	ax = gj
	h = d4
	goto r
E:
	if K&255 == 0 {
		goto u
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d3
	L = b + 1088
	ah = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if ah != 1 {
		goto H
	}
	bL = *(*float64)(unsafe.Add(a, uint32(L)))
	bM = float64(0)
	p = base.F64_gt(bL, bM) | base.F64_lt(bL, bM)
e:
	if p == 0 {
		goto u
	}
	goto q
H:
	aw = *(*float64)(unsafe.Add(a, uint32(L)))
	if ah&-129 == 67 {
		ci = 0
		cj = *(*int32)(unsafe.Add(a, _consts[0]))
		ck = *(*int32)(unsafe.Add(a, uint32(cj+base.I32_trunc_sat_f64_u(aw))))
		p = base.B2i32(ck != ci)
		goto e
	}
	if ah == 4 {
		p = base.F64_ne(aw, float64(0))
		goto e
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(aw) != 0)
	goto e
s:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d9
	Fn2112(m, b+1296, b+1056, 85840, 1131192)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ed
	Fn2112(m, b+3376, b+1040, 85864, 1131264)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a9
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bb+-1) {
		goto I
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l4)))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto v
	}
	goto c
F:
	if h == 0 {
		goto t
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d7
	N = b + 1072
	ai = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if ai != 1 {
		goto J
	}
	bP = *(*float64)(unsafe.Add(a, uint32(N)))
	bQ = float64(0)
	q = base.F64_gt(bP, bQ) | base.F64_lt(bP, bQ)
f:
	if q == 0 {
		goto t
	}
	goto s
J:
	ay = *(*float64)(unsafe.Add(a, uint32(N)))
	if ai&-129 == 67 {
		cl = 0
		cm = *(*int32)(unsafe.Add(a, _consts[0]))
		cn = *(*int32)(unsafe.Add(a, uint32(cm+base.I32_trunc_sat_f64_u(ay))))
		q = base.B2i32(cn != cl)
		goto f
	}
	if ai == 4 {
		q = base.F64_ne(ay, float64(0))
		goto f
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(ay) != 0)
	goto f
v:
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bc+-1) {
		goto K
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto w
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4680024514384363520
L:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	aF = b + 960
	aG = 76952
	aH = 6
	bg = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if bg&-129 == 67 {
		goto M
	}
	k = 0
d:
	if k == 0 {
		goto N
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eq
	Fn2112(m, b+3376, b+944, 91304, 1131480)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = al
	Fn2112(m, b+1200, b+928, 72264, 1256328)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bh
	er = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eu
	Fn1301(m, b+3376, b+912, b+896, b+880)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ev
	if 1 < uint64(an+-1) {
		goto O
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto x
	}
y:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[3]))))
	Y = aS * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	df = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	if uint32(df) <= uint32(B) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = B + aT
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	dh = 72
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(B)>>4)))) = uint8(dh)
	n = B
Q:
	dj = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aU + n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	aV = n + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(j+n))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(n)
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fi
	Fn2112(m, b+3376, b+848, 91304, 1131552)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bq
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fk
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bs+-1) {
		goto R
	}
	cb = *(*float64)(unsafe.Add(a, uint32(l5)))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto z
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = i
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(d)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ft
	gm = *(*float64)(unsafe.Add(a, uint32(d)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = gm
S:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fC
	Fn1304(m, b+3376, b+720, b+704, b+688)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fH
	Fn2112(m, b+3376, b+672, 91080, 1131912)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	Fn2112(m, b+3376, b+656, 91336, 1131984)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fI
	Fn1306(m, b+3376, b+640, b+624, b+608)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = i
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fM
	gn = *(*float64)(unsafe.Add(a, uint32(d)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = gn
	fN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fO
	aZ = b + 3376
	dC = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[3]))))
	ab = a0 * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if uint32(dD) <= uint32(G) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = G + a1
	dE = *(*int32)(unsafe.Add(a, _consts[6]))
	dF = 7
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(G)>>4)))) = uint8(dF)
	H = G
V:
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_convert_i32_u(H)
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	I = dI + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(dC)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(dH)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	a2 = H + 16
	a3 = 2147483647
	if uint32(a2) < uint32(a3) {
		goto W
	}
	a4 = a3
X:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a4
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fQ
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	g = j + base.I32_trunc_sat_f64_u(gp)
	dJ = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(dJ)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681016823628431360
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = gq
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(fR)
	dK = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dK)
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if a5 != 0 {
		goto Y
	}
	dL = 0
	dM = m.G0
	e = dM - 32
	m.G0 = e
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[9])))
	ac = Fn2073(m, o, o)
	a = m.M
	a6 = o << 3
	if a6 == dL {
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	dO = *(*int32)(unsafe.Add(a, uint32(ad+ac)+4))
	base.MemoryCopy(m, ad+dO, ad+91432, a6)
Z:
	if o < 1 {
		goto aa
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = 91432
	af = dP
	ag = dQ
ab:
	bA = *(*int64)(unsafe.Add(a, uint32(ag+ae)))
	if bA&-8796093022208 != -1618481116086272 {
		a7 = ag
		goto ac
	}
	dR = Fn2082(m, base.I32_wrap_i64(bA))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(dR)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bB
	fS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = fS
	Fn2079(m, ac, af, e)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = dS
ac:
	a8 = af + 1
	if o != a8 {
		ae = ae + 8
		af = a8
		ag = a7
		goto ab
	}
aa:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ac)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fV
	Fn1004(m, b+3376, b+256, 1055808, b+240)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
ad:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f1
	Fn1308(m, b+3376, b+224, b+208, b+192, b+176)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bE
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	Fn245(m, b+3376, l1, b+160, b+144)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f5
	Fn2112(m, b+3376, b+128, 88472, 1132272)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f7
	Fn1321(m, b+3376, b+112, b+96)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
	Fn300(m, b+3376, l1, b+80)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto c
I:
	if bb == 0 {
		goto c
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ef
	O = b + 1024
	aj = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if aj != 1 {
		goto ae
	}
	bT = *(*float64)(unsafe.Add(a, uint32(O)))
	bU = float64(0)
	r = base.F64_gt(bT, bU) | base.F64_lt(bT, bU)
i:
	if r == 0 {
		goto c
	}
	goto v
ae:
	az = *(*float64)(unsafe.Add(a, uint32(O)))
	if aj&-129 == 67 {
		cq = 0
		cr = *(*int32)(unsafe.Add(a, _consts[0]))
		cs = *(*int32)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(az))))
		r = base.B2i32(cs != cq)
		goto i
	}
	if aj == 4 {
		r = base.F64_ne(az, float64(0))
		goto i
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(az) != 0)
	goto i
w:
	ei = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ej
	Fn2112(m, b+3376, b+992, 76824, 1131336)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bd
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ek
	if bd&4294967167 != 67 {
		goto g
	}
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = em
	Fn2112(m, b+1280, b+976, 76824, 1131408)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eo
	goto L
K:
	if bc == 0 {
		goto g
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eh
	P = b + 1008
	ak = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if ak != 1 {
		goto af
	}
	bX = *(*float64)(unsafe.Add(a, uint32(P)))
	bY = float64(0)
	s = base.F64_gt(bX, bY) | base.F64_lt(bX, bY)
j:
	if s == 0 {
		goto g
	}
	goto w
af:
	aA = *(*float64)(unsafe.Add(a, uint32(P)))
	if ak&-129 == 67 {
		ct = 0
		cu = *(*int32)(unsafe.Add(a, _consts[0]))
		cv = *(*int32)(unsafe.Add(a, uint32(cu+base.I32_trunc_sat_f64_u(aA))))
		s = base.B2i32(cv != ct)
		goto j
	}
	if ak == 4 {
		s = base.F64_ne(aA, float64(0))
		goto j
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto j
N:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eB
	Fn2112(m, b+3376, b+592, 91360, 1132056)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	Fn2112(m, b+1136, b+576, 72264, 1256400)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eH
	Fn1301(m, b+3376, b+560, b+544, b+528)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ap
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eI
	if 1 < uint64(ap+-1) {
		goto ag
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto A
	}
B:
	aI = b + 1264
	c0 = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[3]))))
	W = aJ * 12
	w = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(c1) <= uint32(w) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = w + aK
	c2 = *(*int32)(unsafe.Add(a, _consts[6]))
	c3 = 7
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(w)>>4)))) = uint8(c3)
	x = w
ai:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(x)
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = c6 + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(c0)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(c5)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aL = x + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto aj
	}
	aN = aM
ak:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aN
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e5
	Fn2112(m, b+1200, b+368, 91360, 1132200)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fb
	Fn1304(m, b+3376, b+352, b+336, b+320)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
k:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[3]))))
	X = aO * 12
	z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	c9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if uint32(c9) <= uint32(z) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = z + aP
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	db = 72
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(z)>>4)))) = uint8(db)
	l = z
am:
	dd = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aQ + l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	aR = l + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(j+l))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(l)
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+944)))
	gl = *(*float64)(unsafe.Add(a, uint32(d)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	Fn1304(m, b+3376, b+304, b+288, b+272)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto T
M:
	gk = *(*float64)(unsafe.Add(a, uint32(aF)))
	Q = base.I32_trunc_sat_f64_u(gk)
	if aG == Q {
		k = 1
		goto d
	}
	cy = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = R + Q
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if cz != aH {
		goto an
	}
	if bg == 195 {
		goto ao
	}
	cA = Fn2093(m, aG, Q, aH)
	a = m.M
	k = cA
	goto d
an:
	k = cy
	goto d
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(S+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	cD = *(*int32)(unsafe.Add(a, uint32(S+6)))
	cE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	k = base.B2i32(cB == cC) & base.B2i32(cD == cE)
	goto d
x:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cL == 0 {
		goto ap
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ez
	goto b
O:
	if an == 0 {
		goto y
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ex
	T = b + 864
	ao = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if ao != 1 {
		goto aq
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(T)))
	b2 = float64(0)
	t = base.F64_gt(b1, b2) | base.F64_lt(b1, b2)
l:
	if t == 0 {
		goto y
	}
	goto x
aq:
	aB = *(*float64)(unsafe.Add(a, uint32(T)))
	if ao&-129 == 67 {
		cI = 0
		cJ = *(*int32)(unsafe.Add(a, _consts[0]))
		cK = *(*int32)(unsafe.Add(a, uint32(cJ+base.I32_trunc_sat_f64_u(aB))))
		t = base.B2i32(cK != cI)
		goto l
	}
	if ao == 4 {
		t = base.F64_ne(aB, float64(0))
		goto l
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0)
	goto l
ap:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto b
A:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eM
	Fn2112(m, b+1264, b+496, 91360, 1132128)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eQ
	Fn1302(m, b+1152, b+480, b+464)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eS
	Fn2112(m, b+3376, b+448, 72264, 1256472)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bm
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	Fn1301(m, b+3376, b+432, b+416, b+400)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ar
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eX
	if 1 < uint64(ar+-1) {
		goto ar
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto C
	}
	goto k
ag:
	if ap == 0 {
		goto B
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eK
	U = b + 512
	aq = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aq != 1 {
		goto as
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(U)))
	b6 = float64(0)
	u = base.F64_gt(b5, b6) | base.F64_lt(b5, b6)
m:
	if u == 0 {
		goto B
	}
	goto A
as:
	aC = *(*float64)(unsafe.Add(a, uint32(U)))
	if aq&-129 == 67 {
		cP = 0
		cQ = *(*int32)(unsafe.Add(a, _consts[0]))
		cR = *(*int32)(unsafe.Add(a, uint32(cQ+base.I32_trunc_sat_f64_u(aC))))
		u = base.B2i32(cR != cP)
		goto m
	}
	if aq == 4 {
		u = base.F64_ne(aC, float64(0))
		goto m
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto m
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 0 {
		goto at
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e1
	goto b
ar:
	if ar == 0 {
		goto k
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eZ
	V = b + 384
	as = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if as != 1 {
		goto au
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(V)))
	ca = float64(0)
	v = base.F64_gt(b9, ca) | base.F64_lt(b9, ca)
n:
	if v == 0 {
		goto k
	}
	goto C
au:
	aD = *(*float64)(unsafe.Add(a, uint32(V)))
	if as&-129 == 67 {
		cW = 0
		cX = *(*int32)(unsafe.Add(a, _consts[0]))
		cY = *(*int32)(unsafe.Add(a, uint32(cX+base.I32_trunc_sat_f64_u(aD))))
		v = base.B2i32(cY != cW)
		goto n
	}
	if as == 4 {
		v = base.F64_ne(aD, float64(0))
		goto n
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto n
at:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto b
ah:
	c4 = Fn2005(m, aK, 7)
	a = m.M
	x = c4
	goto ai
aj:
	aN = aL
	goto ak
al:
	dc = Fn2005(m, aP, 72)
	a = m.M
	l = dc
	goto am
P:
	di = Fn2005(m, aT, 72)
	a = m.M
	n = di
	goto Q
D:
	dq = 2
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[3]))))
	aa = aW * 12
	E = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if uint32(dr) <= uint32(E) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = E + aX
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	dt = 72
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(E)>>4)))) = uint8(dt)
	f = E
aw:
	aY = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	F = dv + f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	fu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fv
	Fn2112(m, b+3376, b+784, 76752, 1131768)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	Fn2079(m, f, 0, b+768)
	a = m.M
	fw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fx
	Fn2112(m, b+1168, b+752, 76840, 1131840)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fz
	Fn2079(m, f, 1, b+736)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(f)
	goto S
z:
	fn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fo
	Fn2112(m, b+3376, b+816, 76752, 1131624)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bt
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fp
	if bt&4294967167 == 67 {
		goto D
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fr
	Fn2112(m, b+1184, b+800, 76840, 1131696)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if fs&4294967167 == 67 {
		goto D
	}
	goto h
R:
	if bs == 0 {
		goto h
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fm
	Z = b + 832
	at = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if at != 1 {
		goto ax
	}
	cd = *(*float64)(unsafe.Add(a, uint32(Z)))
	ce = float64(0)
	D = base.F64_gt(cd, ce) | base.F64_lt(cd, ce)
o:
	if D == 0 {
		goto h
	}
	goto z
ax:
	aE = *(*float64)(unsafe.Add(a, uint32(Z)))
	if at&-129 == 67 {
		dl = 0
		dm = *(*int32)(unsafe.Add(a, _consts[0]))
		dn = *(*int32)(unsafe.Add(a, uint32(dm+base.I32_trunc_sat_f64_u(aE))))
		D = base.B2i32(dn != dl)
		goto o
	}
	if at == 4 {
		D = base.F64_ne(aE, float64(0))
		goto o
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto o
av:
	du = Fn2005(m, aX, 72)
	a = m.M
	f = du
	goto aw
U:
	dG = Fn2005(m, a1, 7)
	a = m.M
	H = dG
	goto V
W:
	a4 = a2
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a5)
	goto ad
G:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto b
}
func Fn63(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bS, b, bT, bU, bV, bW, bX, bY, bZ, b0, aj, b1, b2, b3, b4, b5 int32
	var b6, b7, ak, b8, b9, F, ca, cb, cc, j, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, al int32
	var cy, am, an, G, k, cz, cA, cB, cC, l, cD, cE, n, ao, ap, aq int32
	var H, o, cF, ar, cG, cH, e, cI, h, I, as, J, cJ, cK, cL, K int32
	var L, N, cM, cN, at, au, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, av, c7, aw, ax, O, p, c8 int32
	var c9, da, db, q, dc, dd, r, ay, az, aA, de, df, aB, dg, aC, aD int32
	var P, s, dh, di, dj, dk, t, dl, dm, u, aE, aF, aG, dn, aH, do int32
	var aI, dp, aJ, aK, Q, v, dq, dr, ds, dt, w, du, dv, x, aL, aM int32
	var aN, dw, dx, dy, R, aO, dz, dA, dB, dC, aP, dD, aQ, aR, S, y int32
	var dE, dF, dG, dH, z, dI, dJ, A, aS, aT, aU, c, dK, aV, dL, dM int32
	var f, dN, i, T, aW, U, dO, dP, dQ, V, W, X, dR, dS, aX, aY int32
	var dT, aZ, Y, dU, dV, dW, B, dX, dY, g, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8 int32
	var d, d9, ea, a0, eb, ec, ed, a1, ee, ef, eg, eh, ei, ej, a2, a3 int64
	var ek, el, em, en, eo, ep, eq, a4, er, es, a5, a6, et, eu, ev, ew int64
	var ex, Z, ey, ez, eA, aa, eB, eC, a7, eD, eE, eF, a8, eG, eH, eI int64
	var a9, eJ, C, eK, eL, eM, eN, D, eO, eP, eQ, eR, E, eS, eT, eU int64
	var eV, eW, eX, ba, bb, eY, eZ, bc, bd, be, bf, e0, e1, e2, e3, bg int64
	var bh, e4, e5, e6, e7, bi, bj, e8, e9, fa, fb, fc, fd, bk, bl, bm int64
	var fe, bn, bo, ff, bp, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var bq, br, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, bs, bt, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, bu, bv, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, bw, bx, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, by, ab, gw, gx, ac, gy int64
	var gz, bz, bA, gA, gB, bB, gC, gD, gE, gF, gG, gH, gI, bC, bD, gJ int64
	var bE, gK, gL, gM, ad, gN, gO, gP, ae, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, bF, gY, bG, gZ, g0, af, bH, g1, g2, bI, bJ, bK, bL, ag float64
	var g3, g4, g5, g6, ah, bM, bN, g7, g8, g9, ha, bO, bP, bQ, bR, ai float64
	bS = m.G0
	b = bS - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bT-(b+1392)) < 131073 {
		goto g
	}
	Fn475(m, b+1392)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ea
	Fn2112(m, b+1360, b+1056, 88856, 1235376)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a0
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eb
	if base.I32_wrap_i64(a0) != 7 {
		goto k
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(gW) == 0 {
		goto l
	}
k:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ed
	Fn2112(m, b+1232, b+1040, 89656, 1235448)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a1
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ee
	if base.I32_wrap_i64(a1) != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+base.I32_trunc_sat_f64_u(gX))))
	bF = base.F64_convert_i32_u(bZ)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bF
	aj = bX
	bG = bF
n:
	if aj != 0 {
		goto b
	}
	if base.F64_ne(bG, float64(0)) != 0 {
		goto b
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ej
	Fn2112(m, b+1328, b+1008, 89848, 1235520)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if b2 != 7 {
		goto b
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(gZ) != 0 {
		goto b
	}
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b3 == 0 {
		goto o
	}
	a2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a3
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
	Fn728(m, b+1232, b+16, 88856, b, 1235592, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = en
	g = b + 1360
c:
	gU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
	m.G0 = b + 3440
	return
a:
	return
p:
	Fn2003(m, 42, 72808)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2003(m, 42, 72808)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2003(m, 42, 72808)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2003(m, 42, 72808)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2003(m, 42, 72808)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2003(m, 42, 72808)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2003(m, 42, 72808)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2003(m, 42, 72808)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2003(m, 42, 72808)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2003(m, 42, 72808)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ah
	gy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gz
	Fn2112(m, b+1232, b+160, 100736, 1238112)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bz
	gA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	Fn2112(m, b+1232, b+144, 89776, 1238184)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bB
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bN
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gD
	Fn2112(m, b+1232, b+128, 85840, 1238256)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gF
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	Fn2112(m, b+1232, b+112, 89656, 1238328)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	aP = b + 1248
	dD = 6
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[3]))))
	S = aQ * 12
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	dE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	if uint32(dE) <= uint32(y) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = y + aR
	dF = *(*int32)(unsafe.Add(a, _consts[6]))
	dG = 7
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(y)>>4)))) = uint8(dG)
	z = y
A:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(z)
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	A = dJ + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(dD)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(dI)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	aS = z + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto B
	}
	aU = aT
C:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aU
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	c = R + base.I32_trunc_sat_f64_u(g9)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ah
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ha
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(gH)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(gI)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(gG)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bN
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = g7
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = g8
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bM
	dK = 6
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dK)
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	if aV != 0 {
		goto D
	}
	dL = 0
	dM = m.G0
	f = dM - 32
	m.G0 = f
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[15])))
	T = Fn2073(m, i, i)
	a = m.M
	aW = i << 3
	if aW == dL {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	dO = *(*int32)(unsafe.Add(a, uint32(U+T)+4))
	base.MemoryCopy(m, U+dO, U+106416, aW)
E:
	if i < 1 {
		goto F
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	V = 106416
	W = dP
	X = dQ
G:
	bC = *(*int64)(unsafe.Add(a, uint32(X+V)))
	if bC&-8796093022208 != -1618481116086272 {
		aX = X
		goto H
	}
	dR = Fn2082(m, base.I32_wrap_i64(bC))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(dR)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bD
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bD
	gJ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = gJ
	Fn2079(m, T, W, f)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = dS
H:
	aY = W + 1
	if i != aY {
		V = V + 8
		W = aY
		X = aX
		goto G
	}
F:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(T)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gM
	Fn1004(m, b+1232, b+96, 1062936, b+80)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
I:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ad
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gN
	if 1 < uint64(ad+-1) {
		goto J
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto i
	}
	g = b + 1248
	goto c
d:
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eX
	Fn2112(m, b+1232, b+768, 85840, 1236384)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ba
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eZ
	Fn2112(m, b+1232, b+752, 85864, 1236456)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bc
	cs = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if cs == 0 {
		goto y
	}
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bf
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	Fn728(m, b+1232, b+736, 100432, b+720, 1236528, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e3
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bg
	bh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bh
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e5
	Fn728(m, b+1232, b+704, 90688, b+688, 1236600, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e7
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bi
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bj
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e9
	Fn728(m, b+1232, b+672, 90712, b+656, 1236672, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fd
	Fn2112(m, b+1232, b+640, 86200, 1236744)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bk
	Fn2112(m, b+1232, b+624, 76832, 1236816)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bm
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fe
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	al = b + 1296
	cy = 2
	am = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[3]))))
	G = am * 12
	k = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	cz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(cz) <= uint32(k) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = k + an
	cA = *(*int32)(unsafe.Add(a, _consts[6]))
	cB = 7
	*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(k)>>4)))) = uint8(cB)
	l = k
L:
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(l)
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	n = cE + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(cy)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cD)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	ao = l + 16
	ap = 2147483647
	if uint32(ao) < uint32(ap) {
		goto M
	}
	aq = ap
N:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aq
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	o = H + base.I32_trunc_sat_f64_u(g6)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bm)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = g5
	cF = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cF)
	ar = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	if ar != 0 {
		goto O
	}
	cG = 0
	cH = m.G0
	e = cH - 32
	m.G0 = e
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[17])))
	I = Fn2073(m, h, h)
	a = m.M
	as = h << 3
	if as == cG {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(J+I)+4))
	base.MemoryCopy(m, J+cJ, J+106360, as)
P:
	if h < 1 {
		goto Q
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	K = 106360
	L = cK
	N = cL
R:
	bn = *(*int64)(unsafe.Add(a, uint32(N+K)))
	if bn&-8796093022208 != -1618481116086272 {
		at = N
		goto S
	}
	cM = Fn2082(m, base.I32_wrap_i64(bn))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(cM)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bo
	ff = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = ff
	Fn2079(m, I, L, e)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	at = cN
S:
	au = L + 1
	if h != au {
		K = K + 8
		L = au
		N = at
		goto R
	}
Q:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(I)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fi
	Fn1004(m, b+1232, b+608, 1062864, b+592)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
T:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if cP == 0 {
		goto x
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fm
	Fn728(m, b+1232, b+576, 91240, b+560, 1236888, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fq
	Fn2112(m, b+1232, b+544, 86200, 1236960)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	Fn2112(m, b+1232, b+528, 86216, 1237032)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fs
	cT = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if cT == 0 {
		goto w
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fw
	Fn728(m, b+1232, b+512, 85880, b+496, 1237104, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fA
	Fn2112(m, b+1232, b+480, 86200, 1237176)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	Fn2112(m, b+1232, b+464, 90928, 1237248)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fC
	cX = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if cX == 0 {
		goto v
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fG
	Fn728(m, b+1232, b+448, 90856, b+432, 1237320, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fK
	Fn2112(m, b+1232, b+416, 86200, 1237392)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bu
	Fn2112(m, b+1232, b+400, 90984, 1237464)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fM
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if c1 == 0 {
		goto u
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fQ
	Fn728(m, b+1232, b+384, 91008, b+368, 1237536, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fU
	Fn2112(m, b+1232, b+352, 86200, 1237608)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bw
	Fn2112(m, b+1232, b+336, 76880, 1237680)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fW
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if c5 == 0 {
		goto t
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f0
	Fn728(m, b+1232, b+320, 91112, b+304, 1237752, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f2
	av = b + 1232
	c7 = 2
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	O = aw * 12
	p = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if uint32(c8) <= uint32(p) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))) = p + ax
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	da = 7
	*(*uint8)(unsafe.Add(a, uint32(c9+int32(uint32(p)>>4)))) = uint8(da)
	q = p
V:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_u(q)
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	r = dd + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dc)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	ay = q + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto W
	}
	aA = az
X:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aA
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f4
	de = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if de == 0 {
		goto s
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f8
	Fn728(m, b+1232, b+288, 91176, b+272, 1237824, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gc
	aB = b + 1232
	dg = 2
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[3]))))
	P = aC * 12
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(dh) <= uint32(s) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = s + aD
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	dj = 7
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(s)>>4)))) = uint8(dj)
	t = s
Z:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_convert_i32_u(t)
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	u = dm + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(dg)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dl)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	aE = t + 16
	aF = 2147483647
	if uint32(aE) < uint32(aF) {
		goto aa
	}
	aG = aF
ab:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aG
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ge
	dn = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if dn == 0 {
		goto r
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gi
	aH = 1
	Fn728(m, b+1232, b+256, 91360, b+240, 1237896, aH)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gm
	aI = b + 1232
	dp = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[3]))))
	Q = aJ * 12
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	dq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	if uint32(dq) <= uint32(v) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4]))) = v + aK
	dr = *(*int32)(unsafe.Add(a, _consts[6]))
	ds = 7
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(v)>>4)))) = uint8(ds)
	w = v
ad:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(w)
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	x = dv + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(dp)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(du)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	aL = w + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto ae
	}
	aN = aM
af:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aN
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gp
	dw = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if dw == 0 {
		goto q
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gt
	Fn728(m, b+1232, b+224, 91304, b+208, 1237968, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gv
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = by
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gx
	Fn728(m, b+1232, b+192, 88488, b+176, 1238040, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ac = ab
	ah = float64(0)
	bM = float64(-1)
	R = H
	aO = aH
	goto h
ag:
	Fn2003(m, 42, 72808)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2003(m, 42, 72808)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2003(m, 42, 72808)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2003(m, 42, 72808)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ep
	Fn2112(m, b+1232, b+992, 88040, 1235664)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eq
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	af = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(a4) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(g0) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = af
	bH = float64(0)
	if base.F64_gt(af, bH)|base.F64_lt(af, bH) != 0 {
		goto aj
	}
	er = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = es
	Fn2112(m, b+1232, b+976, 88040, 1235736)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a5
	Fn2112(m, b+1232, b+960, 73776, 1235808)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	et = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ak = base.B2i32(et != 1) | base.F64_ne(g1, float64(5))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(ak)
	if ak != 1 {
		goto ak
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ev
	Fn2112(m, b+1232, b+944, 88064, 1235880)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(base.B2i32(b9 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(g2) != 0))
ak:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ex
aj:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Z
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ey
	if 1 < uint64(Z+-1) {
		goto al
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto j
	}
	goto d
m:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eg
	Fn1309(m, b+1344, b+1024)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	gY = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aj = base.B2i32(eh != 1)
	bG = gY
	goto n
j:
	eB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eC
	Fn2112(m, b+1232, b+912, 88576, 1235952)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a7
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eF
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	Fn2112(m, b+1232, b+896, 89848, 1236024)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a8
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eG
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	eH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eI
	Fn2112(m, b+1232, b+880, 85840, 1236096)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a9
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eJ
	if base.I32_wrap_i64(a9) == 0 {
		goto ai
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = C
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	Fn728(m, b+1232, b+864, 100472, b+848, 1236168, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eN
	ch = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if ch == 0 {
		goto ah
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	Fn728(m, b+1232, b+832, 88432, b+816, 1236240, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eR
	cj = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if cj == 0 {
		goto ag
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = E
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	Fn728(m, b+1232, b+800, 100504, b+784, 1236312, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eV
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = a7
	ah = g3
	bM = g4
	R = cl
	aO = base.I32_wrap_i64(a8)
	goto h
al:
	if Z == 0 {
		goto d
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eA
	F = b + 928
	aa = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if aa != 1 {
		goto am
	}
	bK = *(*float64)(unsafe.Add(a, uint32(F)))
	bL = float64(0)
	j = base.F64_gt(bK, bL) | base.F64_lt(bK, bL)
e:
	if j == 0 {
		goto d
	}
	goto j
am:
	ag = *(*float64)(unsafe.Add(a, uint32(F)))
	if aa&-129 == 67 {
		ca = 0
		cb = *(*int32)(unsafe.Add(a, _consts[0]))
		cc = *(*int32)(unsafe.Add(a, uint32(cb+base.I32_trunc_sat_f64_u(ag))))
		j = base.B2i32(cc != ca)
		goto e
	}
	if aa == 4 {
		j = base.F64_ne(ag, float64(0))
		goto e
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto e
K:
	cC = Fn2005(m, an, 7)
	a = m.M
	l = cC
	goto L
M:
	aq = ao
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ar)
	goto T
U:
	db = Fn2005(m, ax, 7)
	a = m.M
	q = db
	goto V
W:
	aA = ay
	goto X
Y:
	dk = Fn2005(m, aD, 7)
	a = m.M
	t = dk
	goto Z
aa:
	aG = aE
	goto ab
ac:
	dt = Fn2005(m, aK, 7)
	a = m.M
	w = dt
	goto ad
ae:
	aN = aL
	goto af
z:
	dH = Fn2005(m, aR, 7)
	a = m.M
	z = dH
	goto A
B:
	aU = aS
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aV)
	goto I
i:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dX == 0 {
		goto p
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gT
	Fn728(m, b+1232, b+48, 90664, b+32, 1238400, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	g = b + 1248
	goto c
J:
	aZ = b + 1248
	if ad == 0 {
		g = aZ
		goto c
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	Y = b + 64
	ae = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if ae != 1 {
		goto an
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(Y)))
	bR = float64(0)
	B = base.F64_gt(bQ, bR) | base.F64_lt(bQ, bR)
f:
	if B == 0 {
		g = aZ
		goto c
	}
	goto i
an:
	ai = *(*float64)(unsafe.Add(a, uint32(Y)))
	if ae&-129 == 67 {
		dU = 0
		dV = *(*int32)(unsafe.Add(a, _consts[0]))
		dW = *(*int32)(unsafe.Add(a, uint32(dV+base.I32_trunc_sat_f64_u(ai))))
		B = base.B2i32(dW != dU)
		goto f
	}
	if ae == 4 {
		B = base.F64_ne(ai, float64(0))
		goto f
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	goto f
}
func Fn69(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, bU, b, aS, D, E, F, G, H, I, J, K, L, N, O, P int32
	var ao, ap, aq, ar, ab, ac, as, aj, aT, bV, aU, bW, bX, bY, B, Q int32
	var aV, Y, S, T, Z, aW, bZ, b0, b1, aX, b2, aY, aZ, b3, b4, a0 int32
	var ak, a1, a2, a3, at, al, b5, b6, b7, b8, ad, b9, a4, am, a5, a6 int32
	var ca, a7, cb, a8, a9, cc, cd, au, ce, av, cf, cg, ba, y, bb, ch int32
	var ci, bc, aw, bd, be, bf, h, i, j, k, l, n, o, p, f, q int32
	var r, s, t, g, e, bg, ax, u, bh, ay, ae, w, az, z, aA, d int32
	var af, bi, aB, A, bj, cj, ck, cl, bk, cm, cn, aC, co, aD, cp, cq int32
	var cr, bl, aE, cs, ct, cu, an, U, cv, bm, bn, cw, cx, cy, bo, aF int32
	var aG, ag, bp, cz, cA, bq, cB, br, cC, bs, bt, bu, bv, bw, cD, cE int32
	var cF, cG, cH, cI, cJ, aH, bx, cK, cL, x, by, aI, cM, cN, cO, cP int32
	var cQ, aJ, cR, cS, cT, C, cU, bz, bA, aK, bB, bC, cV, aL, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df int32
	var R, dg, bD, dh, v, di, bE, dj, bF, aM, dk, bG, bH, bI, bJ, aN float64
	var ah, dl, dm, dn, bK, do float64
	var aa, dp, dq, dr, ds, aO, bL, dt, du, dv, dw, dx, dy, bM, dz, dA int64
	var dB, V, dC, aP, dD, dE, dF, bN, dG, dH, aQ, W, bO, bP, dI, dJ int64
	var aR, ai, dK, dL, bQ, dM, dN, dO, dP, dQ, dR, dS, bR, X, bS, dT int64
	var dU, dV, dW, dX, dY, bT, dZ, d0, d1, d2, d3 int64
	_, _, _, _, _, _, _, _ = cf, cv, cy, cz, cF, cH, cK, cP
	c = 0
	bU = m.G0
	b = bU - 2528
	m.G0 = b
	aS = -1
	D = c
	E = c
	F = c
	G = c
	H = c
	I = c
	R = float64(0)
	J = c
	K = c
	L = c
	N = c
	O = c
	P = c
	ao = c
	ap = c
	aq = c
	ar = c
	ab = c
	ac = c
	as = c
	aj = c
	aT = c
s:
	if aS == 1 {
		goto t
	}
	if 33030144 <= uint32(b+384) {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bV-(b+384)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = ar
	aU = 1
	bW = ab & aU
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(bW)
	bX = ac & aU
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = as
	Fn475(m, b+384)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		C = aj
		goto a
	}
i:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = B + l1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+208)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+240)) = uint8(aV)
	dg = *(*float64)(unsafe.Add(a, uint32(Q)+200))
	*(*float64)(unsafe.Add(a, uint32(Q)+232)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	Y = l0 + 8
	S = Q + 240
	T = Q + 232
	Z = b + 360
	if uint32(aV) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = B
	aW = 1
	bZ = ab & aW
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(bZ)
	b0 = ac & aW
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = Z
	b1 = 0
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	if aX == b1 {
		goto e
	}
	if uint32(l1) < uint32(aX) {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[19]))
	aY = int32(uint32(l1) >> 5)
	aZ = b2 + aY&134217472 + aY&224
	dp = *(*int64)(unsafe.Add(a, uint32(aZ)))
	dq = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if dp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dq^-1) == 0 {
		goto e
	}
u:
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(l1)>>9)))) = uint8(b4)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = B
	a0 = 1
	ak = ab & a0
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(ak)
	a1 = ac & a0
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = Z
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[3]))))
	at = a2 * 12
	al = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	b5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[5])))
	if uint32(b5) <= uint32(al) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4]))) = al + a3
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	b7 = 72
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(al)>>4)))) = uint8(b7)
	ad = al
w:
	b9 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	am = a4 + ad
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 4
	a5 = ad + 16
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	base.MemoryFill(m, a4+a5, int32(0), int32(32))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(B+ad))) = a6
	*(*float64)(unsafe.Add(a, uint32(Q)+200)) = base.F64_convert_i32_u(ad)
	ca = 72
	*(*uint8)(unsafe.Add(a, uint32(Q)+208)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = S
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = Z
	a7 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a7 == a6 {
		goto j
	}
	if uint32(l1) < uint32(a7) {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, _consts[19]))
	a8 = int32(uint32(l1) >> 5)
	a9 = cb + a8&134217472 + a8&224
	dr = *(*int64)(unsafe.Add(a, uint32(a9)))
	ds = *(*int64)(unsafe.Add(a, uint32(a9)+16))
	if dr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ds^-1) == 0 {
		goto j
	}
x:
	cc = *(*int32)(unsafe.Add(a, _consts[20]))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(l1)>>9)))) = uint8(cd)
j:
	bD = *(*float64)(unsafe.Add(a, uint32(T)))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(S))))
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bD
	au = base.B2i32(aO == 72)
	if aO == 72 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = Z
	dt = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = du
	Fn704(m, l0, b+168)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		C = aj
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = B
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = Z
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dw
	av = b + 152
	cf = 0
	cg = m.G0
	ba = 48
	y = cg - ba
	m.G0 = y
	dh = *(*float64)(unsafe.Add(a, uint32(av)))
	dx = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dy
	bb = base.I32_trunc_sat_f64_u(dh)
	Fn2079(m, bb, 4, y+16)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, _consts[23]))
	ci = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = base.F64_convert_i32_s(ch - ci)
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bM
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bM
	dz = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(y))) = dz
	Fn2079(m, bb, 5, y)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, _consts[21])) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, _consts[22])) = dB
	m.G0 = y + ba
y:
	bc = base.I32_trunc_sat_f64_u(bD)
	aw = B + bc
	bd = 0
	be = b + 248
	bf = bd
	h = be
	i = b + 328
	j = b + 344
	k = b + 296
	l = b + 280
	v = base.F64_convert_i32_u(bc)
	n = b + 312
	o = aw + 4
	p = aw + 8
	f = be
	q = b + 264
	r = aw
	s = S
	t = T
	g = Y
	e = B
	bg = 1
	ax = au
	u = Z
	bh = bd
z:
	ae = bf
	az = D
	aA = bg
	af = bh
	aB = aT
	ay = ae
	w = az
	z = aA
	d = af
	bi = aB
k:
	switch ay {
	case 0:
		goto A
	default:
	}
	if bi != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	bu = 1
	bv = z & bu
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(bv)
	bw = ax & bu
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	dK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dL
	Fn2112(m, b+320, b+136, 107368, 1246032)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		C = d
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(i)))
	if bQ == 0 {
		goto l
	}
	if bQ != 7 {
		goto C
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto l
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	dM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	Fn1312(m, b+224, b+120, b+104)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		C = d
		goto a
	}
l:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cG + -1
	aH = z
m:
	ae = 0
	aA = aH
	af = w
	ay = ae
	z = aA
	d = af
	goto k
n:
	m.G0 = b + 2528
	return
D:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
	goto n
a:
	cU = int32(m.ExcTag)
	d1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cU == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
t:
	bf = 1
	h = E
	i = F
	j = G
	k = H
	l = I
	v = R
	n = J
	o = K
	p = L
	f = N
	q = O
	r = P
	s = ao
	t = ap
	g = aq
	e = ar
	bg = ab
	ax = ac
	u = as
	bh = aj
	goto z
v:
	b8 = Fn2005(m, a3, 72)
	a = m.M
	ad = b8
	goto w
f:
	dS = *(*int64)(unsafe.Add(a, uint32(g)))
	if dS != 0 {
		goto G
	}
	dm = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(dm) == 0 {
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	bx = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	cK = 0
	cL = m.G0
	x = cL - 16
	m.G0 = x
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = *(*float64)(unsafe.Add(a, _consts[22]))
	aI = by + base.I32_trunc_sat_f64_u(dn)
	cM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(cM) < 5 {
		goto I
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if 4 < uint32(cN) {
		goto J
	}
I:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(x))) = bR
b:
	cP = 0
	dT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, _consts[21])) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, _consts[22])) = dU
	m.G0 = x + 16
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	dV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dW
	Fn851(m, b+208, b+56)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		C = d
		goto a
	}
H:
	aJ = z & 1
	if aJ != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	dX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	Fn2001(m, b+40)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		C = d
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	A = ax & 1
	if A == 0 {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if bj <= d {
		goto f
	}
	if uint32(bj) <= uint32(d) {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cj) <= uint32(d) {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	V = *(*int64)(unsafe.Add(a, uint32(e+ck+d<<3)))
	if V == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(V) {
		goto M
	}
	ah = base.F64_reinterpret_i64(V)
	ai = 1
	U = d + 1
d:
	*(*int64)(unsafe.Add(a, uint32(j))) = ai
	cv = 0
	bm = *(*int32)(unsafe.Add(a, _consts[23]))
	bn = bm + 1
	*(*int32)(unsafe.Add(a, _consts[23])) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ah
	cw = *(*int32)(unsafe.Add(a, _consts[25]))
	if bm < cw {
		br = bn
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	cx = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	cy = 0
	bo = *(*int32)(unsafe.Add(a, _consts[23]))
	aF = *(*int32)(unsafe.Add(a, _consts[25]))
	if bo <= aF {
		bp = aF
		goto N
	}
	aG = aF
O:
	if aG != 0 {
		goto P
	}
	ag = 8
Q:
	if ag < bo {
		aG = ag
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = ag
	bp = ag
N:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[26]))
	bq = Fn471(m, cA, bp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[26])) = bq
	if bq != 0 {
		goto R
	}
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	aC = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	dG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	Fn1136(m, b+256, b+88)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		C = d
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(q)))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+256))
	dk = *(*float64)(unsafe.Add(a, uint32(l0)))
	aD = e + base.I32_trunc_sat_f64_u(dk)
	cp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(cp) < 3 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(cq) <= 2 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	W = *(*int64)(unsafe.Add(a, uint32(e+cr)+16))
	if W != 0 {
		goto S
	}
p:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
g:
	bP = *(*int64)(unsafe.Add(a, uint32(h)))
	if 1 < uint64(bP+-1) {
		goto T
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+240))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		ah = aM
		ai = aQ
		U = d
		goto d
	}
	goto f
q:
	ah = bF
	ai = bN
	U = d + 1
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(l))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	cm = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	dD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	Fn1096(m, b+288, b+8, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		C = d
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(k)))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+288))
	bF = dj
	bN = dF
	goto q
M:
	if V&4398046511104 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	cl = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	bk = b + 304
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
	dC = *(*int64)(unsafe.Add(a, uint32(n)))
	di = *(*float64)(unsafe.Add(a, uint32(b)+304))
	bE = di
	aP = dC
V:
	if base.I32_wrap_i64(aP) != 0 {
		bF = bE
		bN = aP
		goto q
	}
	goto c
U:
	bE = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	aP = int64(uint64(V)>>43) & 255
	goto V
S:
	if !(18444492273895866367 < uint64(W)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
		goto g
	}
	if W&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(aC)
		*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
		bl = b + 240
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto g
T:
	if bP == 0 {
		ah = aM
		ai = aQ
		U = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	dI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dJ
	aE = b + 72
	aR = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	if aR != 1 {
		goto W
	}
	bI = *(*float64)(unsafe.Add(a, uint32(aE)))
	bJ = float64(0)
	an = base.F64_gt(bI, bJ) | base.F64_lt(bI, bJ)
h:
	if an != 0 {
		goto f
	}
	ah = aM
	ai = aQ
	U = d
	goto d
W:
	aN = *(*float64)(unsafe.Add(a, uint32(aE)))
	if aR&-129 == 67 {
		cs = 0
		ct = *(*int32)(unsafe.Add(a, _consts[0]))
		cu = *(*int32)(unsafe.Add(a, uint32(ct+base.I32_trunc_sat_f64_u(aN))))
		an = base.B2i32(cu != cs)
		goto h
	}
	if aR == 4 {
		an = base.F64_ne(aN, float64(0))
		goto h
	}
	an = base.B2i32(base.I32_trunc_sat_f64_u(aN) != 0)
	goto h
o:
	cC = *(*int32)(unsafe.Add(a, _consts[26]))
	bs = cC + br*164 + -164
	bt = b + 188
	if bt == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	ae = 1
	az = U
	af = U
	aB = 0
	ay = ae
	w = az
	d = af
	bi = aB
	goto k
R:
	cB = *(*int32)(unsafe.Add(a, _consts[23]))
	br = cB
	goto o
P:
	ag = aG << 1
	goto Q
X:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cI + -1
	if z&1 == 0 {
		aH = z
		goto m
	}
	dQ = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dQ
	cJ = 0
	dR = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dR
	aH = cJ
	goto m
J:
	cO = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	X = *(*int64)(unsafe.Add(a, uint32(by+cO)+32))
	if X == 0 {
		bS = 0
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = bS
		*(*int64)(unsafe.Add(a, uint32(x))) = bS
		goto b
	}
	if !(18444492273895866367 < uint64(X)) {
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(x))) = X
		goto b
	}
	if X&4398046511104 != 0 {
		Fn1984(m, x, X)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto b
K:
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(u))) = bT
	bK = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bK
	if bT == 72 {
		*(*int64)(unsafe.Add(a, uint32(g))) = 1
		cS = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bK))))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cS)
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2468)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2500)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2451)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+2507)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = e
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	Fn1309(m, b+192, b+24)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		C = d
		goto a
	}
	goto D
E:
	bz = int32(d1)
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = b + 188
	bC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bC == 0 {
		goto r
	}
	if bB == 0 {
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cV == bB {
		goto Y
	}
	aL = 0
Z:
	if aL != 0 {
		cW = *(*int32)(unsafe.Add(a, uint32(b)+2524))
		cX = *(*int32)(unsafe.Add(a, uint32(b)+2520))
		cY = *(*int32)(unsafe.Add(a, uint32(b)+2516))
		cZ = *(*int32)(unsafe.Add(a, uint32(b)+2512))
		c0 = *(*int32)(unsafe.Add(a, uint32(b)+2508))
		c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2507)))
		c2 = *(*int32)(unsafe.Add(a, uint32(b)+2500))
		c3 = *(*int32)(unsafe.Add(a, uint32(b)+2496))
		c4 = *(*int32)(unsafe.Add(a, uint32(b)+2492))
		c5 = *(*int32)(unsafe.Add(a, uint32(b)+2488))
		c6 = *(*int32)(unsafe.Add(a, uint32(b)+2484))
		c7 = *(*int32)(unsafe.Add(a, uint32(b)+2480))
		do = *(*float64)(unsafe.Add(a, uint32(b)+2472))
		c8 = *(*int32)(unsafe.Add(a, uint32(b)+2468))
		c9 = *(*int32)(unsafe.Add(a, uint32(b)+2464))
		da = *(*int32)(unsafe.Add(a, uint32(b)+2460))
		db = *(*int32)(unsafe.Add(a, uint32(b)+2456))
		dc = *(*int32)(unsafe.Add(a, uint32(b)+2452))
		dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2451)))
		de = *(*int32)(unsafe.Add(a, uint32(b)+2444))
		aS = aL
		D = de
		E = dc
		F = db
		G = da
		H = c9
		I = c8
		R = do
		J = c7
		K = c6
		L = c5
		N = c4
		O = c3
		P = c2
		ao = c0
		ap = cZ
		aq = cY
		ar = cX
		ab = dd
		ac = c1
		as = cW
		aj = C
		aT = bA
		goto s
	}
	Fn23(m, aK, bA)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aL = bC
	goto Z
}
func Fn154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aT, b, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, f, c, a4 int32
	var a5, a6, a7, a8, a9, ba, s, bb, bc, bd, n, be, bf, bg, bh, bi int32
	var t, bj, bk, u, bl, bm, bn, o, bo, E, p, bp, bq, F, br, bs int32
	var G, g, bt, bu, bv, H, bw, bx, by, bz, bA, bB, bC, bD, I, q int32
	var r, bE, bF, bG, bH, bI, J, h, bJ, bK, bL, K, bM, bN, bO, bP int32
	var bQ, bR, L, bS, bT, bU, N, bV, bW, bX, bY int32
	var d, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, O, cb, cc int64
	var cd, ce, cf, cg, ch, P, Q, R, ci, cj, ck, cl, cm, S, T, cn int64
	var co, U, V, cp, cq, v, W, X, cr, cs, ct, cu, Y, cv, cw, w int64
	var cx, cy, Z, cz, cA, cB, cC, cD, aa, cE, cF, cG, cH, cI, cJ, cK int64
	var ab, ac, cL, cM, cN, cO, cP, cQ, ad, cR, cS, x, ae, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, i, dd, y, af, de, df, z, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, ag, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, ah, ai, dF, dG, aj, dH, dI, dJ, ak, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, j, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, al, am, ee, an, ef, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, ao, eq, er, es, ap, et, aq int64
	var ar, eu, ev, as, at, au, av, aw, ax, ay, ew, az, ex, aA, aB, ey int64
	var ez, aC, aD, aE, aF, aG, eA, eB, eC, aH int64
	var eD, k, eE, eF, aI, aJ, aK, aL, A, eG, eH, eI, aM, aN, aO, aP float64
	var B, eJ, eK, l, eL, eM, aQ, eN, eO, aR, eP, C, eQ, eR, aS, eS float64
	var eT, e, eU, eV, eW, eX, eY float64
	_ = bE
	aT = m.G0
	b = aT - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1424) {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aU-(b+1424)) < 131073 {
		goto l
	}
	Fn475(m, b+1424)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b0
	Fn2112(m, b+1408, b+1120, 88320, 1093104)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	switch aX + -11 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b8
	Fn2112(m, b+3472, b+1072, 86712, 1093176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ca
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = 0
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = O
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if cb != O {
		goto x
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	D = base.F64_gt(eD, float64(0))
y:
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ch
	Fn2112(m, b+3472, b+1024, 88320, 1093248)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = k
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1616)))
	eE = *(*float64)(unsafe.Add(a, uint32(c)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = R
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ck
	Fn1322(m, b+3472, b+1008, b+992, b+976)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cm
	Fn2112(m, b+3472, b+960, 88320, 1093536)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = S
	Fn1323(m, b+3472, b+944)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = co
	Fn2112(m, b+3472, b+928, 88352, 1093608)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cq
	Fn2112(m, b+3472, b+912, 88368, 1093680)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = W
	X = v & 4294967295
	if D == 0 {
		goto d
	}
	if X != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	a9 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(eF))))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(a9)
A:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(Y+-1) {
		goto B
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto d
	}
b:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bY == 0 {
		goto C
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
D:
	m.G0 = b + 3488
	return
a:
	return
v:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b4
	Fn1229(m, b+3472, b+1104)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b6
	goto m
w:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b2
	Fn1022(m, b+1392, b+1088)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto m
x:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cf
	a1 = Fn2107(m, b+1056, b+1040)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	D = base.B2i32(a1 == -1)
	goto y
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = k
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cy
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1440)))
	eG = *(*float64)(unsafe.Add(a, uint32(c)+1432))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Z
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cz
	Fn2112(m, b+1328, b+864, 88384, 1093752)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	Fn147(m, b+3472, l1, b+848, b+832)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = k
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aa
	eH = *(*float64)(unsafe.Add(a, uint32(c)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eH
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	Fn147(m, b+3472, l1, b+816, b+800)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cK
	Fn2112(m, b+3472, b+784, 76896, 1093824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ac
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ab
	Fn147(m, b+3472, l1, b+768, b+752)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	t = base.I32_wrap_i64(X)
	if t != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bj = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(eI))))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bj)
F:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(ad+-1) {
		goto G
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto n
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = k
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1664)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aj
	eS = *(*float64)(unsafe.Add(a, uint32(c)+1656))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eS
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	Fn147(m, b+3472, l1, b+400, b+384)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	I = base.I32_trunc_sat_f64_u(eT)
	q = f + I
	r = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	bE = base.B2i32(r != 72)
	e = float64(0)
H:
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ak
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dK
	if r != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bF)
J:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if dP != 1 {
		goto K
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_lt(e, eU) != 0 {
		goto o
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = k
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ao
	eW = *(*float64)(unsafe.Add(a, uint32(c)+1672))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eW
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	Fn147(m, b+3472, l1, b+320, b+304)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ap
	et = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = et
	L = base.I32_wrap_i64(ap)
	if L == 72 {
		goto M
	}
	if L == 0 {
		goto N
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ar
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	Fn728(m, b+3472, b+240, 304, b+224, 1093896, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = as
O:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = az
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ex
	N = base.I32_wrap_i64(az)
	if N == 72 {
		goto P
	}
	if N == 0 {
		goto Q
	}
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aB
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn728(m, b+3472, b+160, 304, b+144, 1093968, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
z:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cs
	Fn1309(m, b+3472, b+896)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cu
	goto A
B:
	if Y == 0 {
		goto b
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cw
	s = b + 880
	w = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if w != 1 {
		goto R
	}
	aK = *(*float64)(unsafe.Add(a, uint32(s)))
	aL = float64(0)
	n = base.F64_gt(aK, aL) | base.F64_lt(aK, aL)
f:
	if n == 0 {
		goto b
	}
	goto d
R:
	A = *(*float64)(unsafe.Add(a, uint32(s)))
	if w&-129 == 67 {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[0]))
		bd = *(*int32)(unsafe.Add(a, uint32(bc+base.I32_trunc_sat_f64_u(A))))
		n = base.B2i32(bd != bb)
		goto f
	}
	if w == 4 {
		n = base.F64_ne(A, float64(0))
		goto f
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto f
E:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cO
	Fn1309(m, b+3472, b+736)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cQ
	goto F
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = k
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1648)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ae
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+1640))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = eJ
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	Fn147(m, b+3472, l1, b+704, b+688)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	E = base.I32_trunc_sat_f64_u(eK)
	p = f + E
	l = float64(0)
S:
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cX
	if t == 72 {
		goto T
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cZ
	Fn1309(m, b+1376, b+672)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if c0 == 1 {
		F = b + 1376
		goto U
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c2
	Fn783(m, b+3472, b+656)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	F = b + 3472
U:
	eM = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(eL, base.F64_add(eM, float64(-1))) == 0 {
		goto p
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c4
	if base.B2i32(t&-129 == 67) == 0 {
		goto V
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c8
	Fn698(m, b+3472, b+608, b+592)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = da
g:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dt
	Fn147(m, b+3472, l1, b+528, b+512)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(c)+1480))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = eQ
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1488)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ag
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	Fn147(m, b+3472, l1, b+496, b+480)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dy
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aS = base.F64_add(eR, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l4))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dx
	l = aS
	goto S
G:
	if ad == 0 {
		goto e
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cS
	u = b + 720
	x = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if x != 1 {
		goto W
	}
	aO = *(*float64)(unsafe.Add(a, uint32(u)))
	aP = float64(0)
	o = base.F64_gt(aO, aP) | base.F64_lt(aO, aP)
h:
	if o == 0 {
		goto e
	}
	goto n
W:
	B = *(*float64)(unsafe.Add(a, uint32(u)))
	if x&-129 == 67 {
		bl = 0
		bm = *(*int32)(unsafe.Add(a, _consts[0]))
		bn = *(*int32)(unsafe.Add(a, uint32(bm+base.I32_trunc_sat_f64_u(B))))
		o = base.B2i32(bn != bl)
		goto h
	}
	if x == 4 {
		o = base.F64_ne(B, float64(0))
		goto h
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(B) != 0)
	goto h
p:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dE
	Fn1302(m, b+3472, b+464, b+448)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ai
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	Fn147(m, b+3472, l1, b+432, b+416)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
V:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dn
	Fn1302(m, b+3472, b+640, b+624)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dp
	goto g
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = base.F64_convert_i32_u(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = aQ
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_lt(eN, base.F64_add(aQ, float64(-1))) == 0 {
		goto p
	}
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dc
	if base.F64_gt(l, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_u(l)
X:
	if 2147483646 < uint32(g) {
		goto r
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bt) <= uint32(g) {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bu) <= uint32(g) {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+bv+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto Y
	}
	z = 1
	C = base.F64_reinterpret_i64(i)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = C
	goto g
q:
	if base.F64_gt(l, float64(0)) != 0 {
		goto Z
	}
	G = 0
aa:
	g = G
	goto X
Z:
	G = -1
	goto aa
r:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dj
	Fn1302(m, b+1312, b+576, b+560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(E)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	de = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = de
	Fn1096(m, b+3472, b+544, g)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	z = df
	C = eP
	goto s
Y:
	if i&4398046511104 == 0 {
		goto ab
	}
	H = b + 3472
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	eO = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	y = dd
	aR = eO
ac:
	if base.I32_wrap_i64(y) != 0 {
		z = y
		C = aR
		goto s
	}
	goto c
ab:
	y = int64(uint64(i)>>43) & 255
	aR = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ac
I:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn1309(m, b+3472, b+368)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dO
	goto J
o:
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dV
	if r != 72 {
		goto ad
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto t
	}
	h = base.I32_trunc_sat_f64_u(e)
ae:
	if 2147483646 < uint32(h) {
		goto u
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bJ) <= uint32(h) {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bK) <= uint32(h) {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+bL+h<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = j
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = am
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ee
	if base.I32_wrap_i64(am) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(I)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	Fn1096(m, b+3472, b+32, h)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eh
ag:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ej
k:
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	Fn147(m, b+3472, l1, b+16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ep
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	e = base.F64_add(eV, float64(1))
	goto H
K:
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dT
	bH = Fn2107(m, b+352, b+336)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != -1 {
		goto L
	}
	goto o
i:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = al
	goto j
ad:
	if r&-129 != 67 {
		goto ah
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	Fn698(m, b+3472, b+96, b+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d7
	goto k
t:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ai
	}
	J = 0
aj:
	h = J
	goto ae
ai:
	J = -1
	goto aj
u:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dZ
	Fn1302(m, b+3472, b+64, b+48)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d1
	goto k
af:
	if j&4398046511104 != 0 {
		K = b + 3472
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
ah:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eb
	Fn1302(m, b+3472, b+128, b+112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ed
	goto k
N:
	Fn2003(m, 42, 72808)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eX))
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aw
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ax
	ay = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ew
	Fn710(m, b+3472, b+288, b+272, b+256)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 0
	goto O
Q:
	Fn2003(m, 42, 72808)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eY))
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aC
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aE
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aF
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eA
	Fn710(m, b+3472, b+208, b+192, b+176)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
C:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto D
}
func Fn157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cr, b, cs, ct, cu, g, l, cv, cw, c, al, C, cx, cy, cz, am int32
	var an, ao, ap, D, cA, E, F, cB, cC, p, aq, ar, as, G, cD, H int32
	var I, cE, cF, cG, cH, cI, cJ, q, f, t, d, cK, cL, cM, at, cN int32
	var cO, au, cP, cQ, cR, av, cS, cT, cU, aw, cV, cW, cX, ax, cY, cZ int32
	var c0, ay, c1, c2, c3, az, c4, r, n, c5, h, aA, aB, c6, u, c7 int32
	var c8, aC, c9, da, db, dc, dd, de, J, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, aD, aE, aF, K, dp, aG, aH, dq, dr, L, N, O, aI int32
	var aJ, aK, aL, P, v, ds, aM, aN, aO, Q, dt, aP, aQ, du, dv, R int32
	var S, T, aR, aS, aT, aU, U, w, dw, aV, aW, aX, V, dx, aY, aZ int32
	var dy, dz, W, X, Y, a0, a1, a2, a3, Z, x, dA, a4, a5, a6, aa int32
	var dB, a7, a8, dC, dD, ab, ac, ad, a9, ba, bb, bc, ae, y, dE, af int32
	var dF, dG, dH, z, dI, dJ, dK, A, e, dL, dM, bd, dN, be, bf, dO int32
	var bg, dP, dQ, dR, dS, dT, dU, bh, bi, dV, bj, dW, dX, dY, dZ, d0 int32
	var d1 int32
	var o, d2, d3, ag, d4, d5, bk, k, bl, bm, d6, d7, d8, d9, ea, bn int64
	var eb, ec, ed, ee, ef, eg, bo, bp, bq, eh, ei, br, bs, ej, ek, bt int64
	var bu, el, em, bv, bw, en, eo, bx, by, ep, eq, bz, bA, er, es, bB int64
	var bC, et, eu, bD, ev, ew, ex, ey, ez, bE, bF, eA, eB, bG, bH, eC int64
	var eD, bI, bJ, eE, eF, eG, eH, eI, eJ, ah, bK, eK, eL, bL, bM, eM int64
	var eN, eO, eP, eQ, eR, bN, bO, eS, eT, eU, eV, eW, eX, bP, bQ, eY int64
	var eZ, bR, bS, e0, e1, e2, e3, e4, e5, bT, e6, e7, e8, e9, fa, bU int64
	var bV, fb, fc, fd, fe, bW, bX, bY, ff, fg, fh, fi, bZ, b0, b1, fj int64
	var fk, fl, fm, b2, b3, b4, fn, fo, fp, fq, b5, fr, fs, b6, ft, fu int64
	var ai, b7, b8, fv, fw, fx, fy, fz, fA, b9, ca, fB, fC, s, cb, fD int64
	var fE, fF, fG, fH, i, fI, cc, fJ, cd, fK, fL, fM, fN, fO, ce, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, cf, f0, f1, f2, f3, f4 int64
	var j, f5, f6, cg, f7, ch, f8, f9, ga, gb, gc, gd, ge, ci, gf, gg int64
	var gh, gi, gj, gk, gl, cj, ck, gm, gn, cl int64
	var aj, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD float64
	var gE, gF, cm, cn, co, cp, ak, gG, B, cq, gH, gI, gJ, gK, gL, gM float64
	var gN, gO float64
	cr = m.G0
	b = cr - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1808) {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cs-(b+1808)) < 131073 {
		goto w
	}
	Fn475(m, b+1808)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
w:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d3
	Fn1320(m, b+3936, b+1328)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch g {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 33:
		goto K
	case 67:
		goto x
	default:
	}
	if g == 195 {
		goto x
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4665148671816368128
d:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ea
	an = b + 1296
	ao = 7648
	ap = 8
	bn = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if bn&-129 == 67 {
		goto L
	}
	p = 0
e:
	if p != 0 {
		goto c
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eg
	aq = b + 1280
	ar = 73224
	as = 6
	bo = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if bo&-129 == 67 {
		goto M
	}
	q = 0
f:
	if q != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f|128 != 195 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	gt = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = t + base.I32_trunc_sat_f64_u(gt)
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cK + -3 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
	case 6:
		goto R
	case 20:
		goto S
	case 21:
		goto T
	case 27:
		goto U
	}
b:
	di = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if di != 72 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	gA = *(*float64)(unsafe.Add(a, uint32(l3)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+base.I32_trunc_sat_f64_u(gA))))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(dk)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = 4611686018427387904
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bT
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if e6 != bT {
		goto X
	}
	gB = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(gB, float64(2)) != 0 {
		goto y
	}
i:
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fs
	Fn148(m, b+1376, l1, b+528)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(b6+-1) {
		goto Y
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto z
	}
c:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	m.G0 = b + 3952
	return
a:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4642648265865560064
	goto d
K:
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d5
	l = b + 1792
	cv = 0
	cw = m.G0
	c = cw - 48
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = *(*float64)(unsafe.Add(a, uint32(b+1312)))
	C = al + base.I32_trunc_sat_f64_u(gp)
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if cx == cv {
		goto Z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cy != 0 {
		goto aa
	}
Z:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bk
g:
	bm = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d6
	am = base.I32_wrap_i64(bm)
	if am == 33 {
		goto ab
	}
	if am != 6 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665131079630323712
A:
	m.G0 = c + 48
	goto d
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4679768328175091712
	goto d
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4665131079630323712
	goto d
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4657900691166068736
	goto d
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4679767228663463936
	goto d
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4658340495817179136
	goto d
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(al+cz)))
	if k == 0 {
		bl = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bl
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bl
		goto g
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		goto g
	}
	if k&4398046511104 != 0 {
		Fn1984(m, c+32, k)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
ac:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665148671816368128
	goto A
ab:
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d8
	Fn1046(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	gq = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gq))
	goto A
B:
	Fn2003(m, 42, 73624)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2003(m, 42, 73624)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	gr = *(*float64)(unsafe.Add(a, uint32(an)))
	D = base.I32_trunc_sat_f64_u(gr)
	if ao == D {
		p = 1
		goto e
	}
	cA = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + D
	cB = *(*int32)(unsafe.Add(a, uint32(F)))
	if cB != ap {
		goto ad
	}
	if bn == 195 {
		goto ae
	}
	cC = Fn2093(m, ao, D, ap)
	a = m.M
	p = cC
	goto e
ad:
	p = cA
	goto e
ae:
	eb = *(*int64)(unsafe.Add(a, uint32(F+4)))
	ec = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[29])))
	ed = *(*int64)(unsafe.Add(a, uint32(F+4)))
	ee = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[29])))
	p = base.B2i32(eb == ec) & base.B2i32(ed == ee)
	goto e
M:
	gs = *(*float64)(unsafe.Add(a, uint32(aq)))
	G = base.I32_trunc_sat_f64_u(gs)
	if ar == G {
		q = 1
		goto f
	}
	cD = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + G
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	if cE != as {
		goto af
	}
	if bo == 195 {
		goto ag
	}
	cF = Fn2093(m, ar, G, as)
	a = m.M
	q = cF
	goto f
af:
	q = cD
	goto f
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(I+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30])))
	cI = *(*int32)(unsafe.Add(a, uint32(I+6)))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	q = base.B2i32(cG == cH) & base.B2i32(cI == cJ)
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	cq = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = cq
	e = A + l1
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1776)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cb
	gH = *(*float64)(unsafe.Add(a, uint32(e)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = gH
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	Fn147(m, b+3936, l1, b+432, b+416)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fH
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = s
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = i
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	Fn847(m, b+3936, b+400, b+384, b+368)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if cc == 0 {
		goto C
	}
	if cc != 7 {
		goto ah
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	if base.I32_trunc_sat_f64_u(gI) == 0 {
		goto C
	}
ah:
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fJ
	gJ = *(*float64)(unsafe.Add(a, uint32(e)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = gJ
	bd = 0
	dN = *(*int32)(unsafe.Add(a, _consts[32]))
	be = dN + 160
	bf = Fn1983(m, bd, 6)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = bf + dO
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bg))) = be
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(bf)
	cd = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fO
	Fn1313(m, b+1776, b+352, b+336, b+320)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gK = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = gK
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fP
	Fn2112(m, b+3920, b+304, 86240, 1089792)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fV
	Fn1301(m, b+1760, b+288, b+272, b+256)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fZ
	Fn147(m, b+3936, l1, b+240, b+224)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = cq
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1776)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cf
	gL = *(*float64)(unsafe.Add(a, uint32(e)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = gL
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	Fn147(m, b+3936, l1, b+208, b+192)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f4
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = j
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	Fn847(m, b+3936, b+176, b+160, b+144)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if cg == 0 {
		goto B
	}
	if cg != 7 {
		goto ai
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	if base.I32_trunc_sat_f64_u(gM) == 0 {
		goto B
	}
ai:
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = f7
	gN = *(*float64)(unsafe.Add(a, uint32(e)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = gN
	bh = 0
	bi = Fn1983(m, bh, 6)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = bi + dV
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bj))) = be
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(bi)
	ch = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	Fn1313(m, b+3856, b+128, b+112, b+96)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ge
	gO = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = gO
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gf
	Fn2112(m, b+3920, b+80, 86240, 1089792)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gl
	Fn1301(m, b+3904, b+64, b+48, b+32)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ck
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gn
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	Fn147(m, b+3936, l1, b+16, b)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto c
aj:
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bR
	bS = 4680667728686612480
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bS
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	dh = Fn2095(m, b+800, b+784)
	a = m.M
	if dh != 0 {
		goto c
	}
	goto b
D:
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eP
	Fn149(m, b+3936, l1, b+1136)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eR
	J = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if J < 6 {
		goto j
	}
	gz = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gz) == 0) != 0 {
		goto j
	}
	if J|128 == 195 {
		goto j
	}
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bN
	bO = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bO
	eS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eS
	Fn661(m, b+3936, b+1120, b+1104)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eV
ak:
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bP
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bP
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eZ
	Fn898(m, l3, b+1088, b+1072)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	s = ag
	B = aj
	A = t
	goto h
al:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bL
	bM = 4680691368186609664
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bM
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bL
	dd = Fn2095(m, b+1168, b+1152)
	a = m.M
	if dd == 0 {
		goto b
	}
	goto D
am:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bG
	bH = 4680666629174984704
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bH
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bG
	da = Fn2095(m, b+896, b+880)
	a = m.M
	if da == 0 {
		goto b
	}
	if g < 6 {
		goto k
	}
	if g != 7 {
		goto an
	}
	gy = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(gy) == 0 {
		goto k
	}
an:
	if g|128 == 195 {
		goto k
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bI
	bJ = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bJ
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eE
	Fn661(m, b+3936, b+864, b+848)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eH
ao:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ah
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ah
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eL
	Fn898(m, l3, b+832, b+816)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	s = ah
	B = float64(87472)
	A = t
	goto h
O:
	if f != 195 {
		goto ap
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aC = c7
aq:
	if aC != 104 {
		goto b
	}
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bE
	bF = 4680692467698237440
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bF
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bE
	c9 = Fn2095(m, b+1264, b+1248)
	a = m.M
	if c9 != 0 {
		goto D
	}
	goto b
Q:
	if f != 195 {
		goto ar
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	az = c2
as:
	if az != 104 {
		goto b
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bz
	bA = 4680709510128467968
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bA
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bz
	c4 = Fn2095(m, b+1232, b+1216)
	a = m.M
	if c4 == 0 {
		goto b
	}
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bB
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eu
	r = b + 1200
	n = b + 1184
	c5 = m.G0
	h = c5 - 32
	m.G0 = h
	bD = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if bD != 1 {
		goto at
	}
	ev = *(*int64)(unsafe.Add(a, uint32(n)+8))
	gu = *(*float64)(unsafe.Add(a, uint32(r)))
	gv = *(*float64)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(ev == 1) & base.F64_eq(gu, gv)
l:
	m.G0 = h + 32
	if u != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	s = ag
	B = aj
	A = t
	goto h
N:
	if f != 195 {
		goto au
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ay = cZ
av:
	switch ay&65535 + -114 {
	case 0:
		goto aw
	case 1:
		goto al
	default:
		goto b
	}
P:
	if f != 195 {
		goto ax
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ax = cW
ay:
	if ax != 115 {
		goto b
	}
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bv
	bw = 4680019566582038528
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bw
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bv
	cY = Fn2095(m, b+1024, b+1008)
	a = m.M
	if cY == 0 {
		goto b
	}
	goto c
T:
	if f != 195 {
		goto az
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aw = cT
aA:
	if aw != 115 {
		goto b
	}
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bt
	bu = 4680727102314512384
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bu
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bt
	cV = Fn2095(m, b+992, b+976)
	a = m.M
	if cV == 0 {
		goto b
	}
	goto c
U:
	if f != 195 {
		goto aB
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	av = cQ
aC:
	if av != 115 {
		goto b
	}
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = br
	bs = 4680724353535442944
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bs
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = br
	cS = Fn2095(m, b+960, b+944)
	a = m.M
	if cS == 0 {
		goto b
	}
	goto c
S:
	if f != 195 {
		goto aD
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	au = cN
aE:
	if au != 100 {
		goto b
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bp
	bq = 4680664430151729152
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bq
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bp
	cP = Fn2095(m, b+928, b+912)
	a = m.M
	if cP == 0 {
		goto b
	}
	goto c
R:
	if f != 195 {
		goto aF
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	at = cL
aG:
	switch at&65535 + -99 {
	case 0:
		goto am
	default:
		goto b
	case 6:
		goto aj
	}
aF:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	at = cM
	goto aG
aD:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	au = cO
	goto aE
aB:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	av = cR
	goto aC
az:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aw = cU
	goto aA
ax:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ax = cX
	goto ay
au:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ay = c0
	goto av
aw:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bx
	by = 4679800214012297216
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = by
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bx
	c1 = Fn2095(m, b+1056, b+1040)
	a = m.M
	if c1 == 0 {
		goto b
	}
	goto c
ar:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	az = c3
	goto as
at:
	aA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aB = base.I32_wrap_i64(bD)
	if aB&-129 != 67 {
		goto aH
	}
	if aA&-129 == 67 {
		ew = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(h))) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ez
		c6 = Fn2095(m, h+16, h)
		a = m.M
		u = c6
		goto l
	}
aH:
	if aB != aA {
		u = 0
		goto l
	}
	gw = *(*float64)(unsafe.Add(a, uint32(r)))
	gx = *(*float64)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(base.I32_trunc_sat_f64_u(gw) == base.I32_trunc_sat_f64_u(gx))
	goto l
ap:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	aC = c8
	goto aq
k:
	eI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eJ
	goto ao
j:
	eW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eX
	goto ak
V:
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e3
	Fn1309(m, b+3936, b+768)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e5
	goto W
y:
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bU
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bV
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bU
	Fn1302(m, b+1504, b+720, b+704)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fe
	aD = b + 688
	aE = 87808
	aF = 1
	bW = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if bW&-129 == 67 {
		goto aI
	}
	v = 0
m:
	if v != 0 {
		goto aJ
	}
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bX
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bY
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	Fn1302(m, b+1472, b+672, b+656)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fi
	aM = b + 640
	aN = 87816
	aO = 1
	bZ = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if bZ&-129 == 67 {
		goto aK
	}
	w = 0
n:
	if w == 0 {
		goto i
	}
aJ:
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b0
	b1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b1
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	Fn1302(m, b+1440, b+624, b+608)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fm
	aV = b + 592
	aW = 87824
	aX = 1
	b2 = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if b2&-129 == 67 {
		goto aL
	}
	x = 0
o:
	if x != 0 {
		goto c
	}
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b3
	b4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b4
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b3
	Fn1302(m, b+1408, b+576, b+560)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fq
	a4 = b + 544
	a5 = 87832
	a6 = 1
	b5 = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if b5&-129 == 67 {
		goto aM
	}
	y = 0
p:
	if y != 0 {
		goto c
	}
	goto i
X:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fa
	dm = Fn2107(m, b+752, b+736)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != -1 {
		goto i
	}
	goto y
aI:
	gC = *(*float64)(unsafe.Add(a, uint32(aD)))
	K = base.I32_trunc_sat_f64_u(gC)
	if aE == K {
		v = 1
		goto m
	}
	dp = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = aG + K
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dq != aF {
		P = dp
		goto q
	}
	if bW == 195 {
		goto aN
	}
	dr = Fn2093(m, aE, K, aF)
	a = m.M
	v = dr
	goto m
q:
	v = P
	goto m
aN:
	L = aH + 4
	N = aG + 87812
	O = 0
aO:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aK = base.B2i32(aI == aJ)
	if aI != aJ {
		P = aK
		goto q
	}
	aL = 1
	if O != 0 {
		L = L + aL
		N = N + aL
		O = O + -1
		goto aO
	}
	P = aK
	goto q
aK:
	gD = *(*float64)(unsafe.Add(a, uint32(aM)))
	Q = base.I32_trunc_sat_f64_u(gD)
	if aN == Q {
		w = 1
		goto n
	}
	dt = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = aP + Q
	du = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if du != aO {
		U = dt
		goto r
	}
	if bZ == 195 {
		goto aP
	}
	dv = Fn2093(m, aN, Q, aO)
	a = m.M
	w = dv
	goto n
r:
	w = U
	goto n
aP:
	R = aQ + 4
	S = aP + 87820
	T = 0
aQ:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aT = base.B2i32(aR == aS)
	if aR != aS {
		U = aT
		goto r
	}
	aU = 1
	if T != 0 {
		R = R + aU
		S = S + aU
		T = T + -1
		goto aQ
	}
	U = aT
	goto r
aL:
	gE = *(*float64)(unsafe.Add(a, uint32(aV)))
	V = base.I32_trunc_sat_f64_u(gE)
	if aW == V {
		x = 1
		goto o
	}
	dx = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = aY + V
	dy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dy != aX {
		Z = dx
		goto s
	}
	if b2 == 195 {
		goto aR
	}
	dz = Fn2093(m, aW, V, aX)
	a = m.M
	x = dz
	goto o
s:
	x = Z
	goto o
aR:
	W = aZ + 4
	X = aY + 87828
	Y = 0
aS:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a2 = base.B2i32(a0 == a1)
	if a0 != a1 {
		Z = a2
		goto s
	}
	a3 = 1
	if Y != 0 {
		W = W + a3
		X = X + a3
		Y = Y + -1
		goto aS
	}
	Z = a2
	goto s
aM:
	gF = *(*float64)(unsafe.Add(a, uint32(a4)))
	aa = base.I32_trunc_sat_f64_u(gF)
	if a5 == aa {
		y = 1
		goto p
	}
	dB = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = a7 + aa
	dC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if dC != a6 {
		ae = dB
		goto t
	}
	if b5 == 195 {
		goto aT
	}
	dD = Fn2093(m, a5, aa, a6)
	a = m.M
	y = dD
	goto p
t:
	y = ae
	goto p
aT:
	ab = a8 + 4
	ac = a7 + 87836
	ad = 0
aU:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bb = base.B2i32(a9 == ba)
	if a9 != ba {
		ae = bb
		goto t
	}
	bc = 1
	if ad != 0 {
		ab = ab + bc
		ac = ac + bc
		ad = ad + -1
		goto aU
	}
	ae = bb
	goto t
z:
	if g < 6 {
		goto u
	}
	if g != 7 {
		goto aV
	}
	gG = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(gG) == 0 {
		goto u
	}
aV:
	if g|128 == 195 {
		goto u
	}
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b7
	b8 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b8
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fv
	Fn661(m, b+3936, b+496, b+480)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fy
aW:
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b9
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fC
	Fn898(m, l3, b+464, b+448)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	s = ag
	B = aj
	A = dK
	goto h
Y:
	if b6 == 0 {
		goto c
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fu
	af = b + 512
	ai = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if ai != 1 {
		goto aX
	}
	co = *(*float64)(unsafe.Add(a, uint32(af)))
	cp = float64(0)
	z = base.F64_gt(co, cp) | base.F64_lt(co, cp)
v:
	if z == 0 {
		goto c
	}
	goto z
aX:
	ak = *(*float64)(unsafe.Add(a, uint32(af)))
	if ai&-129 == 67 {
		dF = 0
		dG = *(*int32)(unsafe.Add(a, _consts[0]))
		dH = *(*int32)(unsafe.Add(a, uint32(dG+base.I32_trunc_sat_f64_u(ak))))
		z = base.B2i32(dH != dF)
		goto v
	}
	if ai == 4 {
		z = base.F64_ne(ak, float64(0))
		goto v
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto v
u:
	fz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fA
	goto aW
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cA, b, cB, cC, cD, aG, aH, aI, aJ, W, D, cE, cF, cG, w, E int32
	var aK, cH, aL, cI, X, aM, aN, cJ, cK, aO, cL, cM, cN, cO, d, aP int32
	var x, aQ, F, cP, cQ, cR, cS, cT, cU, G, cV, cW, cX, cY, cZ, c0 int32
	var c1, aR, Y, H, Z, c2, aS, aT, aa, ab, ac, i, j, ad, ae, c3 int32
	var c4, c5, aU, c6, c7, c8, c9, da, af, db, dc, dd, I, ag, de, df int32
	var dg, J, dh, di, dj, dk, dl, ah, dm, dn, do, K, dp, dq, dr, ds int32
	var r, dt, e, aV, aW, du, ai, dv, aX, aY, aZ, n, dw, dx, dy, a0 int32
	var dz, dA, dB, dC, a1, a2, a3, aj, dD, ak, al, dE, dF, y, a4, a5 int32
	var a6, am, dG, a7, a8, dH, dI, an, ao, ap, a9, ba, bb, bc, aq, L int32
	var dJ, bd, dK, s, dL, be, bf, bg, ar, N, dM, dN, dO, z, O, bh int32
	var dP, bi, dQ, as, bj, bk, dR, dS, bl, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, bm, bn, bo, at, P, d2, d3, d4, A, Q, bp, d5, bq, d6 int32
	var au, br, bs, d7, d8, bt, d9, ea, eb, ec, ed int32
	var c, ee, R, ef, eg, eh, ei, bu, bv, bw, bx, by, S, bz, bA, ej int64
	var ek, el, em, en, eo, ep, bB, bC, eq, er, es, et, eu, ev, av, bD int64
	var ew, bE, bF, ex, ey, ez, eA, eB, t, o, bG, bH, eC, eD, eE, eF int64
	var eG, eH, bI, eI, eJ, aw, bJ, ax, eK, eL, bK, eM, eN, ay, bL, bM int64
	var eO, eP, bN, eQ, eR, eS, eT, eU, bO, bP, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, bQ, bR, e3, e4, e5, e6, e7, e8, e9, fa, bS, bT, fb, fc int64
	var az, fd, fe, B, bU, ff, fg, fh, fi, fj, p, fk, aA, bV, fl, fm int64
	var aB, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, C, bW, fF, fG, bX, fH, fI, fJ, fK, fL, fM, bY, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, q, k, fX, fY, fZ, f0, f1 int64
	var f2, f3, bZ, b0, b1, b2, b3, T, b4, b5, f4, f5, f6, f7, f8, b6 int64
	var b7, b8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, U, gj, gk, gl int64
	var gm, gn, b9, gp, gq, gr, gs, gt, gu, gv, gw, gx, ca, cb, cc, cd int64
	var ce, V, cf, cg, gy, gz, gA, gB, gC, ch, ci, gD, gE, gF, gG, gH int64
	var gI int64
	var gJ, f, gK, gL, cj, gM, ck, u, gN, cl, cm, cn, co, aC, gO, v float64
	var cp, cq, cr, cs, aD, gP, ct, cu, cv, cw, aE, gQ, cx, gR, gS, cy float64
	var gT, aF, gU, gV, gW, l, cz, gX, g, gY, gZ, g0, h float64
	_, _ = cR, cY
	cA = m.G0
	b = cA - 5456
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cB-(b+1328)) < 131073 {
		goto t
	}
	Fn475(m, b+1328)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
t:
	c = 0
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
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ee
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	if R == c {
		goto u
	}
	if R != 7 {
		goto K
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(gJ) == 0 {
		goto u
	}
K:
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eg
	Fn235(m, b+1312, l1, b+1040)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if base.I32_wrap_i64(R) != 72 {
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aI = 72
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[3]))))
	W = aH * 12
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	cE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(cE) <= uint32(D) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = D + aJ
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(D)>>4)))) = uint8(aI)
	w = D
N:
	E = aG + w
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ei
	aK = b + 960
	f = *(*float64)(unsafe.Add(a, uint32(aK)))
	bu = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto i
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto O
	}
	bw = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bw) {
		goto P
	}
	bx = bw
Q:
	S = bx
v:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = cK + w
	*(*int32)(unsafe.Add(a, uint32(aO))) = 1
	if S == 0 {
		goto R
	}
	bz = S
S:
	*(*int64)(unsafe.Add(a, uint32(aO+cJ)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(w)
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	el = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ej
	Fn670(m, b+1296, b+944, b+928)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	d = aG
T:
	av = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = av
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = bD
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = av
	aP = 0
	bF = bE & 4294967295
	if bF != av {
		G = aP
		goto j
	}
	gK = *(*float64)(unsafe.Add(a, uint32(l0)))
	x = base.I32_trunc_sat_f64_u(gK)
	aQ = d + x
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+6)))
	if F == 0 {
		G = x
		goto j
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ey
	cP = Fn716(m, b+912)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		G = x
		goto j
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = *(*int32)(unsafe.Add(a, _consts[33]))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS+cT+F*24)+22)))
	if cU == 0 {
		goto U
	}
	G = x
j:
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eA
	Fn858(m, b+1312, b+896)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	gL = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	cW = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gL))))
	aR = aP
	Y = G
	H = 65536
	Z = cW
V:
	c2 = *(*int32)(unsafe.Add(a, _consts[34]))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if Z == 0 {
		cz = cj
		goto W
	}
	aS = d + l1
	aT = d + Y
	gM = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = base.I32_trunc_sat_f64_u(gM)
	ab = d + aa
	ck = base.F64_convert_i32_u(l1)
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = aR + d + 9
	j = 0
	t = eB
	u = cj
	ad = d
X:
	if H != 65536 {
		goto Y
	}
	gN = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ae = d + base.I32_trunc_sat_f64_u(gN)
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(c3) <= uint32(j) {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(c4) <= uint32(j) {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	o = *(*int64)(unsafe.Add(a, uint32(ad+c5)))
	if o == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(o) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = o
l:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eD
aa:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+6)))
	if H == c8 {
		goto e
	}
	if bF != 7 {
		goto ab
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[34]))
	if c9 == c2 {
		goto e
	}
ab:
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eH
	Fn633(m, b+1120, b+880, b+864)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(bI+-1) {
		goto ac
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto e
	}
	k = t
	l = u
c:
	bd = j + 1
	if Z != bd {
		i = i + 12
		j = bd
		t = k
		u = l
		ad = ad + 8
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k
	cz = l
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cz
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f0
	Fn242(m, b+3408, l1, b+368, b+352)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	s = d + l1
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dL != 72 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(l1)
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(s)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f1
	gX = *(*float64)(unsafe.Add(a, uint32(s)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = gX
	be = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[3]))))
	ar = be * 12
	N = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	dM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	if uint32(dM) <= uint32(N) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4]))) = N + bg
	dN = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(N)>>4)))) = uint8(bf)
	z = N
af:
	O = d + z
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f3
	bh = b + 272
	g = *(*float64)(unsafe.Add(a, uint32(bh)))
	bZ = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto m
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ag
	}
	b1 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(b1) {
		goto ah
	}
	b2 = b1
ai:
	T = b2
w:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = dS + z
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if T == 0 {
		goto aj
	}
	b4 = T
ak:
	*(*int64)(unsafe.Add(a, uint32(bl+dR)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(z)
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f4
	Fn670(m, l0, b+256, b+240)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
al:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gh
	Fn233(m, b+3408, l1, b+224, b+208, b+192)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if gi&4294967167 != 67 {
		goto am
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = U
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gj
	if U == 0 {
		goto x
	}
	if U != 7 {
		goto an
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.I32_trunc_sat_f64_u(gZ) == 0 {
		goto x
	}
an:
	gk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gl
	Fn366(m, b+3408, l1, b+176)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gn
	if 33030144 <= uint32(b+3408) {
		goto y
	}
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dY-(b+3408)) < 131073 {
		goto y
	}
	Fn475(m, b+3408)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
y:
	g0 = *(*float64)(unsafe.Add(a, uint32(s)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = g0
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(s)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gp
	Fn2112(m, b+3376, b+160, 86240, 1089792)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	Fn1301(m, b+1264, b+144, b+128, b+112)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if base.I32_wrap_i64(U) != 72 {
		goto ao
	}
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bn = 72
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[3]))))
	at = bm * 12
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	d2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[5])))
	if uint32(d2) <= uint32(P) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4]))) = P + bo
	d3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(P)>>4)))) = uint8(bn)
	A = P
aq:
	Q = d + A
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gx
	bp = b + 32
	h = *(*float64)(unsafe.Add(a, uint32(bp)))
	ca = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	cb = ca + -1
	if 3 < uint64(cb) {
		goto n
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ar
	}
	cc = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cc) {
		goto as
	}
	cd = cc
at:
	V = cd
z:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = d8 + A
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	if V == 0 {
		goto au
	}
	cf = V
av:
	*(*int64)(unsafe.Add(a, uint32(bt+d7)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(A)
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	Fn670(m, b+3408, b+16, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
ax:
	m.G0 = b + 5456
	return
a:
	return
u:
	Fn2003(m, 42, 73624)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ep
	Fn2112(m, b+1248, b+1024, 108552, 1264680)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bB
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	es = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eq
	Fn1301(m, b+3408, b+1008, b+992, b+976)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ev
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	d = cO
	goto T
M:
	cG = Fn2005(m, aJ, aI)
	a = m.M
	w = cG
	goto N
i:
	S = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto v
O:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
az:
	S = base.I64_extend_i32_u(aN) | -2212217395085312
	goto v
P:
	bx = 9221120237041090560
	goto Q
A:
	cH = 0
	aL = Fn1983(m, cH, 4)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aL + cI
	by = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(f, float64(0))
	if uint64(by) < 4294967296 {
		goto aA
	}
	aM = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aM
	aN = aL
	goto az
aA:
	aM = 1
	goto aB
R:
	bz = -2243003720663040
	goto S
U:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = *(*int32)(unsafe.Add(a, _consts[33]))
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ+c0+F*24)+8))
	aR = c1 + 8
	Y = x
	H = F
	Z = cX
	goto V
k:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bH
	goto l
Y:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if c6&4 == 0 {
		k = t
		l = u
		goto c
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bG == 5 {
		k = t
		l = u
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bG
	c7 = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(c7)
	goto aa
Z:
	if o&4398046511104 != 0 {
		aU = b + 3408
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
e:
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bJ
	gO = *(*float64)(unsafe.Add(a, uint32(aS)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = gO
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	v = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if bJ != 6 {
		goto aC
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eL
	Fn582(m, b+1104, b+752)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(bK+-1) {
		goto aD
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto B
	}
C:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e3
	Fn1301(m, b+3408, b+640, b+624, b+608)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e8
aE:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fa
aF:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(bS+-1) {
		goto aG
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto D
	}
	q = 37
d:
	k = q
	l = ck
	goto c
ac:
	if bI == 0 {
		k = t
		l = u
		goto c
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eJ
	af = b + 848
	aw = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if aw != 1 {
		goto aH
	}
	cn = *(*float64)(unsafe.Add(a, uint32(af)))
	co = float64(0)
	I = base.F64_gt(cn, co) | base.F64_lt(cn, co)
o:
	if I == 0 {
		k = t
		l = u
		goto c
	}
	goto e
aH:
	aC = *(*float64)(unsafe.Add(a, uint32(af)))
	if aw&-129 == 67 {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[0]))
		dd = *(*int32)(unsafe.Add(a, uint32(dc+base.I32_trunc_sat_f64_u(aC))))
		I = base.B2i32(dd != db)
		goto o
	}
	if aw == 4 {
		I = base.F64_ne(aC, float64(0))
		goto o
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto o
aC:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bO
	Fn2112(m, b+1168, b+832, 72288, 1264752)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eZ
	Fn1308(m, b+1232, b+816, b+800, b+784, b+768)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aF
B:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	Fn2112(m, b+3408, b+720, 72288, 1170936)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = gP
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eP
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bN
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eU
	Fn1308(m, b+1216, b+704, b+688, b+672, b+656)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aE
aD:
	if bK == 0 {
		goto C
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eN
	ag = b + 736
	ay = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if ay != 1 {
		goto aI
	}
	cr = *(*float64)(unsafe.Add(a, uint32(ag)))
	cs = float64(0)
	J = base.F64_gt(cr, cs) | base.F64_lt(cr, cs)
p:
	if J == 0 {
		goto C
	}
	goto B
aI:
	aD = *(*float64)(unsafe.Add(a, uint32(ag)))
	if ay&-129 == 67 {
		de = 0
		df = *(*int32)(unsafe.Add(a, _consts[0]))
		dg = *(*int32)(unsafe.Add(a, uint32(df+base.I32_trunc_sat_f64_u(aD))))
		J = base.B2i32(dg != de)
		goto p
	}
	if ay == 4 {
		J = base.F64_ne(aD, float64(0))
		goto p
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto p
D:
	if ac == 72 {
		goto aJ
	}
	if ac != 7 {
		goto aK
	}
	if Y != aa {
		goto b
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+6)))
	if H != dp {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i+-5)))
	if dq != base.I32_trunc_sat_f64_u(v) {
		goto b
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.I32_wrap_i64(ax) != dr {
		goto b
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1))))
	if ds&1 != 0 {
		goto b
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fe
	r = b + 3408
	dt = m.G0
	e = dt - 48
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	gQ = *(*float64)(unsafe.Add(a, uint32(b+528)))
	aW = aV + base.I32_trunc_sat_f64_u(gQ)
	du = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ai = aV + du
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+6)))
	if dv != 0 {
		goto aL
	}
	aX = ai + j*20
	cx = *(*float64)(unsafe.Add(a, uint32(aX)+8))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	if B != 58 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = B
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cx
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = B
	bU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(e))) = bU
	Fn2092(m, e+32, e)
	a = m.M
	ff = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r))) = fg
E:
	m.G0 = e + 48
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fj
aN:
	C = 37
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if bW == 0 {
		q = C
		goto d
	}
	if bW != 7 {
		goto aO
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(gU) == 0 {
		q = C
		goto d
	}
aO:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fG
	a1 = b + 448
	a2 = 74728
	a3 = 8
	bX = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	if bX&-129 == 67 {
		goto aP
	}
	y = 0
f:
	if y != 0 {
		goto aQ
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fM
	a4 = b + 432
	a5 = 86264
	a6 = 23
	bY = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if bY&-129 == 67 {
		goto aR
	}
	L = 0
q:
	if L == 0 {
		goto aS
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fO
	q = C
	goto d
aG:
	bT = 37
	if bS == 0 {
		q = bT
		goto d
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fc
	ah = b + 592
	az = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if az != 1 {
		goto aT
	}
	cv = *(*float64)(unsafe.Add(a, uint32(ah)))
	cw = float64(0)
	K = base.F64_gt(cv, cw) | base.F64_lt(cv, cw)
r:
	if K == 0 {
		k = bT
		l = ck
		goto c
	}
	goto D
aT:
	aE = *(*float64)(unsafe.Add(a, uint32(ah)))
	if az&-129 == 67 {
		dm = 0
		dn = *(*int32)(unsafe.Add(a, _consts[0]))
		do = *(*int32)(unsafe.Add(a, uint32(dn+base.I32_trunc_sat_f64_u(aE))))
		K = base.B2i32(do != dm)
		goto r
	}
	if az == 4 {
		K = base.F64_ne(aE, float64(0))
		goto r
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto r
g:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fE
	goto aN
b:
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fA
	Fn1302(m, b+3408, b+512, b+496)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fC
	goto g
aK:
	if ac&-129 != 67 {
		goto b
	}
	if ax != 1 {
		goto b
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fu
	Fn698(m, b+3408, b+480, b+464)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fw
	goto g
aJ:
	if ax != 1 {
		goto b
	}
	if base.F64_gt(v, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto F
	}
	n = base.I32_trunc_sat_f64_u(v)
aU:
	if 2147483646 < uint32(n) {
		goto G
	}
	if base.F64_ne(v, base.F64_convert_i32_u(n)) != 0 {
		goto G
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(dw) <= uint32(n) {
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(dx) <= uint32(n) {
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dy+n<<3)))
	if p == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(p) {
		goto aV
	}
	aB = 1
	aF = base.F64_reinterpret_i64(p)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aF
	goto g
aL:
	aY = j << 3
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(ai+j+aY&-64))))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fh
	gR = *(*float64)(unsafe.Add(a, uint32(ai+aY+j&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(r))) = gR
	goto E
aM:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(r))) = cx
	goto E
F:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aW
	}
	aZ = 0
aX:
	n = aZ
	goto aU
aW:
	aZ = -1
	goto aX
G:
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fq
	Fn1302(m, b+1200, b+576, b+560)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto g
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aa)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fl
	Fn1096(m, b+3408, b+544, n)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	gT = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	aB = fm
	aF = gT
	goto H
aV:
	if p&4398046511104 == 0 {
		goto aY
	}
	a0 = b + 3408
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	gS = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	aA = fk
	cy = gS
aZ:
	if base.I32_wrap_i64(aA) != 0 {
		aB = aA
		aF = cy
		goto H
	}
	goto h
aY:
	aA = int64(uint64(p)>>43) & 255
	cy = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aZ
aQ:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fW
	q = C
	goto d
aP:
	gV = *(*float64)(unsafe.Add(a, uint32(a1)))
	aj = base.I32_trunc_sat_f64_u(gV)
	if a2 == aj {
		y = 1
		goto f
	}
	dD = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	al = ak + aj
	dE = *(*int32)(unsafe.Add(a, uint32(al)))
	if dE != a3 {
		goto a0
	}
	if bX == 195 {
		goto a1
	}
	dF = Fn2093(m, a2, aj, a3)
	a = m.M
	y = dF
	goto f
a0:
	y = dD
	goto f
a1:
	fH = *(*int64)(unsafe.Add(a, uint32(al+4)))
	fI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	fJ = *(*int64)(unsafe.Add(a, uint32(al+4)))
	fK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	y = base.B2i32(fH == fI) & base.B2i32(fJ == fK)
	goto f
aS:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fU
	Fn232(m, b+3408, l1, b+416, b+400, b+384)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	q = C
	goto d
aR:
	gW = *(*float64)(unsafe.Add(a, uint32(a4)))
	am = base.I32_trunc_sat_f64_u(gW)
	if a5 == am {
		L = 1
		goto q
	}
	dG = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = a7 + am
	dH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if dH != a6 {
		aq = dG
		goto s
	}
	if bY == 195 {
		goto a2
	}
	dI = Fn2093(m, a5, am, a6)
	a = m.M
	L = dI
	goto q
s:
	L = aq
	goto q
a2:
	an = a8 + 4
	ao = a7 + 86268
	ap = 22
a3:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bb = base.B2i32(a9 == ba)
	if a9 != ba {
		aq = bb
		goto s
	}
	bc = 1
	if ap != 0 {
		an = an + bc
		ao = ao + bc
		ap = ap + -1
		goto a3
	}
	aq = bb
	goto s
ad:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f8
	Fn2112(m, b+3408, b+336, 108552, 1264824)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b7
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(s)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b8
	gY = *(*float64)(unsafe.Add(a, uint32(s)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f9
	Fn1301(m, l0, b+320, b+304, b+288)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto al
ae:
	dO = Fn2005(m, bg, bf)
	a = m.M
	z = dO
	goto af
m:
	T = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ag:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
a4:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a5:
	T = base.I64_extend_i32_u(bk) | -2212217395085312
	goto w
ah:
	b2 = 9221120237041090560
	goto ai
I:
	dP = 0
	bi = Fn1983(m, dP, 4)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	as = bi + dQ
	b3 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(g, float64(0))
	if uint64(b3) < 4294967296 {
		goto a6
	}
	bj = 2
a7:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bj
	bk = bi
	goto a5
a6:
	bj = 1
	goto a7
aj:
	b4 = -2243003720663040
	goto ak
x:
	Fn2003(m, 42, 73624)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gI
	goto ax
ao:
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gC
	Fn2112(m, b+3408, b+96, 108552, 1264896)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gD
	Fn1301(m, b+3408, b+80, b+64, b+48)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto aw
ap:
	d4 = Fn2005(m, bo, bn)
	a = m.M
	A = d4
	goto aq
n:
	V = ca<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto z
ar:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto n
	}
a8:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bs = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a9:
	V = base.I64_extend_i32_u(bs) | -2212217395085312
	goto z
as:
	cd = 9221120237041090560
	goto at
J:
	d5 = 0
	bq = Fn1983(m, d5, 4)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bq + d6
	ce = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(h, float64(0))
	if uint64(ce) < 4294967296 {
		goto ba
	}
	br = 2
bb:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = br
	bs = bq
	goto a9
ba:
	br = 1
	goto bb
au:
	cf = -2243003720663040
	goto av
}
func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, b, al, am, an, ao, ap, aq, ar, p, as, at, au, i, av, aw int32
	var ax, B, C, D, q, j, ay, az, aA, h, k, E, aB, F, aC, r int32
	var G, H, aD, aE, I, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, aO int32
	var J, K, f, L, t, aP, aQ, aR, N, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, l int32
	var c, a0, a1, a2, a3, u, a4, a5, v, a6, a7, a8, a9, O, P, Q int64
	var R, S, n, T, U, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, V, bv, bw, bx, by, w int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, W, bI, g, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, X, Y int64
	var b1, Z, b2, b3, b4, b5, b6, b7, b8, b9, ca, aa, o, cb, cc, cd int64
	var ce, cf int64
	var cg, ab, ac, x, ad, ae, af, y, d, e, ch, ci, z, cj, ck, ag float64
	var ah, ai, aj, A float64
	ak = m.G0
	b = ak - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+608)) < 131073 {
		goto j
	}
	Fn475(m, b+608)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	Fn2112(m, b+592, b+432, 89344, 1102104)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ao != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+base.I32_trunc_sat_f64_u(cg))))
	ab = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ab
	x = ab
t:
	ad = float64(0)
	if base.F64_gt(x, ad)|base.F64_lt(x, ad) == 1 {
		goto k
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = float64(0)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	Fn2112(m, b+2656, b+240, 74728, 1102248)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bv
	if base.I32_wrap_i64(V) != 72 {
		goto v
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aK = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(ch))))
	w = 1
	z = base.F64_convert_i32_u(aK)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = z
	bz = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bz != 1 {
		goto l
	}
	if w != 1 {
		goto l
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_lt(cj, z) != 0 {
		goto m
	}
x:
	m.G0 = b + 2672
	return
a:
	return
k:
	av = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if av != 72 {
		goto y
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	Fn2112(m, b+544, b+304, 89344, 1102176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	C = 72
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	q = B * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(ay) <= uint32(j) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = j + D
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(j)>>4)))) = uint8(C)
	h = j
A:
	k = ax + h
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	E = b + 288
	d = *(*float64)(unsafe.Add(a, uint32(E)))
	O = *(*int64)(unsafe.Add(a, uint32(E)+8))
	P = O + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	Q = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(Q) {
		goto C
	}
	R = Q
D:
	n = R
n:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aE + h
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if n == 0 {
		goto E
	}
	T = n
F:
	*(*int64)(unsafe.Add(a, uint32(I+aD)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(h)
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	Fn670(m, b+560, b+272, b+256)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
G:
	if u == 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	p = b + 400
	v = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if v != 1 {
		goto H
	}
	ae = *(*float64)(unsafe.Add(a, uint32(p)))
	af = float64(0)
	i = base.F64_gt(ae, af) | base.F64_lt(ae, af)
d:
	if i == 0 {
		goto b
	}
	goto k
s:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	Fn1309(m, b+576, b+416)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+576))
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = ac
	if 1 < uint64(u+-1) {
		goto G
	}
	x = ac
	goto t
H:
	y = *(*float64)(unsafe.Add(a, uint32(p)))
	if v&-129 == 67 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[0]))
		au = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(y))))
		i = base.B2i32(au != as)
		goto d
	}
	if v == 4 {
		i = base.F64_ne(y, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto d
y:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	Fn2112(m, b+512, b+384, 108552, 1254384)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bk
	Fn2112(m, b+480, b+368, 89344, 1254456)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn1301(m, b+2656, b+352, b+336, b+320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	goto b
z:
	aA = Fn2005(m, D, C)
	a = m.M
	h = aA
	goto A
c:
	n = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto n
B:
	if base.F64_ge(d, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
I:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
J:
	n = base.I64_extend_i32_u(H) | -2212217395085312
	goto n
C:
	R = 9221120237041090560
	goto D
o:
	aB = 0
	F = Fn1983(m, aB, 4)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	r = F + aC
	S = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(S) < 4294967296 {
		goto K
	}
	G = 2
L:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	H = F
	goto J
K:
	G = 1
	goto L
E:
	T = -2243003720663040
	goto F
v:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bx
	Fn1309(m, b+2656, b+224)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	w = by
	z = ci
	goto w
m:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	Fn2112(m, b+2656, b+176, 74728, 1102320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	J = base.I32_wrap_i64(W)
	if J != 72 {
		goto M
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(e)
N:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+544))
	L = base.I32_trunc_sat_f64_u(ck)
	t = s + L
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aP) <= uint32(f) {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aQ) <= uint32(f) {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(s+aR+f<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b1
	if base.I32_wrap_i64(Y) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(L)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	Fn1096(m, b+496, b+64, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
P:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b4
g:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	Fn276(m, b+496, l1, b+48, b+32, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(aa+-1) {
		goto Q
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto h
	}
r:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	e = base.F64_add(e, float64(1))
	goto u
l:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	aM = Fn2107(m, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto x
	}
	goto m
e:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = X
	goto f
M:
	if J&-129 != 67 {
		goto R
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	Fn698(m, b+2656, b+128, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bU
	goto g
p:
	if base.F64_gt(e, float64(0)) != 0 {
		goto S
	}
	K = 0
T:
	f = K
	goto N
S:
	K = -1
	goto T
q:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	Fn1302(m, b+2656, b+96, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bO
	goto g
O:
	if g&4398046511104 != 0 {
		N = b + 2656
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
R:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	Fn1302(m, b+2656, b+160, b+144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	goto g
h:
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	goto r
Q:
	if aa == 0 {
		goto h
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	cb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	if o != 1 {
		goto U
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)))
	aj = float64(0)
	l = base.F64_gt(ai, aj) | base.F64_lt(ai, aj)
i:
	if l != 0 {
		goto r
	}
	goto h
U:
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	if o&-129 == 67 {
		aX = 0
		aY = *(*int32)(unsafe.Add(a, _consts[0]))
		aZ = *(*int32)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(A))))
		l = base.B2i32(aZ != aX)
		goto i
	}
	if o == 4 {
		l = base.F64_ne(A, float64(0))
		goto i
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(A) != 0)
	goto i
}
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, b, at, au, av, aw, ax, ay, z, az, i, h, aA, f, A, B int32
	var aB, l, aC, aD, aE, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO int32
	var r, aP, aQ, aR, n, aS, aT, aU, D, E, F, s, o, aV, aW, aX int32
	var j, p, G, aY, H, aZ, t, I, J, a0, a1, K, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb int32
	var c, bc, bd, L, be, bf, bg, bh, bi, bj, bk, bl, bm, u, N, bn int64
	var bo, k, bp, v, bq, br, O, P, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, Q, R, bF, bG, bH, bI, S, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, T, U, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, V, W, X, Y, Z, b4, b5, w, b6, b7, b8, b9, ca int64
	var cb, aa, ab, ac, ad, ae, af, ag, q, ah, g, ai, aj, ak, cc, al int64
	var am, d, cd, ce, cf, cg, ch, ci, an, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, x, cA, cB, cC, cD, cE, cF, ao, ap, aq, ar, y, e, cG float64
	var cH float64
	_ = az
	as = m.G0
	b = as - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(at-(b+1184)) < 131073 {
		goto h
	}
	Fn475(m, b+1184)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	c = 0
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
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	Fn2112(m, b+1152, b+784, 88528, 1102032)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = be
	if base.I32_wrap_i64(L) != 7 {
		goto i
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.I32_trunc_sat_f64_u(cy) != 0 {
		goto i
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn275(m, l0, l1, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 3232
	return
a:
	return
i:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bm
	Fn2112(m, b+1008, b+768, 88112, 1102392)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = u
	N = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	if base.I32_wrap_i64(u) != 7 {
		goto r
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(cz) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto b
	}
r:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bo
	Fn2112(m, b+1008, b+752, 73776, 1102464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = k
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	x = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if k != 1 {
		goto s
	}
	if base.F64_eq(x, float64(1)) != 0 {
		goto j
	}
	if base.F64_ne(x, float64(5)) != 0 {
		goto c
	}
t:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	Fn2112(m, b+1120, b+704, 88856, 1103832)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if a6 != 7 {
		goto u
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto k
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
k:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ci
	Fn2112(m, b+1008, b+688, 73776, 1103904)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = an
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cj
	if an != 1 {
		goto d
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_ne(cH, float64(1)) != 0 {
		goto d
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	Fn2112(m, b+1104, b+672, 85864, 1103976)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	Fn2112(m, b+1072, b+656, 89424, 1104048)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	Fn248(m, b+1008, b+640, b+624)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cx
	Fn275(m, l0, l1, b+608, b+592, b+576)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
j:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	Fn2112(m, b+1120, b+560, 85864, 1103472)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	Fn2112(m, b+1088, b+544, 89384, 1103544)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	Fn248(m, b+1008, b+528, b+512)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto v
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Q
	R = 4680790324233109504
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = R
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	Fn1098(m, b+1072, b+496, b+480, -381565839, 1103616)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	Fn2112(m, b+1056, b+464, 88096, 1254528)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	C = base.I32_wrap_i64(S)
	switch C + -58 {
	case 0, 9:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto l
	default:
	}
	if C != 195 {
		goto l
	}
w:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	Fn645(m, b+1040, b+448, b+432)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if aK != 58 {
		goto x
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	U = 4680790324233109504
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bV
	Fn639(m, b+1024, b+352, b+336, -381565839, b+320, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
y:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	Fn2112(m, b+1008, b+304, 89400, 1103760)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn1302(m, l3, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(Z+-1) {
		goto z
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto n
	}
o:
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	D = 72
	E = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[3]))))
	s = E * 12
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(aV) <= uint32(o) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = o + F
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(o)>>4)))) = uint8(D)
	j = o
B:
	p = aU + j
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aa = 4645586160934977536
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	G = b + 192
	e = *(*float64)(unsafe.Add(a, uint32(G)))
	ac = *(*int64)(unsafe.Add(a, uint32(G)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto e
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	ae = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ae) {
		goto D
	}
	af = ae
E:
	q = af
p:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = a1 + j
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	if q == 0 {
		goto F
	}
	ah = q
G:
	*(*int64)(unsafe.Add(a, uint32(K+a0)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	ai = 4645586160934977536
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(j)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	Fn241(m, b+1008, b+176, b+160, b+144, b+128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = am
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	Fn752(m, b+848, b+112, b+96, b+80, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	Fn2001(m, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = v
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = br
	O = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	i = b + 736
	h = b + 720
	aA = m.G0
	f = aA - 32
	m.G0 = f
	P = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if P != v {
		goto H
	}
	bs = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cA = *(*float64)(unsafe.Add(a, uint32(i)))
	cB = *(*float64)(unsafe.Add(a, uint32(h)))
	l = base.B2i32(bs == 1) & base.F64_eq(cA, cB)
f:
	m.G0 = f + 32
	if l == 0 {
		goto d
	}
	goto k
s:
	z = base.I32_trunc_sat_f64_u(x)
	az = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto I
	}
	if z == 1 {
		goto j
	}
I:
	if base.I32_wrap_i64(k) != 1 {
		goto c
	}
	if z == 5 {
		goto t
	}
	goto c
H:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = base.I32_wrap_i64(P)
	if B&-129 != 67 {
		goto J
	}
	if A&-129 == 67 {
		bt = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bv
		bw = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = bw
		aB = Fn2095(m, f+16, f)
		a = m.M
		l = aB
		goto f
	}
J:
	if B != A {
		l = 0
		goto f
	}
	cC = *(*float64)(unsafe.Add(a, uint32(i)))
	cD = *(*float64)(unsafe.Add(a, uint32(h)))
	l = base.B2i32(base.I32_trunc_sat_f64_u(cC) == base.I32_trunc_sat_f64_u(cD))
	goto f
v:
	Fn2003(m, 42, 72808)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if S != 1 {
		goto K
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if bN == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		cE = *(*float64)(unsafe.Add(a, uint32(b)+1072))
		cF = *(*float64)(unsafe.Add(a, uint32(b)+1056))
		*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_add(cE, cF)
		goto m
	}
K:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	Fn612(m, b+1040, b+416, b+400)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto m
x:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bZ
	Fn728(m, b+1024, b+384, 88096, b+368, 1103688, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto y
n:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	Fn275(m, l0, l1, b+240, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
z:
	if Z == 0 {
		goto o
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	r = b + 256
	w = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if w != 1 {
		goto L
	}
	aq = *(*float64)(unsafe.Add(a, uint32(r)))
	ar = float64(0)
	n = base.F64_gt(aq, ar) | base.F64_lt(aq, ar)
g:
	if n == 0 {
		goto o
	}
	goto n
L:
	y = *(*float64)(unsafe.Add(a, uint32(r)))
	if w&-129 == 67 {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[0]))
		aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(y))))
		n = base.B2i32(aR != aP)
		goto g
	}
	if w == 4 {
		n = base.F64_ne(y, float64(0))
		goto g
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto g
A:
	aX = Fn2005(m, F, D)
	a = m.M
	j = aX
	goto B
e:
	q = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
C:
	if base.F64_ge(e, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto e
	}
M:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
N:
	q = base.I64_extend_i32_u(J) | -2212217395085312
	goto p
D:
	af = 9221120237041090560
	goto E
q:
	aY = 0
	H = Fn1983(m, aY, 4)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	t = H + aZ
	ag = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(ag) < 4294967296 {
		goto O
	}
	I = 2
P:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I
	J = H
	goto N
O:
	I = 1
	goto P
F:
	ah = -2243003720663040
	goto G
}
func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ar, cQ, b, bc, bd, as, U, cR, cS, cT, cU, o, cV, be, V, bf int32
	var bg, bh, at, W, cW, cX, cY, cZ, e, c0, bi, X, bj, f, au, av int32
	var c1, bk, Y, bl, bm, k, r, c2, c3, c4, bn, bo, Z, bp, c5, K int32
	var bq, aw, x, c6, br, aa, c7, ab, ac, bs, bt, bu, L, ax, bv, bw int32
	var ay, az, bx, by, aA, y, aB, bz, ad, bA, c8, aC, bB, p, c9, da int32
	var bC, z, aD, bD, ae, bE, db, aE, bF, d, dc, dd, de, bG, aF, N int32
	var aG, df, dg, dh, bH, di, bI, c, l, dj, dk, dl, s, aH, bJ, aI int32
	var bK, A, aJ, dm, dn, do, bL, dp, bM, bN, bO, bP, aK, af, g, B int32
	var O, dq, bQ, dr, ds, bR, bS, bT, dt, du, bU, dv, bV, dw, C, dx int32
	var bW, bX, ag, bY, dy, q, P, bZ, dz, Q, aL, b0, D, aM, ah, dA int32
	var dB, dC, b1, dD, b2, ai, b3, dE, aN, b4, aj, b5, n, aO, ak, R int32
	var dF, b6, dG, dH, b7, b8, b9, dI, dJ, ca, dK, cb, dL, dM, dN, cc int32
	var cd, al, ce, dO, S, cf, T, h, aP, cg, aQ, aR, ch, ci, cj, dP int32
	var dQ, dR, aS, dS, ck, cl, cm, cn, co, am, cp, dT, E, cq, F, cr int32
	var G, an, aT, aU, aV, cs, ct, dU, dV, aW int32
	var i, dW, aX, dX, cu, dY, dZ, d0, d1, d2, aY, d3, cv, d4, d5, d6 int64
	var d7, d8, d9, ea, aZ, eb, cw, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, t, cx, cy, cz, ao, en, eo, cA, u, cB, ep, eq, cC, er int64
	var es, et, eu, ev, ew, ex, cD, ey, ez, a0, eA, cE, eB, eC, eD, eE int64
	var eF, eG, eH, eI, eJ, v, cF, cG, cH, ap, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, cI, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, cJ, cK, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var cL, fi, a1, a2, aq, fj, H, j, a3, a4, cM, fk, a5, a6, cN, fl float64
	var fm, a7, fn, w, I, a8, cO, cP, J, a9, fo, ba, bb float64
	ar = 0
	i = 0
	cQ = m.G0
	b = cQ - 912
	m.G0 = b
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
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[3]))))
	as = bc * 12
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
	cR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5])))
	if uint32(cR) <= uint32(U) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4]))) = U + bd
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	cT = 72
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(U)>>4)))) = uint8(cT)
	o = U
G:
	cV = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	V = be + o
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 4
	bf = o + 16
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	base.MemoryFill(m, be+bf, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	cL = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cL
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[3]))))
	at = bg * 12
	W = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	cW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[5])))
	if uint32(cW) <= uint32(W) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4]))) = W + bh
	cX = *(*int32)(unsafe.Add(a, _consts[6]))
	cY = 72
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(W)>>4)))) = uint8(cY)
	e = W
I:
	c0 = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	X = bi + e
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	bj = e + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, bi+bj, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = l2 & 1
	av = au & int32(uint32(l2^-1)>>3)
	if av == 0 {
		x = ar
		goto q
	}
	if f != 72 {
		x = ar
		goto q
	}
	c1 = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	fi = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = bk + base.I32_trunc_sat_f64_u(fi)
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bl < 1 {
		p = c1
		goto b
	}
	bm = 0
	k = bm
	r = bm
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(c2) <= uint32(r) {
		K = k
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(c3) <= uint32(r) {
		K = k
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dW = *(*int64)(unsafe.Add(a, uint32(bk+c4+r<<3)))
	if dW == 0 {
		K = k
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a1 = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a1
	bn = k + 1
	if -1 < k {
		Z = k
		goto K
	}
	if base.F64_gt(a1, float64(0)) != 0 {
		goto L
	}
	bo = 0
M:
	Z = bo
K:
	if bn < k {
		goto N
	}
	bp = bn
O:
	a2 = base.F64_convert_i32_s(r)
	if 2147483646 < uint32(Z) {
		goto r
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(Z)) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a2
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	dX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dX
	Fn2079(m, e, Z, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a2
P:
	K = bp
h:
	bq = r + 1
	if bq < r {
		goto Q
	}
	aw = bq
R:
	if aw < bl {
		k = K
		r = aw
		goto J
	}
	x = K
q:
	if av == 0 {
		p = x
		goto b
	}
	if uint32(f+-92) < 4294967284 {
		p = x
		goto b
	}
	aq = float64(0)
	c6 = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	fj = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = br + base.I32_trunc_sat_f64_u(fj)
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(br+(c7-ab)+-4)))
	if ac < c6 {
		j = aq
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if -1 < bs {
		az = bs
		goto s
	}
	if 83 <= uint32(f) {
		goto S
	}
	L = 1
i:
	ax = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if -1 < ax {
		goto T
	}
	if ac < ab {
		j = aq
		goto c
	}
	H = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ac-ab), base.F64_convert_i32_u(L)))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto t
	}
	ay = base.I32_trunc_sat_f64_s(H)
U:
	if ay < 0 {
		j = aq
		goto c
	}
	az = ay
s:
	j = base.F64_convert_i32_u(az)
c:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aA = base.I32_trunc_sat_f64_s(j)
V:
	if aA < 1 {
		p = x
		goto b
	}
	y = x
	aB = 0
	a3 = float64(0)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a4 = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a4
	if -1 < y {
		ad = y
		goto X
	}
	if base.F64_gt(a4, float64(0)) != 0 {
		goto Y
	}
	bz = 0
Z:
	ad = bz
X:
	bA = y + 1
	if 2147483646 < uint32(ad) {
		goto v
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(ad)) != 0 {
		goto v
	}
	cM = base.F64_convert_i32_u(aB)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cM
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d3
	Fn2079(m, e, ad, b+480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cM
aa:
	if bA < y {
		goto ab
	}
	aC = bA
ac:
	bB = aB + 1
	if aA != bB {
		y = aC
		aB = bB
		a3 = base.F64_add(a3, float64(1))
		goto W
	}
	p = aC
b:
	if au == 0 {
		d = p
		goto j
	}
	if base.B2i32(f == 36)|base.B2i32(f&-129 == 67) == 0 {
		d = p
		goto j
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(da+base.I32_trunc_sat_f64_u(fk))))
	if bC < 1 {
		d = p
		goto j
	}
	z = p
	aD = c9
	a5 = float64(0)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a6 = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a6
	if -1 < z {
		ae = z
		goto ae
	}
	if base.F64_gt(a6, float64(0)) != 0 {
		goto af
	}
	bD = 0
ag:
	ae = bD
ae:
	bE = z + 1
	if 2147483646 < uint32(ae) {
		goto w
	}
	if base.F64_ne(a6, base.F64_convert_i32_u(ae)) != 0 {
		goto w
	}
	cN = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cN
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	eb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eb
	Fn2079(m, e, ae, b+416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cN
ah:
	if bE < z {
		goto ai
	}
	aE = bE
aj:
	bF = aD + 1
	if bC != bF {
		z = aE
		aD = bF
		a5 = base.F64_add(a5, float64(1))
		goto ad
	}
	d = aE
j:
	ej = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ek
	Fn663(m, b+736, b+400)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if dd == 7 {
		goto ak
	}
	if d < 1 {
		F = d
		goto d
	}
	de = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bG + e
	N = de
	aG = bG
al:
	el = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = em
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(df) <= uint32(N) {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(dg) <= uint32(N) {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aG+dh)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
l:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cz
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	Fn1033(m, b+816, b+384, b+368)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eo
	fl = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn2079(m, base.I32_trunc_sat_f64_u(fl), N, b+352)
	a = m.M
	bI = N + 1
	if d != bI {
		N = bI
		aG = aG + 8
		goto al
	}
	F = d
d:
	cr = 0
	if cr < F {
		goto an
	}
	G = cr
ao:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = an + o
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(aU) <= uint32(G) {
		aW = an
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(aV) <= uint32(G) {
		aW = an
		goto x
	}
	if uint32(aU) < uint32(aV) {
		goto ap
	}
	cs = aV
aq:
	ct = (cs - G) << 3
	if ct == 0 {
		goto ar
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	base.MemoryFill(m, an+dU+G<<3, int32(0), ct)
ar:
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = dV
x:
	*(*int32)(unsafe.Add(a, uint32(aW+o))) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = cL
	m.G0 = b + 912
	return
F:
	cU = Fn2005(m, bd, 72)
	a = m.M
	o = cU
	goto G
H:
	cZ = Fn2005(m, bh, 72)
	a = m.M
	e = cZ
	goto I
L:
	bo = -1
	goto M
N:
	bp = 2147483647
	goto O
r:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a2
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cu
	dY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cu
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d2
	Fn660(m, b+848, b+592, b+576, b+560)
	a = m.M
	c5 = m.ExcPending
	if c5 == 0 {
		goto P
	}
a:
	return
Q:
	aw = 2147483647
	goto R
S:
	if !(85 <= uint32(f)) {
		L = 2
		goto i
	}
	if !(87 <= uint32(f)) {
		L = 4
		goto i
	}
	if f == 90 {
		goto as
	}
	bt = 8
at:
	if f == 89 {
		goto au
	}
	bu = bt
av:
	L = bu
	goto i
as:
	bt = 4
	goto at
au:
	bu = 2
	goto av
t:
	if base.F64_lt(H, float64(0)) != 0 {
		goto aw
	}
	bv = 2147483647
ax:
	if base.F64_ne(H, H) != 0 {
		goto ay
	}
	bw = bv
az:
	ay = bw
	goto U
T:
	if ax*L+ab <= ac {
		az = ax
		goto s
	}
	j = aq
	goto c
aw:
	bv = -2147483648
	goto ax
ay:
	bw = 0
	goto az
u:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aA
	}
	bx = 2147483647
aB:
	if base.F64_ne(j, j) != 0 {
		goto aC
	}
	by = bx
aD:
	aA = by
	goto V
aA:
	bx = -2147483648
	goto aB
aC:
	by = 0
	goto aD
Y:
	bz = -1
	goto Z
v:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a3
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cv
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d8
	Fn660(m, b+736, b+528, b+512, b+496)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ea
	goto aa
ab:
	aC = 2147483647
	goto ac
af:
	bD = -1
	goto ag
w:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a5
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cw
	ec = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	eg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eg
	Fn660(m, b+736, b+464, b+448, b+432)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ei
	goto ah
ai:
	aE = 2147483647
	goto aj
ak:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fm = *(*float64)(unsafe.Add(a, uint32(b)+736))
	l = c + base.I32_trunc_sat_f64_u(fm)
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if dj != 0 {
		goto aE
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	s = dk
aF:
	aH = int32(uint32(l2)>>2) & 1
	if av != 0 {
		goto aG
	}
	Q = d
m:
	if 1 <= Q {
		goto aH
	}
	aj = 0
aI:
	if au == 0 {
		T = aj
		goto y
	}
	if s < 1 {
		T = aj
		goto y
	}
	b5 = l + 12
	n = aj
	aO = c + 8
	ak = 0
aJ:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if R != 0 {
		goto aK
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = c + dF + ak*20
	b8 = b6 + 18
	b9 = b6
aL:
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(b8))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cI
	dI = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dI)
	if cI == 5 {
		S = n
		goto n
	}
	if aH == 0 {
		goto aM
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[33]))
	if R != 0 {
		goto aN
	}
	ca = b5
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if R != 0 {
		goto aP
	}
	cb = 20
aQ:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c+dK+ak*cb+16))))
	if dL&4 == 0 {
		S = n
		goto n
	}
aM:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eT
	dM = Fn803(m, b+128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != -1 {
		S = n
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	ba = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ba
	cc = n + 1
	if -1 < n {
		al = n
		goto aR
	}
	if base.F64_gt(ba, float64(0)) != 0 {
		goto aS
	}
	cd = 0
aT:
	al = cd
aR:
	if cc < n {
		goto aU
	}
	ce = cc
aV:
	if 2147483646 < uint32(al) {
		goto z
	}
	if base.F64_ne(ba, base.F64_convert_i32_u(al)) != 0 {
		goto z
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	Fn2079(m, o, al, b+64)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eX
aW:
	S = ce
n:
	cf = ak + 1
	if s != cf {
		n = S
		aO = aO + 12
		ak = cf
		goto aJ
	}
	T = S
y:
	if l2&2 == 0 {
		F = T
		goto d
	}
	if s < 1 {
		F = T
		goto d
	}
	h = T
	aP = 0
	cg = s
	aQ = c
	aR = c + 18
aX:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if ch != 0 {
		goto aY
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cj = aR + ci
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(cj))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	dP = *(*int32)(unsafe.Add(a, uint32(cj+-14)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dP)
	if cJ != 5 {
		E = h
		goto e
	}
	ck = c + ci + aP*20
aZ:
	cl = 16
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ck+cl))))
	if cm&cl != 0 {
		E = h
		goto e
	}
	if aH == 0 {
		goto a0
	}
	if cm&4 == 0 {
		E = h
		goto e
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	bb = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bb
	cn = h + 1
	if -1 < h {
		am = h
		goto a1
	}
	if base.F64_gt(bb, float64(0)) != 0 {
		goto a2
	}
	co = 0
a3:
	am = co
a1:
	if cn < h {
		goto a4
	}
	cp = cn
a5:
	if 2147483646 < uint32(am) {
		goto A
	}
	if base.F64_ne(bb, base.F64_convert_i32_u(am)) != 0 {
		goto A
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = e7
	Fn2079(m, o, am, b)
	a = m.M
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e9
a6:
	E = cp
e:
	cq = cg + -1
	if cq != 0 {
		h = E
		aP = aP + 1
		cg = cq
		aQ = aQ + 12
		aR = aR + 20
		goto aX
	}
	F = E
	goto d
k:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cx
	goto l
am:
	if t&4398046511104 != 0 {
		bH = b + 736
		*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
aE:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	s = dl
	goto aF
aG:
	if d != 0 {
		goto a7
	}
	w = float64(0)
a8:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bO = base.I32_trunc_sat_f64_s(w)
a9:
	if 1 <= s {
		goto ba
	}
	Q = d
	goto m
a7:
	bJ = -1
	aI = d + bJ
	a7 = base.F64_convert_i32_s(aI)
	if bJ < aI {
		A = aI
		goto bb
	}
	if base.F64_gt(a7, float64(0)) != 0 {
		goto bc
	}
	bK = 0
bd:
	A = bK
bb:
	if 2147483646 < uint32(A) {
		goto C
	}
	if base.F64_ne(a7, base.F64_convert_i32_u(A)) != 0 {
		goto C
	}
	aJ = c + e
	dm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dm) <= uint32(A) {
		goto be
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(A) < uint32(dn) {
		goto bf
	}
be:
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cA
f:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eq
bg:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ex
	fn = *(*float64)(unsafe.Add(a, uint32(b)+864))
	w = fn
	goto a8
bc:
	bK = -1
	goto bd
C:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a7
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cC
	er = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	et = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = et
	Fn657(m, b+736, b+336, b+320)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ev
	goto bg
bf:
	do = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+do+A<<3)))
	if u == 0 {
		cB = 0
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = cB
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
		goto f
	}
	if u&4398046511104 != 0 {
		bL = b + 736
		*(*int64)(unsafe.Add(a, uint32(bL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
B:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bh
	}
	bM = 2147483647
bi:
	if base.F64_ne(w, w) != 0 {
		goto bj
	}
	bN = bM
bk:
	bO = bN
	goto a9
bh:
	bM = -2147483648
	goto bi
bj:
	bN = 0
	goto bk
ba:
	bP = l + 12
	aK = c + 8
	af = 0
	g = d
	I = float64(1)
	B = bO
bl:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if O != 0 {
		goto bm
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = c + dq + af*20
	bS = bQ + 18
	bT = bQ
bn:
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(bS))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	dt = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dt)
	if cD == 5 {
		q = g
		J = I
		P = B
		goto g
	}
	if aH == 0 {
		goto bo
	}
	du = *(*int32)(unsafe.Add(a, _consts[33]))
	if O != 0 {
		goto bp
	}
	bU = bP
bq:
	dv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if O != 0 {
		goto br
	}
	bV = 20
bs:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c+dv+af*bV+16))))
	if dw&4 == 0 {
		q = g
		J = I
		P = B
		goto g
	}
bo:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ez
	C = Fn803(m, b+304)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if C == -1 {
		q = g
		J = I
		P = B
		goto g
	}
	if base.B2i32(f == 36)&base.B2i32(C < d) != 0 {
		q = g
		J = I
		P = B
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a8 = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a8
	bW = g + 1
	if -1 < g {
		ag = g
		goto bt
	}
	if base.F64_gt(a8, float64(0)) != 0 {
		goto bu
	}
	bX = 0
bv:
	ag = bX
bt:
	if bW < g {
		goto bw
	}
	bY = bW
bx:
	if C < B {
		goto by
	}
	cO = I
bz:
	if 2147483646 < uint32(ag) {
		goto D
	}
	if base.F64_ne(a8, base.F64_convert_i32_u(ag)) != 0 {
		goto D
	}
	cP = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cP
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	eA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eA
	Fn2079(m, e, ag, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cP
bA:
	q = bY
	J = cO
	P = C
g:
	bZ = af + 1
	if s != bZ {
		aK = aK + 12
		af = bZ
		g = q
		I = J
		B = P
		goto bl
	}
	if base.F64_ne(J, float64(0)) != 0 {
		Q = q
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+e)+4))
	Fn452(m, c+dz, q, 8, 2)
	a = m.M
	Q = q
	goto m
bm:
	dr = *(*int32)(unsafe.Add(a, _consts[33]))
	ds = *(*int32)(unsafe.Add(a, uint32(c+dr+O*24)+8))
	bR = aK + ds
	bS = bR + 9
	bT = bR
	goto bn
bp:
	bU = c + du + O*24 + 8
	goto bq
br:
	bV = 12
	goto bs
bu:
	bX = -1
	goto bv
bw:
	bY = 2147483647
	goto bx
by:
	cO = float64(0)
	goto bz
D:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_s(C)
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cE
	eB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eF
	Fn660(m, b+736, b+288, b+272, b+256)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eH
	goto bA
aH:
	aL = c + e
	b0 = 0
	D = b0
	aM = c
	ah = b0
bB:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	a9 = base.F64_convert_i32_s(D)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a9
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(dA) <= uint32(ah) {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(dB) <= uint32(ah) {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	v = *(*int64)(unsafe.Add(a, uint32(aM+dC)))
	if v == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(v) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
p:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cH
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	Fn1033(m, b+800, b+224, b+208)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if -1 < D {
		ai = D
		goto bD
	}
	if base.F64_gt(a9, float64(0)) != 0 {
		goto bE
	}
	b2 = 0
bF:
	ai = b2
bD:
	b3 = D + 1
	if 2147483646 < uint32(ai) {
		goto E
	}
	if base.F64_ne(a9, base.F64_convert_i32_u(ai)) != 0 {
		goto E
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eL
	Fn2079(m, base.I32_trunc_sat_f64_u(fo), ai, b+144)
	a = m.M
bG:
	if b3 < D {
		goto bH
	}
	aN = b3
bI:
	b4 = ah + 1
	if Q != b4 {
		D = aN
		aM = aM + 8
		ah = b4
		goto bB
	}
	aj = aN
	goto aI
o:
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cF
	goto p
bC:
	if v&4398046511104 != 0 {
		b1 = b + 736
		*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto p
bE:
	b2 = -1
	goto bF
E:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eR
	Fn660(m, b+736, b+192, b+176, b+160)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bG
bH:
	aN = 2147483647
	goto bI
aK:
	dG = *(*int32)(unsafe.Add(a, _consts[33]))
	dH = *(*int32)(unsafe.Add(a, uint32(c+dG+R*24)+8))
	b7 = aO + dH
	b8 = b7 + 9
	b9 = b7
	goto aL
aN:
	ca = c + dJ + R*24 + 8
	goto aO
aP:
	cb = 12
	goto aQ
aS:
	cd = -1
	goto aT
aU:
	ce = 2147483647
	goto aV
z:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	Fn660(m, b+736, b+112, b+96, b+80)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e5
	goto aW
aY:
	dQ = *(*int32)(unsafe.Add(a, _consts[33]))
	dR = *(*int32)(unsafe.Add(a, uint32(c+dQ+ch*24)+8))
	aS = aQ + dR
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(aS+17))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	dS = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dS)
	if cK != 5 {
		E = h
		goto e
	}
	ck = aS
	goto aZ
a2:
	co = -1
	goto a3
a4:
	cp = 2147483647
	goto a5
A:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ff
	Fn660(m, b+736, b+48, b+32, b+16)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fh
	goto a6
an:
	G = F
	goto ao
ap:
	cs = aU
	goto aq
}
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, q, au, av, dm, dn, do, aw, dp, dq, dr, ds, dt, du, dv, t int64
	var dw, ax, ay, dx, dy, R, az, u, dz, dA, dB, dC, v, aA, aB, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, S, aC, aD, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, aE, aF, aG, aH, aI, w, dW, dX, dY, dZ, aJ int64
	var d0, d1, d2, d3, d4, aK, aL, aM, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, T, ee, ef, aN, n, aO, aP, aQ, aR, aS, eg, eh, aT, ei, ej int64
	var ek, el, em, en, aU, aV, aW, aX, aY, x, aZ, eo, ep, a0, a1, a2 int64
	var a3, a4, y, a5, a6, a7, eq, er, es, et, eu, ev, ew, ex, a8, a9 int64
	var ba, bb, bc, z, bd, be, bf, bg, bh, ey, ez, eA, eB, bi, eC, eD int64
	var bj, eE, eF, eG, eH, eI, eJ, bk, bl, bm, bn, bo, A, bp, eK, eL int64
	var bq, br, bs, bt, bu, B, bv, eM, eN, bw, bx, by, bz, bA, C, bB int64
	var eO, bC, bD, eP, eQ, eR, eS, eT, bE, bF, eU, eV, eW, U, eX, eY int64
	var eZ, e0 int64
	var e1, b, d, bG, e2, e3, V, bH, e4, bI, D, e5, e6, bJ, e7, bK int32
	var e8, W, bL, X, bM, bN, bO, e9, bP, bQ, E, Y, bR, fa, Z, fb int32
	var fc, fd, fe, ff, bS, bT, l, bU, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, bV, bW, bX, bY, aa, F, fp, fq, fr, bZ, fs, ft, ab, b0, fu int32
	var fv, fw, b1, b2, b3, ac, G, fx, fy, fz, b4, fA, ad, b5, b6, fB int32
	var H, fC, b7, b8, b9, fD, fE, fF, ca, cb, cc, cd, fG, ae, ce, cf int32
	var fH, fI, fJ, fK, cg, ch, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var ci, cj, fV, fW, fX, fY, ck, af, fZ, f0, f1, cl, cm, cn, co, ag int32
	var I, f2, f3, f4, cp, f5, r, ah, f6, c, cq, f7, cr, ai, f8, f9 int32
	var ga, gb, gc, gd, ge, cs, gf, ct, cu, aj, J, gg, gh, gi, gj, K int32
	var gk, gl, L, cv, cw, cx, gm, gn, ak, cy, gp, cz, gq, al, cA, cB int32
	var cC, cD, gr, cE, gs, am, cF, cG, cH, cI, gt, cJ, cK, an, N, gu int32
	var gv, gw, gx, O, gy, gz, P, cL, cM, cN, gA, gB, s, cO, gC, cP int32
	var gD, ao, cQ, cR, cS, gE, gF, cT, gG, gH, gI, gJ, gK, gL, gM, ap int32
	var cU, gN, cV, gO, aq, cW, cX, cY, cZ, gP, c0, gQ, ar, c1, c2, c3 int32
	var c4, gR, c5, gS, as, c6, c7, c8, Q, gT, gU, gV, c9, gW, gX, da int32
	var gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var db, g6, at, g7, dc, g8, g9, dd, de, df, p, dg, dh, o, ha, hb float64
	var hc, di, hd, he, hf, e, f, g, hg, h, i, j, dj, dk, dl float64
	_, _, _, _, _, _ = fg, fu, fv, fI, fM, fX
	k = 0
	e1 = m.G0
	b = e1 - 1392
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = d & 31
	db = *(*float64)(unsafe.Add(a, uint32(l1)))
	if d != 72 {
		goto L
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[0]))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+base.I32_trunc_sat_f64_u(db))+12))
	l = e3
b:
	bU = int32(1) << (uint(bG^16) % 32)
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[36]))
	fi = *(*int32)(unsafe.Add(a, _consts[37]))
	if fh != fi {
		goto c
	}
	if l != 0 {
		goto c
	}
	fj = 0
	fk = *(*int32)(unsafe.Add(a, _consts[38]))
	if fk&bU == fj {
		goto c
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = au
	av = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = av
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	Fn672(m, b+1264, b+1040, b+1024, -1793307432)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if d != 81 {
		goto c
	}
	do = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	fm = *(*int32)(unsafe.Add(a, _consts[39]))
	if fm != 0 {
		bV = 62472
		goto M
	}
	fn = Fn1000(m)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bV = fn
M:
	if do != 6 {
		goto c
	}
	if bV != base.I32_trunc_sat_f64_u(g7) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 4678818899884507136
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	bX = 81
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[3]))))
	aa = bW * 12
	F = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	if uint32(fp) <= uint32(F) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = F + bY
	fq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fq+int32(uint32(F)>>4)))) = uint8(bX)
	bZ = F
O:
	dc = base.F64_convert_i32_u(bZ)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dc
	aw = 81
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dv
	Fn730(m, b+1360, b+64, b+48, b+32, b+16)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
	*(*float64)(unsafe.Add(a, uint32(l0))) = dc
	t = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b))) = dw
	if t != 1 {
		goto P
	}
d:
	m.G0 = b + 1392
	return
L:
	V = 0
	bH = *(*int32)(unsafe.Add(a, _consts[41]))
	if bH == V {
		l = V
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&28)+uint32(_consts[42])))
	if int32(uint32(e4)>>(uint(bG)%32))&1 == 0 {
		l = V
		goto b
	}
	bI = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	e5 = *(*int32)(unsafe.Add(a, uint32(D+bH)))
	if e5 == bI {
		l = bI
		goto b
	}
	e6 = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[43]))
	if bJ != 0 {
		bK = bJ
		goto Q
	}
	Fn1190(m, b+1376)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, _consts[43]))
	bK = e7
Q:
	e8 = *(*int32)(unsafe.Add(a, _consts[44]))
	W = base.I32_trunc_sat_f64_u(db)
	bL = 2147483647
	if uint32(W) < uint32(bL) {
		goto R
	}
	X = bL
S:
	bM = (int32(uint32(X)>>16) ^ X) * 2146121005
	bN = (e8 + -1) & (int32(uint32(bM)>>15) ^ d ^ bM)
	bO = *(*int32)(unsafe.Add(a, uint32(D+bK+bN<<2)))
	if bO == 0 {
		l = e6
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[41]))
	bP = bO
	bQ = bN
	E = e9
T:
	Y = D + E + bP<<4
	q = *(*int64)(unsafe.Add(a, uint32(Y+-8)))
	if 18444492273895866367 < uint64(q) {
		goto U
	}
	at = base.F64_reinterpret_i64(q)
	Z = E
q:
	if base.I32_trunc_sat_f64_u(at) != W {
		goto r
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(Y+4))))
	if d != fb {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = fc
	goto b
R:
	X = W
	goto S
V:
	l = fd
	goto b
U:
	if q&4398046511104 != 0 {
		bR = b + 1376
		*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		fa = *(*int32)(unsafe.Add(a, _consts[41]))
		g6 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
		at = g6
		Z = fa
		goto q
	}
	at = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	Z = E
	goto q
r:
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[43]))
	ff = *(*int32)(unsafe.Add(a, _consts[44]))
	bS = (ff + -1) & (bQ + 1)
	bT = *(*int32)(unsafe.Add(a, uint32(D+fe+bS<<2)))
	if bT != 0 {
		bP = bT
		bQ = bS
		E = Z
		goto T
	}
	goto V
s:
	Fn2003(m, 42, 38104)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2003(m, 42, 38048)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2003(m, 42, 38000)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2003(m, 42, 36784)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn2003(m, 42, 37952)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2003(m, 42, 37816)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn2003(m, 42, 37816)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2003(m, 42, 37848)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ay
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ay
	Fn672(m, b+1376, b+1008, b+992, -1793307432)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = R
	az = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	ab = base.I32_trunc_sat_f64_u(g8)
	u = R & 4294967295
	if u != 0 {
		goto ac
	}
	if ab == 0 {
		goto t
	}
ac:
	b0 = base.I32_wrap_i64(u)
	if b0&-129 == 67 {
		goto g
	}
	if b0 < 6 {
		goto g
	}
	if base.B2i32(u == 7)&base.B2i32(ab == 0) != 0 {
		goto g
	}
	fu = 8
	*(*int64)(unsafe.Add(a, _consts[45])) = 2
	fv = 0
	*(*int64)(unsafe.Add(a, _consts[46])) = 0
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dA
	dB = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dB
	dC = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dC
	Fn657(m, b+1376, b+976, b+960)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aA
	if v == 0 {
		goto t
	}
	if v != 7 {
		goto u
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(g9) != 0 {
		goto u
	}
t:
	if d != 81 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 4678818899884507136
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	b2 = 81
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[3]))))
	ac = b1 * 12
	G = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	fx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	if uint32(fx) <= uint32(G) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4]))) = G + b3
	fy = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(G)>>4)))) = uint8(b2)
	b4 = G
ae:
	dd = base.F64_convert_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dd
	aB = 81
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	Fn730(m, b+1360, b+144, b+128, b+112, b+96)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
	*(*float64)(unsafe.Add(a, uint32(l0))) = dd
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	S = *(*int64)(unsafe.Add(a, uint32(b+80)+8))
	if S != 1 {
		goto af
	}
h:
	goto d
a:
	return
N:
	fr = Fn2005(m, bY, bX)
	a = m.M
	bZ = fr
	goto O
P:
	if t&-129 == 67 {
		goto d
	}
	if t != 4 {
		goto d
	}
	goto d
u:
	ad = base.B2i32(l == 0)
	de = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	df = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if aD != 1 {
		goto ag
	}
	if base.B2i32(aC != 1)|base.F64_ne(de, df) != 0 {
		goto e
	}
	H = ad
i:
	fC = 0
	p = *(*float64)(unsafe.Add(a, _consts[46]))
	if base.F64_gt(p, float64(-2.147483649e+09)) == fC {
		goto v
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto v
	}
	b9 = base.I32_trunc_sat_f64_s(p)
ah:
	if d != 81 {
		o = float64(0)
		goto ai
	}
	fD = *(*int32)(unsafe.Add(a, _consts[39]))
	if fD != 0 {
		ca = 62472
		goto aj
	}
	fE = Fn1000(m)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ca = fE
aj:
	if ca == ab {
		goto ak
	}
	dg = float64(0)
al:
	if u == 6 {
		goto am
	}
	dh = float64(0)
an:
	o = dh
ai:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cd = base.I32_trunc_sat_f64_s(o)
ao:
	if H&b9&cd == 0 {
		goto ap
	}
	Fn1040(m, b+1376, d)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dR
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ce = ae + base.I32_trunc_sat_f64_u(ha)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+4)))
	if cf&16 != 0 {
		goto aq
	}
	fH = cf | 16
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(fH)
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = fJ + 1
aq:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dT
	Fn663(m, b+1376, b+912)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dV
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	cg = ae + base.I32_trunc_sat_f64_u(hb)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+4)))
	if ch&16 != 0 {
		goto ar
	}
	fL = ch | 16
	*(*uint8)(unsafe.Add(a, uint32(cg)+4)) = uint8(fL)
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = fN + 1
ar:
	fO = *(*int32)(unsafe.Add(a, _consts[49]))
	if fO != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 1
	aE = 4678816700861251584
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aE
	aF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aG
	Fn663(m, b+1376, b+896)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aH
	aI = 4679434626396061696
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aI
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = w
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dX
	dY = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dZ
	Fn959(m, b+1312, b+880, b+864, b+848, b+832, 3)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4644477853214179328
	fR = Fn997(m)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(fR)
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aJ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d4
	Fn725(m, b+1280, b+816, b+800, b+784, 0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
as:
	aK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aK
	aL = 4678816700861251584
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	Fn663(m, b+1216, b+768)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ci = ae + base.I32_trunc_sat_f64_u(hc)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	if cj&16 == 0 {
		goto at
	}
	fV = *(*int32)(unsafe.Add(a, _consts[37]))
	af = fV
au:
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = af
	f1 = *(*int32)(unsafe.Add(a, _consts[38]))
	if f0 == af {
		goto av
	}
	cl = fZ
aw:
	*(*int32)(unsafe.Add(a, _consts[38])) = int32(int64(bU) | int64(cl))
	if d != 81 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 4678818899884507136
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	cn = 81
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[3]))))
	ag = cm * 12
	I = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	if uint32(f2) <= uint32(I) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4]))) = I + co
	f3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(f3+int32(uint32(I)>>4)))) = uint8(cn)
	cp = I
ay:
	di = base.F64_convert_i32_u(cp)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = di
	aM = 81
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aM
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eb
	Fn730(m, b+1360, b+752, b+736, b+720, b+704)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 81
	*(*float64)(unsafe.Add(a, uint32(l0))) = di
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ed
	T = *(*int64)(unsafe.Add(a, uint32(b+688)+8))
	if T != 1 {
		goto az
	}
j:
	goto d
ad:
	fz = Fn2005(m, b3, b2)
	a = m.M
	b4 = fz
	goto ae
af:
	if S&-129 == 67 {
		goto h
	}
	if S != 4 {
		goto h
	}
	goto h
e:
	H = 0
	goto i
ag:
	b5 = base.I32_wrap_i64(aC)
	b6 = base.I32_wrap_i64(aD)
	if b6&-129 != 67 {
		goto aA
	}
	if b5&-129 == 67 {
		goto aB
	}
aA:
	if b6 != b5 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(de) != base.I32_trunc_sat_f64_u(df) {
		goto e
	}
	H = ad
	goto i
aB:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dP
	fB = Fn2095(m, b+944, b+928)
	a = m.M
	if fB != 0 {
		H = ad
		goto i
	}
	goto e
v:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aC
	}
	b7 = 2147483647
aD:
	if base.F64_ne(p, p) != 0 {
		goto aE
	}
	b8 = b7
aF:
	b9 = b8
	goto ah
aC:
	b7 = -2147483648
	goto aD
aE:
	b8 = 0
	goto aF
ak:
	dg = float64(1)
	goto al
am:
	dh = dg
	goto an
w:
	if base.F64_lt(o, float64(0)) != 0 {
		goto aG
	}
	cb = 2147483647
aH:
	if base.F64_ne(o, o) != 0 {
		goto aI
	}
	cc = cb
aJ:
	cd = cc
	goto ao
aG:
	cb = -2147483648
	goto aH
aI:
	cc = 0
	goto aJ
ap:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ef
	r = b + 1376
	ah = b + 672
	f6 = m.G0
	c = f6 - 48
	m.G0 = c
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if cq == 6 {
		goto aK
	}
	if cq != 33 {
		goto aL
	}
	f7 = 0
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	hd = *(*float64)(unsafe.Add(a, uint32(ah)))
	ai = cr + base.I32_trunc_sat_f64_u(hd)
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f8 == f7 {
		goto aM
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if f9 != 0 {
		goto aN
	}
aM:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aN
f:
	aP = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	Fn1041(m, r, c)
	a = m.M
x:
	m.G0 = c + 48
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.F64_eq(hf, float64(0)) != 0 {
		goto Z
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aR == 1 {
		goto aO
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cs = b + 1264
	gf = 4
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[3]))))
	aj = ct * 12
	J = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4])))
	gg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	if uint32(gg) <= uint32(J) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[4]))) = J + cu
	gh = *(*int32)(unsafe.Add(a, _consts[6]))
	gi = 7
	*(*uint8)(unsafe.Add(a, uint32(gh+int32(uint32(J)>>4)))) = uint8(gi)
	K = J
aQ:
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cs))) = base.F64_convert_i32_u(K)
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	L = gl + K
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(gf)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(gk)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 65536
	cv = K + 16
	cw = 2147483647
	if uint32(cv) < uint32(cw) {
		goto aR
	}
	cx = cw
aS:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cx
	if ge != 0 {
		goto aT
	}
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aS
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eh
	aT = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	Fn672(m, b+1216, b+544, b+528, 132808088)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = el
	Fn682(m, b+1376, b+512, b+496)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[51]))) = 2
	*(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[52]))) = 4506485845393408
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = en
	cy = b + 480
	e = *(*float64)(unsafe.Add(a, uint32(cy)))
	aU = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto k
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aU
	}
	aW = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aW) {
		goto aV
	}
	aX = aW
aW:
	x = aX
y:
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[52]))) = 1
	if x == 0 {
		goto aX
	}
	aZ = x
aY:
	*(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[53]))) = aZ
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ep
	cD = b + 464
	f = *(*float64)(unsafe.Add(a, uint32(cD)))
	a0 = *(*int64)(unsafe.Add(a, uint32(cD)+8))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto l
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aZ
	}
	a2 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(a2) {
		goto a0
	}
	a3 = a2
a1:
	y = a3
z:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[52]))) = 2
	if y == 0 {
		goto a2
	}
	a5 = y
a3:
	*(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[54]))) = a5
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[52]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 4697257228845973504
	Q = b + 1104
a4:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 72
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eO
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	eQ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eR
	Fn1948(m, b+1200, b+448, b+432, b+416, b+400)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eT
	gU = Fn731(m, b+384)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	c9 = gU
a5:
	dj = base.F64_convert_i32_u(c9)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dj
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bE
	if aR != bE {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dj
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eW
	gW = Fn2106(m, b+208, b+192)
	a = m.M
	if gW == -1 {
		goto W
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	gX = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if uint32(gX+-87) < 2 {
		goto a7
	}
	dk = float64(0)
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dk
	if uint32(d+-87) < 2 {
		goto a9
	}
	dl = float64(0)
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dl
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = U
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eY
	da = Fn2108(m, b+176, b+160)
	a = m.M
	if da != 2 {
		goto bb
	}
	goto s
at:
	fW = cj | 16
	*(*uint8)(unsafe.Add(a, uint32(ci)+4)) = uint8(fW)
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[37]))
	ck = fY + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = ck
	af = ck
	goto au
av:
	cl = f1
	goto aw
ax:
	f4 = Fn2005(m, co, cn)
	a = m.M
	cp = f4
	goto ay
az:
	if T&-129 == 67 {
		goto j
	}
	if T != 4 {
		goto j
	}
	goto j
aK:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	he = *(*float64)(unsafe.Add(a, uint32(ah)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb+base.I32_trunc_sat_f64_u(he))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[55]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(gd)>>4) & 1)
	goto x
aL:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto x
aN:
	ga = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	n = *(*int64)(unsafe.Add(a, uint32(cr+ga)))
	if n == 0 {
		aO = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aO
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aO
		goto f
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto f
	}
	if n&4398046511104 != 0 {
		Fn1984(m, c+32, n)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
aT:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bi
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eD
	bj = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	Fn672(m, b+1216, b+656, b+640, 132808088)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eH
	Fn682(m, b+1376, b+624, b+608)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[56]))) = 3
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[57]))) = 4506623284346880
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eJ
	cU = b + 592
	h = *(*float64)(unsafe.Add(a, uint32(cU)))
	bk = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto m
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bc
	}
	bm = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bm) {
		goto bd
	}
	bn = bm
be:
	A = bn
A:
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[57]))) = 1
	if A == 0 {
		goto bf
	}
	bp = A
bg:
	*(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[58]))) = bp
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eL
	cZ = b + 576
	i = *(*float64)(unsafe.Add(a, uint32(cZ)))
	bq = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	br = bq + -1
	if 3 < uint64(br) {
		goto n
	}
	switch base.I32_wrap_i64(br) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bh
	}
	bs = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bs) {
		goto bi
	}
	bt = bs
bj:
	B = bt
B:
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[57]))) = 2
	if B == 0 {
		goto bk
	}
	bv = B
bl:
	*(*int64)(unsafe.Add(a, uint32(c3)+uint32(_consts[59]))) = bv
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eN
	c4 = b + 560
	j = *(*float64)(unsafe.Add(a, uint32(c4)))
	bw = *(*int64)(unsafe.Add(a, uint32(c4)+8))
	bx = bw + -1
	if 3 < uint64(bx) {
		goto o
	}
	switch base.I32_wrap_i64(bx) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bm
	}
	by = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(by) {
		goto bn
	}
	bz = by
bo:
	C = bz
C:
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[57]))) = 3
	if C == 0 {
		goto bp
	}
	bB = C
bq:
	*(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[60]))) = bB
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[57]))) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4697257366284926976
	Q = b + 1072
	goto a4
aO:
	cI = b + 1264
	gt = 4
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[3]))))
	an = cJ * 12
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	gu = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	if uint32(gu) <= uint32(N) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4]))) = N + cK
	gv = *(*int32)(unsafe.Add(a, _consts[6]))
	gw = 7
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(N)>>4)))) = uint8(gw)
	O = N
bs:
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cI))) = base.F64_convert_i32_u(O)
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[0]))
	P = gz + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(gt)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(gy)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	cL = O + 16
	cM = 2147483647
	if uint32(cL) < uint32(cM) {
		goto bt
	}
	cN = cM
bu:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cN
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a6
	a7 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = er
	Fn672(m, b+1216, b+368, b+352, 132808088)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ev
	Fn682(m, b+1376, b+336, b+320)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61]))) = 2
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[62]))) = 4506348406439936
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ex
	cO = b + 304
	g = *(*float64)(unsafe.Add(a, uint32(cO)))
	a8 = *(*int64)(unsafe.Add(a, uint32(cO)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto p
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bv
	}
	ba = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ba) {
		goto bw
	}
	bb = ba
bx:
	z = bb
D:
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[62]))) = 1
	if z == 0 {
		goto by
	}
	bd = z
bz:
	*(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[63]))) = bd
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62]))) = 1
	be = 4697257091407020032
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = be
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	Fn1948(m, b+1200, b+288, b+272, b+256, b+240)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if uint32(gF+-92) <= 4294967283 {
		goto Y
	}
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cT = s + base.I32_trunc_sat_f64_u(hg)
	gG = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(gG-gH+s)))
	if gI&2147483647 == 2147483646 {
		goto X
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eB
	gJ = Fn731(m, b+224)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	c9 = gJ
	goto a5
aP:
	gj = Fn2005(m, cu, 7)
	a = m.M
	K = gj
	goto aQ
aR:
	cx = cv
	goto aS
k:
	x = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto y
aU:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto k
	}
bA:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	cB = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
bB:
	x = base.I64_extend_i32_u(cB) | -2212217395085312
	goto y
aV:
	aX = 9221120237041090560
	goto aW
E:
	gp = 0
	cz = Fn1983(m, gp, 4)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	al = cz + gq
	aY = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(e, float64(0))
	if uint64(aY) < 4294967296 {
		goto bC
	}
	cA = 2
bD:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cA
	cB = cz
	goto bB
bC:
	cA = 1
	goto bD
aX:
	aZ = -2243003720663040
	goto aY
l:
	y = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto z
aZ:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bE
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto l
	}
bE:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bF:
	y = base.I64_extend_i32_u(cG) | -2212217395085312
	goto z
a0:
	a3 = 9221120237041090560
	goto a1
F:
	gr = 0
	cE = Fn1983(m, gr, 4)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	am = cE + gs
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(am))) = base.F64_lt(f, float64(0))
	if uint64(a4) < 4294967296 {
		goto bG
	}
	cF = 2
bH:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cF
	cG = cE
	goto bF
bG:
	cF = 1
	goto bH
a2:
	a5 = -2243003720663040
	goto a3
br:
	gx = Fn2005(m, cK, 7)
	a = m.M
	O = gx
	goto bs
bt:
	cN = cL
	goto bu
p:
	z = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto D
bv:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto p
	}
bI:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	cR = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bJ:
	z = base.I64_extend_i32_u(cR) | -2212217395085312
	goto D
bw:
	bb = 9221120237041090560
	goto bx
G:
	gC = 0
	cP = Fn1983(m, gC, 4)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = cP + gD
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(g, float64(0))
	if uint64(bc) < 4294967296 {
		goto bK
	}
	cQ = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cQ
	cR = cP
	goto bJ
bK:
	cQ = 1
	goto bL
by:
	bd = -2243003720663040
	goto bz
m:
	A = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto A
bc:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bM
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto m
	}
bM:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	cX = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bN:
	A = base.I64_extend_i32_u(cX) | -2212217395085312
	goto A
bd:
	bn = 9221120237041090560
	goto be
H:
	gN = 0
	cV = Fn1983(m, gN, 4)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = cV + gO
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(h, float64(0))
	if uint64(bo) < 4294967296 {
		goto bO
	}
	cW = 2
bP:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cW
	cX = cV
	goto bN
bO:
	cW = 1
	goto bP
bf:
	bp = -2243003720663040
	goto bg
n:
	B = bq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto B
bh:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bQ
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto n
	}
bQ:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	c2 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bR:
	B = base.I64_extend_i32_u(c2) | -2212217395085312
	goto B
bi:
	bt = 9221120237041090560
	goto bj
I:
	gP = 0
	c0 = Fn1983(m, gP, 4)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = c0 + gQ
	bu = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(ar))) = base.F64_lt(i, float64(0))
	if uint64(bu) < 4294967296 {
		goto bS
	}
	c1 = 2
bT:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = c1
	c2 = c0
	goto bR
bS:
	c1 = 1
	goto bT
bk:
	bv = -2243003720663040
	goto bl
o:
	C = bw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto C
bm:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bU
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto o
	}
bU:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	c7 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bV:
	C = base.I64_extend_i32_u(c7) | -2212217395085312
	goto C
bn:
	bz = 9221120237041090560
	goto bo
J:
	gR = 0
	c5 = Fn1983(m, gR, 4)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	as = c5 + gS
	bA = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(j, float64(0))
	if uint64(bA) < 4294967296 {
		goto bW
	}
	c6 = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c6
	c7 = c5
	goto bV
bW:
	c6 = 1
	goto bX
bp:
	bB = -2243003720663040
	goto bq
a7:
	dk = float64(1)
	goto a8
a9:
	dl = float64(1)
	goto ba
K:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e0
	goto d
bb:
	if da == 0 {
		goto s
	}
	goto K
	goto K
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b0, b1, eJ, eK, b2, eL, eM, b3, b4, eN, eO, eP, eQ, eR, eS int64
	var b5, b6, eT, eU, b7, b8, eV, b9, ca, eW, eX, eY, eZ, e0, e1, cb int64
	var e2, e3, e4, u, e5, e6, v, cc, cd, e7, e8, aY, e9, ce, w, cf int64
	var fa, fb, fc, fd, cg, fe, ff, fg, ch, x, fh, fi, fj, aZ, fk, ci int64
	var cj, fl, fm, fn, fo, y, fp, fq, fr, a0, fs, ck, cl, ft, fu, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, cm, fJ, fK int64
	var cn, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, co, cp int64
	var cq, cr, a1, z, fY, B, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, cs, gl, gm, ct int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, a2, gB, cu int64
	var cv, cw, A, cx, cy, cz, gC, gD, gE, gF, gG, gH, cA, gI, gJ, a3 int64
	var cB, cC, gK, gL, gM, gN, gO, gP int64
	var gQ, b, cD, cE, a4, Y, gR, gS, gT, gU, C, gV, cF, Z, cG, cH int32
	var cI, a5, aa, gW, gX, gY, gZ, D, g0, cJ, ab, cK, cL, ac, a6, E int32
	var g1, g2, g3, g4, g5, g6, cM, f, cN, cO, cP, c, ad, cQ, cR, cS int32
	var g7, cT, cU, g8, cV, cW, g9, ha, hb, cX, hc, hd, a7, he, hf, hg int32
	var a8, hh, hi, cY, hj, hk, hl, hm, a9, cZ, hn, ho, hp, ba, hq, hr int32
	var c0, g, c1, hs, ht, bb, k, h, c2, hu, hv, c3, hw, bc, hx, hy int32
	var hz, c4, bd, hA, hB, hC, ae, hD, hE, e, c5, be, hF, hG, hH, hI int32
	var hJ, G, i, j, c6, bf, hK, hL, hM, c7, c8, c9, da, hN, db, af int32
	var hO, ag, ah, dc, H, dd, de, I, bg, hP, bh, bi, hQ, df, dg, hR int32
	var hS, hT, dh, bj, hU, hV, hW, di, dj, dk, dl, hX, dm, ai, hY, aj int32
	var ak, dn, J, do, dp, K, bk, hZ, bl, bm, h0, dq, dr, h1, h2, h3 int32
	var h4, bn, ds, dt, h5, du, al, h6, am, an, dv, L, dw, dx, N, bo int32
	var h7, bp, bq, h8, dy, dz, h9, ia, dA, dB, br, ao, ib, ic, id, bs int32
	var dC, ie, ig, bt, dD, dE, ih, dF, ap, ii, aq, ar, dG, O, dH, dI int32
	var P, bu, ij, bv, bw, ik, dJ, dK, il, im, dL, dM, bx, as, in, io int32
	var ip, by, dN, iq, dO, dP, dQ, ir, dR, at, is, au, av, dS, Q, dT int32
	var dU, R, bz, it, bA, bB, iu, dV, dW, iv, iw, bC, ix, iy, iz, dX int32
	var iA, bD, dY, dZ, iB, d0, aw, iC, ax, ay, d1, S, d2, d3, T, bE int32
	var iD, bF, bG, iE, d4, d5, iF, iG, d6, d7, bH, az, iH, iI, iJ, bI int32
	var d8, iK, iL, bJ, d9, ea, iM, eb, aA, iN, aB, aC, ec, U, ed, ee int32
	var V, bK, iO, bL, bM, iP, ef, eg, iQ, iR, eh, ei, bN, aD, iS, iT int32
	var iU, bO, ej, iV, ek, el, em, iW, en, aE, iX, aF, aG, eo, W, ep int32
	var eq, X, bP, iY, bQ, bR, iZ, er, es, i0, i1, bS, i2, i3, i4, et int32
	var i5, i6, i7, i8, i9, bT, ja, jb, jc, aH, jd, bU, eu, je int32
	var bV, bW, ev, jf, jg, jh, ew, ji, jj, jk, ex, ey, ez, eA, bX, jl float64
	var jm, jn, aI, jo, aJ, l, eB, aK, jp, aL, n, eC, jq, aM, jr, aN float64
	var o, js, aO, jt, aP, p, aQ, ju, aR, q, eD, bY, jv, F, jw, aS float64
	var jx, aT, r, jy, aU, jz, aV, s, aW, jA, aX, t, eE, eF, eG, eH float64
	var eI, bZ, jB, jC float64
	_, _, _ = hq, hD, hI
	d = 0
	gQ = m.G0
	b = gQ - 1024
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if b0 == d {
		goto aD
	}
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[3]))))
	a4 = cD * 12
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	gR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[5])))
	if uint32(gR) <= uint32(Y) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4]))) = Y + cE
	gS = *(*int32)(unsafe.Add(a, _consts[6]))
	gT = 72
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(Y)>>4)))) = uint8(gT)
	C = Y
aF:
	gV = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = cF + C
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = gV
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 4
	cG = C + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	base.MemoryFill(m, cF+cG, int32(0), int32(32))
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cH<<1)+uint32(_consts[3]))))
	a5 = cH * 12
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	gW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	if uint32(gW) <= uint32(aa) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4]))) = aa + cI
	gX = *(*int32)(unsafe.Add(a, _consts[6]))
	gY = 72
	*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(aa)>>4)))) = uint8(gY)
	D = aa
aH:
	g0 = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = cJ + D
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 4
	cK = D + 16
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	base.MemoryFill(m, cJ+cK, int32(0), int32(32))
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<1)+uint32(_consts[3]))))
	a6 = cL * 12
	E = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	g1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[5])))
	if uint32(g1) <= uint32(E) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4]))) = E + ac
	g2 = *(*int32)(unsafe.Add(a, _consts[6]))
	g3 = -2
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(E)>>4)))) = uint8(g3)
	if ac == 0 {
		cM = E
		goto O
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g5+E, g4, ac)
	f = E
aJ:
	if -1 < C {
		cP = C
		goto aK
	}
	bV = base.F64_convert_i32_u(C)
	if base.F64_lt(bV, float64(0)) != 0 {
		goto aL
	}
	cN = 2147483647
aM:
	if base.F64_ne(bV, bV) != 0 {
		goto aN
	}
	cO = cN
aO:
	cP = cO
aK:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = c + f
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if -1 < D {
		cS = D
		goto aP
	}
	bW = base.F64_convert_i32_u(D)
	if base.F64_lt(bW, float64(0)) != 0 {
		goto aQ
	}
	cQ = 2147483647
aR:
	if base.F64_ne(bW, bW) != 0 {
		goto aS
	}
	cR = cQ
aT:
	cS = cR
aP:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cS
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 12
	ev = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ev
	if f == 0 {
		goto b
	}
	g7 = 0
	cT = *(*int32)(unsafe.Add(a, _consts[18]))
	if cT == g7 {
		goto b
	}
	cU = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cT) {
		goto aU
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[19]))
	cV = int32(uint32(f) >> 5)
	cW = g8 + cV&134217472 + cV&224
	eJ = *(*int64)(unsafe.Add(a, uint32(cW)))
	eK = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if eJ&(int64(1)<<(uint(base.I64_extend_i32_u(cU))%64))&(eK^-1) == 0 {
		goto aV
	}
aU:
	g9 = *(*int32)(unsafe.Add(a, _consts[20]))
	ha = 1
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(f)>>9)))) = uint8(ha)
aV:
	hb = *(*int32)(unsafe.Add(a, _consts[6]))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(hb+cU))))
	if cX == 12 {
		goto b
	}
	if cX == 246 {
		goto b
	}
	hc = 12
	hd = *(*int32)(unsafe.Add(a, _consts[65]))
	a7 = int32(uint32(f) >> 13)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+a7))))
	switch he + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
b:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b2 == 0 {
		goto e
	}
	if b2 != 7 {
		goto aY
	}
	jf = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(jf) == 0 {
		goto e
	}
aY:
	if b0 != 6 {
		goto aZ
	}
	jg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(jg) == 62352 {
		goto f
	}
aZ:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eM
	b3 = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b4
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b4
	Fn672(m, b+1008, b+736, b+720, 132808088)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if a9&-129 == 67 {
		goto f
	}
	if a9 < 6 {
		goto f
	}
	jh = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cZ = 0
	if base.B2i32(a9 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jh) != cZ) == cZ {
		goto f
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eS
	Fn682(m, b+976, b+704, b+688)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
f:
	b5 = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	eT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	Fn657(m, b+1008, b+672, b+656)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if base.I32_wrap_i64(b7) != 6 {
		goto a0
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eV
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b9
	ca = b8 & 4294967295
	if ca == 72 {
		goto a1
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eX
	Fn704(m, b+944, b+640)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eZ
	ba = b + 624
	hq = 0
	hr = m.G0
	c0 = 48
	g = hr - c0
	m.G0 = g
	ji = *(*float64)(unsafe.Add(a, uint32(ba)))
	e0 = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = e1
	c1 = base.I32_trunc_sat_f64_u(ji)
	Fn2079(m, c1, 4, g+16)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, _consts[23]))
	ht = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(hs - ht)
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cb
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cb
	e2 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = e2
	Fn2079(m, c1, 5, g)
	a = m.M
	e3 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, _consts[21])) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, _consts[22])) = e4
	m.G0 = g + c0
a1:
	jj = *(*float64)(unsafe.Add(a, uint32(l0)))
	bb = c + base.I32_trunc_sat_f64_u(jj)
	k = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	h = 0
P:
	if ca != 72 {
		goto a2
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c2 <= h {
		goto s
	}
	if uint32(c2) <= uint32(h) {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(hu) <= uint32(h) {
		goto t
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+hv+h<<3)))
	if u == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(u) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = u
u:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ff
	G = h + 1
v:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ch
	i = base.I32_wrap_i64(ch)
	if i&-129 == 67 {
		goto w
	}
	if i < 6 {
		goto w
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+928))
	j = base.I32_trunc_sat_f64_u(jn)
	if base.B2i32(i == 7)&base.B2i32(j == 0) != 0 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(ew) != 63216 {
		goto a4
	}
	c6 = i + -67
	switch c6 {
	case 0:
		goto Q
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a5
	case 5:
		goto a6
	case 14:
		goto a7
	default:
	}
	if i == 195 {
		goto Q
	}
a5:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ci
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cj
	fl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	Fn657(m, b+1008, b+240, b+224)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fo
a8:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gk
	switch c6 {
	case 0:
		goto R
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a9
	case 5:
		goto S
	case 14:
		goto T
	default:
	}
	if i == 195 {
		goto R
	}
a9:
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cs
	gl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gm
	ct = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	Fn657(m, b+880, b+144, b+128)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
x:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if i5 != 12 {
		goto ba
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gH
	Fn855(m, b+1008, b+112, b+96, b+80)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	h = G
	goto P
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 12
	*(*float64)(unsafe.Add(a, uint32(l0))) = ev
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(cA+-1) {
		goto bb
	}
	eF = *(*float64)(unsafe.Add(a, uint32(l1)))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto U
	}
c:
	m.G0 = b + 1024
	return
aD:
	Fn2003(m, 42, 7680)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	gU = Fn2005(m, cE, 72)
	a = m.M
	C = gU
	goto aF
aG:
	gZ = Fn2005(m, cI, 72)
	a = m.M
	D = gZ
	goto aH
O:
	f = cM
	goto aJ
aI:
	g6 = Fn2005(m, ac, 0)
	a = m.M
	cM = g6
	goto O
aL:
	cN = -2147483648
	goto aM
aN:
	cO = 0
	goto aO
aQ:
	cQ = -2147483648
	goto aR
aS:
	cR = 0
	goto aT
V:
	hl = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hl+int32(uint32(f)>>4)))) = uint8(hc)
	goto b
aX:
	if f&8191 != 0 {
		goto b
	}
	goto V
aW:
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[67]))
	a8 = hg + a7*12
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+2)))
	if hh&8 == hf {
		cY = a7
		goto bc
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	cY = hi
bc:
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	hk = base.I32_rem_u_s(f-cY<<13, hj)
	if hk == 0 {
		goto V
	}
	goto b
a:
	return
a0:
	Fn2003(m, 42, 7720)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn2003(m, 42, 7792)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cg
	goto u
s:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if e9 != 0 {
		goto bd
	}
	jl = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(jl) == 0 {
		goto e
	}
bd:
	hD = 0
	hE = m.G0
	e = hE - 16
	m.G0 = e
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	jm = *(*float64)(unsafe.Add(a, _consts[22]))
	be = c5 + base.I32_trunc_sat_f64_u(jm)
	hF = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(hF) < 5 {
		goto be
	}
	hG = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 4 < uint32(hG) {
		goto bf
	}
be:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(e))) = ce
g:
	hI = 0
	fa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[21])) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[22])) = fb
	m.G0 = e + 16
	fc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fd
	Fn851(m, b+1008, b+576)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto e
a2:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e6
	Fn1136(m, b+912, b+608)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	jk = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bc = c + base.I32_trunc_sat_f64_u(jk)
	hx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(hx) < 3 {
		goto y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if uint32(hy) <= 2 {
		goto y
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+hz)+16))
	if v == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(v) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
z:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(cd+-1) {
		goto bh
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ey = float64(0)
	if base.F64_gt(ex, ey)|base.F64_lt(ex, ey) != 1 {
		G = h
		goto v
	}
	goto s
a3:
	if u&4398046511104 != 0 {
		c3 = b + 1008
		*(*int64)(unsafe.Add(a, uint32(c3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto u
y:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cc
	goto z
bg:
	if v&4398046511104 != 0 {
		c4 = b + 816
		*(*int64)(unsafe.Add(a, uint32(c4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto z
bh:
	if cd == 0 {
		G = h
		goto v
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e8
	bd = b + 592
	aY = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	if aY != 1 {
		goto bi
	}
	ez = *(*float64)(unsafe.Add(a, uint32(bd)))
	eA = float64(0)
	ae = base.F64_gt(ez, eA) | base.F64_lt(ez, eA)
A:
	if ae == 0 {
		G = h
		goto v
	}
	goto s
bi:
	bX = *(*float64)(unsafe.Add(a, uint32(bd)))
	if aY&-129 == 67 {
		hA = 0
		hB = *(*int32)(unsafe.Add(a, _consts[0]))
		hC = *(*int32)(unsafe.Add(a, uint32(hB+base.I32_trunc_sat_f64_u(bX))))
		ae = base.B2i32(hC != hA)
		goto A
	}
	if aY == 4 {
		ae = base.F64_ne(bX, float64(0))
		goto A
	}
	ae = base.B2i32(base.I32_trunc_sat_f64_u(bX) != 0)
	goto A
bf:
	hH = *(*int32)(unsafe.Add(a, uint32(be)+4))
	w = *(*int64)(unsafe.Add(a, uint32(c5+hH)+32))
	if w == 0 {
		cf = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = cf
		*(*int64)(unsafe.Add(a, uint32(e))) = cf
		goto g
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = w
		goto g
	}
	if w&4398046511104 != 0 {
		Fn1984(m, e, w)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto g
S:
	bS = c + j
	i2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(i2) < 2 {
		goto B
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if uint32(i3) <= 1 {
		goto B
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+i4)+8))
	if A == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(A) {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = A
C:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cy
	goto x
h:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	goto S
D:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cu
	goto h
T:
	ek = c + j
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if el != -1 {
		es = el
		goto bk
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gz
	em = b + 208
	aW = float64(0)
	iW = 0
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	jA = *(*float64)(unsafe.Add(a, uint32(em)))
	aE = en + base.I32_trunc_sat_f64_u(jA)
	iX = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(en+(iX-aF)+-4)))
	if aG < iW {
		t = aW
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if -1 < eo {
		bR = eo
		goto W
	}
	gA = *(*int64)(unsafe.Add(a, uint32(em)+8))
	W = base.I32_wrap_i64(gA)
	if 83 <= W {
		goto bl
	}
	X = 1
E:
	bP = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if -1 < bP {
		goto bm
	}
	if aG < aF {
		t = aW
		goto i
	}
	aX = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aG-aF), base.F64_convert_i32_u(X)))
	if base.F64_gt(aX, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(aX, float64(2.147483648e+09)) == 0 {
		goto X
	}
	bQ = base.I32_trunc_sat_f64_s(aX)
bn:
	if bQ < 0 {
		t = aW
		goto i
	}
	bR = bQ
W:
	t = base.F64_convert_i32_u(bR)
i:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	er = base.I32_trunc_sat_f64_s(t)
bo:
	es = er
bk:
	if 2 <= uint32(es) {
		goto bp
	}
	a2 = 0
	eE = float64(0)
bq:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	gB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gB
	goto x
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 0
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	jw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bD = c + base.I32_trunc_sat_f64_u(jw)
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dY != -1 {
		d5 = dY
		goto br
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gb
	dZ = b + 288
	aS = float64(0)
	iB = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	jx = *(*float64)(unsafe.Add(a, uint32(dZ)))
	aw = d0 + base.I32_trunc_sat_f64_u(jx)
	iC = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d0+(iC-ax)+-4)))
	if ay < iB {
		r = aS
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if -1 < d1 {
		bG = d1
		goto Z
	}
	gc = *(*int64)(unsafe.Add(a, uint32(dZ)+8))
	S = base.I32_wrap_i64(gc)
	if 83 <= S {
		goto bs
	}
	T = 1
F:
	bE = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if -1 < bE {
		goto bt
	}
	if ay < ax {
		r = aS
		goto j
	}
	aT = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ay-ax), base.F64_convert_i32_u(T)))
	if base.F64_gt(aT, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(aT, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	bF = base.I32_trunc_sat_f64_s(aT)
bu:
	if bF < 0 {
		r = aS
		goto j
	}
	bG = bF
Z:
	r = base.F64_convert_i32_u(bG)
j:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	d4 = base.I32_trunc_sat_f64_s(r)
bv:
	d5 = d4
br:
	if 0 < d5 {
		goto bw
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gg
	Fn657(m, b+992, b+272, b+256)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
ac:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gi
	goto a8
k:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f6
	Fn1308(m, b+1008, b+368, b+352, b+336, b+320)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f8
	h = G
	goto P
ad:
	bY = float64(0)
	a1 = 0
	bC = c + j
	ix = *(*int32)(unsafe.Add(a, uint32(bC)))
	if uint32(ix) < 2 {
		B = a1
		F = bY
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if uint32(iy) < 2 {
		B = a1
		F = bY
		goto d
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+iz)+8))
	if z == 0 {
		B = a1
		F = bY
		goto d
	}
	if 18444492273895866367 < uint64(z) {
		goto bx
	}
	B = 1
	F = base.F64_reinterpret_i64(z)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = F
	goto k
l:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cq
	goto ad
G:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cp
	goto l
ae:
	dO = c + j
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dP != -1 {
		dW = dP
		goto by
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fW
	dQ = b + 464
	aQ = float64(0)
	ir = 0
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	ju = *(*float64)(unsafe.Add(a, uint32(dQ)))
	at = dR + base.I32_trunc_sat_f64_u(ju)
	is = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = *(*int32)(unsafe.Add(a, uint32(dR+(is-au)+-4)))
	if av < ir {
		q = aQ
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if -1 < dS {
		bB = dS
		goto af
	}
	fX = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	Q = base.I32_wrap_i64(fX)
	if 83 <= Q {
		goto bz
	}
	R = 1
H:
	bz = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if -1 < bz {
		goto bA
	}
	if av < au {
		q = aQ
		goto m
	}
	aR = base.F64_floor(base.F64_div(base.F64_convert_i32_s(av-au), base.F64_convert_i32_u(R)))
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	bA = base.I32_trunc_sat_f64_s(aR)
bB:
	if bA < 0 {
		q = aQ
		goto m
	}
	bB = bA
af:
	q = base.F64_convert_i32_u(bB)
m:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	dV = base.I32_trunc_sat_f64_s(q)
bC:
	dW = dV
by:
	if 2 <= uint32(dW) {
		goto bD
	}
	co = 0
	eD = float64(0)
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eD
	goto k
ai:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fI
	switch dh {
	case 0:
		goto aj
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto bF
	case 5:
		goto ad
	case 14:
		goto ae
	default:
	}
	if i == 195 {
		goto aj
	}
bF:
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cm
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fK
	cn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	Fn657(m, b+848, b+400, b+384)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto k
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 0
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	jq = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bn = c + base.I32_trunc_sat_f64_u(jq)
	ds = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ds != -1 {
		dz = ds
		goto bG
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fz
	dt = b + 544
	aM = float64(0)
	h5 = 0
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	jr = *(*float64)(unsafe.Add(a, uint32(dt)))
	al = du + base.I32_trunc_sat_f64_u(jr)
	h6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	an = *(*int32)(unsafe.Add(a, uint32(du+(h6-am)+-4)))
	if an < h5 {
		o = aM
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	if -1 < dv {
		bq = dv
		goto al
	}
	fA = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	L = base.I32_wrap_i64(fA)
	if 83 <= L {
		goto bH
	}
	N = 1
I:
	bo = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if -1 < bo {
		goto bI
	}
	if an < am {
		o = aM
		goto n
	}
	aN = base.F64_floor(base.F64_div(base.F64_convert_i32_s(an-am), base.F64_convert_i32_u(N)))
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto am
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto am
	}
	bp = base.I32_trunc_sat_f64_s(aN)
bJ:
	if bp < 0 {
		o = aM
		goto n
	}
	bq = bp
al:
	o = base.F64_convert_i32_u(bq)
n:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto an
	}
	dy = base.I32_trunc_sat_f64_s(o)
bK:
	dz = dy
bG:
	if 0 < dz {
		goto bL
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fE
	Fn657(m, b+992, b+528, b+512)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
ao:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fG
	goto ai
w:
	Fn2003(m, 42, 7760)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ew
	dh = i + -67
	switch dh {
	case 0:
		goto ak
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto bM
	case 5:
		goto bN
	case 14:
		goto bO
	default:
	}
	if i == 195 {
		goto ak
	}
bM:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	ft = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	Fn657(m, b+1008, b+496, b+480)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fw
	goto ai
a7:
	c8 = c + j
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if c9 != -1 {
		dg = c9
		goto bP
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fi
	da = b + 304
	aI = float64(0)
	hN = 0
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	jo = *(*float64)(unsafe.Add(a, uint32(da)))
	af = db + base.I32_trunc_sat_f64_u(jo)
	hO = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(db+(hO-ag)+-4)))
	if ah < hN {
		l = aI
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if -1 < dc {
		bi = dc
		goto ap
	}
	fj = *(*int64)(unsafe.Add(a, uint32(da)+8))
	H = base.I32_wrap_i64(fj)
	if 83 <= H {
		goto bQ
	}
	I = 1
J:
	bg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if -1 < bg {
		goto bR
	}
	if ah < ag {
		l = aI
		goto o
	}
	aJ = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ah-ag), base.F64_convert_i32_u(I)))
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	bh = base.I32_trunc_sat_f64_s(aJ)
bS:
	if bh < 0 {
		l = aI
		goto o
	}
	bi = bh
ap:
	l = base.F64_convert_i32_u(bi)
o:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	df = base.I32_trunc_sat_f64_s(l)
bT:
	dg = df
bP:
	if dg != 0 {
		goto bU
	}
	aZ = 0
	eB = float64(0)
bV:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aZ
	fk = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fk
	goto T
a6:
	bf = c + j
	hK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hK == 0 {
		goto D
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if hL == 0 {
		goto D
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+hM)))
	if x == 0 {
		goto D
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = x
		goto h
	}
	if x&4398046511104 != 0 {
		c7 = b + 1008
		*(*int64)(unsafe.Add(a, uint32(c7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto h
bQ:
	if !(85 <= uint32(H)) {
		I = 2
		goto J
	}
	if !(87 <= uint32(H)) {
		I = 4
		goto J
	}
	if H == 90 {
		goto bW
	}
	dd = 8
bX:
	if H == 89 {
		goto bY
	}
	de = dd
bZ:
	I = de
	goto J
bW:
	dd = 4
	goto bX
bY:
	de = 2
	goto bZ
aq:
	hP = Fn1992(m, aJ)
	a = m.M
	bh = hP
	goto bS
bR:
	if bg*I+ag <= ah {
		bi = bg
		goto ap
	}
	l = aI
	goto o
ar:
	hQ = Fn1992(m, l)
	a = m.M
	df = hQ
	goto bT
bU:
	hR = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c+hR)+4)))
	aZ = 1
	eB = base.F64_convert_i32_u(hS)
	goto bV
bO:
	dj = c + j
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk != -1 {
		dr = dk
		goto b0
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fq
	dl = b + 560
	aK = float64(0)
	hX = 0
	dm = *(*int32)(unsafe.Add(a, _consts[0]))
	jp = *(*float64)(unsafe.Add(a, uint32(dl)))
	ai = dm + base.I32_trunc_sat_f64_u(jp)
	hY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(dm+(hY-aj)+-4)))
	if ak < hX {
		n = aK
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if -1 < dn {
		bm = dn
		goto as
	}
	fr = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	J = base.I32_wrap_i64(fr)
	if 83 <= J {
		goto b1
	}
	K = 1
K:
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < bk {
		goto b2
	}
	if ak < aj {
		n = aK
		goto p
	}
	aL = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(K)))
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto at
	}
	bl = base.I32_trunc_sat_f64_s(aL)
b3:
	if bl < 0 {
		n = aK
		goto p
	}
	bm = bl
as:
	n = base.F64_convert_i32_u(bm)
p:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto au
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto au
	}
	dq = base.I32_trunc_sat_f64_s(n)
b4:
	dr = dq
b0:
	if dr != 0 {
		goto b5
	}
	a0 = 0
	eC = float64(0)
b6:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a0
	fs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fs
	goto ae
bN:
	bj = c + j
	hU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if hU == 0 {
		goto G
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if hV == 0 {
		goto G
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+hW)))
	if y == 0 {
		goto G
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = y
		goto l
	}
	if y&4398046511104 != 0 {
		di = b + 1008
		*(*int64)(unsafe.Add(a, uint32(di)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(di))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto l
b1:
	if !(85 <= uint32(J)) {
		K = 2
		goto K
	}
	if !(87 <= uint32(J)) {
		K = 4
		goto K
	}
	if J == 90 {
		goto b7
	}
	do = 8
b8:
	if J == 89 {
		goto b9
	}
	dp = do
ca:
	K = dp
	goto K
b7:
	do = 4
	goto b8
b9:
	dp = 2
	goto ca
at:
	hZ = Fn1992(m, aL)
	a = m.M
	bl = hZ
	goto b3
b2:
	if bk*K+aj <= ak {
		bm = bk
		goto as
	}
	n = aK
	goto p
au:
	h0 = Fn1992(m, n)
	a = m.M
	dq = h0
	goto b4
b5:
	h1 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h1)+4)))
	a0 = 1
	eC = base.F64_convert_i32_u(h2)
	goto b6
bH:
	if !(85 <= uint32(L)) {
		N = 2
		goto I
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto I
	}
	if L == 90 {
		goto cb
	}
	dw = 8
cc:
	if L == 89 {
		goto cd
	}
	dx = dw
ce:
	N = dx
	goto I
cb:
	dw = 4
	goto cc
cd:
	dx = 2
	goto ce
am:
	h7 = Fn1992(m, aN)
	a = m.M
	bp = h7
	goto bJ
bI:
	if bo*N+am <= an {
		bq = bo
		goto al
	}
	o = aM
	goto n
an:
	h8 = Fn1992(m, o)
	a = m.M
	dy = h8
	goto bK
bL:
	if fx == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 195
		ia = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(ia<<3 + 376)
		goto ao
	}
	dA = 67
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	br = k * 12
	ao = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	ib = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[5])))
	if uint32(ib) <= uint32(ao) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4]))) = ao + dB
	ic = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ic+int32(uint32(ao)>>4)))) = uint8(dA)
	bs = ao
cg:
	dC = c + bs
	*(*int32)(unsafe.Add(a, uint32(dC))) = 1
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+4)))
	*(*uint16)(unsafe.Add(a, uint32(dC)+4)) = uint16(ie)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bs)
	goto ao
cf:
	id = Fn2005(m, dB, dA)
	a = m.M
	bs = id
	goto cg
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4607182418800017408
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	js = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bt = c + base.I32_trunc_sat_f64_u(js)
	dD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dD != -1 {
		dK = dD
		goto ch
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fN
	dE = b + 448
	aO = float64(0)
	ih = 0
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	jt = *(*float64)(unsafe.Add(a, uint32(dE)))
	ap = dF + base.I32_trunc_sat_f64_u(jt)
	ii = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(dF+(ii-aq)+-4)))
	if ar < ih {
		p = aO
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if -1 < dG {
		bw = dG
		goto av
	}
	fO = *(*int64)(unsafe.Add(a, uint32(dE)+8))
	O = base.I32_wrap_i64(fO)
	if 83 <= O {
		goto ci
	}
	P = 1
L:
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if -1 < bu {
		goto cj
	}
	if ar < aq {
		p = aO
		goto q
	}
	aP = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ar-aq), base.F64_convert_i32_u(P)))
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto aw
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	bv = base.I32_trunc_sat_f64_s(aP)
ck:
	if bv < 0 {
		p = aO
		goto q
	}
	bw = bv
av:
	p = base.F64_convert_i32_u(bw)
q:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto ax
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto ax
	}
	dJ = base.I32_trunc_sat_f64_s(p)
cl:
	dK = dJ
ch:
	if 1 < dK {
		goto cm
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fS
	Fn657(m, b+992, b+432, b+416)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
ay:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fU
	goto k
ci:
	if !(85 <= uint32(O)) {
		P = 2
		goto L
	}
	if !(87 <= uint32(O)) {
		P = 4
		goto L
	}
	if O == 90 {
		goto cn
	}
	dH = 8
co:
	if O == 89 {
		goto cp
	}
	dI = dH
cq:
	P = dI
	goto L
cn:
	dH = 4
	goto co
cp:
	dI = 2
	goto cq
aw:
	ij = Fn1992(m, aP)
	a = m.M
	bv = ij
	goto ck
cj:
	if bu*P+aq <= ar {
		bw = bu
		goto av
	}
	p = aO
	goto q
ax:
	ik = Fn1992(m, p)
	a = m.M
	dJ = ik
	goto cl
cm:
	if fL == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 195
		im = int32(*(*uint8)(unsafe.Add(a, uint32(bt+5))))
		*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(im<<3 + 376)
		goto ay
	}
	dL = 67
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	bx = k * 12
	as = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	in = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[5])))
	if uint32(in) <= uint32(as) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4]))) = as + dM
	io = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(io+int32(uint32(as)>>4)))) = uint8(dL)
	by = as
cs:
	dN = c + by
	*(*int32)(unsafe.Add(a, uint32(dN))) = 1
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(bt+6))))
	*(*uint16)(unsafe.Add(a, uint32(dN)+4)) = uint16(iq)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(by)
	goto ay
cr:
	ip = Fn2005(m, dM, dL)
	a = m.M
	by = ip
	goto cs
bz:
	if !(85 <= uint32(Q)) {
		R = 2
		goto H
	}
	if !(87 <= uint32(Q)) {
		R = 4
		goto H
	}
	if Q == 90 {
		goto ct
	}
	dT = 8
cu:
	if Q == 89 {
		goto cv
	}
	dU = dT
cw:
	R = dU
	goto H
ct:
	dT = 4
	goto cu
cv:
	dU = 2
	goto cw
ag:
	it = Fn1992(m, aR)
	a = m.M
	bA = it
	goto bB
bA:
	if bz*R+au <= av {
		bB = bz
		goto af
	}
	q = aQ
	goto m
ah:
	iu = Fn1992(m, q)
	a = m.M
	dV = iu
	goto bC
bD:
	iv = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c+iv)+5)))
	co = 1
	eD = base.F64_convert_i32_u(iw)
	goto bE
bx:
	if z&4398046511104 != 0 {
		dX = b + 1008
		*(*int64)(unsafe.Add(a, uint32(dX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		fY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
		jv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
		B = fY
		F = jv
		goto d
	}
	B = int64(uint64(z)>>43) & 255
	F = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto d
bs:
	if !(85 <= uint32(S)) {
		T = 2
		goto F
	}
	if !(87 <= uint32(S)) {
		T = 4
		goto F
	}
	if S == 90 {
		goto cx
	}
	d2 = 8
cy:
	if S == 89 {
		goto cz
	}
	d3 = d2
cA:
	T = d3
	goto F
cx:
	d2 = 4
	goto cy
cz:
	d3 = 2
	goto cA
aa:
	iD = Fn1992(m, aT)
	a = m.M
	bF = iD
	goto bu
bt:
	if bE*T+ax <= ay {
		bG = bE
		goto Z
	}
	r = aS
	goto j
ab:
	iE = Fn1992(m, r)
	a = m.M
	d4 = iE
	goto bv
bw:
	if f9 == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 195
		iG = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(iG<<3 + 376)
		goto ac
	}
	d6 = 67
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	bH = k * 12
	az = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	iH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[5])))
	if uint32(iH) <= uint32(az) {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4]))) = az + d7
	iI = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(iI+int32(uint32(az)>>4)))) = uint8(d6)
	bI = az
cC:
	d8 = c + bI
	*(*int32)(unsafe.Add(a, uint32(d8))) = 1
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d8)+4)) = uint16(iK)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bI)
	goto ac
cB:
	iJ = Fn2005(m, d7, d6)
	a = m.M
	bI = iJ
	goto cC
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4607182418800017408
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+936)))
	jy = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bJ = c + base.I32_trunc_sat_f64_u(jy)
	d9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if d9 != -1 {
		eg = d9
		goto cD
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gq
	ea = b + 192
	aU = float64(0)
	iM = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	jz = *(*float64)(unsafe.Add(a, uint32(ea)))
	aA = eb + base.I32_trunc_sat_f64_u(jz)
	iN = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(eb+(iN-aB)+-4)))
	if aC < iM {
		s = aU
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	if -1 < ec {
		bM = ec
		goto az
	}
	gr = *(*int64)(unsafe.Add(a, uint32(ea)+8))
	U = base.I32_wrap_i64(gr)
	if 83 <= U {
		goto cE
	}
	V = 1
M:
	bK = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if -1 < bK {
		goto cF
	}
	if aC < aB {
		s = aU
		goto r
	}
	aV = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aC-aB), base.F64_convert_i32_u(V)))
	if base.F64_gt(aV, float64(-2.147483649e+09)) == 0 {
		goto aA
	}
	if base.F64_lt(aV, float64(2.147483648e+09)) == 0 {
		goto aA
	}
	bL = base.I32_trunc_sat_f64_s(aV)
cG:
	if bL < 0 {
		s = aU
		goto r
	}
	bM = bL
az:
	s = base.F64_convert_i32_u(bM)
r:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	ef = base.I32_trunc_sat_f64_s(s)
cH:
	eg = ef
cD:
	if 1 < eg {
		goto cI
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	Fn657(m, b+992, b+176, b+160)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
aC:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gx
	goto x
cE:
	if !(85 <= uint32(U)) {
		V = 2
		goto M
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto M
	}
	if U == 90 {
		goto cJ
	}
	ed = 8
cK:
	if U == 89 {
		goto cL
	}
	ee = ed
cM:
	V = ee
	goto M
cJ:
	ed = 4
	goto cK
cL:
	ee = 2
	goto cM
aA:
	iO = Fn1992(m, aV)
	a = m.M
	bL = iO
	goto cG
cF:
	if bK*V+aB <= aC {
		bM = bK
		goto az
	}
	s = aU
	goto r
aB:
	iP = Fn1992(m, s)
	a = m.M
	ef = iP
	goto cH
cI:
	if gn == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 195
		iR = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+5))))
		*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(iR<<3 + 376)
		goto aC
	}
	eh = 67
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[3]))))
	bN = k * 12
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4])))
	iS = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[5])))
	if uint32(iS) <= uint32(aD) {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[4]))) = aD + ei
	iT = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(iT+int32(uint32(aD)>>4)))) = uint8(eh)
	bO = aD
cO:
	ej = c + bO
	*(*int32)(unsafe.Add(a, uint32(ej))) = 1
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+6))))
	*(*uint16)(unsafe.Add(a, uint32(ej)+4)) = uint16(iV)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bO)
	goto aC
cN:
	iU = Fn2005(m, ei, eh)
	a = m.M
	bO = iU
	goto cO
bl:
	if !(85 <= uint32(W)) {
		X = 2
		goto E
	}
	if !(87 <= uint32(W)) {
		X = 4
		goto E
	}
	if W == 90 {
		goto cP
	}
	ep = 8
cQ:
	if W == 89 {
		goto cR
	}
	eq = ep
cS:
	X = eq
	goto E
cP:
	ep = 4
	goto cQ
cR:
	eq = 2
	goto cS
X:
	iY = Fn1992(m, aX)
	a = m.M
	bQ = iY
	goto bn
bm:
	if bP*X+aF <= aG {
		bR = bP
		goto W
	}
	t = aW
	goto i
Y:
	iZ = Fn1992(m, t)
	a = m.M
	er = iZ
	goto bo
bp:
	i0 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+i0)+5)))
	a2 = 1
	eE = base.F64_convert_i32_u(i1)
	goto bq
B:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cx
	goto C
bj:
	if A&4398046511104 != 0 {
		et = b + 1008
		*(*int64)(unsafe.Add(a, uint32(et)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(et))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto C
U:
	jB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(jB) == 62352 {
		goto c
	}
	cB = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cB
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cC
	gK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	Fn672(m, b+1008, b+48, b+32, 132808088)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bU&-129 == 67 {
		goto c
	}
	if bU < 6 {
		goto c
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	eu = 0
	if base.B2i32(bU != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jC) != eu) == eu {
		goto c
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b))) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gP
	Fn682(m, b+976, b+16, b)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto c
bb:
	if cA == 0 {
		goto c
	}
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gJ
	bT = b + 64
	a3 = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	if a3 != 1 {
		goto cT
	}
	eH = *(*float64)(unsafe.Add(a, uint32(bT)))
	eI = float64(0)
	aH = base.F64_gt(eH, eI) | base.F64_lt(eH, eI)
N:
	if aH == 0 {
		goto c
	}
	goto U
cT:
	bZ = *(*float64)(unsafe.Add(a, uint32(bT)))
	if a3&-129 == 67 {
		ja = 0
		jb = *(*int32)(unsafe.Add(a, _consts[0]))
		jc = *(*int32)(unsafe.Add(a, uint32(jb+base.I32_trunc_sat_f64_u(bZ))))
		aH = base.B2i32(jc != ja)
		goto N
	}
	if a3 == 4 {
		aH = base.F64_ne(bZ, float64(0))
		goto N
	}
	aH = base.B2i32(base.I32_trunc_sat_f64_u(bZ) != 0)
	goto N
}
func Fn858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, z, av, dD, dE, dF, dG, dH, dI, dJ, dK, l, bl, S, aw, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, ax, dW, ay, A, dX, dY int64
	var dZ, d0, az, n, bm, d1, d2, d3, d4, g, o, bn, d5, d6, d7, bo int64
	var d8, d9, bp, ea, eb, ec, ed, bq, ee, ef, br, eg, eh, bs, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, aA, ex, aB int64
	var ey, c, bt, bu, aC, T, ez, eA, eB, eC, U, eD, bv, V, bw, eE int32
	var eF, aD, eG, eH, eI, i, bx, by, bz, aE, W, eJ, eK, eL, B, X int32
	var bA, bB, bC, eM, Y, bD, bE, C, eN, eO, bF, bG, aF, bH, r, aG int32
	var bI, bJ, bK, bL, aH, bM, D, aI, bN, bO, bP, bQ, Z, aJ, E, bR int32
	var bS, bT, aK, aL, bU, bV, bW, bX, bY, aM, aa, bZ, b0, eP, b1, ab int32
	var aN, eQ, b2, aO, b3, b4, F, b5, b6, aP, eR, eS, b7, b8, aQ, eT int32
	var eU, eV, b9, eW, eX, ac, b, G, e, ad, j, ae, af, eY, ca, eZ int32
	var cb, H, e0, ag, cc, I, p, cd, s, e1, e2, e3, ce, e4, e5, cf int32
	var cg, t, e6, e7, e8, ch, e9, ci, cj, fa, ah, ck, ai, aR, cl, u int32
	var aS, cm, cn, co, cp, aT, cq, J, aU, cr, cs, ct, cu, aj, aV, K int32
	var cv, cw, cx, aW, aX, cy, cz, cA, cB, cC, aY, ak, cD, cE, fb, cF int32
	var al, aZ, fc, cG, a0, cH, cI, L, cJ, cK, k, cL, am, a1, a2, v int32
	var cM, cN, cO, cP, an, cQ, fd, fe, cR, cS, N, a3, ff, cT, fg, cU int32
	var a4, a5, ao, cV, cW, cX, ap, a6, aq, fh, cY, O, cZ, c0, fi, c1 int32
	var c2, fj, c3, a7, fk, fl, c4, a8, c5, c6, P, c7, fm, fn, a9, ba int32
	var bb, fo, c8, fp, w, fq, c9, fr, fs, ar, da, ft, fu, db, dc, dd int32
	var de, df, as, fv, bc, bd, fw, dg, dh, fx, di, dj, fy, dk, dl, fz int32
	var dm, dn, do, fA, fB, dp, dq, be, fC, bf, d, bg, bh, dr, ds, dt int32
	var du, bi, fD, fE, fF, dv, fG, fH, x, Q, R, fI int32
	var dw, fJ, fK, fL, fM, fN, fO, dx, dy, fP, fQ, at, bj, fR, f, au float64
	var dz, dA, bk, q, y, dB, fS, fT, dC float64
	_, _ = eR, fA
	h = 0
	ey = m.G0
	c = ey - 624
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = h
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == h {
		goto E
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if z != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(dw) != 0 {
		goto o
	}
E:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[3]))))
	aC = bt * 12
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	ez = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[5])))
	if uint32(ez) <= uint32(T) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4]))) = T + bu
	eA = *(*int32)(unsafe.Add(a, _consts[6]))
	eB = 72
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(T)>>4)))) = uint8(eB)
	U = T
G:
	eD = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	V = bv + U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 4
	bw = U + 16
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	base.MemoryFill(m, bv+bw, int32(0), int32(32))
	x = l0
	Q = c
	R = U
f:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(R)
	m.G0 = Q + 624
	return
p:
	Fn2003(m, 42, 5760)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 0 {
		goto p
	}
	if av != 7 {
		goto H
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fJ) == 0 {
		goto p
	}
H:
	if base.I32_wrap_i64(av) != 33 {
		goto I
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = dE
	Fn859(m, c+608, c+400, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
J:
	fK = *(*float64)(unsafe.Add(a, uint32(c)+608))
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = dI
	aD = base.I32_trunc_sat_f64_u(fK)
	eG = Fn716(m, c+384)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		x = l0
		Q = c
		R = aD
		goto f
	}
	eI = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	by = 7
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[3]))))
	aE = bx * 12
	W = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5])))
	if uint32(eJ) <= uint32(W) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4]))) = W + bz
	eK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eK+int32(uint32(W)>>4)))) = uint8(by)
	B = W
L:
	X = i + B
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(X))) = 281474976841728
	bA = B + 16
	bB = 2147483647
	if uint32(bA) < uint32(bB) {
		goto M
	}
	bC = bB
N:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = 7
	*(*float64)(unsafe.Add(a, uint32(c)+560)) = base.F64_convert_i32_u(B)
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = dK
	Fn679(m, c+608, c+368, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	fL = *(*float64)(unsafe.Add(a, uint32(c)+608))
	Y = i + base.I32_trunc_sat_f64_u(fL)
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bD < 1 {
		goto O
	}
	bE = bD
	C = eI
P:
	if uint32(bE) <= uint32(C) {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(eN) <= uint32(C) {
		goto g
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(i+eO+C<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = l
h:
	S = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = S
	aw = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = S
	bG = base.I32_wrap_i64(S)
	if bG == 5 {
		aP = 0
		goto q
	}
	fM = *(*float64)(unsafe.Add(a, uint32(c)+512))
	aF = base.I32_trunc_sat_f64_u(fM)
	bH = 2147483647
	if uint32(aF) < uint32(bH) {
		goto R
	}
	r = bH
S:
	aG = *(*int32)(unsafe.Add(a, uint32(i+aF)))
	if bG != 67 {
		goto T
	}
	bI = 1
	bJ = aG << (uint(bI) % 32)
	if bI <= bJ {
		goto U
	}
	F = 374761393
i:
	b5 = (int32(uint32(F)>>15) ^ F) * -2048144777
	b6 = (int32(uint32(b5)>>13) ^ b5) * -1028477379
	aP = int32(uint32(b6)>>16) ^ b6
q:
	dL = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = dO
	eR = Fn720(m, c+352, c+336, aP, 14)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b7 = C + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b7 < b8 {
		bE = b8
		C = b7
		goto P
	}
O:
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+576)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = z
	dP = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = dP
	aQ = base.I32_wrap_i64(z)
	if aQ == 7 {
		goto r
	}
	if aQ != 33 {
		goto V
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = dR
	Fn665(m, c+592, c+320)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(c)+600))
	fN = *(*float64)(unsafe.Add(a, uint32(c)+592))
	dx = fN
	ax = dS
W:
	if base.I32_wrap_i64(ax) == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = ax
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = dx
X:
	dW = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = dW
	ay = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = ay
	if ay == 0 {
		x = l0
		Q = c
		R = aD
		goto f
	}
	ac = l0
	b = c
	A = ay
	G = aD
	e = i
	ad = B
	j = X
	ae = i + 17
	af = i + 4
Y:
	dy = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if A != 7 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		x = ac
		Q = b
		R = G
		goto f
	}
Z:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	Fn679(m, b+608, b+288, 1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	fP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ca = base.I32_trunc_sat_f64_u(fP)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ca)
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d0
	Fn679(m, b+608, b+272, 5)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	cb = base.I32_trunc_sat_f64_u(fQ)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(cb)
	H = e + ca
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if e0 == 0 {
		bf = ac
		d = b
		bg = G
		bh = e
		dr = ad
		ds = j
		dt = ae
		du = af
		goto aa
	}
	ag = e + cb
	cc = 0
	at = float64(0)
	I = cc
	p = cc
ab:
	if -1 < I {
		s = I
		goto ac
	}
	if base.F64_gt(at, float64(0)) != 0 {
		goto ad
	}
	cd = 0
ae:
	s = cd
ac:
	if 2147483646 < uint32(s) {
		goto t
	}
	if base.F64_ne(at, base.F64_convert_i32_u(s)) != 0 {
		goto t
	}
	bj = float64(0)
	az = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(e1) <= uint32(s) {
		f = bj
		g = az
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(e2) <= uint32(s) {
		f = bj
		g = az
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+e3+s<<3)))
	if n == 0 {
		f = bj
		g = az
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto af
	}
	f = base.F64_reinterpret_i64(n)
	g = 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = f
	au = base.F64_convert_i32_s(p)
	e5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	cf = base.F64_lt(au, base.F64_convert_i32_u(e5))
	if cf != 0 {
		goto ag
	}
	if cf != 0 {
		goto ah
	}
	dz = float64(0)
ai:
	bk = dz
aj:
	ck = p + 1
	ai = base.I32_wrap_i64(g)
	if ai == 5 {
		k = 0
		goto u
	}
	aR = base.I32_trunc_sat_f64_u(f)
	cl = 2147483647
	if uint32(aR) < uint32(cl) {
		goto ak
	}
	u = cl
al:
	aS = *(*int32)(unsafe.Add(a, uint32(e+aR)))
	if ai != 67 {
		goto am
	}
	cm = 1
	cn = aS << (uint(cm) % 32)
	if cm <= cn {
		goto an
	}
	L = 374761393
j:
	cJ = (int32(uint32(L)>>15) ^ L) * -2048144777
	cK = (int32(uint32(cJ)>>13) ^ cJ) * -1028477379
	k = int32(uint32(cK)>>16) ^ cK
u:
	if ck < p {
		goto ao
	}
	cL = ck
ap:
	if ad == 0 {
		goto b
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if am != 0 {
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = a1 * 20
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cM = a2 + v
	if ai != 5 {
		goto ar
	}
	if a2 < 1 {
		goto b
	}
	cN = base.I32_trunc_sat_f64_u(f)
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto as
	}
	cP = cO
at:
	an = v
au:
	cQ = e + an
	fd = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	if fd != cP {
		goto av
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+18))))
	if fe&255 == 5 {
		w = an
		goto d
	}
av:
	cR = an + 20
	if cR < cM {
		an = cR
		goto au
	}
b:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	fA = Fn720(m, b+64, b+48, k, 14)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if base.F64_eq(bk, float64(0)) != 0 {
		goto e
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ep
	Fn2087(m, b+608, G, b+32)
	a = m.M
e:
	if base.F64_ne(bk, float64(0)) != 0 {
		goto aw
	}
	dp = p
ax:
	dq = I + 1
	if dq < I {
		goto ay
	}
	be = dq
az:
	dB = base.F64_convert_i32_s(be)
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(dB, base.F64_convert_i32_u(fC)) != 0 {
		at = dB
		I = be
		p = dp
		goto ab
	}
	bf = ac
	d = b
	bg = G
	bh = e
	dr = ad
	ds = j
	dt = ae
	du = af
aa:
	*(*int64)(unsafe.Add(a, uint32(d)+584)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+576)) = dy
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = A
	eq = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+608)) = eq
	bi = base.I32_wrap_i64(A)
	if bi == 7 {
		goto k
	}
	if bi != 33 {
		goto aA
	}
	er = *(*int64)(unsafe.Add(a, uint32(d)+584))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = es
	Fn665(m, d+592, d+16)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(d)+600))
	fS = *(*float64)(unsafe.Add(a, uint32(d)+592))
	dC = fS
	aA = et
aB:
	if base.I32_wrap_i64(aA) == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = aA
	*(*float64)(unsafe.Add(a, uint32(d)+608)) = dC
aC:
	ex = *(*int64)(unsafe.Add(a, uint32(d)+608))
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = ex
	aB = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(d)+504)) = aB
	if aB != 0 {
		ac = bf
		b = d
		A = aB
		G = bg
		e = bh
		ad = dr
		j = ds
		ae = dt
		af = du
		goto Y
	}
	x = bf
	Q = d
	R = bg
	goto f
F:
	eC = Fn2005(m, bu, 72)
	a = m.M
	U = eC
	goto G
I:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = dG
	Fn679(m, c+608, c+416, 5)
	a = m.M
	eF = m.ExcPending
	if eF == 0 {
		goto J
	}
a:
	return
K:
	eL = Fn2005(m, bz, by)
	a = m.M
	B = eL
	goto L
M:
	bC = bA
	goto N
g:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = bl
	goto h
Q:
	if l&4398046511104 != 0 {
		bF = c + 608
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
R:
	r = aF
	goto S
T:
	aM = r + aG
	if aG < 4 {
		ab = r
		aN = 374761393
		goto aD
	}
	aa = r
	bZ = 374761393
aE:
	b0 = aa + 4
	eP = *(*int32)(unsafe.Add(a, uint32(i+4+aa)))
	b1 = base.I32_rotl(eP*-1028477379+bZ, int32(17)) * 668265263
	if aa+8 <= aM {
		aa = b0
		bZ = b1
		goto aE
	}
	ab = b0
	aN = b1
aD:
	if aM == ab {
		aO = aN
		goto aF
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i+ab)+4))
	b2 = -1
	aO = base.I32_rotl(eQ&int32(int64(b2<<(uint((aM-ab)<<3)%32))^int64(b2))*-1028477379+aN, int32(17)) * 668265263
aF:
	b3 = (int32(uint32(aO)>>15) ^ aO) * -2048144777
	b4 = (int32(uint32(b3)>>13) ^ b3) * -1028477379
	aP = int32(uint32(b4)>>16) ^ b4
	goto q
U:
	bK = r + bJ
	bL = 0
	aH = bL
	bM = bL
	D = r + 2
	aI = 374761393
aG:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i+D+2))))
	bO = int32(int64(bN&255<<(uint(aH)%32)) | int64(bM))
	bP = aH + 8
	if bP != 32 {
		Z = bP
		aJ = bO
		E = aI
		goto aH
	}
	bQ = 0
	Z = bQ
	aJ = bQ
	E = base.I32_rotl(bO*-1028477379+aI, int32(17)) * 668265263
aH:
	bR = int32(uint32(bN) >> 8)
	if bR == 0 {
		aK = Z
		aL = aJ
		goto aI
	}
	bS = int32(int64(bR<<(uint(Z)%32)) | int64(aJ))
	bT = Z + 8
	if bT == 32 {
		goto aJ
	}
	aK = bT
	aL = bS
aI:
	if bK <= D {
		goto aK
	}
	bW = aK
	bX = aL
	bY = E
aL:
	aH = bW
	bM = bX
	D = D + 2
	aI = bY
	goto aG
aK:
	if aK == 0 {
		F = E
		goto i
	}
	F = base.I32_rotl(aL*-1028477379+E, int32(17)) * 668265263
	goto i
aJ:
	bU = base.I32_rotl(bS*-1028477379+E, int32(17)) * 668265263
	bV = 0
	if D < bK {
		bW = bV
		bX = bV
		bY = bU
		goto aL
	}
	F = bU
	goto i
s:
	Fn1040(m, c+608, aQ)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto X
r:
	fO = *(*float64)(unsafe.Add(a, uint32(c)+608))
	b9 = i + base.I32_trunc_sat_f64_u(fO)
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+5)))
	eW = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	dx = base.F64_convert_i32_s(eW)
	ax = dV
	goto W
V:
	dT = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dU
	Fn663(m, c+608, c+304)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+616))
	if eV != 7 {
		goto s
	}
	goto r
ad:
	cd = -1
	goto ae
w:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	fR = *(*float64)(unsafe.Add(a, uint32(b)+608))
	f = fR
	g = d4
	goto c
t:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = at
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	Fn657(m, b+608, b+256, b+240)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto w
af:
	if n&4398046511104 != 0 {
		ce = b + 608
		*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto w
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	g = int64(uint64(n)>>43) & 255
	goto c
ag:
	if -1 < p {
		t = p
		goto aM
	}
	if base.F64_gt(au, float64(0)) != 0 {
		goto aN
	}
	cg = 0
aO:
	t = cg
aM:
	if 2147483646 < uint32(t) {
		goto x
	}
	if base.F64_ne(au, base.F64_convert_i32_u(t)) != 0 {
		goto x
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(e6) <= uint32(t) {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(e7) <= uint32(t) {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+e8+t<<3)))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
m:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d9
aQ:
	dA = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bp != 1 {
		goto aR
	}
	ah = base.B2i32(g == 1) & base.F64_eq(dA, f)
n:
	bk = base.F64_convert_i32_s(ah)
	goto aj
ah:
	dz = float64(1)
	goto ai
aN:
	cg = -1
	goto aO
l:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	goto m
x:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d7
	Fn657(m, b+544, b+224, b+208)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aQ
aP:
	if o&4398046511104 != 0 {
		ch = b + 608
		*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
aR:
	ci = base.I32_wrap_i64(g)
	cj = base.I32_wrap_i64(bp)
	if cj&-129 != 67 {
		goto aS
	}
	if ci&-129 == 67 {
		ea = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
		ed = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = ed
		fa = Fn2095(m, b+192, b+176)
		a = m.M
		ah = fa
		goto n
	}
aS:
	if cj != ci {
		ah = 0
		goto n
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(dA) == base.I32_trunc_sat_f64_u(f))
	goto n
ak:
	u = aR
	goto al
am:
	aY = aS + u
	if aS < 4 {
		al = u
		aZ = 374761393
		goto aT
	}
	ak = u
	cD = 374761393
aU:
	cE = ak + 4
	fb = *(*int32)(unsafe.Add(a, uint32(af+ak)))
	cF = base.I32_rotl(fb*-1028477379+cD, int32(17)) * 668265263
	if ak+8 <= aY {
		ak = cE
		cD = cF
		goto aU
	}
	al = cE
	aZ = cF
aT:
	if aY == al {
		a0 = aZ
		goto aV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e+al)+4))
	cG = -1
	a0 = base.I32_rotl(fc&int32(int64(cG<<(uint((aY-al)<<3)%32))^int64(cG))*-1028477379+aZ, int32(17)) * 668265263
aV:
	cH = (int32(uint32(a0)>>15) ^ a0) * -2048144777
	cI = (int32(uint32(cH)>>13) ^ cH) * -1028477379
	k = int32(uint32(cI)>>16) ^ cI
	goto u
an:
	co = cn + u
	cp = 0
	aT = cp
	cq = cp
	J = u + 2
	aU = 374761393
aW:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e+J+2))))
	cs = int32(int64(cr&255<<(uint(aT)%32)) | int64(cq))
	ct = aT + 8
	if ct != 32 {
		aj = ct
		aV = cs
		K = aU
		goto aX
	}
	cu = 0
	aj = cu
	aV = cu
	K = base.I32_rotl(cs*-1028477379+aU, int32(17)) * 668265263
aX:
	cv = int32(uint32(cr) >> 8)
	if cv == 0 {
		aW = aj
		aX = aV
		goto aY
	}
	cw = int32(int64(cv<<(uint(aj)%32)) | int64(aV))
	cx = aj + 8
	if cx == 32 {
		goto aZ
	}
	aW = cx
	aX = cw
aY:
	if co <= J {
		goto a0
	}
	cA = aW
	cB = aX
	cC = K
a1:
	aT = cA
	cq = cB
	J = J + 2
	aU = cC
	goto aW
a0:
	if aW == 0 {
		L = K
		goto j
	}
	L = base.I32_rotl(aX*-1028477379+K, int32(17)) * 668265263
	goto j
aZ:
	cy = base.I32_rotl(cw*-1028477379+K, int32(17)) * 668265263
	cz = 0
	if J < co {
		cA = cz
		cB = cz
		cC = cy
		goto a1
	}
	L = cy
	goto j
ao:
	cL = 2147483647
	goto ap
y:
	if do != 0 {
		goto e
	}
	goto b
z:
	if base.F64_lt(y, float64(0)) != 0 {
		goto a2
	}
	dm = 2147483647
a3:
	if base.F64_ne(y, y) != 0 {
		goto a4
	}
	dn = dm
a5:
	do = dn
	goto y
aq:
	if ai != 5 {
		goto a6
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if c9 == 0 {
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, _consts[33]))
	fs = *(*int32)(unsafe.Add(a, uint32(e+fr+am*24)+8))
	ar = ae + fs
	da = c9
a7:
	ft = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if ft != base.I32_trunc_sat_f64_u(f) {
		goto a8
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fu&255 == 5 {
		goto e
	}
a8:
	db = da + -1
	if db == 0 {
		goto b
	}
	ar = ar + 12
	da = db
	goto a7
d:
	if w == 0 {
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(w-fq), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto z
	}
	do = base.I32_trunc_sat_f64_s(y)
	goto y
ar:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cS&8 != 0 {
		goto a9
	}
	if a2 < 1 {
		goto b
	}
	N = v
ba:
	a3 = e + N
	ff = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ff != k {
		goto bb
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if cT == base.I32_trunc_sat_f64_u(f) {
		w = N
		goto d
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(a3+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cT)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	ee = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ef
	fg = Fn2095(m, b+96, b+80)
	a = m.M
	if fg != 0 {
		w = N
		goto d
	}
bb:
	cU = N + 20
	if cU < cM {
		N = cU
		goto ba
	}
	goto b
as:
	cP = cN
	goto at
a9:
	if cS&32 == 0 {
		goto bc
	}
	a4 = e + v
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+19)))
	ao = a5 & 31
	cV = int32(1) << (uint(a5) % 32)
	if cV < 16 {
		ap = 0
		goto A
	}
	if 15 < uint32(ao) {
		goto bd
	}
	q = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
be:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ap = base.I32_trunc_sat_f64_s(q)
A:
	a6 = int32(int64(a4) + int64(int32(20)<<(uint(a5)%32)))
	if ap == 0 {
		goto bf
	}
	base.MemoryFill(m, a6, int32(0), ap)
bf:
	if a1 < 1 {
		goto bg
	}
	aq = 0
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(a4+aq*20)))
	cY = fh
bi:
	O = cY & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if cV < 32769 {
		goto bj
	}
	cZ = 2
	c0 = a6 + int32(uint32(O)>>(uint(cZ)%32))*20 + O<<(uint(cZ)%32)&12
	fi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if fi != 0 {
		goto C
	}
	c1 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	a7 = c1
bk:
	if a7 != a1 {
		aq = a7
		goto bh
	}
bg:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	fl = fk & 223
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(fl)
bc:
	c4 = e + v
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+19)))
	c5 = int32(int64(c4) + int64(int32(20)<<(uint(a8)%32)))
	c6 = k
bl:
	P = c6 & int32(int64(int32(2)<<(uint(a8)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a8)%32) < 32769 {
		goto bm
	}
	c7 = 2
	fm = *(*int32)(unsafe.Add(a, uint32(c5+int32(uint32(P)>>(uint(c7)%32))*20+P<<(uint(c7)%32)&12)))
	a9 = fm
bn:
	if a9 == 0 {
		goto b
	}
	ba = v + -20 + a9*20
	bb = e + ba
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fo != k {
		goto bo
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if c8 == base.I32_trunc_sat_f64_u(f) {
		w = ba
		goto d
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(c8)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	eg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eh
	fp = Fn2095(m, b+128, b+112)
	a = m.M
	if fp != 0 {
		w = ba
		goto d
	}
bo:
	c6 = P + 1
	goto bl
B:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bp
	}
	cW = 2147483647
bq:
	if base.F64_ne(q, q) != 0 {
		goto br
	}
	cX = cW
bs:
	ap = cX
	goto A
bd:
	q = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto be
bp:
	cW = -2147483648
	goto bq
br:
	cX = 0
	goto bs
bt:
	c3 = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(c3)
	a7 = c3
	goto bk
C:
	cY = O + 1
	goto bi
bj:
	c2 = a6 + O>>3*20 + O<<1&14
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	if fj == 0 {
		goto bt
	}
	goto C
bm:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c5+P>>3*20+P<<1&14))))
	a9 = fn
	goto bn
a6:
	if am == 1 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, _consts[33]))
	dd = am * 24
	de = dc + dd
	df = e + de
	as = int32(*(*uint16)(unsafe.Add(a, uint32(df)+6)))
	if 11 < uint32(as) {
		goto bu
	}
	if as == 0 {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bc = e + fv + 8
	bd = 0
bv:
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fw == k {
		goto bw
	}
	dg = bd + 1
	if as != dg {
		bc = bc + 12
		bd = dg
		goto bv
	}
	goto b
D:
	fy = *(*int32)(unsafe.Add(a, uint32(e+dj+dd)+8))
	dk = e + fy + di*12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl == base.I32_trunc_sat_f64_u(f) {
		goto e
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(dk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(dl)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	ei = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	fz = Fn2095(m, b+160, b+144)
	a = m.M
	if fz == 0 {
		goto b
	}
	goto e
bw:
	di = bd + 1
	dj = dc
	goto D
bu:
	dh = Fn1189(m, de, as, k)
	a = m.M
	if dh == 0 {
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, _consts[33]))
	di = dh
	dj = fx
	goto D
a2:
	dm = -2147483648
	goto a3
a4:
	dn = 0
	goto a5
aw:
	dp = cL
	goto ax
ay:
	be = 2147483647
	goto az
v:
	Fn1040(m, d+608, bi)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto aC
k:
	fT = *(*float64)(unsafe.Add(a, uint32(d)+608))
	dv = bh + base.I32_trunc_sat_f64_u(fT)
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(dv)+5)))
	fG = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	dC = base.F64_convert_i32_s(fG)
	aA = ew
	goto aB
aA:
	eu = *(*int64)(unsafe.Add(a, uint32(d)+584))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d))) = ev
	Fn663(m, d+608, d)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)+616))
	if fF != 7 {
		goto v
	}
	goto k
	goto k
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, Q, ar, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, as, bQ int64
	var bR, at, R, au, bS, bT, bU, bV, bW, bX, av, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, aw, ax, b7, b8, b9, ca, cb, cc, cd, ay, az, S int64
	var ce, cf, cg, T, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aA, cr int64
	var cs, aB, ct, cu, cv, cw, cx, cy, U, aC, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, aD, aE, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, aF, cX, cY, aG, cZ, aH, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, aI, s, c8, c9, da, aJ, t, db, dc, dd, aK, aL, de, df int64
	var dg, dh, di, dj, aM, u, dk, dl, dm, aN, v, dn, do, dp, aO, aP int64
	var dq, b, V, aQ, dr, ds, dt, aR, du, dv, dw, dx, dy, W, dz, aS int32
	var dA, aT, aU, X, w, dB, dC, dD, dE, x, dF, aV, y, aW, dG, dH int32
	var dI, dJ, dK, Y, dL, dM, dN, z, dO, dP, dQ, aX, aY, Z, A, dR int32
	var dS, dT, dU, e, dV, aZ, B, a0, a1, dW, dX, h, C, aa, D, a2 int32
	var dY, E, F, a3, a4, p, ab, a5, a6, ac, a7, a8, a9, f, ba, dZ int32
	var d0, G, ad, d1, bb, d2, d3, d4, d5, bc, bd, d6, be, d7, d8, d9 int32
	var ea, bf, bg, eb, ec, bh, bi, H, ed, I, ee, bj, ae, q, af, ef int32
	var eg int32
	var bk, eh, ei, ej, ag, bl, ah, bm, ai, bn, r, bo, bp, bq, br, aj float64
	var ek, J, ak, bs, bt, al, bu, am, an, K, el, L, l, d, em, N float64
	var ao, bv, i, en, eo, bw, ep, j, eq, er, es, n, ap, bx, by, O float64
	var bz, bA, o, g, bB, et, k, eu, bC, ev, bD, aq, ew, P, bE float64
	c = 0
	dq = m.G0
	b = dq - 1168
	m.G0 = b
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
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = base.I32_wrap_i64(Q)
	if V&-129 == 67 {
		goto f
	}
	if V < 6 {
		goto f
	}
	ar = Q & 4294967295
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = base.I32_trunc_sat_f64_u(bk)
	if base.B2i32(ar == 7)&base.B2i32(aQ == 0) != 0 {
		goto f
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bF&4294967167 != 67 {
		goto D
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bH
E:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bN
	Fn824(m, b+1072, b+880)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if dt != 6 {
		goto b
	}
	if V != 9 {
		goto b
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(eh) != 62408 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bk
	if ar != 9 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bP
	Fn582(m, b+1152, b+864)
	a = m.M
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aR = base.I32_trunc_sat_f64_u(ei)
	if aR == 0 {
		goto F
	}
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du+aR))))
	if dv != 0 {
		goto b
	}
F:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bR
	at = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = as
	Fn580(m, b+1136, b+848, b+832)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if dx != 6 {
		goto b
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(ej) != 67960 {
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	W = dy + aQ
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if dz&32 != 0 {
		goto b
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	au = R & 4294967295
	if au != 0 {
		goto G
	}
	aS = base.I32_trunc_sat_f64_u(ag)
	if aS != 0 {
		goto H
	}
	r = float64(4.294967295e+09)
g:
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[3]))))
	X = aT * 12
	w = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	dB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if uint32(dB) <= uint32(w) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = w + aU
	dC = *(*int32)(unsafe.Add(a, _consts[6]))
	dD = 72
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(w)>>4)))) = uint8(dD)
	x = w
J:
	dF = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aV + x
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	aW = x + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, aV+aW, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(x)
	if base.F64_ne(r, float64(0)) != 0 {
		goto K
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
m:
	m.G0 = b + 1168
	return
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto m
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aa = base.I32_trunc_sat_f64_u(el)
	D = C + aa
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a2 != -1 {
		f = a2
		goto n
	}
	L = float64(0)
	dY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	F = *(*int32)(unsafe.Add(a, uint32(C+(dY-E)+-4)))
	if F < 0 {
		d = L
		goto d
	}
	if 83 <= h {
		goto L
	}
	p = 1
i:
	ab = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if -1 < ab {
		goto M
	}
	if F < E {
		d = L
		goto d
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(F-E), base.F64_convert_i32_u(p)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto o
	}
	ac = base.I32_trunc_sat_f64_s(l)
N:
	if ac < 0 {
		d = L
		goto d
	}
	a7 = ac
O:
	d = base.F64_convert_i32_u(a7)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_s(d)
n:
	if f == 0 {
		goto P
	}
	ba = 0
	if ba < f {
		goto Q
	}
	af = ba
	P = base.F64_convert_i32_s(f)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	bE = base.F64_convert_i32_s(af)
	if h != 195 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = P
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aM
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = u
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	Fn1155(m, b+1104, b+176, b+160, b+144)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn2087(m, b+1152, e, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
s:
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if 9218868437227405312 <= base.I64_reinterpret_f64(bt)&9223372036854775807 {
		goto S
	}
	al = base.F64_trunc(bt)
	bu = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(al, base.F64_mul(base.F64_trunc(base.F64_mul(al, float64(2.3283064365386963e-10))), bu)), al)
	if base.F64_lt(am, float64(0)) != 0 {
		goto T
	}
	an = am
U:
	if base.F64_ne(an, float64(0)) != 0 {
		K = an
		goto h
	}
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
t:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cC
	Fn750(m, b+1152, b+624)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto s
f:
	Fn2003(m, 42, 39904)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
	Fn576(m, b+1152, b+896)
	a = m.M
	dr = m.ExcPending
	if dr == 0 {
		goto E
	}
a:
	return
b:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	ax = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ax
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aw
	Fn580(m, b+1040, b+816, b+800)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if b9&4294967167 != 67 {
		goto V
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cb
W:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	Fn640(m, b+1152, b+768, 117)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ce
	if 1 < uint64(S+-1) {
		goto X
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto j
	}
u:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = co
	Fn640(m, b+1152, b+720, 121)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(ek, float64(0)) != 0 {
		goto Y
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cq
Z:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cv
	Fn875(m, b+992, b+672, b+656, b+640)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[3]))))
	Z = aX * 12
	A = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	dR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(dR) <= uint32(A) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = A + aY
	dS = *(*int32)(unsafe.Add(a, _consts[6]))
	dT = 72
	*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(A)>>4)))) = uint8(dT)
	e = A
ab:
	dV = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aZ + e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	a0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aZ+a0, int32(0), int32(32))
	J = base.F64_convert_i32_u(e)
	ak = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aC = U & 4294967295
	if aC != 0 {
		goto ac
	}
	bs = float64(4.294967295e+09)
	a1 = base.I32_trunc_sat_f64_u(ak)
	if a1 == 0 {
		K = bs
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ak
	if a1 == 0 {
		K = bs
		goto h
	}
	goto t
v:
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I64_reinterpret_f64(bl)&9223372036854775807 <= 9218868437227405311 {
		goto ad
	}
	r = float64(0)
	goto g
w:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	Fn750(m, b+1152, b+64)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto v
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ag
	if au != 1 {
		goto w
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bT
	goto v
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ag
	if aS != 0 {
		goto w
	}
	r = float64(4.294967295e+09)
	goto g
ad:
	ah = base.F64_trunc(bl)
	bm = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), bm)), ah)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto ae
	}
	bn = ai
af:
	r = bn
	goto g
ae:
	bn = base.F64_add(ai, bm)
	goto af
I:
	dE = Fn2005(m, aU, 72)
	a = m.M
	x = dE
	goto J
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = r
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = av
	dG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	Fn884(m, b+1152, b+48, b+32, b+16, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dG
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto m
V:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cd
	Fn576(m, b+1152, b+784)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto W
j:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ci
	Fn640(m, b+1152, b+736, 118)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ck
	goto u
X:
	if S == 0 {
		goto j
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cg
	Y = b + 752
	T = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if T != 1 {
		goto ag
	}
	bq = *(*float64)(unsafe.Add(a, uint32(Y)))
	br = float64(0)
	z = base.F64_gt(bq, br) | base.F64_lt(bq, br)
k:
	if z != 0 {
		goto u
	}
	goto j
ag:
	aj = *(*float64)(unsafe.Add(a, uint32(Y)))
	if T&-129 == 67 {
		dL = 0
		dM = *(*int32)(unsafe.Add(a, _consts[0]))
		dN = *(*int32)(unsafe.Add(a, uint32(dM+base.I32_trunc_sat_f64_u(aj))))
		z = base.B2i32(dN != dL)
		goto k
	}
	if T == 4 {
		z = base.F64_ne(aj, float64(0))
		goto k
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0)
	goto k
Y:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cs
	aB = 4678684759465918464
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	Fn897(m, b+1040, b+704, b+688)
	a = m.M
	goto Z
aa:
	dU = Fn2005(m, aY, 72)
	a = m.M
	e = dU
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ak
	if aC != 1 {
		goto t
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cA
	goto s
T:
	an = base.F64_add(am, bu)
	goto U
L:
	if !(85 <= uint32(h)) {
		p = 2
		goto i
	}
	if !(87 <= uint32(h)) {
		p = 4
		goto i
	}
	if h == 90 {
		goto ah
	}
	a3 = 8
ai:
	if h == 89 {
		goto aj
	}
	a4 = a3
ak:
	p = a4
	goto i
ah:
	a3 = 4
	goto ai
aj:
	a4 = 2
	goto ak
o:
	if base.F64_lt(l, float64(0)) != 0 {
		goto al
	}
	a5 = 2147483647
am:
	if base.F64_ne(l, l) != 0 {
		goto an
	}
	a6 = a5
ao:
	ac = a6
	goto N
M:
	if ab*p+E <= F {
		a7 = ab
		goto O
	}
	d = L
	goto d
al:
	a5 = -2147483648
	goto am
an:
	a6 = 0
	goto ao
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ap
	}
	a8 = 2147483647
aq:
	if base.F64_ne(d, d) != 0 {
		goto ar
	}
	a9 = a8
as:
	f = a9
	goto n
ap:
	a8 = -2147483648
	goto aq
ar:
	a9 = 0
	goto as
Q:
	N = base.F64_convert_i32_u(f)
	G = 0
at:
	ao = base.F64_convert_i32_s(G)
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ad = G
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	i = base.F64_convert_i32_s(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if d1 != 9 {
		goto x
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bb = C + base.I32_trunc_sat_f64_u(en)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+20)))
	if d2 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ad
av:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cQ
	Fn823(m, b+976, b+560, b+544)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if d5 != 7 {
		goto y
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(eo) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i
	if base.F64_ne(bv, float64(0)) != 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bw = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bw
	j = bw
ax:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto z
	}
	q = base.I32_trunc_sat_f64_s(j)
l:
	if q < f {
		ad = q
		goto au
	}
	af = G
	P = N
	goto q
P:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	Fn823(m, b+912, b+112, b+96)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if d0 != 7 {
		goto ay
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(em) == 0 {
		goto az
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
az:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cI
	Fn2087(m, b+1152, e, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
x:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aD
	aE = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aE
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cM
	Fn660(m, b+1136, b+608, b+592, b+576)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto av
y:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if d6 != 9 {
		goto A
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+992))
	be = C + base.I32_trunc_sat_f64_u(eq)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+20)))
	if d7 != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(d8)
aA:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cZ
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	if base.I32_wrap_i64(aH) != 1 {
		goto aB
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	n = er
aC:
	ap = float64(0)
	if base.F64_gt(n, ap)|base.F64_lt(n, ap) != 1 {
		o = ap
		goto e
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		O = n
		goto aD
	}
	bx = float64(0)
	by = base.F64_trunc(n)
	if base.F64_eq(by, bx) != 0 {
		o = bx
		goto e
	}
	O = by
aD:
	bz = float64(0)
	if base.F64_le(O, bz) != 0 {
		o = bz
		goto e
	}
	bA = float64(9.007199254740991e+15)
	if base.F64_gt(O, bA) != 0 {
		o = bA
		goto e
	}
	o = O
e:
	if base.F64_gt(o, N) != 0 {
		goto aE
	}
	g = o
aF:
	if base.F64_ne(g, ao) != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i
	if base.F64_ne(bv, float64(0)) != 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bB = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bB
	k = bB
aI:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto B
	}
	q = base.I32_trunc_sat_f64_s(k)
	goto l
aw:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cW
	Fn1102(m, b+1136, b+272, b+256, b+240)
	a = m.M
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	j = ep
	goto ax
z:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aJ
	}
	bc = 2147483647
aK:
	if base.F64_ne(j, j) != 0 {
		goto aL
	}
	bd = bc
aM:
	q = bd
	goto l
aJ:
	bc = -2147483648
	goto aK
aL:
	bd = 0
	goto aM
A:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aF
	cX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cY
	aG = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	Fn657(m, b+1136, b+528, b+512)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto aA
aB:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c1
	Fn750(m, b+1152, b+496)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	n = es
	goto aC
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	if h != 195 {
		goto aN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aI
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = s
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = da
	Fn1155(m, b+1104, b+432, b+416, b+400)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
aO:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	Fn2087(m, b+1152, e, b+384)
	a = m.M
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(K, base.F64_trunc(eu)) != 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aE:
	g = N
	goto aF
aH:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c7
	Fn1102(m, b+1136, b+320, b+304, b+288)
	a = m.M
	et = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	k = et
	goto aI
B:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aQ
	}
	bf = 2147483647
aR:
	if base.F64_ne(k, k) != 0 {
		goto aS
	}
	bg = bf
aT:
	q = bg
	goto l
aQ:
	bf = -2147483648
	goto aR
aS:
	bg = 0
	goto aT
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aJ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	db = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dd
	Fn1196(m, b+1104, b+480, b+464, b+448)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto aO
aP:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto C
	}
	H = base.I32_trunc_sat_f64_s(g)
aU:
	de = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = df
	Fn705(m, b+1152, b+368)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bC = float64(0)
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bD = base.F64_add(ev, float64(-1))
	if base.F64_lt(bD, bC) != 0 {
		goto aV
	}
	aq = bD
aW:
	if base.F64_ge(aq, float64(1)) == 0 {
		goto aX
	}
	I = 1
aY:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dh
	Fn1195(m, b+960, b+352, I)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dj
	Fn2087(m, b+1152, e, b+336)
	a = m.M
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(K, base.F64_trunc(ew)) != 0 {
		goto aZ
	}
	bj = I + 1
	if bj < I {
		goto a0
	}
	ae = bj
a1:
	if base.F64_ge(aq, base.F64_convert_i32_s(ae)) != 0 {
		I = ae
		goto aY
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = J
	if f <= H {
		af = H
		P = N
		goto q
	}
	G = H
	goto at
C:
	if base.F64_lt(g, float64(0)) != 0 {
		goto a2
	}
	bh = 2147483647
a3:
	if base.F64_ne(g, g) != 0 {
		goto a4
	}
	bi = bh
a5:
	H = bi
	goto aU
a2:
	bh = -2147483648
	goto a3
a4:
	bi = 0
	goto a5
aZ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aV:
	aq = bC
	goto aW
a0:
	ae = 2147483647
	goto a1
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = P
	aN = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = v
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	do = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	Fn1196(m, b+1104, b+224, b+208, b+192)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gp, w, c, aQ, ai, cq, gq, aj, ak, N, cr, cs, O, aR, ct, cu int32
	var aS, cv, cw, cx, o, al, cy, cz, gr, C, P, gs, gt, gu, aT, gv int32
	var cA, aU, am, gw, gx, cB, gy, gz, gA, gB, cC, cD, aV, an, gC, gD int32
	var gE, cE, gF, D, Q, gG, gH, gI, aW, gJ, cF, aX, ao, gK, gL, cG int32
	var gM, gN, gO, gP, s, t, gQ, f, cH, cI, cJ, cK, gR, gS, gT, cL int32
	var cM, gU, gV, gW, cN, cO, aY, i, ap, cP, cQ, cR, cS, cT, aq, aZ int32
	var cU, gX, cV, cW, cX, a0, cY, a1, a2, a3, cZ, c0, c1, c2, a4, a5 int32
	var a6, c3, c4, c5, c6, c7, c8, gY, g, c9, da, db, dc, gZ, g0, g1 int32
	var dd, de, g2, g3, g4, df, dg, a7, j, ar, dh, di, dj, dk, dl, as int32
	var a8, x, dm, dn, do, dp, a9, dq, R, dr, l, ds, ba, bb, h, b int32
	var y, g5, g6, d, dt, du, dv, dw, dx, dy, bc, dz, dA, at, bd, be int32
	var E, dB, dC, au, S, av, T, dD, U, z, aw, bf, bg, dE, bh, dF int32
	var bi, dG, dH, dI, dJ, dK, bj, bk, dL, bl, dM, dN, dO, bm, bn, dP int32
	var bo, dQ, dR, dS, dT, dU, dV, ax, F, bp, bq, dW, br, dX, bs, dY int32
	var dZ, d0, d1, d2, bt, bu, d3, bv, d4, d5, d6, bw, bx, d7, by, d8 int32
	var d9, ea, eb, ec, ed, ee, ay, ef, V, W, eg, X, A, az, bz, bA int32
	var eh, bB, ei, bC, ej, ek, el, em, en, bD, bE, eo, bF, ep, eq, er int32
	var bG, bH, es, bI, et, eu, ev, ew, ex, ey, aA, bJ, bK, ez, bL, eA int32
	var bM, eB, eC, eD, eE, eF, bN, eG, bO, bP, eH, eI, eJ, bQ, bR, eK int32
	var bS, eL, eM, eN, eO, eP, eQ, bT, eR, eS, eT, eU, bU, eV, e, Y int32
	var g7, bV, g8, eW, g9, eX, eY, eZ, e0, e1, e2, e3, e4, ha, e5, bW int32
	var bX, e6, bY, bZ, hb, aB, b0, hc, hd, e7, e8, aC, e9, b1, he, b2 int32
	var hf, hg, Z, fa, u, G, fb, fc, fd, fe, ff, fg, hh, H, aa, hi int32
	var hj, hk, b3, hl, fh, b4, aD, hm, hn, fi, ho, hp, hq, hr, fj, fk int32
	var b5, aE, hs, ht, hu, fl, hv, I, ab, hw, hx, hy, b6, hz, fm, b7 int32
	var aF, hA, hB, fn, hC, hD, hE, hF, aG, b8, fo, ac, fp, hG, b9, ca int32
	var fq, ad, hH, fr, cb, fs, ft, fu, fv, fw, fx, fy, fz, fA, hI, hJ int32
	var p, q, v, fB, cc, fC, fD int32
	var hK, aH, J, n, cd, ae, aI, af, ag, aJ, ah, k, K, hL, B, hM float64
	var hN, fE, fF, hO, fG, L, r, fH, fI float64
	var fJ, hP, hQ, fK, ce, hR, hS, fL, fM, cf, fN, cg, fO, fP, aK, fQ int64
	var fR, fS, hT, hU, hV, fT, ch, hW, hX, fU, fV, ci, fW, cj, fX, fY int64
	var aL, fZ, f0, f1, hY, aM, f2, f3, hZ, aN, f4, f5, h0, h1, h2, h3 int64
	var h4, f6, ck, h5, h6, f7, f8, cl, f9, cm, ga, gb, aO, gc, gd, ge int64
	var h7, h8, h9, gf, cn, ia, ib, gg, gh, co, gi, cp, gj, gk, aP, gl int64
	var gm, gn, ic int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gt, gy, gB, gH, gM, gP, g8, g9, hb, hj, ho, hr, hx, hC, hF
	gp = m.G0
	w = gp - 32
	m.G0 = w
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	hK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = base.I32_trunc_sat_f64_u(hK)
	ai = c + aQ
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cq != -1 {
		o = cq
		goto o
	}
	aH = float64(0)
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c+(gq-aj)+-4)))
	if ak < 0 {
		n = aH
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= N {
		goto I
	}
	O = 1
h:
	aR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < aR {
		goto J
	}
	if ak < aj {
		n = aH
		goto e
	}
	J = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(O)))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aS = base.I32_trunc_sat_f64_s(J)
K:
	if aS < 0 {
		n = aH
		goto e
	}
	cv = aS
L:
	n = base.F64_convert_i32_u(cv)
e:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(n)
o:
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	al = o << 1
	cy = al + 6
	if uint32(cy) < 8193 {
		goto M
	}
	cz = 67
	gr = m.G0
	C = gr - 32
	m.G0 = C
	P = cy
r:
	gs = *(*int32)(unsafe.Add(a, _consts[18]))
	if gs != 0 {
		goto N
	}
	Fn2007(m)
	a = m.M
	goto r
I:
	if !(85 <= uint32(N)) {
		O = 2
		goto h
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto h
	}
	if N == 90 {
		goto O
	}
	cr = 8
P:
	if N == 89 {
		goto Q
	}
	cs = cr
R:
	O = cs
	goto h
O:
	cr = 4
	goto P
Q:
	cs = 2
	goto R
p:
	if base.F64_lt(J, float64(0)) != 0 {
		goto S
	}
	ct = 2147483647
T:
	if base.F64_ne(J, J) != 0 {
		goto U
	}
	cu = ct
V:
	aS = cu
	goto K
J:
	if aR*O+aj <= ak {
		cv = aR
		goto L
	}
	n = aH
	goto e
S:
	ct = -2147483648
	goto T
U:
	cu = 0
	goto V
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto W
	}
	cw = 2147483647
X:
	if base.F64_ne(n, n) != 0 {
		goto Y
	}
	cx = cw
Z:
	o = cx
	goto o
W:
	cw = -2147483648
	goto X
Y:
	cx = 0
	goto Z
i:
	if uint32(aQ) < 2147483647 {
		goto aa
	}
	t = 2147483647
ab:
	cd = base.F64_convert_i32_u(s)
	if fJ == 67 {
		goto ac
	}
	gQ = m.G0
	f = gQ - 64
	m.G0 = f
	if l2 != 0 {
		goto ad
	}
	cH = 33741696
ae:
	aM = *(*int64)(unsafe.Add(a, uint32(cH)))
	if l2 != 0 {
		goto af
	}
	cI = 33741688
ag:
	ae = *(*float64)(unsafe.Add(a, uint32(cI)))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ae
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = f2
	f3 = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = f3
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = f2
	hZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hZ
	cJ = Fn2108(m, f+16, f)
	a = m.M
	if cJ != 2 {
		cL = cJ
		goto ah
	}
	if base.I32_wrap_i64(aM) == 2 {
		af = ae
		goto c
	}
	if aM&4294967167 != 67 {
		af = ae
		goto c
	}
	cK = base.I32_trunc_sat_f64_u(ae)
	if cK == 0 {
		goto ai
	}
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+cK)))
	cL = base.B2i32(gT == gR)
ah:
	if cL == 0 {
		af = ae
		goto c
	}
ai:
	if l2 != 0 {
		goto aj
	}
	cM = 3
ak:
	gU = 0
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	cN = Fn1983(m, gW, gU)
	a = m.M
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto al
	}
	aY = cO
am:
	i = 0
	ap = gV + aY
an:
	if 127 < uint32(i) {
		goto ao
	}
	if l2 != 0 {
		goto ap
	}
	if uint32(i+-65) < 26 {
		goto aq
	}
	cP = i
ar:
	cT = cP
as:
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(cT)
at:
	i = i + 1
	ap = ap + 2
	goto an
M:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+13)>>3))+uint32(_consts[69]))))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[3]))))
	aV = cC * 12
	an = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	gC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	if uint32(gC) <= uint32(an) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4]))) = an + cD
	gD = *(*int32)(unsafe.Add(a, _consts[6]))
	gE = 67
	*(*uint8)(unsafe.Add(a, uint32(gD+int32(uint32(an)>>4)))) = uint8(gE)
	s = an
	goto i
av:
	s = cB
	goto i
aw:
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = gz
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	hT = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(hT) >> 20)
	gA = *(*int32)(unsafe.Add(a, _consts[72]))
	gB = Fn1977(m, gA, 33561946, C)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = C + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[4]))) = am + cA
	gx = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gx+int32(uint32(am)>>4)))) = uint8(cz)
	cB = am
	goto s
N:
	gt = 0
	hP = *(*int64)(unsafe.Add(a, _consts[73]))
	hQ = *(*int64)(unsafe.Add(a, _consts[74]))
	fK = hP + hQ
	ce = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	hR = *(*int64)(unsafe.Add(a, _consts[76]))
	if hR < 51 {
		cg = ce
		goto ay
	}
	hS = *(*int64)(unsafe.Add(a, _consts[77]))
	fL = hS << 1
	fM = 134217728
	if fL < fM {
		goto az
	}
	cf = fM
aA:
	if ce < cf {
		goto aB
	}
	fN = ce
aC:
	cg = fN
ay:
	fO = 134217728
	fP = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	if uint64(fP) < uint64(fO) {
		goto aD
	}
	aK = 0
aE:
	fQ = 1048576
	if uint64(fQ) < uint64(aK) {
		goto aF
	}
	fR = fQ
aG:
	if uint64(aK) < uint64(cg) {
		goto aH
	}
	fS = cg
aI:
	if fK < fS {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
	Fn2026(m, fK)
	a = m.M
aJ:
	if uint32(P) < 8193 {
		goto aK
	}
	gu = Fn2027(m, P, cz)
	a = m.M
	cB = gu
	goto s
az:
	cf = fL
	goto aA
aB:
	fN = cf
	goto aC
aD:
	aK = int64(uint64(fO-fP) >> 2)
	goto aE
aF:
	fR = aK
	goto aG
aH:
	fS = fR
	goto aI
aK:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[69]))))
	gv = Fn2025(m, aT)
	a = m.M
	if gv == 0 {
		goto aw
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[3]))))
	aU = aT * 12
	am = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[4])))
	gw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	if uint32(gw) <= uint32(am) {
		P = cA
		goto r
	}
	goto ax
au:
	cE = 67
	gF = m.G0
	D = gF - 32
	m.G0 = D
	Q = cD
t:
	gG = *(*int32)(unsafe.Add(a, _consts[18]))
	if gG != 0 {
		goto aL
	}
	Fn2007(m)
	a = m.M
	goto t
aM:
	s = cG
	goto i
aN:
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = gN
	*(*int32)(unsafe.Add(a, uint32(D))) = Q
	hY = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(hY) >> 20)
	gO = *(*int32)(unsafe.Add(a, _consts[72]))
	gP = Fn1977(m, gO, 33561946, D)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = D + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4]))) = ao + cF
	gL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(gL+int32(uint32(ao)>>4)))) = uint8(cE)
	cG = ao
	goto u
aL:
	gH = 0
	hU = *(*int64)(unsafe.Add(a, _consts[73]))
	hV = *(*int64)(unsafe.Add(a, _consts[74]))
	fT = hU + hV
	ch = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	hW = *(*int64)(unsafe.Add(a, _consts[76]))
	if hW < 51 {
		cj = ch
		goto aP
	}
	hX = *(*int64)(unsafe.Add(a, _consts[77]))
	fU = hX << 1
	fV = 134217728
	if fU < fV {
		goto aQ
	}
	ci = fV
aR:
	if ch < ci {
		goto aS
	}
	fW = ch
aT:
	cj = fW
aP:
	fX = 134217728
	fY = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	if uint64(fY) < uint64(fX) {
		goto aU
	}
	aL = 0
aV:
	fZ = 1048576
	if uint64(fZ) < uint64(aL) {
		goto aW
	}
	f0 = fZ
aX:
	if uint64(aL) < uint64(cj) {
		goto aY
	}
	f1 = cj
aZ:
	if fT < f1 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
	Fn2026(m, fT)
	a = m.M
a0:
	if uint32(Q) < 8193 {
		goto a1
	}
	gI = Fn2027(m, Q, cE)
	a = m.M
	cG = gI
	goto u
aQ:
	ci = fU
	goto aR
aS:
	fW = ci
	goto aT
aU:
	aL = int64(uint64(fX-fY) >> 2)
	goto aV
aW:
	f0 = aL
	goto aX
aY:
	f1 = f0
	goto aZ
a1:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[69]))))
	gJ = Fn2025(m, aW)
	a = m.M
	if gJ == 0 {
		goto aN
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[3]))))
	aX = aW * 12
	ao = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	gK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5])))
	if uint32(gK) <= uint32(ao) {
		Q = cF
		goto t
	}
	goto aO
aa:
	t = aQ
	goto ab
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = fI
	m.G0 = w + 32
	return
w:
	if o <= R {
		fH = cd
		fC = R
		goto a2
	}
	if l2 != 0 {
		goto a3
	}
	l = 3
a4:
	if l2 != 0 {
		goto a5
	}
	ds = 36392
a6:
	ba = c + ds
	bb = c + t
	h = R
	k = cd
	b = R
	y = o
a7:
	if fJ != 67 {
		goto a8
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(bb+h<<1)+4)))
	d = g5
a9:
	if 127 < uint32(d) {
		goto ba
	}
	if l2 == 0 {
		goto bb
	}
	if uint32(d+-97) < 26 {
		goto bc
	}
	dt = d
bd:
	dv = dt
be:
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(dw)%32))+4)) = uint16(dv)
	dx = b + dw
	if dx < b {
		goto bf
	}
	dy = dx
bg:
	p = h
	r = k
	q = dy
	v = y
a:
	fB = p + 1
	if fB < p {
		goto bh
	}
	cc = fB
bi:
	if cc < o {
		h = cc
		k = r
		b = q
		y = v
		goto a7
	}
	fH = r
	fC = q
a2:
	fD = base.I32_trunc_sat_f64_u(fH)
	*(*int32)(unsafe.Add(a, uint32(c+fD))) = fC
	fI = base.F64_convert_i32_u(fD)
	goto v
ac:
	if al < 1 {
		goto x
	}
	aq = al + t
	aZ = t
	cU = 0
bj:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c+4+aZ))))
	cV = cU | gX
	cW = aZ + 2
	if cW < aq {
		aZ = cW
		cU = cV
		goto bj
	}
	if 127 < cV {
		goto bk
	}
	cX = 2147483647
	if uint32(s) < uint32(cX) {
		goto bl
	}
	a0 = cX
bm:
	if l2 == 0 {
		goto bn
	}
	cY = c + 4
	a1 = cY + a0
	a2 = t
bo:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+a2))))
	if uint32((a3+-97)&65535) < 26 {
		goto bp
	}
	cZ = a3
bq:
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(cZ)
	c0 = 2
	c1 = a2 + c0
	if c1 < aq {
		a1 = a1 + c0
		a2 = c1
		goto bo
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+s))) = o
	fI = cd
	goto v
br:
	R = 0
	dr = base.I32_trunc_sat_f64_u(af)
	goto w
ad:
	cH = 33741680
	goto ae
af:
	cI = 33741672
	goto ag
c:
	m.G0 = f + 64
	goto br
aj:
	cM = 2
	goto ak
al:
	aY = cN
	goto am
ao:
	cR = Fn1105(m, cM, i)
	a = m.M
	if 1114111 < cR {
		goto bs
	}
	cS = cR
bt:
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(cS)
	if i != 1535 {
		goto at
	}
	aI = base.F64_convert_i32_u(aY)
	if l2 == 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	*(*float64)(unsafe.Add(a, _consts[79])) = aI
	af = aI
	goto c
ap:
	if uint32(i+-97) < 26 {
		goto bv
	}
	cQ = i
bw:
	cT = cQ
	goto as
aq:
	cP = i + 32
	goto ar
bv:
	cQ = i + -32
	goto bw
bs:
	cS = 0
	goto bt
bu:
	*(*int64)(unsafe.Add(a, _consts[80])) = 195
	*(*float64)(unsafe.Add(a, _consts[81])) = aI
	af = aI
	goto c
bk:
	c6 = c + 4
	c7 = 2147483647
	if uint32(s) < uint32(c7) {
		goto bx
	}
	c8 = c7
by:
	gY = m.G0
	g = gY - 64
	m.G0 = g
	if l2 != 0 {
		goto bz
	}
	c9 = 33741696
bA:
	aN = *(*int64)(unsafe.Add(a, uint32(c9)))
	if l2 != 0 {
		goto bB
	}
	da = 33741688
bC:
	ag = *(*float64)(unsafe.Add(a, uint32(da)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ag
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = f4
	f5 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = f5
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = f4
	h0 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h0
	db = Fn2108(m, g+16, g)
	a = m.M
	if db != 2 {
		dd = db
		goto bD
	}
	if base.I32_wrap_i64(aN) == 2 {
		ah = ag
		goto d
	}
	if aN&4294967167 != 67 {
		ah = ag
		goto d
	}
	dc = base.I32_trunc_sat_f64_u(ag)
	if dc == 0 {
		goto bE
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+dc)))
	dd = base.B2i32(g1 == gZ)
bD:
	if dd == 0 {
		ah = ag
		goto d
	}
bE:
	if l2 != 0 {
		goto bF
	}
	de = 3
bG:
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	g4 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	df = Fn1983(m, g4, g2)
	a = m.M
	dg = 2147483647
	if uint32(df) < uint32(dg) {
		goto bH
	}
	a7 = dg
bI:
	j = 0
	ar = g3 + a7
bJ:
	if 127 < uint32(j) {
		goto bK
	}
	if l2 != 0 {
		goto bL
	}
	if uint32(j+-65) < 26 {
		goto bM
	}
	dh = j
bN:
	dl = dh
bO:
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dl)
bP:
	j = j + 1
	ar = ar + 2
	goto bJ
bl:
	a0 = s
	goto bm
bn:
	c2 = c + 4
	a4 = c2 + a0
	a5 = t
bQ:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c2+a5))))
	if uint32((a6+-65)&65535) < 26 {
		goto bR
	}
	c3 = a6
bS:
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(c3)
	c4 = 2
	c5 = a5 + c4
	if c5 < aq {
		a4 = a4 + c4
		a5 = c5
		goto bQ
	}
	goto x
bp:
	cZ = a3 + -32
	goto bq
bR:
	c3 = a6 | 32
	goto bS
bx:
	c8 = s
	goto by
bT:
	as = t
	a8 = c6 + c8
bU:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c6+as))))
	if 127 < uint32(x) {
		dq = as
		goto bV
	}
	if l2 == 0 {
		goto bW
	}
	if uint32((x+-97)&65535) < 26 {
		goto bX
	}
	dm = x
bY:
	do = dm
bZ:
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(do)
	dp = 2
	a9 = as + dp
	if a9 < aq {
		as = a9
		a8 = a8 + dp
		goto bU
	}
	dq = a9
bV:
	R = (dq - t) >> 1
	dr = base.I32_trunc_sat_f64_u(ah)
	goto w
bz:
	c9 = 33741680
	goto bA
bB:
	da = 33741672
	goto bC
d:
	m.G0 = g + 64
	goto bT
bF:
	de = 2
	goto bG
bH:
	a7 = df
	goto bI
bK:
	dj = Fn1105(m, de, j)
	a = m.M
	if 1114111 < dj {
		goto b0
	}
	dk = dj
b1:
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dk)
	if j != 1535 {
		goto bP
	}
	aJ = base.F64_convert_i32_u(a7)
	if l2 == 0 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	*(*float64)(unsafe.Add(a, _consts[79])) = aJ
	ah = aJ
	goto d
bL:
	if uint32(j+-97) < 26 {
		goto b3
	}
	di = j
b4:
	dl = di
	goto bO
bM:
	dh = j + 32
	goto bN
b3:
	di = j + -32
	goto b4
b0:
	dk = 0
	goto b1
b2:
	*(*int64)(unsafe.Add(a, _consts[80])) = 195
	*(*float64)(unsafe.Add(a, _consts[81])) = aJ
	ah = aJ
	goto d
bW:
	if uint32((x+-65)&65535) < 26 {
		goto b5
	}
	dn = x
b6:
	do = dn
	goto bZ
bX:
	dm = x + -32
	goto bY
b5:
	dn = x | 32
	goto b6
a3:
	l = 2
	goto a4
a5:
	ds = 35568
	goto a6
a8:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+h)+4)))
	d = g6
	goto a9
ba:
	if 1535 < uint32(d) {
		goto b7
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+dr+d<<1))))
	if l2 != 0 {
		goto y
	}
	if d != 931 {
		goto y
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(w))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = h2
	dz = w + 16
	K = float64(0)
	dA = h + -1
	if dA < 0 {
		B = K
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	hL = *(*float64)(unsafe.Add(a, uint32(w)))
	bd = base.I32_trunc_sat_f64_u(hL)
	be = *(*int32)(unsafe.Add(a, uint32(at+bd)))
	E = at + 34572
	dB = 2147483647
	if uint32(bd) < uint32(dB) {
		goto b8
	}
	dC = dB
b9:
	au = at + dC
	S = dA
ca:
	av = S + -1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(au+S<<1)+4)))
	if S != 0 {
		goto cb
	}
	U = av
	z = T
j:
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = aw
	bf = aw
	bg = aw
	dE = aw
cc:
	bh = bf + 1
	dF = int32(*(*int8)(unsafe.Add(a, uint32(E+bf))))
	bi = int32(int64(dF&127<<(uint(bg)%32)) | int64(dE))
	if dF < 0 {
		bf = bh
		bg = bg + 7
		dE = bi
		goto cc
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = bh
	if bi < 1 {
		goto z
	}
	dG = 0
	dH = bh
	dI = dG
	dJ = dG
cd:
	dK = 0
	bj = dH
	bk = dK
	dL = dK
ce:
	bl = bj + 1
	dM = int32(*(*int8)(unsafe.Add(a, uint32(E+bj))))
	dN = int32(int64(dM&127<<(uint(bk)%32)) | int64(dL))
	if dM < 0 {
		bj = bl
		bk = bk + 7
		dL = dN
		goto ce
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = bl
	bm = bl
	bn = dO
	dP = dO
cf:
	bo = bm + 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(E+bm))))
	dR = int32(int64(dQ&127<<(uint(bn)%32)) | int64(dP))
	if dQ < 0 {
		bm = bo
		bn = bn + 7
		dP = dR
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = bo
	dS = dN + dJ
	if z < dS {
		goto z
	}
	dT = dR + dS
	if z <= dT {
		goto cg
	}
	dU = 1
	dV = dI + dU
	if dV != bi {
		dH = bo
		dI = dV
		dJ = dT + dU
		goto cd
	}
z:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ax
	F = at + 34212
	bp = ax
	bq = ax
	dW = ax
ch:
	br = bp + 1
	dX = int32(*(*int8)(unsafe.Add(a, uint32(F+bp))))
	bs = int32(int64(dX&127<<(uint(bq)%32)) | int64(dW))
	if dX < 0 {
		bp = br
		bq = bq + 7
		dW = bs
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = br
	if bs < 1 {
		B = K
		goto b
	}
	dY = 0
	dZ = br
	d0 = dY
	d1 = dY
ci:
	d2 = 0
	bt = dZ
	bu = d2
	d3 = d2
cj:
	bv = bt + 1
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(F+bt))))
	d5 = int32(int64(d4&127<<(uint(bu)%32)) | int64(d3))
	if d4 < 0 {
		bt = bv
		bu = bu + 7
		d3 = d5
		goto cj
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = bv
	bw = bv
	bx = d6
	d7 = d6
ck:
	by = bw + 1
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(F+bw))))
	d9 = int32(int64(d8&127<<(uint(bx)%32)) | int64(d7))
	if d8 < 0 {
		bw = by
		bx = bx + 7
		d7 = d9
		goto ck
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = by
	ea = d5 + d1
	if z < ea {
		B = K
		goto b
	}
	eb = d9 + ea
	if z <= eb {
		goto cl
	}
	ec = 1
	ed = d0 + ec
	if ed != bs {
		dZ = by
		d0 = ed
		d1 = eb + ec
		goto ci
	}
	B = K
b:
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(dz))) = B
	hM = *(*float64)(unsafe.Add(a, uint32(w)+16))
	if base.F64_ne(hM, float64(0)) != 0 {
		eR = 962
		goto cm
	}
y:
	if bc != 0 {
		goto cn
	}
	bT = 1114112
co:
	if 1535 < uint32(bT) {
		fa = d
		u = h
		G = bT
		goto A
	}
	eR = bc
cm:
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(eS)%32))+4)) = uint16(eR)
	eT = b + eS
	if eT < b {
		goto cp
	}
	eU = eT
cq:
	p = h
	r = k
	q = eU
	v = y
	goto a
bb:
	if uint32(d+-65) < 26 {
		goto cr
	}
	du = d
cs:
	dv = du
	goto be
bc:
	dt = d + -32
	goto bd
cr:
	du = d | 32
	goto cs
bf:
	dy = 2147483647
	goto bg
ct:
	fA = c + base.I32_trunc_sat_f64_u(k) + b<<1
	hI = G&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(fA)+6)) = uint16(hI)
	hJ = int32(uint32(G+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(fA)+4)) = uint16(hJ)
	p = u
	r = k
	q = b + 2
	v = y
	goto a
B:
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(k)+b<<(uint(fx)%32))+4)) = uint16(fv)
	fy = b + fx
	if fy < b {
		goto cu
	}
	fz = fy
cv:
	p = fw
	r = k
	q = fz
	v = y
	goto a
A:
	if G < 1114112 {
		goto cw
	}
	fb = o + (u ^ -1)
	fc = b + 3
	if y < fb+fc {
		goto cx
	}
	L = k
	ac = y
	fp = b << 1
cy:
	hG = *(*int32)(unsafe.Add(a, uint32(ba)))
	b9 = hG >> 2
	if b9 < 1 {
		goto k
	}
	ca = ba + 4
	fq = b9
	ad = ba + 8 + b9<<1
cz:
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if fa != hH {
		goto cA
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(ad+-4))))
	if fr == 0 {
		goto k
	}
	cb = c + base.I32_trunc_sat_f64_u(L) + fp + 4
	*(*uint16)(unsafe.Add(a, uint32(cb))) = uint16(fr)
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(ad+-2))))
	if fs != 0 {
		goto cB
	}
	p = u
	r = L
	q = 1 + b
	v = ac
	goto a
b7:
	bU = h + 1
	if bU < o {
		goto cC
	}
	e = d
	Y = h
l:
	if e&-2048 != 55296 {
		goto cD
	}
	fv = e
	fw = Y
	goto B
b8:
	dC = bd
	goto b9
cE:
	B = K
	goto b
cb:
	if T&64512 != 56320 {
		U = av
		z = T
		goto j
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(au+av<<1)+4)))
	if dD&64512 != 55296 {
		U = av
		z = T
		goto j
	}
	U = S + -2
	z = T + dD<<10 + -56613888
	goto j
cg:
	if 0 <= U {
		S = U
		goto ca
	}
	goto cE
cl:
	ee = h + 1
	if be <= ee {
		goto f
	}
	ay = ee
cF:
	ef = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(au+ay<<(uint(ef)%32))+4)))
	W = ay + ef
	if W < be {
		goto cG
	}
	X = W
	A = V
m:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = az
	bz = az
	bA = az
	eh = az
cH:
	bB = bz + 1
	ei = int32(*(*int8)(unsafe.Add(a, uint32(E+bz))))
	bC = int32(int64(ei&127<<(uint(bA)%32)) | int64(eh))
	if ei < 0 {
		bz = bB
		bA = bA + 7
		eh = bC
		goto cH
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = bB
	if bC < 1 {
		goto C
	}
	ej = 0
	ek = bB
	el = ej
	em = ej
cI:
	en = 0
	bD = ek
	bE = en
	eo = en
cJ:
	bF = bD + 1
	ep = int32(*(*int8)(unsafe.Add(a, uint32(E+bD))))
	eq = int32(int64(ep&127<<(uint(bE)%32)) | int64(eo))
	if ep < 0 {
		bD = bF
		bE = bE + 7
		eo = eq
		goto cJ
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = bF
	bG = bF
	bH = er
	es = er
cK:
	bI = bG + 1
	et = int32(*(*int8)(unsafe.Add(a, uint32(E+bG))))
	eu = int32(int64(et&127<<(uint(bH)%32)) | int64(es))
	if et < 0 {
		bG = bI
		bH = bH + 7
		es = eu
		goto cK
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = bI
	ev = eq + em
	if A < ev {
		goto C
	}
	ew = eu + ev
	if A <= ew {
		goto cL
	}
	ex = 1
	ey = el + ex
	if ey != bC {
		ek = bI
		el = ey
		em = ew + ex
		goto cI
	}
C:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = aA
	bJ = aA
	bK = aA
	ez = aA
cM:
	bL = bJ + 1
	eA = int32(*(*int8)(unsafe.Add(a, uint32(F+bJ))))
	bM = int32(int64(eA&127<<(uint(bK)%32)) | int64(ez))
	if eA < 0 {
		bJ = bL
		bK = bK + 7
		ez = bM
		goto cM
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = bL
	if bM < 1 {
		goto f
	}
	eB = 0
	eC = bL
	eD = eB
	eE = eB
cN:
	eF = 0
	bN = eC
	eG = eF
	bO = eF
cO:
	bP = bN + 1
	eH = int32(*(*int8)(unsafe.Add(a, uint32(F+bN))))
	eI = int32(int64(eH&127<<(uint(bO)%32)) | int64(eG))
	if eH < 0 {
		bN = bP
		eG = eI
		bO = bO + 7
		goto cO
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = bP
	bQ = bP
	bR = eJ
	eK = eJ
cP:
	bS = bQ + 1
	eL = int32(*(*int8)(unsafe.Add(a, uint32(F+bQ))))
	eM = int32(int64(eL&127<<(uint(bR)%32)) | int64(eK))
	if eL < 0 {
		bQ = bS
		bR = bR + 7
		eK = eM
		goto cP
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = bS
	eN = eI + eE
	if A < eN {
		goto f
	}
	eO = eM + eN
	if A <= eO {
		B = K
		goto b
	}
	eP = 1
	eQ = eD + eP
	if eQ != bM {
		eC = bS
		eD = eQ
		eE = eO + eP
		goto cN
	}
f:
	B = float64(1)
	goto b
cG:
	if V&64512 != 55296 {
		X = W
		A = V
		goto m
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(au+W<<1)+4)))
	if eg&64512 != 56320 {
		X = W
		A = V
		goto m
	}
	X = ay + 2
	A = V<<10 + eg + -56613888
	goto m
cL:
	if X < be {
		ay = X
		goto cF
	}
	goto f
cn:
	bT = bc
	goto co
cp:
	eU = 2147483647
	goto cq
cC:
	if d&64512 != 55296 {
		e = d
		Y = h
		goto l
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bb+bU<<1)+4)))
	if eV&64512 != 56320 {
		e = d
		Y = h
		goto l
	}
	e = d<<10 + eV + -56613888
	Y = bU
	goto l
cD:
	g7 = m.G0
	bV = g7 - 16
	m.G0 = bV
	Fn880(m, bV, l)
	a = m.M
	g8 = base.B2i32(l == 2)
	if l == 2 {
		goto cQ
	}
	eW = 33741384
cR:
	g9 = base.B2i32(l == 1)
	if l == 1 {
		goto cS
	}
	eX = eW
cT:
	if l != 0 {
		goto cU
	}
	eY = 33741336
cV:
	hN = *(*float64)(unsafe.Add(a, uint32(eY)))
	eZ = base.I32_trunc_sat_f64_u(hN)
	if l == 2 {
		goto cW
	}
	e0 = 33742264
cX:
	if l == 1 {
		goto cY
	}
	e1 = e0
cZ:
	if l != 0 {
		goto c0
	}
	e2 = 33742252
c1:
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = e3 + -1
	if e4 < 1 {
		goto c2
	}
	ha = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = ha
	bX = e4
c3:
	e6 = 1
	bY = int32(uint32(bX+bW+e6) >> (uint(e6) % 32))
	bZ = *(*int32)(unsafe.Add(a, uint32(e5+eZ+bY<<4)))
	hb = base.B2i32(e < bZ)
	if e < bZ {
		goto c4
	}
	aB = bY
c5:
	if e < bZ {
		goto c6
	}
	b0 = bX
c7:
	if aB < b0 {
		bW = aB
		bX = b0
		goto c3
	}
	e7 = aB << 4
	e8 = e5
c8:
	aC = e8 + eZ + e7
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if e < e9 {
		Z = e
		goto g
	}
	b1 = e - e9
	fE = base.F64_convert_i32_s(b1)
	he = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fF = base.F64_convert_i32_s(b2)
	if b1 < 1 {
		goto D
	}
	if b2 < 1 {
		goto D
	}
	hf = base.I32_rem_u_s(b1, b2)
	fG = base.F64_convert_i32_u(hf)
c9:
	if base.F64_ne(fG, float64(0)) != 0 {
		Z = e
		goto g
	}
	if base.F64_ge(base.F64_div(fE, fF), base.F64_convert_i32_s(he)) != 0 {
		Z = e
		goto g
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Z = hg + e
g:
	m.G0 = bV + 16
	fa = e
	u = Y
	G = Z
	goto A
cQ:
	eW = 33741368
	goto cR
cS:
	eX = 33741352
	goto cT
cU:
	eY = eX
	goto cV
c2:
	if e3 == 0 {
		Z = e
		goto g
	}
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = hc
	e8 = hd
	goto c8
cW:
	e0 = 33742260
	goto cX
cY:
	e1 = 33742256
	goto cZ
c0:
	e2 = e1
	goto c1
c4:
	aB = bW
	goto c5
c6:
	b0 = bY + -1
	goto c7
D:
	hO = Fn2148(m, fE, fF)
	a = m.M
	fG = hO
	goto c9
cw:
	if 65536 <= G {
		goto ct
	}
	fv = G
	fw = u
	goto B
cx:
	fd = fb*3 + fc
	fe = fd << 1
	ff = fe + 6
	if uint32(ff) < 8193 {
		goto da
	}
	fg = 67
	hh = m.G0
	H = hh - 32
	m.G0 = H
	aa = ff
E:
	hi = *(*int32)(unsafe.Add(a, _consts[18]))
	if hi != 0 {
		goto db
	}
	Fn2007(m)
	a = m.M
	goto E
n:
	b8 = b << 1
	if b8 == 0 {
		goto dc
	}
	fo = 4
	base.MemoryCopy(m, c+aG+fo, c+base.I32_trunc_sat_f64_u(k)+fo, b8)
dc:
	L = base.F64_convert_i32_u(aG)
	ac = fd
	fp = b8
	goto cy
da:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fe+13)>>3))+uint32(_consts[69]))))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj<<1)+uint32(_consts[3]))))
	b5 = fj * 12
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	hs = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[5])))
	if uint32(hs) <= uint32(aE) {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4]))) = aE + fk
	ht = *(*int32)(unsafe.Add(a, _consts[6]))
	hu = 67
	*(*uint8)(unsafe.Add(a, uint32(ht+int32(uint32(aE)>>4)))) = uint8(hu)
	aG = aE
	goto n
de:
	aG = fi
	goto n
df:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	h7 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(h7) >> 20)
	hq = *(*int32)(unsafe.Add(a, _consts[72]))
	hr = Fn1977(m, hq, 33561946, H)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = H + 32
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[4]))) = aD + fh
	hn = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hn+int32(uint32(aD)>>4)))) = uint8(fg)
	fi = aD
	goto F
db:
	hj = 0
	h3 = *(*int64)(unsafe.Add(a, _consts[73]))
	h4 = *(*int64)(unsafe.Add(a, _consts[74]))
	f6 = h3 + h4
	ck = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	h5 = *(*int64)(unsafe.Add(a, _consts[76]))
	if h5 < 51 {
		cm = ck
		goto dh
	}
	h6 = *(*int64)(unsafe.Add(a, _consts[77]))
	f7 = h6 << 1
	f8 = 134217728
	if f7 < f8 {
		goto di
	}
	cl = f8
dj:
	if ck < cl {
		goto dk
	}
	f9 = ck
dl:
	cm = f9
dh:
	ga = 134217728
	gb = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	if uint64(gb) < uint64(ga) {
		goto dm
	}
	aO = 0
dn:
	gc = 1048576
	if uint64(gc) < uint64(aO) {
		goto do
	}
	gd = gc
dp:
	if uint64(aO) < uint64(cm) {
		goto dq
	}
	ge = cm
dr:
	if f6 < ge {
		goto ds
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
	Fn2026(m, f6)
	a = m.M
ds:
	if uint32(aa) < 8193 {
		goto dt
	}
	hk = Fn2027(m, aa, fg)
	a = m.M
	fi = hk
	goto F
di:
	cl = f7
	goto dj
dk:
	f9 = cl
	goto dl
dm:
	aO = int64(uint64(ga-gb) >> 2)
	goto dn
do:
	gd = aO
	goto dp
dq:
	ge = gd
	goto dr
dt:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[69]))))
	hl = Fn2025(m, b3)
	a = m.M
	if hl == 0 {
		goto df
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<1)+uint32(_consts[3]))))
	b4 = b3 * 12
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[4])))
	hm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[5])))
	if uint32(hm) <= uint32(aD) {
		aa = fh
		goto E
	}
	goto dg
dd:
	fl = 67
	hv = m.G0
	I = hv - 32
	m.G0 = I
	ab = fk
G:
	hw = *(*int32)(unsafe.Add(a, _consts[18]))
	if hw != 0 {
		goto du
	}
	Fn2007(m)
	a = m.M
	goto G
dv:
	aG = fn
	goto n
dw:
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(I+16))) = hD
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	ic = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = int64(uint64(ic) >> 20)
	hE = *(*int32)(unsafe.Add(a, _consts[72]))
	hF = Fn1977(m, hE, 33561946, I)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = I + 32
	goto dv
dx:
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[4]))) = aF + fm
	hB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(aF)>>4)))) = uint8(fl)
	fn = aF
	goto H
du:
	hx = 0
	h8 = *(*int64)(unsafe.Add(a, _consts[73]))
	h9 = *(*int64)(unsafe.Add(a, _consts[74]))
	gf = h8 + h9
	cn = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	ia = *(*int64)(unsafe.Add(a, _consts[76]))
	if ia < 51 {
		cp = cn
		goto dy
	}
	ib = *(*int64)(unsafe.Add(a, _consts[77]))
	gg = ib << 1
	gh = 134217728
	if gg < gh {
		goto dz
	}
	co = gh
dA:
	if cn < co {
		goto dB
	}
	gi = cn
dC:
	cp = gi
dy:
	gj = 134217728
	gk = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	if uint64(gk) < uint64(gj) {
		goto dD
	}
	aP = 0
dE:
	gl = 1048576
	if uint64(gl) < uint64(aP) {
		goto dF
	}
	gm = gl
dG:
	if uint64(aP) < uint64(cp) {
		goto dH
	}
	gn = cp
dI:
	if gf < gn {
		goto dJ
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
	Fn2026(m, gf)
	a = m.M
dJ:
	if uint32(ab) < 8193 {
		goto dK
	}
	hy = Fn2027(m, ab, fl)
	a = m.M
	fn = hy
	goto H
dz:
	co = gg
	goto dA
dB:
	gi = co
	goto dC
dD:
	aP = int64(uint64(gj-gk) >> 2)
	goto dE
dF:
	gm = aP
	goto dG
dH:
	gn = gm
	goto dI
dK:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[69]))))
	hz = Fn2025(m, b6)
	a = m.M
	if hz == 0 {
		goto dw
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[3]))))
	b7 = b6 * 12
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[4])))
	hA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[5])))
	if uint32(hA) <= uint32(aF) {
		ab = fm
		goto G
	}
	goto dx
k:
	p = u
	r = L
	q = 0 + b
	v = ac
	goto a
cA:
	fu = fq + -1
	if fu != 0 {
		ca = ca + 2
		fq = fu
		ad = ad + 6
		goto cz
	}
	goto k
cB:
	*(*uint16)(unsafe.Add(a, uint32(cb)+2)) = uint16(fs)
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ft == 0 {
		p = u
		r = L
		q = 2 + b
		v = ac
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(cb)+4)) = uint16(ft)
	p = u
	r = L
	q = 3 + b
	v = ac
	goto a
cu:
	fz = 2147483647
	goto cv
bh:
	cc = 2147483647
	goto bi
}
func Fn1943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 33561622
	*(*int32)(unsafe.Add(a, uint32(b))) = 33561770
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	e = Fn1977(m, d, 33561788, b)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
