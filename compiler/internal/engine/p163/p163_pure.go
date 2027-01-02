package p163

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p162"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a4, b, a5, a6, p, a7, Z, a8, a9, ba, bb, bc, q, bd, aa, be int32
	var bf, bg, bh, bi, bj, bk, r, bl, ab, bm, s, bn, ac, bo, bp, bq int32
	var br, bs, bt, bu, e, ad, j, t, bv, d, ae, bw, bx, by, bz, bA int32
	var bB, bC, u, bD, af, v, bE, ag, bF, bG, w, bH, ah, bI, bJ, x int32
	var bK, ai, bL, bM, bN, y, bO, aj, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var ak, z, bX, A, Q, bY, al, am, an, bZ, B, b0, ao, b1, b2, b3 int32
	var b4, b5, b6, b7, C, b8, ap, b9, ca, cb, cc, cd, ce, cf, D, E int32
	var aq, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var c, F, cq, cr, cs, ct, cu, cv, cw, k, ar, cx, cy, cz, cA, cB int64
	var cC, cD, cE, as, at, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, G, cR, cS, cT, l, au, cU, cV, cW, cX, cY, cZ, c0, c1, av int64
	var aw, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, ax int64
	var dg, dh, di, dj, dk, ay, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var az, aA, dv, dw, h, R, i, aB, dx, dy, dz, dA, aC, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, aD, dL, dM, dN, dO, aE, n, S, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, T, aF, U, V, H, ed, ee, ef, eg int64
	var eh, ei, ej, aG, aH, aI, ek, el, aJ, em, aK, en, eo, aL, aM, ep int64
	var eq, er, es, et, eu, ev, ew, I, J, ex, ey, ez, eA, eB, eC, aN int64
	var aO, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, aP, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, aQ, fe, ff, aR, fg, aS, fh, fi, aT int64
	var aU, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, W, aV, ft, fu, fv int64
	var fw, fx, fy int64
	var aW, aX, aY, fz, K, fA, fB, fC, aZ, a0, a1, L, fD, fE, fF, fG float64
	var fH, a2, a3, f, g, o, fI, fJ, fK, fL, fM, fN, fO, X, Y, N float64
	var fP, fQ, O, P, fR, fS, fT, fU float64
	a4 = m.G0
	b = a4 - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a5-(b+1376)) < 131073 {
		goto l
	}
	Fn8678(m, b+1376)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	aW = *(*float64)(unsafe.Add(a, uint32(l5)))
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if F&-129 != 67 {
		goto J
	}
	p = -32
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if a7 != base.I32_trunc_sat_f64_u(aW) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2]))) = 0
L:
	Z = p + 4
	if Z != 0 {
		p = Z
		goto K
	}
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = F
	if 1 < uint64(F+-1) {
		goto M
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) != 1 {
		goto b
	}
m:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cw
	k = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = k
	K = *(*float64)(unsafe.Add(a, uint32(l5)))
	if k&-129 != 67 {
		goto N
	}
	q = -32
O:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	if bd != base.I32_trunc_sat_f64_u(K) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2]))) = 0
P:
	aa = q + 4
	if aa != 0 {
		q = aa
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
Q:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cA
	be = Fn10149(m, b+1064, b+1048)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != -1 {
		goto n
	}
R:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	fA = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+base.I32_trunc_sat_f64_u(fA))))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bi)
T:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	at = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if at&4294967167 != 67 {
		goto U
	}
	if as&4294967167 != 67 {
		goto c
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cI
	Fn10122(m, b+1328, b+984, b+968)
	a = m.M
o:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cQ
n:
	aZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if G&-129 != 67 {
		goto V
	}
	r = -32
W:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	if bl != base.I32_trunc_sat_f64_u(aZ) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2]))) = 0
X:
	ab = r + 4
	if ab != 0 {
		r = ab
		goto W
	}
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = G
	if 1 < uint64(G+-1) {
		goto Y
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto d
	}
p:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cT
	l = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = l
	L = *(*float64)(unsafe.Add(a, uint32(l4)))
	if l&-129 != 67 {
		goto Z
	}
	s = -32
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	if bn != base.I32_trunc_sat_f64_u(L) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2]))) = 0
ab:
	ac = s + 4
	if ac != 0 {
		s = ac
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
ac:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cX
	bo = Fn10149(m, b+936, b+920)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != -1 {
		goto q
	}
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	fD = *(*float64)(unsafe.Add(a, uint32(l3)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(fD))))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bs)
af:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if aw&4294967167 != 67 {
		goto ag
	}
	if av&4294967167 != 67 {
		goto e
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c5
	Fn10122(m, b+3440, b+856, b+840)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c7
r:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l4))) = df
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = e + l1
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	fG = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dg
	j = b + 1200
	t = b + 824
	bv = m.G0
	d = bv - 48
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ae == 6 {
		goto ah
	}
	if ae != 33 {
		goto ai
	}
	dh = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = di
	Fn8721(m, d+32, d+16)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = dk
	Fn8779(m, j, d)
	a = m.M
s:
	m.G0 = d + 48
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(ay+-1) {
		goto aj
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto t
	}
u:
	Fn10017(m, 42, 243456)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 != 72 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	fz = *(*float64)(unsafe.Add(a, uint32(l3)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+base.I32_trunc_sat_f64_u(fz))))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bb)
al:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cv
	goto m
M:
	if F == 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cr
	a8 = Fn10003(m, b+1096)
	a = m.M
	if a8 != 0 {
		goto m
	}
	goto b
ak:
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ct
	Fn9872(m, b+1344, b+1080)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto al
N:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = k
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ar
	if k != ar {
		goto Q
	}
	if base.F64_lt(K, float64(0)) == 0 {
		goto n
	}
	goto R
S:
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cC
	Fn9872(m, b+3440, b+1032)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cE
	goto T
c:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cM
	Fn9559(m, b+3440, b+1016, b+1000)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cO
	goto o
U:
	if at != 1 {
		goto c
	}
	if as != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_add(fB, fC)
	goto o
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	goto p
Y:
	if G == 0 {
		goto d
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cS
	bm = Fn10003(m, b+952)
	a = m.M
	if bm != 0 {
		goto p
	}
	goto d
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = l
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = au
	if l != au {
		goto ac
	}
	if base.F64_lt(L, float64(0)) == 0 {
		goto q
	}
	goto ad
ae:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cZ
	Fn9872(m, b+3440, b+904)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c1
	goto af
e:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = db
	Fn9559(m, b+3440, b+888, b+872)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dd
	goto r
ag:
	if aw != 1 {
		goto e
	}
	if av != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_add(fE, fF)
	goto r
ah:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	bw = *(*int32)(unsafe.Add(a, _consts[3]))
	fH = *(*float64)(unsafe.Add(a, uint32(t)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(fH))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(by)>>4) & 1)
	goto s
ai:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto s
t:
	Fn9120(m, b+3440, 2)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dq
	Fn10157(m, b+1296, b+792, 376, 4362288)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	Fn9306(m, b+3440, b+776, b+760)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = -2251799813685248
	az = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aA
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	Fn9895(m, b+1312, b+744, b+728, b+712, 0, b+1192)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	R = h & -129
	if R != 67 {
		goto am
	}
	u = -32
an:
	bD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	if bD != base.I32_trunc_sat_f64_u(f) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2]))) = 0
ao:
	af = u + 4
	if af != 0 {
		u = af
		goto an
	}
am:
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aB = i & -129
	if aB != 67 {
		goto ap
	}
	v = -32
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	if bE != base.I32_trunc_sat_f64_u(g) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2]))) = 0
ar:
	ag = v + 4
	if ag != 0 {
		v = ag
		goto aq
	}
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = h
	if h != 1 {
		goto v
	}
	if i != 1 {
		goto v
	}
	if base.F64_lt(f, g) == 0 {
		goto w
	}
f:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bL == 0 {
		goto as
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI
	Fn10004(m, l0, b+24, b+8)
	a = m.M
g:
	m.G0 = b + 3456
	return
aj:
	if ay == 0 {
		goto u
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dm
	bz = Fn10003(m, b+808)
	a = m.M
	if bz == 0 {
		goto u
	}
	goto t
h:
	if R != 67 {
		goto at
	}
	y = -32
au:
	bO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	if bO != base.I32_trunc_sat_f64_u(f) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2]))) = 0
av:
	aj = y + 4
	if aj != 0 {
		y = aj
		goto au
	}
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = f
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if S != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	fI = *(*float64)(unsafe.Add(a, uint32(l3)))
	bP = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fI))))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bP)
ax:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if dT != 1 {
		goto x
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if dU != 1 {
		goto x
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(fJ, fK) != 0 {
		goto y
	}
z:
	if S != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	fM = *(*float64)(unsafe.Add(a, uint32(l3)))
	bV = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fM))))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bV)
az:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d8
	ak = 0
	fN = *(*float64)(unsafe.Add(a, uint32(l3)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d9 == 7 {
		goto aA
	}
	z = ak
aB:
	if z == 0 {
		A = ak
		goto aC
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(e+z)+6)))
	A = bX
aC:
	if A == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+A<<2&28)+uint32(_consts[5])))
	if int32(uint32(Q)>>16) != A {
		goto A
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e+z)+12))
	al = e + bY
	am = Q & 65535
	an = am << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ea
	fO = *(*float64)(unsafe.Add(a, uint32(al+an+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = fO
aD:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = T
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	X = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	Y = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = T & 4294967295
	if V != 7 {
		goto aE
	}
	if base.I32_trunc_sat_f64_u(X) == 0 {
		J = V
		P = X
		goto i
	}
aE:
	H = V
	N = X
B:
	if U&-129 != 67 {
		goto aF
	}
	B = -32
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	if b0 != base.I32_trunc_sat_f64_u(Y) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))) = 0
aH:
	ao = B + 4
	if ao != 0 {
		B = ao
		goto aG
	}
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = U
	if U != 1 {
		goto C
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if ed != 1 {
		goto C
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(fP, Y) == 0 {
		J = H
		P = N
		goto i
	}
aI:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ej
	Fn10157(m, b+3440, b+472, 487968, 4362432)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aG
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if aI == 1 {
		aK = aI
		goto aJ
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = el
	Fn9067(m, b+3440, b+456)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aJ
	em = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = em
	aK = aJ & 4294967295
aJ:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eo
	if base.I32_wrap_i64(aK) != 4 {
		goto aK
	}
	aL = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	Fn9085(m, b+1176, b+440)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	Fn9070(m, b+3440, 1, b+424, b+408)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eu
aL:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ew
	O = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	if I != 7 {
		H = I
		N = O
		goto B
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		H = I
		N = O
		goto B
	}
	J = I
	P = O
i:
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1320)))
	if base.I32_wrap_i64(J) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto k
	}
j:
	if n&-129 != 67 {
		goto aM
	}
	C = -32
aN:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	if b8 != base.I32_trunc_sat_f64_u(o) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2]))) = 0
aO:
	ap = C + 4
	if ap != 0 {
		C = ap
		goto aN
	}
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = n
	if n != 1 {
		goto D
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if ey != 1 {
		goto D
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(fS, o) != 0 {
		goto E
	}
k:
	co = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if co == 0 {
		goto aP
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fw
	Fn10004(m, l0, b+56, b+40)
	a = m.M
	goto g
F:
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	o = float64(0)
	n = aE
	goto h
G:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dO
	bM = Fn10149(m, b+632, b+616)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != -1 {
		o = g
		n = i
		goto h
	}
	goto F
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = i
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aD
	if i != aD {
		goto G
	}
	if base.F64_lt(g, float64(0)) == 0 {
		o = g
		n = 1
		goto h
	}
	goto F
H:
	if aB != 67 {
		goto aQ
	}
	x = -32
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	if bK != base.I32_trunc_sat_f64_u(g) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))) = 0
aS:
	ai = x + 4
	if ai != 0 {
		x = ai
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	goto G
I:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dE
	bI = Fn10149(m, b+664, b+648)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == -1 {
		goto f
	}
	goto H
w:
	if base.F64_lt(f, float64(0)) == 0 {
		goto H
	}
	goto f
v:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dA
	bF = Fn10149(m, b+696, b+680)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == -1 {
		goto f
	}
	if R != 67 {
		goto aT
	}
	w = -32
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	if bH != base.I32_trunc_sat_f64_u(f) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2]))) = 0
aV:
	ah = w + 4
	if ah != 0 {
		w = ah
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	goto I
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = h
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aC
	if h != aC {
		goto I
	}
	goto w
as:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto g
aw:
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dQ
	Fn9872(m, b+3440, b+600)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dS
	goto ax
y:
	if S != 72 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	fL = *(*float64)(unsafe.Add(a, uint32(l3)))
	bT = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fL))))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bT)
aX:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l5))) = d4
	goto z
x:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dY
	bR = Fn10149(m, b+584, b+568)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 1 {
		goto z
	}
	goto y
aW:
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d0
	Fn9872(m, b+3440, b+552)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d2
	goto aX
ay:
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d6
	Fn9872(m, b+1360, b+536)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto az
aA:
	z = base.I32_trunc_sat_f64_u(fN)
	goto aB
A:
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ec
	Fn9162(m, b+3440, b+520, 151160, 4362360)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto aD
C:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eh
	b1 = Fn10149(m, b+504, b+488)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 1 {
		J = H
		P = N
		goto i
	}
	goto aI
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_add(fQ, float64(-1))
	goto aL
E:
	if ex != 72 {
		goto aY
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fR))+12))
	if cb == 0 {
		goto aZ
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	Fn10157(m, b+3440, b+280, 111680, 4362576)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	Fn10157(m, b+1248, b+264, 3152, 4362648)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eM
	Fn9870(m, b+3440, b+248, b+232, b+216)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eO
a0:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e1
a1:
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if aQ == 1 {
		aS = aQ
		goto a2
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ff
	Fn9067(m, b+3440, b+136)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aR
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fg
	aS = aR & 4294967295
a2:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fi
	if base.I32_wrap_i64(aS) != 4 {
		goto a3
	}
	aT = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	Fn9085(m, b+1128, b+120)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fm
	Fn9070(m, b+3440, 1, b+104, b+88)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fo
a4:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fs
	Fn10157(m, b+3440, b+72, 487968, 4362504)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = W
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = W
	if base.I32_wrap_i64(W) != 7 {
		goto j
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(fU) != 0 {
		goto j
	}
	goto k
D:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eC
	b9 = Fn10149(m, b+392, b+376)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 1 {
		goto k
	}
	goto E
aY:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e3
	Fn10157(m, b+1232, b+360, 111680, 6246024)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e5
	Fn10157(m, b+1216, b+344, 3152, 6246096)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fb
	Fn9870(m, b+3440, b+328, b+312, b+296)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fd
	goto a1
aZ:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eQ
	Fn10157(m, b+3440, b+200, 3152, 4362720)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eS
	D = Fn10049(m, b7, 72)
	a = m.M
	E = e + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + 16
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eU
	Fn10109(m, D, aq, b+184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = base.F64_convert_i32_u(D)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eX
	Fn9301(m, b+3440, b+168, b+152)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eZ
	goto a0
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_add(fT, float64(-1))
	goto a4
aP:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fy
	goto g
}
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, Y, f, e, Z, g, c, k, aa, ab, p, h, ac int32
	var q, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, r, s, aJ, t, u, aK, aL, aM, aN, aO, aP, v, aQ, aR int32
	var d, w, aS, aT, aU, x, y, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, z, a6, a7, a8, a9, ba, A, bb, bc, bd, B, be, bf, bg int64
	var bh, bi, C, bj, bk, bl, bm, bn, D, bo, bp, bq, br, bs, E, bt int64
	var bu, bv, bw, bx, F, by, bz, bA, bB, bC, G, bD, bE, bF, bG, bH int64
	var H, bI, bJ, bK, bL, bM, I, bN, bO, bP, bQ, bR, J, bS, bT, bU int64
	var bV, bW, K, bX, bY, bZ, b0, b1, L, b2, b3, b4, b5, b6, N, b7 int64
	var b8, b9, O, i, ca, P, Q, j, cb, R, cc, cd, l, ce, cf, cg int64
	var n, ch, ci, cj, S, ck, cl, T, cm, cn, U, o int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz float64
	V = m.G0
	b = V - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+1040)) < 131073 {
		goto b
	}
	Fn8678(m, b+1040)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	Y = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn10114(m, l1, 11)
	a = m.M
	Z = Fn10113(m, f+3657, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	c = e + g
	k = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(Z)
	Fn10056(m, e)
	a = m.M
	aa = Fn10113(m, f+3659, Y)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_convert_i32_u(aa)
	Fn10056(m, e)
	a = m.M
	ab = Fn10113(m, f+3648, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(ab)
	Fn10056(m, e)
	a = m.M
	p = 2
	Fn9120(m, b+1008, p)
	a = m.M
	co = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	h = g + base.I32_trunc_sat_f64_u(co)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ac)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if q != 0 {
		goto d
	}
	ad = Fn10115(m, 462288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(ad)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aU
	Fn9394(m, b+1024, b+688, 2277096, b+672)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	y = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aY
	Fn9304(m, b+1024, b+656, b+640, b+624)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	cp = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cp
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag == 0 {
		goto f
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a3
	Fn9166(m, b+736, b+608, 462312, b+592, 4156296, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a5
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	cq = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cq
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	Fn9166(m, b+736, b+576, 462432, b+560, 4156440, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ba
	aj = Fn10113(m, f+3656, e)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aj)
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	Fn9166(m, b+1024, b+544, 3120, b+528, 4156728, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn10113(m, f+3654, 0)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(al)
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	Fn9166(m, b+736, b+512, 462448, b+496, 4157088, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bi
	an = Fn10113(m, f+3655, 0)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(an)
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	Fn9166(m, b+736, b+480, 462472, b+464, 4157448, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bn
	ap = Fn10113(m, f+3660, e)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ap)
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn9166(m, b+736, b+448, 217416, b+432, 4157592, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bs
	ar = Fn10113(m, f+3663, e)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ar)
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	Fn9166(m, b+736, b+416, 462496, b+400, 4158960, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bx
	at = Fn10113(m, f+3661, e)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(at)
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	Fn9166(m, b+736, b+384, 217448, b+368, 4159104, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bC
	av = Fn10113(m, f+3649, e)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(av)
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	Fn9166(m, b+736, b+352, 456752, b+336, 4163208, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bH
	ax = Fn10113(m, f+3653, 0)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ax)
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	Fn9166(m, b+736, b+320, 462840, b+304, 4163424, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bM
	az = Fn10113(m, f+3637, 0)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(az)
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	Fn9166(m, b+736, b+288, 462864, b+272, 4163784, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bR
	aB = Fn10113(m, f+3664, 0)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aB)
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	Fn9166(m, b+736, b+256, 462880, b+240, 4163928, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bW
	aD = Fn10113(m, f+3662, e)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aD)
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn9166(m, b+736, b+224, 217480, b+208, 4164072, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b1
	aF = Fn10113(m, f+3652, 0)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aF)
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn9166(m, b+736, b+192, 462920, b+176, 4164288, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b6
	aH = Fn10113(m, f+3651, e)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aH)
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn9166(m, b+736, b+160, 455704, b+144, 4164864, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(r)
	s = g + r
	O = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2432)))
	cr = *(*float64)(unsafe.Add(a, uint32(s)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = O
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	Fn9881(m, b+736, b+128, b+112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+736))
	P = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cs
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(t)
	u = g + t
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(u)+576)))
	ct = *(*float64)(unsafe.Add(a, uint32(u)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ct
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	Fn9881(m, b+784, b+96, b+80)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if R == 0 {
		goto c
	}
	if R != 7 {
		goto h
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		goto c
	}
h:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn10157(m, b+736, b+64, 217416, 4164936)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l
	ce = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ce
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = cv
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	Fn10157(m, b+736, b+48, 217448, 4165008)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = n
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ch
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = cw
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	Fn10157(m, b+736, b+32, 217480, 4165080)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+736))
	S = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = cx
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	Fn10157(m, b+736, b+16, 186552, 4165152)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+736))
	T = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cy
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	Fn10157(m, b+736, b, 195712, 4165224)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+736))
	U = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cz
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	m.G0 = b + 3088
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a0, b, a1, a2, a3, a4, a5, a6, a7, a8, D, E, f, F, a9, ba int32
	var bb, e, d, bc, j, bd, G, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, H, k, bv, I, bw, bx, by, bz int32
	var bA, bB, J, g, bC, K, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, w, bX, bY, L, h, N int32
	var bZ, b0, b1 int32
	var c, O, P, b2, b3, b4, b5, Q, b6, b7, b8, b9, R, S, ca, cb int64
	var cc, cd, ce, cf, cg, ch, T, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var U, x, cr, cs, ct, cu, cv, cw, cx, cy, V, cz, cA, cB, cC, l int64
	var cD, cE, cF, cG, cH, W, cI, cJ, cK, cL, X, cM, n, Y, Z, cN int64
	var cO, aa, cP, cQ, ab, cR, o, ac, ad, cS, cT, ae, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, af, c6, ag, ah, c7, c8, ai, c9 int64
	var da, db, dc, p, dd, de, df, dg, dh, aj, di, dj, dk, dl, dm, ak int64
	var dn, al, do, dp, dq, dr, q, ds, dt, du, dv, dw, am, dx, dy, dz int64
	var dA, dB, dC, an, dD, dE, ao, ap, dF, dG, aq, dH, y, z, r, dI int64
	var dJ, ar, dK, dL, dM, dN, as, dO, s, at, dP, dQ, dR, au, dS, dT int64
	var dU, dV, av, dW, A, B, t, dX, dY, aw, ax, dZ, d0, d1, d2, d3 int64
	var d4, d5, u, ay, az, aA, aB, aC, d6, d7, d8, d9, ea, eb, aD, ec int64
	var ed, ee, ef, eg, eh, aE, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, aF, aG, es, et, eu, i, ev, ew, ex, aH, aI, ey, aJ, aK, ez float64
	var aL, aM, eA, aN, eB, aO, aP, eC, eD, eE, aQ, aR, aS, aT, eF, aU float64
	var aV, eG, eH, aW, aX, eI, C, aY, aZ, eJ, v, eK, eL, eM, eN float64
	a0 = m.G0
	b = a0 - 4128
	m.G0 = b
	if 33030144 <= uint32(b+2080) {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+2080)) < 131073 {
		goto j
	}
	Fn8678(m, b+2080)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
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
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = O
	P = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = P
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = P
	Fn8774(m, b+1712, b+1312, b+1296)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.F64_eq(er, float64(0)) != 0 {
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b5
	Fn10157(m, b+2064, b+1280, 111736, 2933160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(Q+-1) {
		goto w
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto k
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = i
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	d = e + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ev = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = U
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	Fn10157(m, b+2032, b+1136, 106240, 2933448)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cx
	Fn9120(m, b+1936, 2)
	a = m.M
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	j = e + base.I32_trunc_sat_f64_u(ew)
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ex
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cy)
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bd)
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if G != 0 {
		goto x
	}
	be = Fn10115(m, 214304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(be)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cB
	Fn9394(m, b+1712, b+1120, 2190840, b+1104)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
y:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cC
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = l
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cE
	Fn9876(m, b+1648, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(W+-1) {
		goto z
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto l
	}
m:
	ey = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = ey
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = X
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cM
	Fn10157(m, b+1904, b+992, 106192, 2933808)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cO
	Fn9870(m, b+1616, b+976, b+960, b+944)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(aa+-1) {
		goto A
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto e
	}
f:
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cX
	Fn2746(m, b+1952, l1, b+832)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cZ
	Fn10157(m, b+1872, b+816, 139696, 2933952)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c1
	br = Fn10129(m, b+800, 3120, 3)
	a = m.M
	if br == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4686604266842882048
b:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(an+-1) {
		goto C
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto g
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = i
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dH
	Fn10157(m, b+1712, b+448, 105560, 2934384)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = z
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	Fn9870(m, b+1440, b+432, b+416, b+400)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(ar+-1) {
		goto E
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto n
	}
o:
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dO
	Fn10157(m, b+1712, b+352, 104176, 2935320)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = eH
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dR
	Fn9870(m, b+1408, b+336, b+320, b+304)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(au+-1) {
		goto F
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = i
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dW
	Fn10157(m, b+1712, b+256, 106784, 2935464)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = B
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dY
	Fn9870(m, b+1376, b+240, b+224, b+208)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(aw+-1) {
		goto G
	}
	C = float64(0)
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.F64_gt(aY, C)|base.F64_lt(aY, C) == 1 {
		goto r
	}
	u = 7
	v = C
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = v
	w = b + 1824
H:
	ay = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ay
I:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if aA == 0 {
		goto J
	}
	if aA != 7 {
		goto s
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.I32_trunc_sat_f64_u(eK) != 0 {
		goto s
	}
J:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bX == 0 {
		goto K
	}
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aB
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 4128
	return
a:
	return
k:
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b9
	Fn10157(m, b+1712, b+1248, 111736, 2933232)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	Fn10157(m, b+2048, b+1232, 368, 2933304)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cd
	Fn10157(m, b+2016, b+1216, 111736, 2933376)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cf
	D = 2
	Fn9120(m, b+1984, D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	es = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	f = E + base.I32_trunc_sat_f64_u(es)
	et = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = et
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cg)
	eu = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eu
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ch)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(D)
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	if F != 0 {
		goto L
	}
	a9 = Fn10115(m, 214272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(a9)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = T
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ck
	Fn9394(m, b+1712, b+1200, 2190768, b+1184)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
M:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == 0 {
		goto N
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = co
	Fn10004(m, l0, b+1168, b+1152)
	a = m.M
	goto c
w:
	if Q == 0 {
		goto d
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	a5 = Fn10003(m, b+1264)
	a = m.M
	if a5 == 0 {
		goto d
	}
	goto k
L:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(F)
	goto M
N:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto c
x:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(G)
	goto y
l:
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cL
	Fn2746(m, b+1952, l1, b+1008)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
z:
	if W == 0 {
		goto m
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cJ
	bh = Fn10003(m, b+1024)
	a = m.M
	if bh == 0 {
		goto m
	}
	goto l
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = i
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c6
	Fn10157(m, b+1712, b+752, 111360, 2934096)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ag
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c8
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	Fn9120(m, b+1792, 2)
	a = m.M
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	k = e + base.I32_trunc_sat_f64_u(eB)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aN
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bv)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if I != 0 {
		goto O
	}
	bw = Fn10115(m, 214344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bw)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ai
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = db
	Fn9394(m, b+1712, b+736, 2190912, b+720)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
P:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dc
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = p
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	de = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = de
	Fn9876(m, b+1536, b+704, b+688, b+672, b+656)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(aj+-1) {
		goto Q
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto t
	}
u:
	eD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = eD
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dn
	Fn10157(m, b+1760, b+608, 97880, 2934240)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	J = 2
	Fn9120(m, b+1744, J)
	a = m.M
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	g = e + base.I32_trunc_sat_f64_u(eE)
	bC = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4683517662825807872
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if K != 0 {
		goto R
	}
	bD = Fn10115(m, 214368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(bD)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	do = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dq
	Fn9394(m, b+1712, b+592, 2190984, b+576)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
S:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dr
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = q
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	dt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dt
	Fn9876(m, b+1488, b+560, b+544, b+528, b+512)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(am+-1) {
		goto T
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto v
	}
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = i
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ez = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ab
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cR
	Fn10157(m, b+1840, b+912, 99176, 2933880)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cT
	Fn9870(m, b+1584, b+896, b+880, b+864)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(ae+-1) {
		goto U
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto f
	}
	goto i
A:
	if aa == 0 {
		goto e
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cQ
	bl = Fn10003(m, b+928)
	a = m.M
	if bl != 0 {
		goto f
	}
	goto e
U:
	if ae == 0 {
		goto i
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cV
	bo = Fn10003(m, b+848)
	a = m.M
	if bo == 0 {
		goto i
	}
	goto f
B:
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c3
	Fn10157(m, b+1856, b+784, 139696, 2934024)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c5
	bt = Fn10129(m, b+768, 3128, 3)
	a = m.M
	if bt == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4686604541720788992
	goto b
O:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto P
t:
	dk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dl
	Fn10157(m, b+1712, b+624, 111736, 2934168)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dm
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = eC
	goto b
Q:
	if aj == 0 {
		goto u
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dj
	bz = Fn10003(m, b+640)
	a = m.M
	if bz == 0 {
		goto u
	}
	goto t
R:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(K)
	goto S
v:
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dA
	Fn10157(m, b+1728, b+480, 127160, 2934312)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dC
	goto b
T:
	if am == 0 {
		goto b
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dy
	bG = Fn10003(m, b+496)
	a = m.M
	if bG == 0 {
		goto b
	}
	goto v
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 0 {
		goto V
	}
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ao
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
C:
	if an == 0 {
		goto g
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	bI = Fn10003(m, b+464)
	a = m.M
	if bI != 0 {
		goto D
	}
	goto g
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
n:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dN
	Fn2745(m, b+2000, l1, b+368)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto I
E:
	if ar == 0 {
		goto o
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dL
	bM = Fn10003(m, b+384)
	a = m.M
	if bM == 0 {
		goto o
	}
	goto n
p:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dV
	Fn10157(m, b+1888, b+272, 368, 2935392)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	w = b + 1888
	goto H
F:
	if au == 0 {
		goto q
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dT
	bQ = Fn10003(m, b+288)
	a = m.M
	if bQ == 0 {
		goto q
	}
	goto p
r:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d2
	Fn10157(m, b+1808, b+176, 111736, 2935536)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d4
	Fn10157(m, b+1712, b+160, 368, 2935608)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	u = d5
	v = eJ
	goto h
G:
	ax = 7
	aZ = float64(0)
	if aw == 0 {
		u = ax
		v = aZ
		goto h
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d0
	bU = Fn10003(m, b+192)
	a = m.M
	if bU == 0 {
		u = ax
		v = aZ
		goto h
	}
	goto r
s:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eb
	Fn9558(m, b+1712, b+144, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aD
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ee
	eL = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	L = 2
	Fn9120(m, b+1712, L)
	a = m.M
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eg
	eM = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	h = e + base.I32_trunc_sat_f64_u(eM)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eL
	eN = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = eN
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(eh)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if N != 0 {
		goto W
	}
	bZ = Fn10115(m, 214400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bZ)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ek
	Fn9394(m, b+1712, b+112, 2191056, b+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 0 {
		goto Y
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eo
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
W:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(N)
	goto X
Y:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	goto c
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bx, b, by, bz, V, c, g, bA, h, C, bB, W, X, Y, bC, bD int32
	var Z, bE, bF, bG, aa, i, bH, j, D, bI, ab, ac, ad, bJ, bK, ae int32
	var k, bL, l, E, bM, af, ag, ah, bN, bO, bP, ai, aj, n, bQ, o int32
	var F, bR, ak, al, am, bS, bT, bU, an, p, bV, q, G, bW, ao, ap int32
	var aq, bX, bY, bZ, b0, b1, b2, r, s, ar, b3, b4, b5, b6, b7, b8 int32
	var b9, as, t, ca, u, H, cb, at, au, av, cc, cd, aw, v, ce, w int32
	var I, cf, ax, ay, az, cg, ch, ci, cj, ck, cl, cm, x, y, aA, aB int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aC, z, cx, A, J, cy int32
	var aD, aE, aF, cz, cA, cB int32
	var d, cC, cD, cE, cF, aG, aH, aI, cG, cH, K, cI, cJ, cK, cL, aJ int64
	var cM, cN, aK, cO, cP, cQ, cR, cS, cT, aL, aM, cU, cV, cW, cX, cY int64
	var cZ, aN, aO, c0, c1, c2, c3, c4, c5, aP, c6, c7, c8, c9, da, db int64
	var dc, dd, L, N, de, df, dg, dh, aQ, di, dj, dk, dl, dm, dn, do int64
	var dp, aR, aS, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, aT, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, aU, aV, aW, aX, dX, dY, dZ, d0, d1, d2, aY int64
	var aZ, a0, O, d3, d4, d5, d6, d7, d8, a1, a2, a3, a4, d9, ea, eb int64
	var ec, P, Q, ed, ee, ef, eg, eh, ei, ej, ek, a5, el, em, en, eo int64
	var ep, eq, er, es, et, a6, a7, eu, ev, ew, ex, ey, ez, R, eA, eB int64
	var a8, eC, eD, eE, eF, eG, eH, a9, ba, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, bb, bc, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, bd, e8, e9, fa, fb, fc, fd, fe, ff, S, T int64
	var be, bf, fg, fh, fi, fj, bg int64
	var fk, fl, bh, U, e, bi, bj, bk, bl, fm, fn, fo, fp, bm, bn, bo float64
	var fq, fr, bp, bq, fs, ft, fu, br, fv, fw, fx, fy, f, fz, fA, B float64
	var bs, bt, bu, bv, bw, fB, fC float64
	bx = m.G0
	b = bx - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(by-(b+1520)) < 131073 {
		goto f
	}
	Fn8678(m, b+1520)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	V = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	fk = *(*float64)(unsafe.Add(a, uint32(l1)))
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cC == 7 {
		goto y
	}
	g = V
z:
	if g == 0 {
		h = V
		goto A
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bA
A:
	if h == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(C)>>16) != h {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	W = c + bB
	X = C & 65535
	Y = X << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cD
	fl = *(*float64)(unsafe.Add(a, uint32(W+Y+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = fl
B:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aG
	Fn10157(m, b+1472, b+1184, 124552, 3416064)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 0
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cH
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bh = float64(0)
	U = bh
	K = aI
	e = bh
b:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cL
	Fn9906(m, b+1312, b+1168, b+1152)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aJ+-1) {
		goto C
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto c
	}
D:
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.B2i32(R == 0) == 0 {
		goto E
	}
	B = float64(1)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = B
	bs = float64(0)
	if base.F64_gt(B, bs)|base.F64_lt(B, bs) != 0 {
		goto h
	}
	if base.I32_wrap_i64(R) != 6 {
		goto G
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eB
	Fn8778(m, b+1232, b+1040)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(a8+-1) {
		goto H
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto i
	}
j:
	eY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e3
	Fn9870(m, b+1424, b+928, b+912, b+896)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
I:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e7
h:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(bd+-1) {
		goto J
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto d
	}
k:
	fi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fj
	Fn9907(m, b+1328, b+800)
	a = m.M
	cB = m.ExcPending
	if cB == 0 {
		bg = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
		*(*int64)(unsafe.Add(a, uint32(l0))) = bg
		m.G0 = b + 3568
		return
	}
a:
	return
y:
	g = base.I32_trunc_sat_f64_u(fk)
	goto z
g:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cF
	Fn9162(m, b+1328, b+1200, 245536, 3415992)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto B
c:
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aK+-1) {
		goto K
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l4)))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto l
	}
m:
	ae = 0
	fo = *(*float64)(unsafe.Add(a, uint32(l1)))
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cW == 7 {
		goto L
	}
	k = ae
M:
	if k == 0 {
		l = ae
		goto N
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bL
N:
	if l == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3416208+l<<2&28)))
	if int32(uint32(E)>>16) != l {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	af = c + bM
	ag = E & 65535
	ah = ag << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cX
	fp = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = fp
O:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	Fn9881(m, b+1328, b+704, b+688)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c3
P:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c5
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aP+-1) {
		goto Q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	bn = float64(0)
	ai = base.F64_gt(bm, bn) | base.F64_lt(bm, bn) ^ 1
R:
	if ai != 0 {
		f = e
		goto e
	}
	bo = float64(0)
	if base.F64_gt(e, bo)|base.F64_lt(e, bo) != 0 {
		f = e
		goto e
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c9
	aj = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l1)))
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if da == 7 {
		goto S
	}
	n = aj
T:
	if n == 0 {
		o = aj
		goto U
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bQ
U:
	if o == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3416280+o<<2&28)))
	if int32(uint32(F)>>16) != o {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ak = c + bR
	al = F & 65535
	am = al << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = db
	fr = *(*float64)(unsafe.Add(a, uint32(ak+am+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = fr
V:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dh
	Fn9870(m, b+1296, b+640, b+624, b+608)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aQ+-1) {
		goto W
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto p
	}
q:
	aw = 0
	fx = *(*float64)(unsafe.Add(a, uint32(l1)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d5 == 7 {
		goto X
	}
	v = aw
Y:
	if v == 0 {
		w = aw
		goto Z
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ce
Z:
	if w == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3416712+w<<2&28)))
	if int32(uint32(I)>>16) != w {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ax = c + cf
	ay = I & 65535
	az = ay << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d6
	fy = *(*float64)(unsafe.Add(a, uint32(ax+az+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = fy
aa:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	Fn10157(m, b+1328, b+192, 263288, 3416784)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	Fn9908(m, b+1328, b+176)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	f = float64(1)
e:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cj != 72 {
		goto ab
	}
	fz = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fz))+12))
	if ck == 0 {
		goto ac
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ec
	Fn10157(m, b+1328, b+96, 111680, 3416856)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	Fn9870(m, b+1328, b+80, b+64, b+48)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ei
ad:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = er
	e = f
	goto b
C:
	if aJ == 0 {
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cN
	bF = Fn10003(m, b+1136)
	a = m.M
	if bF != 0 {
		goto D
	}
	goto c
l:
	aa = 0
	fm = *(*float64)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cQ == 7 {
		goto ae
	}
	i = aa
af:
	if i == 0 {
		j = aa
		goto ag
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bH
ag:
	if j == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+3416136+j<<2&28)))
	if int32(uint32(D)>>16) != j {
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ab = c + bI
	ac = D & 65535
	ad = ac << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cR
	fn = *(*float64)(unsafe.Add(a, uint32(ab+ad+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = fn
ah:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aL
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cV
	Fn9881(m, b+1488, b+752, b+736)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto P
K:
	if aK == 0 {
		goto m
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cP
	bG = Fn10003(m, b+784)
	a = m.M
	if bG == 0 {
		goto m
	}
	goto l
ae:
	i = base.I32_trunc_sat_f64_u(fm)
	goto af
s:
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
	Fn9162(m, b+1328, b+768, 293712, 3416136)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto ah
L:
	k = base.I32_trunc_sat_f64_u(fo)
	goto M
n:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cZ
	Fn9162(m, b+1328, b+720, 293736, 3416208)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto O
Q:
	if aP == 0 {
		f = e
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c7
	bP = Fn10003(m, b+672)
	a = m.M
	ai = base.B2i32(bP == 0)
	goto R
S:
	n = base.I32_trunc_sat_f64_u(fq)
	goto T
o:
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dd
	Fn9162(m, b+1328, b+656, 244664, 3416280)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto V
p:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dl
	an = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l1)))
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dm == 7 {
		goto ai
	}
	p = an
aj:
	if p == 0 {
		q = an
		goto ak
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bV
ak:
	if q == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3416352+q<<2&28)))
	if int32(uint32(G)>>16) != q {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ao = c + bW
	ap = G & 65535
	aq = ap << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dn
	ft = *(*float64)(unsafe.Add(a, uint32(ao+aq+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ft
al:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aR
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(l1)))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dq
	Fn9870(m, b+1408, b+560, b+544, b+528)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bZ != 72 {
		goto am
	}
	fu = *(*float64)(unsafe.Add(a, uint32(l3)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fu))+12))
	if b0 == 0 {
		goto an
	}
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dv
	Fn10157(m, b+1360, b+448, 111680, 3416424)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dy
	Fn9870(m, b+1376, b+432, b+416, b+400)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
ao:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dK
ap:
	if 1 < uint64(K+-1) {
		goto aq
	}
	br = float64(0)
	if base.F64_gt(U, br)|base.F64_lt(U, br) == 1 {
		goto b
	}
u:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dW
	Fn10157(m, b+1328, b+320, 3152, 3416496)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	Fn10157(m, b+1328, b+304, 3152, 3416568)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	b9 = Fn10129(m, b+288, 294856, 10)
	a = m.M
	if b9 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4607182418800017408
	dX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dY
	as = 0
	fv = *(*float64)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dZ == 7 {
		goto ar
	}
	t = as
as:
	if t == 0 {
		u = as
		goto at
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = ca
at:
	if u == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3416640+u<<2&28)))
	if int32(uint32(H)>>16) != u {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	at = c + cb
	au = H & 65535
	av = au << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d0
	fw = *(*float64)(unsafe.Add(a, uint32(at+av+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = fw
au:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aZ
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a0
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d3
	Fn9870(m, b+1328, b+256, b+240, b+224)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	U = float64(1)
	K = O
	goto b
W:
	if aQ == 0 {
		goto q
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dj
	bU = Fn10003(m, b+592)
	a = m.M
	if bU == 0 {
		goto q
	}
	goto p
ai:
	p = base.I32_trunc_sat_f64_u(fs)
	goto aj
t:
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dp
	Fn9162(m, b+1328, b+576, 293400, 3416352)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto al
am:
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dM
	Fn10157(m, b+1344, b+512, 111680, 6205272)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dP
	Fn9870(m, b+1392, b+496, b+480, b+464)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ap
an:
	r = Fn10049(m, Z, 72)
	a = m.M
	s = c + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dD
	Fn10109(m, r, ar, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(r)
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dE
	Fn9301(m, b+1328, b+368, b+352)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dI
	goto ao
aq:
	if K == 0 {
		goto u
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dU
	b6 = Fn10003(m, b+336)
	a = m.M
	if b6 != 0 {
		goto b
	}
	goto u
ar:
	t = base.I32_trunc_sat_f64_u(fv)
	goto as
v:
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d2
	Fn9162(m, b+1328, b+272, 264960, 3416640)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto au
X:
	v = base.I32_trunc_sat_f64_u(fx)
	goto Y
r:
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	Fn9162(m, b+1328, b+208, 245536, 3416712)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto aa
ab:
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = et
	Fn10157(m, b+1328, b+160, 111680, 6205344)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eu
	Fn9870(m, b+1328, b+144, b+128, b+112)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ez
	e = f
	goto b
ac:
	x = Fn10049(m, Z, 72)
	a = m.M
	y = c + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + aA
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	Fn10109(m, x, aB, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(x)
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	en = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = el
	Fn9301(m, b+1328, b+aA, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ep
	goto ad
E:
	fA = *(*float64)(unsafe.Add(a, uint32(l6)))
	B = base.F64_convert_i32_u(base.B2i32(R == 7) & base.B2i32(base.I32_trunc_sat_f64_u(fA) == 0))
	goto F
G:
	eO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eP
	Fn10157(m, b+1328, b+1120, 96720, 6205416)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bc
	eQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eV
	Fn9876(m, b+1328, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eX
	goto h
i:
	eE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eH
	Fn10157(m, b+1328, b+1008, 96720, 3416928)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ba
	eI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eN
	Fn9876(m, b+1424, b+992, b+976, b+960, b+944)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto I
H:
	if a8 == 0 {
		goto j
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eD
	cq = Fn10003(m, b+1024)
	a = m.M
	if cq == 0 {
		goto j
	}
	goto i
d:
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fb
	aC = 0
	fB = *(*float64)(unsafe.Add(a, uint32(l1)))
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fc == 7 {
		goto av
	}
	z = aC
aw:
	if z == 0 {
		A = aC
		goto ax
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cx
ax:
	if A == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[15])))
	if int32(uint32(J)>>16) != A {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aD = c + cy
	aE = J & 65535
	aF = aE << 3
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fd
	fC = *(*float64)(unsafe.Add(a, uint32(aD+aF+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = fC
x:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = S
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = be
	bf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = T
	fg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = be
	Fn9870(m, b+1328, b+848, b+832, b+816)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto k
J:
	if bd == 0 {
		goto d
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e9
	cw = Fn10003(m, b+880)
	a = m.M
	if cw != 0 {
		goto k
	}
	goto d
av:
	z = base.I32_trunc_sat_f64_u(fB)
	goto aw
w:
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ff
	Fn9162(m, b+1328, b+864, 264960, 3417000)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn4618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, b, a2, a3, d, q, l, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, G, bf, H, f, bg, I, bh, bi, bj, J, K, bk, L, g int32
	var bl, N, bm, bn, bo, s, t, O, P, bp, bq, Q, R, br, S, h int32
	var bs, T, bt, bu, bv, U, V, W, bw, bx, by, bz, bA, C, X, D int32
	var bB, e, Y, bC, bD, Z, bE, E, bF, bG, bH, aa, ab, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, r, n, ac, ad, bV, bW int32
	var bX, ae, F, af, o, bY, ag, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, u, v, ah, ck int32
	var cl, cm, cn, co, i int32
	var c, ai, cp, cq, aj, cr, ak, cs, ct, cu, cv, cw, cx, cy, al, cz int64
	var cA, cB, cC, cD, cE, am, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var an, cP, cQ, cR, cS, cT, ao, cU, cV, cW, cX, cY, cZ, c0, c1, ap int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, aq, p, ar, as, db, dc, dd int64
	var de, df, dg, at, au, dh, av, di, dj, aw, ax, j, dk, dl, k, ay int64
	var az, dm, dn, do, dp, dq, aA, dr, ds, dt, w, du, x, dv, dw, dx int64
	var dy, dz, dA, dB, dC, aB, aC, dD, dE, dF, dG, dH, dI, aD, aE, dJ int64
	var aF, dK, aG, aH, dL, dM, dN, aI, aJ, dO, dP, dQ, aK, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, aL, d2, d3, d4, d5, d6, d7, d8 int64
	var aM, aN, aO, aP, y, d9, z, ea, eb, ec, ed, ee, ef, aQ, aR, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, A, eu, B int64
	var ev, ew, ex, ey, ez, eA, aS, aT, eB, eC, eD, eE, eF, eG, eH, eI int64
	var aU, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, aV, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, aW float64
	var aX, e8, aY, e9, aZ, fa, fb, fc, a0, fd, fe, ff, fg float64
	a1 = m.G0
	b = a1 - 3808
	m.G0 = b
	if 33030144 <= uint32(b+1760) {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a2-(b+1760)) < 131073 {
		goto j
	}
	Fn8678(m, b+1760)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	q = Fn10114(m, l1, 1)
	a = m.M
	l = d + q
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = eU
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < 3 {
		goto n
	}
	Fn10056(m, q)
	a = m.M
n:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cq
	Fn10157(m, b+1728, b+1216, 3152, 5614800)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aj
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cr
	if base.I32_wrap_i64(aj) != 33 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a5 != 0 {
		aV = float64(87872)
		goto p
	}
	a6 = Fn9374(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aV = base.F64_convert_i32_u(a6)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aV
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ak
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ak
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cu
	Fn9164(m, b+1504, b+1184, b+1168)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
q:
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_ne(eV, float64(0)) != 0 {
		goto r
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cy
	Fn10157(m, b+1504, b+272, 710344, 5614872)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = al
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cz
	if base.I32_wrap_i64(al) != 72 {
		goto s
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bc = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(eW))+12))
	if bc == 0 {
		goto t
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	Fn10157(m, b+1680, b+160, 111680, 5614944)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cD
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	G = d + be
	eX = *(*float64)(unsafe.Add(a, uint32(G)+8))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = 4
	Fn9120(m, b+1600, H)
	a = m.M
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	f = d + base.I32_trunc_sat_f64_u(eY)
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = eZ
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bf)
	bg = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(bg)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eX
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if I != 0 {
		goto u
	}
	bh = Fn10115(m, 756968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(bh)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	Fn9394(m, b+1504, b+144, 2502672, b+128)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
v:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	Fn9870(m, b+1696, b+112, b+96, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	i = l2
b:
	eS = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eT
	m.G0 = b + 3808
	return
a:
	return
o:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cw
	a9 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9034(m, b+1504, b+1200, 11, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto q
r:
	U = 0
	V = Fn10106(m, U, 2)
	a = m.M
	W = d + V
	*(*int32)(unsafe.Add(a, uint32(W))) = U
	aq = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aq
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	ar = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ar
	as = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(V)
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	Fn8869(m, b+1712, b+1152, b+1136, b+1120)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1736))
	if bx == 0 {
		goto w
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dg
	Fn9166(m, b+1696, b+1104, 3152, b+1088, 5615088, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = au
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dh
	av = au & 4294967295
	if av == 72 {
		goto x
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	Fn9115(m, b+1504, b+1072)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aw
	Fn10116(m, b+1056)
	a = m.M
x:
	bA = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	X = base.I32_trunc_sat_f64_u(e6)
	D = d + X
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	e = bA
c:
	if av != 72 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y <= e {
		goto d
	}
	if uint32(Y) <= uint32(e) {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bC) <= uint32(e) {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bD+e<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aE
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dJ
	if base.I32_wrap_i64(aE) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(X)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aF
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dK
	Fn9424(m, b+1680, b+848, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
A:
	r = b + 1680
	n = e + 1
g:
	aG = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aG
	aZ = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(ac)
	ad = d + ac
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+32)))
	fa = *(*float64)(unsafe.Add(a, uint32(ad)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aH
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dL
	Fn10157(m, b+1648, b+832, 724344, 5615160)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dN
	Fn10157(m, b+1632, b+816, 721928, 5615232)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	Fn10157(m, b+1600, b+800, 455464, 5615304)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aZ
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dP
	ae = 0
	F = 2
	af = Fn10106(m, ae, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+af))) = ae
	Fn9120(m, b+1520, F)
	a = m.M
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	o = d + base.I32_trunc_sat_f64_u(fb)
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = fc
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dQ)
	bY = 72
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(bY)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = base.F64_convert_i32_u(af)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(F)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if ag != 0 {
		goto B
	}
	bZ = Fn10115(m, 757064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bZ)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dT
	Fn9394(m, b+1504, b+784, 2502816, b+768)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
C:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d1
	Fn9876(m, b+1568, b+752, b+736, b+720, b+704)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if b2 != 33 {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	if b3 != 0 {
		a0 = float64(87832)
		goto E
	}
	b4 = Fn9365(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	a0 = base.F64_convert_i32_u(b4)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = a0
	aL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aL
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d4
	Fn9164(m, b+1504, b+672, b+656)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
F:
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_eq(fd, float64(0)) != 0 {
		goto G
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d8
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	b9 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fe))+12))
	if b9 == 0 {
		goto H
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aM
	Fn10157(m, b+1504, b+608, 111680, 5615376)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aO
	y = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = y
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d9
	if y == 0 {
		goto k
	}
	if y != 7 {
		goto I
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(ff) == 0 {
		goto k
	}
I:
	cb = Fn10113(m, C+6315, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(cb)
	if base.I32_wrap_i64(y) != 32 {
		goto J
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = z
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	Fn8768(m, b+1536, b+528, b+512, b+496)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
K:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = er
	Fn9870(m, b+1504, b+480, b+464, b+448)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = et
	e = n
	goto c
s:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	Fn10157(m, b+1648, b+256, 111680, 6308448)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c0
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	R = d + Q
	e3 = *(*float64)(unsafe.Add(a, uint32(R)+8))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	S = 4
	Fn9120(m, b+1536, S)
	a = m.M
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	h = d + base.I32_trunc_sat_f64_u(e4)
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = e5
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(br)
	bs = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(bs)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = e3
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if T != 0 {
		goto L
	}
	bt = Fn10115(m, 908800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bt)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c4
	Fn9394(m, b+1504, b+240, 5615016, b+224)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
M:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = da
	Fn9870(m, b+1712, b+208, b+192, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	i = l2
	goto b
t:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	K = d + J
	e0 = *(*float64)(unsafe.Add(a, uint32(K)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	L = 4
	Fn9120(m, b+1648, L)
	a = m.M
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	g = d + base.I32_trunc_sat_f64_u(e2)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bk)
	bl = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(bl)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = e0
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = e1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4694676056580292608
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if N != 0 {
		goto N
	}
	bm = Fn10115(m, 757016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(bm)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	Fn9394(m, b+1504, b+64, 2502744, b+48)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
O:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	s = Fn10049(m, bo, 72)
	a = m.M
	t = d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	O = 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	Fn10109(m, s, P, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(s)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	Fn9301(m, b+1696, b+O, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	i = l2
	goto b
u:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(I)
	goto v
N:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(N)
	goto O
L:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(T)
	goto M
w:
	Fn10017(m, 42, 96824)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 97192)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aD
	goto f
d:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if do != 0 {
		goto Q
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.I32_trunc_sat_f64_u(e8) == 0 {
		goto R
	}
Q:
	Fn10117(m)
	a = m.M
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dq
	Fn9116(m, b+1504, b+1008)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
R:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if bK == 0 {
		i = l2
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, _consts[20]))
	if bL != 0 {
		aY = float64(87832)
		goto S
	}
	bM = Fn9365(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aY = base.F64_convert_i32_u(bM)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aY
	aA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aA
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dt
	Fn8940(m, b+1504, b+992, b+976)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = w
	du = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = du
	if w == 0 {
		goto T
	}
	if w != 7 {
		goto m
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(e9) != 0 {
		goto m
	}
T:
	Fn10017(m, 42, 97192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dl
	Fn9207(m, b+1664, b+1040)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	E = d + base.I32_trunc_sat_f64_u(e7)
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bF) < 3 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bG) <= 2 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bH)+16))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = k
i:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(az+-1) {
		goto V
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		r = b + 1664
		n = e
		goto g
	}
	goto d
z:
	if j&4398046511104 != 0 {
		Z = b + 1504
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
h:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ay
	goto i
U:
	if k&4398046511104 != 0 {
		aa = b + 1344
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
V:
	ab = b + 1664
	if az == 0 {
		r = ab
		n = e
		goto g
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dn
	bI = Fn10003(m, b+1024)
	a = m.M
	if bI == 0 {
		r = ab
		n = e
		goto g
	}
	goto d
m:
	bQ = Fn10113(m, C+6317, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bQ)
	if base.I32_wrap_i64(w) != 32 {
		goto W
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = x
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = x
	Fn8768(m, b+1504, b+896, b+880, b+864)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dA
	i = b + 1696
	goto b
W:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dC
	Fn10157(m, b+1504, b+960, 54560, 6308664)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dG
	Fn9870(m, b+1504, b+944, b+928, b+912)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dI
	i = b + 1696
	goto b
B:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ag)
	goto C
D:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d6
	b7 = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn9034(m, b+1504, b+688, 32, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto F
k:
	goto P
G:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eR
	Fn4619(m, b+1504, b+640, b+624)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e = n
	goto c
H:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = A
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eu
	if A == 0 {
		goto l
	}
	if A != 7 {
		goto X
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(fg) == 0 {
		goto l
	}
X:
	cg = Fn10113(m, C+6316, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(cg)
	if base.I32_wrap_i64(A) != 32 {
		goto Y
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = B
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	Fn8768(m, b+1616, b+368, b+352, b+336)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
Z:
	u = Fn10049(m, bB, 72)
	a = m.M
	v = d + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eI
	Fn10109(m, u, ah, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(u)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eL
	Fn9301(m, b+1504, b+304, b+288)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eN
	e = n
	goto c
J:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ef
	Fn10157(m, b+1504, b+592, 54560, 6308520)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aQ
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ej
	Fn9870(m, b+1504, b+576, b+560, b+544)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = el
	goto K
Y:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eA
	Fn10157(m, b+1504, b+432, 54560, 6308592)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eE
	Fn9870(m, b+1504, b+416, b+400, b+384)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eG
	goto Z
}
func Fn4643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bE, b, bF, bG, ab, c, j, bH, k, E, bI, ac, ad, ae, bJ, bK int32
	var bL, af, l, bM, n, F, bN, ag, ah, ai, bO, bP, bQ, aj, o, bR int32
	var p, G, bS, ak, al, am, bT, bU, bV, an, q, bW, r, H, bX, ao int32
	var ap, aq, bY, bZ, ar, s, b0, t, I, b1, as, at, au, b2, b3, b4 int32
	var av, u, b5, v, J, b6, aw, ax, ay, b7, b8, b9, az, w, ca, x int32
	var K, cb, aA, aB, aC, cc, cd, aD, y, ce, z, L, cf, aE, aF, aG int32
	var cg, ch, ci, cj, aH, A, ck, B, N, cl, aI, aJ, aK, cm, cn, aL int32
	var co, cp, O, cq, cr, cs, ct, cu, cv, C, D, aM, cw, cx, cy, cz int32
	var cA, aN, cB, cC, cD, cE, cF int32
	var d, cG, cH, cI, cJ, aO, aP, aQ, aR, cK, cL, cM, cN, cO, cP, aS int64
	var aT, aU, aV, cQ, cR, aW, cS, cT, cU, cV, cW, cX, cY, cZ, P, Q int64
	var aX, aY, c0, c1, aZ, c2, c3, c4, c5, c6, c7, c8, c9, R, S, a0 int64
	var a1, da, db, dc, dd, de, df, dg, dh, T, U, a2, a3, di, dj, a4 int64
	var dk, dl, dm, dn, do, dp, a5, a6, dq, dr, a7, a8, ds, dt, a9, du int64
	var dv, dw, dx, dy, dz, V, W, ba, bb, dA, dB, dC, dD, bc, dE, dF int64
	var dG, dH, bd, be, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var bf, bg, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, bh, bi, bj, bk int64
	var bl, d4, X, bm, bn, bo, d5, Y, bp, bq, br, d6, Z, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, bs, bt, bu, ef, eg, eh, ei, ej, ek, el, em int64
	var en, bv, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, bw, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, bx int64
	var eY, eZ, e, e0, e1, by, bz, aa, e2, e3, bA, bB, e4, e5, e6, e7 float64
	var bC, bD, f, e8, e9, g, fa, fb, h, fc, fd, fe, ff, i, fg, fh float64
	var fi, fj, fk float64
	bE = m.G0
	b = bE - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bF-(b+1536)) < 131073 {
		goto i
	}
	Fn8678(m, b+1536)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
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
	ab = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	eY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cG == 7 {
		goto x
	}
	j = ab
y:
	if j == 0 {
		k = ab
		goto z
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bH
z:
	if k == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[24])))
	if int32(uint32(E)>>16) != k {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ac = c + bI
	ad = E & 65535
	ae = ad << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cH
	eZ = *(*float64)(unsafe.Add(a, uint32(ac+ae+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eZ
A:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aP
	aQ = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aO
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cK
	Fn9870(m, b+1312, b+1032, b+1016, b+1000)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	e = float64(1)
k:
	af = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cM == 7 {
		goto B
	}
	l = af
C:
	if l == 0 {
		n = af
		goto D
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bM
D:
	if n == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3480720+n<<2&28)))
	if int32(uint32(F)>>16) != n {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ag = c + bN
	ah = F & 65535
	ai = ah << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cN
	e1 = *(*float64)(unsafe.Add(a, uint32(ag+ai+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e1
E:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aU
	aV = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aS
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cQ
	Fn9870(m, b+1280, b+968, b+952, b+936)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aW+-1) {
		goto F
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto c
	}
d:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 3584
	return
a:
	return
x:
	j = base.I32_trunc_sat_f64_u(eY)
	goto y
j:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cJ
	Fn9162(m, b+1312, b+1048, 268080, 3480648)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto A
m:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eG
	Fn10155(m, b+1312, b+824, 245448, 3480864, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eH
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fi
	aN = c + l1
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+144)))
	fj = *(*float64)(unsafe.Add(a, uint32(aN)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bw
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eI
	Fn10157(m, b+1312, b+808, 234664, 3480936)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eJ
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = fk
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eL
	Fn10155(m, b+1392, b+792, 245536, 3481008, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eN
	Fn10157(m, b+1376, b+776, 262944, 3481080)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eQ
	Fn9876(m, b+1216, b+760, b+744, b+728, b+712)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eX
	Fn10015(m, b+696)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	l = base.I32_trunc_sat_f64_u(e0)
	goto C
l:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cP
	Fn9162(m, b+1312, b+984, 264544, 3480720)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto E
c:
	aa = float64(0)
	if base.F64_gt(e, aa)|base.F64_lt(e, aa) != 0 {
		f = aa
		goto b
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cV
	aj = 0
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == 7 {
		goto H
	}
	o = aj
I:
	if o == 0 {
		p = aj
		goto J
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bR
J:
	if p == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3480792+p<<2&28)))
	if int32(uint32(G)>>16) != p {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ak = c + bS
	al = G & 65535
	am = al << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cX
	e3 = *(*float64)(unsafe.Add(a, uint32(ak+am+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e3
K:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = P
	aX = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = P
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c0
	Fn9870(m, b+1248, b+888, b+872, b+856)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(aZ+-1) {
		goto L
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto e
	}
	goto m
F:
	if aW == 0 {
		goto c
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	bQ = Fn10003(m, b+920)
	a = m.M
	if bQ != 0 {
		goto d
	}
	goto c
b:
	av = 0
	e8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm == 7 {
		goto M
	}
	u = av
N:
	if u == 0 {
		v = av
		goto O
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b5
O:
	if v == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3481296+v<<2&28)))
	if int32(uint32(J)>>16) != v {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aw = c + b6
	ax = J & 65535
	ay = ax << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dn
	e9 = *(*float64)(unsafe.Add(a, uint32(aw+ay+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e9
P:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dr
	Fn9881(m, b+1360, b+520, b+504)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a7
	a8 = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a8
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	Fn9906(m, b+1312, b+488, b+472)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	g = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dv
	az = 0
	fa = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto Q
	}
	w = az
R:
	if w == 0 {
		x = az
		goto S
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = ca
S:
	if x == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3481368+x<<2&28)))
	if int32(uint32(K)>>16) != x {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aA = c + cb
	aB = K & 65535
	aC = aB << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dx
	fb = *(*float64)(unsafe.Add(a, uint32(aA+aC+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fb
T:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = V
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ba
	bb = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dA
	Fn9870(m, b+1312, b+440, b+424, b+408)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dD
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	h = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aD = 0
	fc = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto U
	}
	y = aD
V:
	if y == 0 {
		z = aD
		goto W
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = ce
W:
	if z == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3481440+z<<2&28)))
	if int32(uint32(L)>>16) != z {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aE = c + cf
	aF = L & 65535
	aG = aF << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dF
	fd = *(*float64)(unsafe.Add(a, uint32(aE+aG+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fd
X:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dJ
	Fn9881(m, b+1472, b+376, b+360)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if ci == 0 {
		goto G
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dN
	Fn9166(m, b+1456, b+344, 136616, b+328, 3481512, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dP
	aH = 0
	fe = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto Y
	}
	A = aH
Z:
	if A == 0 {
		B = aH
		goto aa
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = ck
aa:
	if B == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+3481584+B<<2&28)))
	if int32(uint32(N)>>16) != B {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aI = c + cl
	aJ = N & 65535
	aK = aJ << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dR
	ff = *(*float64)(unsafe.Add(a, uint32(aI+aK+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ff
ab:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bf
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dX
	Fn10157(m, b+1440, b+296, 148536, 3481656)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dZ
	aL = Fn10129(m, b+280, 97528, 4)
	a = m.M
	if aL != 0 {
		O = aL
		goto ac
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d1
	Fn10157(m, b+1424, b+264, 148536, 3481728)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d3
	cp = Fn10129(m, b+248, 123920, 6)
	a = m.M
	O = cp
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_s(O)
	i = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto f
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ad
	}
	bk = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bk) {
		goto ae
	}
	bl = bk
af:
	X = bl
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	bm = a9 + -1
	if 3 < uint64(bm) {
		goto g
	}
	switch base.I32_wrap_i64(bm) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ag
	}
	bn = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bn) {
		goto ah
	}
	bo = bn
ai:
	Y = bo
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = base.I64_extend_i32_u(O) | -2234207627640832
	bp = bc + -1
	if 3 < uint64(bp) {
		goto h
	}
	switch base.I32_wrap_i64(bp) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aj
	}
	bq = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bq) {
		goto ak
	}
	br = bq
al:
	Z = br
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Z
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d9
	Fn9895(m, b+1344, b+232, b+216, b+200, 5, b+1080)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	Fn10157(m, b+1504, b+184, 146936, 3481800)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if cs != 72 {
		goto am
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	ct = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fg))+12))
	if ct == 0 {
		goto an
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn10157(m, b+1312, b+104, 111680, 3481872)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fh
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ej
	Fn9870(m, b+1312, b+88, b+72, b+56)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = el
ao:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eu
	e = f
	goto k
H:
	o = base.I32_trunc_sat_f64_u(e2)
	goto I
n:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cZ
	Fn9162(m, b+1312, b+904, 264544, 3480792)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto K
e:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c5
	an = 0
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c6 == 7 {
		goto ap
	}
	q = an
aq:
	if q == 0 {
		r = an
		goto ar
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bW
ar:
	if r == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3481152+r<<2&28)))
	if int32(uint32(H)>>16) != r {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ao = c + bX
	ap = H & 65535
	aq = ap << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c7
	e5 = *(*float64)(unsafe.Add(a, uint32(ao+aq+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e5
as:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = R
	a0 = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	Fn9870(m, b+1312, b+664, b+648, b+632)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dd
	ar = 0
	e6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if de == 7 {
		goto at
	}
	s = ar
au:
	if s == 0 {
		t = ar
		goto av
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b0
av:
	if t == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3481224+t<<2&28)))
	if int32(uint32(I)>>16) != t {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	as = c + b1
	at = I & 65535
	au = at << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = df
	e7 = *(*float64)(unsafe.Add(a, uint32(as+au+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e7
aw:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = T
	a2 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = di
	Fn9870(m, b+1184, b+600, b+584, b+568)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(a4+-1) {
		goto ax
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto d
	}
	f = e
	goto b
L:
	if aZ == 0 {
		goto e
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c3
	bV = Fn10003(m, b+840)
	a = m.M
	if bV != 0 {
		goto m
	}
	goto e
ap:
	q = base.I32_trunc_sat_f64_u(e4)
	goto aq
v:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c9
	Fn9162(m, b+1312, b+680, 268080, 3481152)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto as
at:
	s = base.I32_trunc_sat_f64_u(e6)
	goto au
w:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dh
	Fn9162(m, b+1312, b+616, 264544, 3481224)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto aw
ax:
	if base.B2i32(a4 == 0) != 0 {
		f = e
		goto b
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dl
	b4 = Fn10003(m, b+552)
	a = m.M
	if b4 != 0 {
		goto d
	}
	f = e
	goto b
M:
	u = base.I32_trunc_sat_f64_u(e8)
	goto N
o:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dp
	Fn9162(m, b+1312, b+536, 244960, 3481296)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto P
Q:
	w = base.I32_trunc_sat_f64_u(fa)
	goto R
p:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dz
	Fn9162(m, b+1312, b+456, 267832, 3481368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto T
U:
	y = base.I32_trunc_sat_f64_u(fc)
	goto V
q:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dH
	Fn9162(m, b+1312, b+392, 295712, 3481440)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto X
Y:
	A = base.I32_trunc_sat_f64_u(fe)
	goto Z
r:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dT
	Fn9162(m, b+1312, b+312, 280760, 3481584)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ab
f:
	X = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto s
ad:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
ay:
	d4 = Fn9997(m, i)
	a = m.M
	X = d4
	goto s
ae:
	bl = 9221120237041090560
	goto af
g:
	Y = a9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
ag:
	if base.F64_ge(g, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
az:
	d5 = Fn9997(m, g)
	a = m.M
	Y = d5
	goto t
ah:
	bo = 9221120237041090560
	goto ai
h:
	Z = bc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
aj:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
aA:
	d6 = Fn9997(m, h)
	a = m.M
	Z = d6
	goto u
ak:
	br = 9221120237041090560
	goto al
am:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ew
	Fn10157(m, b+1328, b+168, 111680, 6206856)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	Fn9870(m, b+1488, b+152, b+136, b+120)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e = f
	goto k
an:
	C = Fn10049(m, bL, 72)
	a = m.M
	D = c + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	em = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = en
	Fn10109(m, C, aM, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1064)) = base.F64_convert_i32_u(C)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eq
	Fn9301(m, b+1312, b+24, b+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = es
	goto ao
}
func Fn5331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b0, b, b1, b2, b3, c, am, g, e, b4, b5, an, h, b6, i, H int32
	var b7, ao, ap, aq, b8, b9, ar, j, ca, k, I, cb, as, at, au, cc int32
	var cd, av, J, K, ce, cf, cg, ch, aw, ax, ci, cj, ck, ay, az, cl int32
	var cm, cn, aA, aB, co, cp, cq, aC, l, cr, n, L, cs, aD, aE, aF int32
	var ct, cu, aG, o, cv, p, N, cw, aH, aI, aJ, cx, cy, aK, q, cz int32
	var r, O, cA, aL, aM, aN, cB, cC, cD, aO, cE, s, cF, t, P, cG int32
	var aP, aQ, aR, cH, cI, cJ, cK, aS, u, cL, v, Q, cM, aT, aU, aV int32
	var cN, cO, aW, w, cP, x, R, cQ, aX, aY, aZ, cR, cS, cT, a0, y int32
	var cU, z, S, cV, a1, a2, a3, cW, cX, a4, A, cY, B, T, cZ, a5 int32
	var a6, a7, c0, c1, c2, c3, a8, C, c4, D, U, c5, a9, ba, bb, c6 int32
	var c7, bc, E, c8, F, V, c9, bd, be, bf, da, db, dc int32
	var d, bg, bh, dd, de, bi, df, dg, dh, di, dj, dk, dl, dm, W, X int64
	var bj, bk, dn, do, dp, dq, dr, ds, dt, du, Y, Z, bl, bm, dv, dw int64
	var dx, dy, bn, bo, bp, dz, dA, dB, aa, dC, dD, dE, bq, dF, dG, dH int64
	var dI, dJ, ab, dK, dL, dM, br, dN, dO, dP, dQ, dR, ac, dS, dT, dU int64
	var bs, dV, dW, dX, dY, dZ, d0, d1, bt, bu, d2, d3, d4, d5, d6, d7 int64
	var bv, bw, d8, d9, ea, eb, ec, ed, ee, ef, bx, by, G, ad, eg, eh int64
	var ei, ej, ek, el, em, en, bz, bA, eo, ep, eq, er, ae, es, et, eu int64
	var ev, ew, ex, ey, bB, bC, ez, eA, eB, eC, eD, eE, eF, eG, af, ag int64
	var bD, bE, eH, eI, eJ, eK, eL, eM, bF, bG, eN, eO, eP, eQ, eR, eS int64
	var bH, bI, eT, eU, eV, eW, ah, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var ai, aj, bJ, bK, e6, e7, e8, e9, fa, fb, fc, fd, ak, al, bL, bM int64
	var fe, ff, fg, fh, bN int64
	var fi, fj, bO, bP, fk, fl, fm, fn, f, bQ, bR, bS, bT, bU, bV, fo float64
	var fp, fq, fr, fs, ft, fu, fv, bW, bX, fw, fx, fy, fz, fA, fB, fC float64
	var fD, bY, bZ, fE, fF, fG, fH float64
	b0 = m.G0
	b = b0 - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b1-(b+1344)) < 131073 {
		goto f
	}
	Fn8678(m, b+1344)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
f:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	b3 = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	am = 3
	g = Fn10114(m, b3, am)
	a = m.M
	e = c + g
	fi = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = fi
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bg)
	if uint32(base.I32_wrap_i64(bg)) < uint32(am) {
		goto A
	}
	Fn10056(m, g)
	a = m.M
A:
	fj = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fj
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bh)
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto B
	}
	Fn10056(m, g)
	a = m.M
B:
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = de
	Fn10157(m, b+1328, b+1000, 159704, 3940584)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(bi+-1) {
		goto C
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto g
	}
h:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dq
	ar = 0
	fm = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto D
	}
	j = ar
E:
	if j == 0 {
		k = ar
		goto F
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ca
F:
	if k == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[25])))
	if int32(uint32(I)>>16) != k {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	as = c + cb
	at = I & 65535
	au = at << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ds
	fn = *(*float64)(unsafe.Add(a, uint32(as+au+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fn
G:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Y
	bl = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bl
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Z
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bl
	Fn9870(m, b+1216, b+888, b+872, b+856)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
H:
	av = 0
	J = Fn10106(m, av, 4)
	a = m.M
	K = c + J
	*(*int32)(unsafe.Add(a, uint32(K))) = av
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dy
	Fn10157(m, b+1216, b+840, 130624, 3940800)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	f = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = f
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bo
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bn
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dz
	Fn9212(m, b+1216, b+824, b+808)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dB
	Fn10157(m, b+1312, b+792, 159584, 3940872)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aa
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dC
	if 1 < uint64(aa+-1) {
		goto I
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) != 1 {
		goto b
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = f
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dH
	Fn9212(m, b+1216, b+760, b+744)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dJ
	Fn10157(m, b+1280, b+728, 159568, 3940944)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ab
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dK
	if 1 < uint64(ab+-1) {
		goto J
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto c
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dP
	Fn9212(m, b+1216, b+696, b+680)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dR
	Fn10157(m, b+1248, b+664, 159608, 3941016)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ac
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dS
	if 1 < uint64(ac+-1) {
		goto K
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto d
	}
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = f
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bs
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dX
	Fn9212(m, b+1216, b+632, b+616)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cp)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = f
	Fn10056(m, g)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if cq == 0 {
		goto L
	}
	aC = 0
	fo = *(*float64)(unsafe.Add(a, uint32(l2)))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dY == 7 {
		goto M
	}
	l = aC
N:
	if l == 0 {
		n = aC
		goto O
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cr
O:
	if n == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[26])))
	if int32(uint32(L)>>16) != n {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aD = c + cs
	aE = L & 65535
	aF = aE << 3
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dZ
	fp = *(*float64)(unsafe.Add(a, uint32(aD+aF+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fp
P:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d3
	Fn9881(m, b+1216, b+584, b+568)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aG = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d4 == 7 {
		goto Q
	}
	o = aG
R:
	if o == 0 {
		p = aG
		goto S
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cv
S:
	if p == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[27])))
	if int32(uint32(N)>>16) != p {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aH = c + cw
	aI = N & 65535
	aJ = aI << 3
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d5
	fr = *(*float64)(unsafe.Add(a, uint32(aH+aJ+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fr
T:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	Fn9881(m, b+1216, b+536, b+520)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eb
	aK = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ec == 7 {
		goto U
	}
	q = aK
V:
	if q == 0 {
		r = aK
		goto W
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cz
W:
	if r == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[28])))
	if int32(uint32(O)>>16) != r {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aL = c + cA
	aM = O & 65535
	aN = aM << 3
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ed
	ft = *(*float64)(unsafe.Add(a, uint32(aL+aN+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ft
X:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = f
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = Fn10113(m, cD+3254, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 6
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = G
	ad = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = base.I64_extend_i32_u(J) | -1618481116086272
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aO)
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = base.I64_extend_i32_u(aO) | -2199023255552000
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	Fn9895(m, b+1216, b+488, b+472, b+456, 5, b+1064)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(a, uint32(l2)))
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ek == 7 {
		goto Y
	}
	s = 0
Z:
	if s == 0 {
		t = cC
		goto aa
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cF
aa:
	if t == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[29])))
	if int32(uint32(P)>>16) != t {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aP = c + cG
	aQ = P & 65535
	aR = aQ << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = el
	fv = *(*float64)(unsafe.Add(a, uint32(aP+aR+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fv
ab:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	Fn9881(m, b+1216, b+424, b+408)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
L:
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = er
	Fn10157(m, b+1216, b+392, 159928, 3941592)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ae
	es = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = es
	if 1 < uint64(ae+-1) {
		goto ac
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto q
	}
e:
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eW
	Fn10157(m, b+1216, b+152, 159704, 3941952)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ah
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eX
	if 1 < uint64(ah+-1) {
		goto ad
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto r
	}
s:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e9
	bc = 0
	fG = *(*float64)(unsafe.Add(a, uint32(l2)))
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fa == 7 {
		goto ae
	}
	E = bc
af:
	if E == 0 {
		F = bc
		goto ag
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = c8
ag:
	if F == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[30])))
	if int32(uint32(V)>>16) != F {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bd = c + c9
	be = V & 65535
	bf = be << 3
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fb
	fH = *(*float64)(unsafe.Add(a, uint32(bd+bf+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fH
ah:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ak
	bL = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn9870(m, b+1216, b+40, b+24, b+8)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dc == 0 {
		goto aj
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fh
ak:
	m.G0 = b + 3392
	return
a:
	return
g:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = di
	an = 0
	fk = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto al
	}
	h = an
am:
	if h == 0 {
		i = an
		goto an
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = b6
an:
	if i == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[31])))
	if int32(uint32(H)>>16) != i {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ao = c + b7
	ap = H & 65535
	aq = ap << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dk
	fl = *(*float64)(unsafe.Add(a, uint32(ao+aq+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fl
ao:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	bj = 4687707077005541376
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bj
	Fn9870(m, b+1216, b+952, b+936, b+920)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto H
C:
	if bi == 0 {
		goto h
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dg
	b5 = Fn10003(m, b+984)
	a = m.M
	if b5 == 0 {
		goto h
	}
	goto g
al:
	h = base.I32_trunc_sat_f64_u(fk)
	goto am
u:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dm
	Fn9162(m, b+1216, b+968, 241168, 3940656)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto ao
D:
	j = base.I32_trunc_sat_f64_u(fm)
	goto E
i:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = du
	Fn9162(m, b+1216, b+904, 444056, 3940728)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto G
b:
	aw = 0
	ax = Fn10106(m, aw, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ax))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(ax)
	goto j
I:
	if aa == 0 {
		goto b
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dE
	ch = Fn10003(m, b+776)
	a = m.M
	if ch != 0 {
		goto j
	}
	goto b
c:
	ay = 0
	az = Fn10106(m, ay, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+az))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(az)
	goto k
J:
	if ab == 0 {
		goto c
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dM
	ck = Fn10003(m, b+712)
	a = m.M
	if ck != 0 {
		goto k
	}
	goto c
d:
	aA = 0
	aB = Fn10106(m, aA, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aB))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aB)
	goto l
K:
	if ac == 0 {
		goto d
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dU
	cn = Fn10003(m, b+648)
	a = m.M
	if cn != 0 {
		goto l
	}
	goto d
M:
	l = base.I32_trunc_sat_f64_u(fo)
	goto N
m:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d1
	Fn9162(m, b+1216, b+600, 444216, 3941088)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto P
Q:
	o = base.I32_trunc_sat_f64_u(fq)
	goto R
n:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d7
	Fn9162(m, b+1216, b+552, 444040, 3941160)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto T
U:
	q = base.I32_trunc_sat_f64_u(fs)
	goto V
o:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ef
	Fn9162(m, b+1216, b+504, 444960, 3941232)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto X
Y:
	s = base.I32_trunc_sat_f64_u(fu)
	goto Z
p:
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = en
	Fn9162(m, b+1216, b+440, 444040, 3941520)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto ab
q:
	aS = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ev == 7 {
		goto ap
	}
	u = aS
aq:
	if u == 0 {
		v = aS
		goto ar
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cL
ar:
	if v == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[32])))
	if int32(uint32(Q)>>16) != v {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aT = c + cM
	aU = Q & 65535
	aV = aU << 3
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ew
	fx = *(*float64)(unsafe.Add(a, uint32(aT+aV+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fx
as:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eA
	Fn9881(m, b+1216, b+344, b+328)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eC
	aW = 0
	fy = *(*float64)(unsafe.Add(a, uint32(l2)))
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eD == 7 {
		goto at
	}
	w = aW
au:
	if w == 0 {
		x = aW
		goto av
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cP
av:
	if x == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[33])))
	if int32(uint32(R)>>16) != x {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aX = c + cQ
	aY = R & 65535
	aZ = aY << 3
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eE
	fz = *(*float64)(unsafe.Add(a, uint32(aX+aZ+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fz
aw:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = af
	bD = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	Fn9870(m, b+1216, b+296, b+280, b+264)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if cT == 0 {
		goto ax
	}
	a0 = 0
	fA = *(*float64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 7 {
		goto ay
	}
	y = a0
az:
	if y == 0 {
		z = a0
		goto aA
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cU
aA:
	if z == 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[34])))
	if int32(uint32(S)>>16) != z {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a1 = c + cV
	a2 = S & 65535
	a3 = a2 << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eK
	fB = *(*float64)(unsafe.Add(a, uint32(a1+a3+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fB
aB:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eO
	Fn9881(m, b+1216, b+232, b+216)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
ax:
	a4 = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l2)))
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eP == 7 {
		goto aC
	}
	A = a4
aD:
	if A == 0 {
		B = a4
		goto aE
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cY
aE:
	if B == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[35])))
	if int32(uint32(T)>>16) != B {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a5 = c + cZ
	a6 = T & 65535
	a7 = a6 << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eQ
	fD = *(*float64)(unsafe.Add(a, uint32(a5+a7+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fD
aF:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eU
	Fn9881(m, b+1216, b+184, b+168)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto e
ac:
	if ae == 0 {
		goto e
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	cK = Fn10003(m, b+376)
	a = m.M
	if cK == 0 {
		goto e
	}
	goto q
ap:
	u = base.I32_trunc_sat_f64_u(fw)
	goto aq
v:
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ey
	Fn9162(m, b+1216, b+360, 444304, 3941664)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto as
at:
	w = base.I32_trunc_sat_f64_u(fy)
	goto au
w:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eG
	Fn9162(m, b+1216, b+312, 241168, 3941736)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aw
ay:
	y = base.I32_trunc_sat_f64_u(fA)
	goto az
x:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eM
	Fn9162(m, b+1216, b+248, 444216, 3941808)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aB
aC:
	A = base.I32_trunc_sat_f64_u(fC)
	goto aD
y:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eS
	Fn9162(m, b+1216, b+200, 444320, 3941880)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aF
r:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e1
	a8 = 0
	fE = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 7 {
		goto aG
	}
	C = a8
aH:
	if C == 0 {
		D = a8
		goto aI
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = c4
aI:
	if D == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[36])))
	if int32(uint32(U)>>16) != D {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a9 = c + c5
	ba = U & 65535
	bb = ba << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e3
	fF = *(*float64)(unsafe.Add(a, uint32(a9+bb+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fF
aJ:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ai
	bJ = 4687709825784610816
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn9870(m, b+1216, b+104, b+88, b+72)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ai
ad:
	if ah == 0 {
		goto s
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eZ
	c3 = Fn10003(m, b+136)
	a = m.M
	if c3 == 0 {
		goto s
	}
	goto r
aG:
	C = base.I32_trunc_sat_f64_u(fE)
	goto aH
z:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e5
	Fn9162(m, b+1216, b+120, 241168, 3942024)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aJ
ae:
	E = base.I32_trunc_sat_f64_u(fG)
	goto af
t:
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fd
	Fn9162(m, b+1216, b+56, 444056, 3942096)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ah
aj:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto ak
}
func Fn5598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bg, b, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, F, e int32
	var f, bt, g, v, bu, G, H, I, bv, J, bw, h, bx, K, by, bz int32
	var bA, L, c, i, bB, j, w, bC, N, O, P, bD, bE, bF, Q, bG int32
	var R, S, T, U, k, bH, l, x, bI, V, W, X, bJ, bK, bL, Y int32
	var n, bM, o, y, bN, Z, aa, ab, bO, ac, bP, p, bQ, ad, bR, bS int32
	var bT, bU, ae, q, bV, r, z, bW, af, ag, ah, bX, bY, bZ, ai, s int32
	var b0, t, A, b1, aj, ak, al, b2, am, b3, b4, b5, b6, b7, b8, b9 int32
	var an, ca, cb, cc, cd, ce, cf, cg, ao, ch, ci, cj, ck, cl, cm, ap int32
	var cn, co, cp, cq, cr int32
	var d, B, cs, ct, aq, cu, cv, cw, cx, cy, cz, cA, ar, cB, cC, as int64
	var cD, cE, cF, cG, at, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, au int64
	var cR, av, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, aw, ax, ay, c9, da, db, az, dc, dd, aA, de, df, dg int64
	var dh, di, dj, dk, dl, dm, aB, aC, dn, u, do, dp, dq, aD, dr, ds int64
	var dt, du, dv, dw, aE, aF, aG, dx, dy, dz, dA, aH, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, aI int64
	var aJ, aK, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, aL, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, aM, ej, ek, el int64
	var em, en, eo, aN, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, aO, eE, eF, eG, eH, eI, eJ, aP, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, aQ, aR, C, eV, eW, eX, eY, eZ, e0, e1 int64
	var aS, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, D, E, aT, aU int64
	var fd, fe, ff, fg, aV int64
	var fh, fi, aW, aX, aY, aZ, a0, a1, fj, fk, fl, fm, fn, fo, fp, a2 float64
	var a3, fq, a4, a5, fr, fs, ft, a6, a7, fu, fv, fw, fx, fy, fz, fA float64
	var fB, a8, a9, fC, fD, fE, ba, bb, fF, bc, bd, fG, be, bf, fH float64
	bg = m.G0
	b = bg - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bh-(b+1552)) < 131073 {
		goto g
	}
	Fn8678(m, b+1552)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if B != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	bj = *(*int32)(unsafe.Add(a, _consts[3]))
	fh = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(fh))))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bk)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = 4621819117588971520
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = aq
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if cu != aq {
		goto z
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.F64_gt(fi, float64(10)) == 0 {
		goto h
	}
b:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	m.G0 = b + 3616
	return
a:
	return
x:
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ct
	Fn9872(m, b+1536, b+1264)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto y
h:
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cA
	Fn5583(m, b+1360, l1, b+1216)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(ar+-1) {
		goto A
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto i
	}
	goto b
z:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cy
	bm = Fn10149(m, b+1248, b+1232)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 1 {
		goto b
	}
	goto h
i:
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(as+-1) {
		goto B
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l5)))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto j
	}
c:
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	fo = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c5 == 7 {
		goto C
	}
	i = L
D:
	if i == 0 {
		j = L
		goto E
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bB
E:
	if j == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[37])))
	if int32(uint32(w)>>16) != j {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + bC
	O = w & 65535
	P = O << 3
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c6
	fp = *(*float64)(unsafe.Add(a, uint32(N+P+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fp
F:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aw
	Fn10157(m, b+1520, b+976, 124552, 3360048)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(ay+-1) {
		goto G
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		goto d
	}
H:
	az = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(az+-1) {
		goto I
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l6)))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) != 1 {
		goto e
	}
J:
	R = 896
	S = 888
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(l1)
	T = c + l1
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(T+R))))
	fr = *(*float64)(unsafe.Add(a, uint32(T+S)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aA
	de = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = de
L:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = di
	U = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto M
	}
	k = U
N:
	if k == 0 {
		l = U
		goto O
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bH
O:
	if l == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[38])))
	if int32(uint32(x)>>16) != l {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	V = c + bI
	W = x & 65535
	X = W << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dk
	ft = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = ft
P:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aC
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dn
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = u
	do = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aC
	Fn9876(m, b+1312, b+912, b+896, b+880, b+864)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aD+-1) {
		goto Q
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto m
	}
n:
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dP
	bU = Fn10129(m, b+688, 124376, 5)
	a = m.M
	if bU == 0 {
		goto R
	}
	ae = 0
	fA = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto S
	}
	q = ae
T:
	if q == 0 {
		r = ae
		goto U
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bV
U:
	if r == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[39])))
	if int32(uint32(z)>>16) != r {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + bW
	ag = z & 65535
	ah = ag << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dR
	fB = *(*float64)(unsafe.Add(a, uint32(af+ah+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fB
V:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aI
	Fn10157(m, b+1472, b+656, 267640, 3360408)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(aK+-1) {
		goto W
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto p
	}
	goto b
A:
	if ar == 0 {
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cC
	bp = Fn10003(m, b+1200)
	a = m.M
	if bp == 0 {
		goto b
	}
	goto i
j:
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cG
	Fn5582(m, b+1344, l1, b+1168)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(at+-1) {
		goto X
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto c
	}
Y:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cK
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	fj = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL == 7 {
		goto Z
	}
	f = F
aa:
	if f == 0 {
		g = F
		goto ab
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = bt
ab:
	if g == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[40])))
	if int32(uint32(v)>>16) != g {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	G = e + bu
	H = v & 65535
	I = H << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cM
	fk = *(*float64)(unsafe.Add(a, uint32(G+I+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fk
ac:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cQ
	J = e + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(J)+144)))
	fl = *(*float64)(unsafe.Add(a, uint32(J)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = au
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cR
	Fn10157(m, b+1456, b+1120, 237584, 3359904)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(a, uint32(l3)))
	Fn9120(m, b+1408, 2)
	a = m.M
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	h = e + base.I32_trunc_sat_f64_u(fn)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = fm
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bx)
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if K != 0 {
		goto ad
	}
	by = Fn10115(m, 292376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(by)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = av
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cU
	Fn9394(m, b+3600, b+1104, 2220000, b+1088)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
ae:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cX
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c4
	Fn9933(m, b+3600, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
B:
	if as == 0 {
		goto c
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cE
	bq = Fn10003(m, b+1184)
	a = m.M
	if bq == 0 {
		goto c
	}
	goto j
X:
	if at == 0 {
		goto c
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cI
	bs = Fn10003(m, b+1152)
	a = m.M
	if bs == 0 {
		goto c
	}
	goto Y
Z:
	f = base.I32_trunc_sat_f64_u(fj)
	goto aa
q:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cO
	Fn9162(m, b+3600, b+1136, 245448, 3359832)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(K)
	goto ae
C:
	i = base.I32_trunc_sat_f64_u(fo)
	goto D
k:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c8
	Fn9162(m, b+3600, b+992, 245536, 3359976)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto F
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(l1)
	Q = c + l1
	db = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = db
	fq = *(*float64)(unsafe.Add(a, uint32(Q)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = fq
	goto L
G:
	if ay == 0 {
		goto d
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = da
	bF = Fn10003(m, b+960)
	a = m.M
	if bF != 0 {
		goto H
	}
	goto d
e:
	R = 448
	S = 440
	goto K
I:
	if az == 0 {
		goto e
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dd
	bG = Fn10003(m, b+944)
	a = m.M
	if bG != 0 {
		goto J
	}
	goto e
M:
	k = base.I32_trunc_sat_f64_u(fs)
	goto N
l:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dm
	Fn9162(m, b+3600, b+928, 261352, 3360120)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto P
m:
	Y = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto af
	}
	n = Y
ag:
	if n == 0 {
		o = Y
		goto ah
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bM
ah:
	if o == 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[42])))
	if int32(uint32(y)>>16) != o {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + bN
	aa = y & 65535
	ab = aa << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = du
	fv = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fv
ai:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aE
	ac = c + l1
	fw = *(*float64)(unsafe.Add(a, uint32(ac)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = fw
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dx
	Fn10157(m, b+3600, b+816, 237760, 3360264)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dy
	fx = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = fx
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dA
	fy = *(*float64)(unsafe.Add(a, uint32(l3)))
	Fn9120(m, b+1376, 2)
	a = m.M
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	p = c + base.I32_trunc_sat_f64_u(fz)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = fy
	bQ = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bQ)
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if ad != 0 {
		goto aj
	}
	bR = Fn10115(m, 292400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bR)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aH
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dD
	Fn9394(m, b+3600, b+800, 2220072, b+784)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
ak:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dG
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dN
	Fn9933(m, b+3600, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
Q:
	if aD == 0 {
		goto n
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ds
	bL = Fn10003(m, b+848)
	a = m.M
	if bL == 0 {
		goto n
	}
	goto m
af:
	n = base.I32_trunc_sat_f64_u(fu)
	goto ag
r:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dw
	Fn9162(m, b+3600, b+832, 245448, 3360192)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ad)
	goto ak
R:
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ee
	b5 = Fn10129(m, b+528, 123504, 5)
	a = m.M
	if b5 == 0 {
		goto al
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eg
	Fn10155(m, b+1488, b+512, 268136, 3360624, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ei
	Fn10157(m, b+1472, b+496, 267624, 3360696)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(aM+-1) {
		goto am
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto s
	}
t:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eU
	Fn10155(m, b+3600, b+368, 268120, 3360912, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	Fn10157(m, b+3600, b+352, 261616, 3360984)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = C
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eV
	if 1 < uint64(C+-1) {
		goto an
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto f
	}
u:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fc
	Fn10155(m, b+3600, b+224, 268152, 3361200, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	Fn10157(m, b+1456, b+208, 267464, 3361272)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fg
	Fn9870(m, b+3600, b+192, b+176, b+160)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
S:
	q = base.I32_trunc_sat_f64_u(fA)
	goto T
o:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dT
	Fn9162(m, b+3600, b+672, 268136, 3360336)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto V
p:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dX
	ai = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l2)))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dY == 7 {
		goto ao
	}
	s = ai
ap:
	if s == 0 {
		t = ai
		goto aq
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b0
aq:
	if t == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[44])))
	if int32(uint32(A)>>16) != t {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aj = c + b1
	ak = A & 65535
	al = ak << 3
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = dZ
	fD = *(*float64)(unsafe.Add(a, uint32(aj+al+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = fD
ar:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d3
	am = c + l1
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(am)+144)))
	fE = *(*float64)(unsafe.Add(a, uint32(am)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d4
	Fn10157(m, b+1392, b+608, 238416, 3360552)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d7
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ec
	Fn9876(m, b+3600, b+592, b+576, b+560, b+544)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
W:
	if aK == 0 {
		goto b
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dV
	bZ = Fn10003(m, b+640)
	a = m.M
	if bZ == 0 {
		goto b
	}
	goto p
ao:
	s = base.I32_trunc_sat_f64_u(fC)
	goto ap
v:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d1
	Fn9162(m, b+3600, b+624, 245448, 3360480)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ar
al:
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ez
	cc = Fn10129(m, b+144, 124488, 9)
	a = m.M
	if cc == 0 {
		goto b
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eB
	Fn10155(m, b+1488, b+128, 268120, 3361344, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eD
	Fn10157(m, b+1472, b+112, 261576, 3361416)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(aO+-1) {
		goto as
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto w
	}
	goto b
s:
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	Fn10155(m, b+1440, b+464, 245448, 3360768, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	an = c + l1
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(an)+144)))
	fF = *(*float64)(unsafe.Add(a, uint32(an)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ep
	Fn10157(m, b+1392, b+448, 233960, 3360840)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = es
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ex
	Fn9876(m, b+3600, b+432, b+416, b+400, b+384)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
am:
	if aM == 0 {
		goto t
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ek
	b8 = Fn10003(m, b+480)
	a = m.M
	if b8 == 0 {
		goto t
	}
	goto s
w:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eJ
	Fn10155(m, b+1440, b+80, 245448, 3361488, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ao = c + l1
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+144)))
	fG = *(*float64)(unsafe.Add(a, uint32(ao)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	Fn10157(m, b+1392, b+64, 233888, 3361560)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	eR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	Fn9876(m, b+3600, b+48, b+32, b+16, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
as:
	if aO == 0 {
		goto b
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eF
	cf = Fn10003(m, b+96)
	a = m.M
	if cf == 0 {
		goto b
	}
	goto w
f:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e1
	Fn10155(m, b+1440, b+320, 245448, 3361056, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ap = c + l1
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+144)))
	fH = *(*float64)(unsafe.Add(a, uint32(ap)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e2
	Fn10157(m, b+1392, b+304, 233992, 3361128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e5
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fa
	Fn9876(m, b+3600, b+288, b+272, b+256, b+240)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
an:
	if C == 0 {
		goto u
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eX
	cl = Fn10003(m, b+336)
	a = m.M
	if cl == 0 {
		goto u
	}
	goto f
	goto f
}
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bc, a, bd, be, d, s, t, bf, bg, bh, bi, bj, bk, N, O, v int32
	var g, P, bl, bm, Q, bn, w, bo, bp, bq, R, br, bs, bt, bu, bv int32
	var bw, q, r, bx, S, by, bz, T, x, bA, bB, bC, U, bD, bE, bF int32
	var y, bG, bH, bI, V, z, e, W, bJ, bK, X, bL, A, bM, bN, bO int32
	var Y, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, Z, b0, b1, b2 int32
	var b3, b4, B, b5, aa, ab, h, ac, C, b6, b7, b8, ad, b9, ca, cb int32
	var cc, cd, ce, cf, p, cg, ch, ci, cj, ck, cl, cm int32
	var c, cn, co, ae, cp, cq, cr, cs, af, ag, ct, ah, cu, cv, cw, cx int64
	var i, cy, cz, cA, cB, j, ai, aj, cC, cD, cE, cF, cG, cH, cI, ak int64
	var al, am, cJ, cK, cL, an, ao, ap, cM, aq, cN, cO, D, ar, as, cP int64
	var cQ, at, au, E, av, cR, cS, cT, cU, cV, u, k, aw, ax, ay, cW int64
	var cX, az, aA, cY, cZ, c0, aB, F, c1, aC, c2, c3, aD, G, H, c4 int64
	var c5, c6, c7, aE, aF, aG, c8, c9, da, db, l, dc, dd, de, df, n int64
	var aH, aI, dg, dh, di, dj, dk, dl, dm, dn, aJ, do, dp, dq, dr, ds int64
	var aK, dt, du, dv, dw, dx, aL, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, aM, dJ, dK, dL, aN, aO, aP, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, aQ, dU, o, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, aR, aS, ed, aT, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, aU, aV, en, aW, eo, aX, aY, aZ, a0, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, a1, eB, eC, eD, eE, eF, eG, eH int64
	var eI int64
	var eJ, eK, eL, a2, a3, eM, eN, eO, eP, eQ, eR, I, a4, eS, a5, a6 float64
	var eT, eU, f, eV, eW, J, eX, eY, eZ, a7, a8, K, L, a9, e0, ba float64
	var bb float64
	bc = m.G0
	a = bc - 3520
	m.G0 = a
	if 33030144 <= uint32(a+1456) {
		goto v
	}
	bd = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bd-(a+1456)) < 131073 {
		goto v
	}
	Fn8678(m, a+1456)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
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
	d = *(*int32)(unsafe.Add(b, _consts[3]))
	s = Fn10114(m, l1, 1)
	b = m.M
	t = d + s
	bf = *(*int32)(unsafe.Add(b, uint32(t)))
	cn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = co
	Fn5558(m, a+1440, bf, a+992)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(t)+8)) = eJ
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*uint8)(unsafe.Add(b, uint32(t)+16)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto C
	}
	Fn10056(m, s)
	b = m.M
C:
	cp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cq
	Fn10157(m, a+1424, a+976, 127048, 4926480)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cs
	Fn10157(m, a+1408, a+960, 622128, 4926552)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ag
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ct
	ah = ag & 4294967295
	if ah == 72 {
		goto D
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cv
	Fn9115(m, a+1376, a+944)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cx
	Fn10116(m, a+928)
	b = m.M
D:
	bk = 0
	N = *(*int32)(unsafe.Add(b, _consts[7]))
	eK = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	O = base.I32_trunc_sat_f64_u(eK)
	v = d + O
	g = bk
w:
	if ah != 72 {
		goto E
	}
	P = *(*int32)(unsafe.Add(b, uint32(v)))
	if P <= g {
		goto c
	}
	if uint32(P) <= uint32(g) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(bl) <= uint32(g) {
		goto d
	}
	bm = *(*int32)(unsafe.Add(b, uint32(v)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bm+g<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = i
e:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ap
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cM
	if base.I32_wrap_i64(ap) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(O)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aq
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cN
	Fn9424(m, a+1344, a+816, g)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
G:
	q = g + 1
f:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cO
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = D
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ar
	r = base.I32_wrap_i64(ar)
	if uint32(r+-80) < 12 {
		aw = D
		goto x
	}
	eN = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	as = 0
	if r == 72 {
		u = as
		goto g
	}
	if r == 195 {
		u = as
		goto g
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cQ
	Fn9115(m, a+3504, a+800)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = at
	Fn10116(m, a+784)
	b = m.M
	eO = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	S = base.I32_trunc_sat_f64_u(eO)
	E = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	av = E & 4294967295
	if av != 0 {
		goto H
	}
	if S == 0 {
		u = E
		goto g
	}
H:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cS
	Fn8912(m, a+3504, a+752)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cU
	Fn9207(m, a+3504, a+736)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	eP = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	y = base.B2i32(av == 0) | base.B2i32(S != 0)
	G = cV
	I = eP
	H = E
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = I
	if H != 0 {
		goto I
	}
	if y == 0 {
		goto J
	}
I:
	Fn10117(m)
	b = m.M
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c5
	Fn9116(m, a+3504, a+656)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
J:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c7
	Fn10157(m, a+3504, a+640, 623648, 4926624)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aF
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = a4
	aG = aF & 4294967295
	if aG == 72 {
		goto K
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c9
	Fn9115(m, a+1296, a+624)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = db
	Fn10116(m, a+608)
	b = m.M
K:
	V = base.I32_trunc_sat_f64_u(a4)
	z = d + V
	e = 0
h:
	if aG != 72 {
		goto L
	}
	W = *(*int32)(unsafe.Add(b, uint32(z)))
	if W <= e {
		goto i
	}
	if uint32(W) <= uint32(e) {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(bJ) <= uint32(e) {
		goto j
	}
	bK = *(*int32)(unsafe.Add(b, uint32(z)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+bK+e<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = l
k:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aV
	en = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = en
	if base.I32_wrap_i64(aV) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(V)
	aW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aW
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eo
	Fn9424(m, a+1248, a+160, e)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
N:
	p = e + 1
l:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aX
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a0
	Fn10157(m, a+1232, a+144, 660208, 4926696)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = es
	Fn10157(m, a+1200, a+128, 594416, 4926768)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eu
	Fn10157(m, a+1184, a+112, 183536, 4926840)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eA
	Fn9870(m, a+1040, a+96, a+80, a+64)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if 1 < uint64(a1+-1) {
		goto O
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		e = p
		goto h
	}
m:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eE
	Fn10157(m, a+1168, a+32, 623648, 4926912)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a))) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eI
	Fn9905(m, a+3504, a+16, a)
	b = m.M
	cm = m.ExcPending
	if cm == 0 {
		e = p
		goto h
	}
a:
	return
d:
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ao
	goto e
c:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if cE != 0 {
		goto P
	}
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	if base.I32_trunc_sat_f64_u(eM) == 0 {
		goto Q
	}
P:
	Fn10117(m)
	b = m.M
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cG
	Fn9116(m, a+3504, a+880)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
Q:
	cH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cI
	Fn10157(m, a+3504, a+864, 263232, 4931736)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ak
	bu = Fn10113(m, N+7739, s)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(bu)
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = am
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cL
	Fn5667(m, a+3504, a+848, a+832)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	an = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(b, uint32(l0))) = an
	m.G0 = a + 3520
	return
E:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cz
	Fn9207(m, a+3504, a+912)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cB
	eL = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	w = d + base.I32_trunc_sat_f64_u(eL)
	bo = *(*int32)(unsafe.Add(b, uint32(w)))
	if uint32(bo) < 3 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if uint32(bp) <= 2 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(b, uint32(w)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bq)+16))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = j
o:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	if 1 < uint64(aj+-1) {
		goto S
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		q = g
		goto f
	}
	goto c
F:
	if i&4398046511104 != 0 {
		Q = a + 3504
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
n:
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ai
	goto o
R:
	if j&4398046511104 != 0 {
		R = a + 1136
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
S:
	if aj == 0 {
		q = g
		goto f
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cD
	br = Fn10003(m, a+896)
	b = m.M
	if br == 0 {
		q = g
		goto f
	}
	goto c
b:
	F = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = F
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c1
	if base.I32_wrap_i64(F) != 0 {
		aD = F
		goto T
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(T)
	aC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aC
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c2
	Fn9424(m, a+1312, a+768, 1)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	aD = c3
T:
	eR = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	y = 0
	G = aD
	I = eR
	H = u
	goto y
p:
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aB
	goto b
x:
	if r&-129 != 67 {
		goto U
	}
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ax
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ay
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ay
	Fn9060(m, a+3504, a+688, a+672)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
V:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	eQ = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	y = 0
	G = c0
	I = eQ
	H = aw
	goto y
g:
	if r != 72 {
		aw = u
		goto x
	}
	T = base.I32_trunc_sat_f64_u(eN)
	x = d + T
	bA = *(*int32)(unsafe.Add(b, uint32(x)))
	if uint32(bA) < 2 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(bB) <= 1 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(b, uint32(x)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bC)+8))
	if k == 0 {
		goto p
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+3504)) = k
		goto b
	}
	if k&4398046511104 != 0 {
		U = a + 3504
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto b
U:
	az = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = az
	aA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aA
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aA
	Fn9878(m, a+3504, a+720, a+704)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto V
j:
	aU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aU
	goto k
i:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if di != 0 {
		goto W
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	if base.I32_trunc_sat_f64_u(eT) == 0 {
		goto X
	}
W:
	Fn10117(m)
	b = m.M
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dk
	Fn9116(m, a+3504, a+560)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
X:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dm
	Fn10157(m, a+3504, a+544, 622176, 4926984)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dn
	eU = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = eU
	bS = Fn10113(m, N+7738, s)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(bS)
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aJ
	do = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dq
	Fn5667(m, a+3504, a+528, a+512)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = float64(0)
Y:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ds
	Fn10157(m, a+3504, a+496, 622176, 4927272)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aK
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dt
	if base.I32_wrap_i64(aK) != 72 {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
	eV = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	bV = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(eV))))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(bV)
aa:
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = f
	aL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aL
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if dy != aL {
		goto ab
	}
	eW = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	if base.F64_lt(f, eW) == 0 {
		g = q
		goto w
	}
ac:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dE
	Fn10157(m, a+1280, a+432, 139696, 4927344)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dG
	Z = Fn10129(m, a+416, 142488, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 2
	if Z != 0 {
		goto ad
	}
	J = float64(1)
ae:
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = J
	if Z != 0 {
		L = J
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = f
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dI
	Fn10157(m, a+3504, a+400, 622176, 4927416)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aM
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dJ
	if base.I32_wrap_i64(aM) != 72 {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 1
	eX = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	b1 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(eX))))
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(b1)
	B = a + 1216
z:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 1
	eZ = *(*float64)(unsafe.Add(b, uint32(B)))
	a7 = base.F64_add(eZ, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = a7
	a8 = a7
ah:
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 2
	if base.F64_eq(f, a8) != 0 {
		goto ai
	}
	K = float64(0)
aj:
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = K
	L = K
af:
	a9 = float64(0)
	if base.F64_gt(L, a9)|base.F64_lt(L, a9) != 0 {
		goto ak
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dT
	Fn10157(m, a+3504, a+320, 622176, 4931664)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aQ
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = f
	aa = base.I32_wrap_i64(aQ)
	if aa != 72 {
		goto al
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto A
	}
	h = base.I32_trunc_sat_f64_u(f)
am:
	if 2147483646 < uint32(h) {
		goto B
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto B
	}
	e0 = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	ac = base.I32_trunc_sat_f64_u(e0)
	C = d + ac
	b6 = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(b6) <= uint32(h) {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(b7) <= uint32(h) {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(C)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+b8+h<<3)))
	if o == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(o) {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = o
r:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aS
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ed
	if base.I32_wrap_i64(aS) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_convert_i32_u(ac)
	aT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aT
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ee
	Fn9424(m, a+3504, a+208, h)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = eg
ao:
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ei
s:
	cd = *(*int32)(unsafe.Add(b, uint32(t)))
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = em
	Fn4758(m, a+3504, cd, a+192, a+176)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
ak:
	f = base.F64_add(f, float64(1))
	goto Y
L:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dd
	Fn9207(m, a+3504, a+592)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = df
	eS = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	A = d + base.I32_trunc_sat_f64_u(eS)
	bM = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(bM) < 3 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(bN) <= 2 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(b, uint32(A)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+bO)+16))
	if n == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(n) {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = n
u:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if 1 < uint64(aI+-1) {
		goto aq
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		p = e
		goto l
	}
	goto i
M:
	if l&4398046511104 != 0 {
		X = a + 3504
		*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
t:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aH
	goto u
ap:
	if n&4398046511104 != 0 {
		Y = a + 1056
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto u
aq:
	if aI == 0 {
		p = e
		goto l
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dh
	bP = Fn10003(m, a+576)
	b = m.M
	if bP == 0 {
		p = e
		goto l
	}
	goto i
Z:
	du = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dv
	Fn9872(m, a+3504, a+480)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dx
	goto aa
ab:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dC
	bX = Fn10149(m, a+464, a+448)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != -1 {
		g = q
		goto w
	}
	goto ac
ad:
	J = float64(0)
	goto ae
ag:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dL
	Fn9872(m, a+1216, a+384)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if base.I32_wrap_i64(aN) != 4 {
		goto ar
	}
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aO
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aP
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aP
	Fn9070(m, a+3504, 1, a+352, a+336)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dP
	eY = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	a8 = eY
	goto ah
ar:
	if aN == 1 {
		B = a + 1216
		goto z
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dR
	Fn9067(m, a+3504, a+368)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	B = a + 3504
	goto z
ai:
	K = float64(1)
	goto aj
q:
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aR
	goto r
al:
	if aa&-129 != 67 {
		goto as
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d4
	Fn9060(m, a+3504, a+272, a+256)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d6
	goto s
A:
	if base.F64_gt(f, float64(0)) != 0 {
		goto at
	}
	ab = 0
au:
	h = ab
	goto am
at:
	ab = -1
	goto au
B:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dY
	Fn9878(m, a+3504, a+240, a+224)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d0
	goto s
an:
	if o&4398046511104 != 0 {
		ad = a + 3504
		*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto r
as:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ea
	Fn9878(m, a+3504, a+304, a+288)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ec
	goto s
O:
	if a1 == 0 {
		goto m
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eC
	ck = Fn10003(m, a+48)
	b = m.M
	if ck != 0 {
		e = p
		goto h
	}
	goto m
	goto m
}
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bt, b, bu, bv, T, c, e, bw, f, A, bx, U, V, W, by, bz int32
	var bA, g, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, X, h, bQ, i, B, bR, Y, Z, aa, bS, bT, bU, bV, bW, ab int32
	var j, bX, k, C, bY, ac, ad, ae, bZ, b0, b1, b2, af, l, b3, n int32
	var D, b4, ag, ah, ai, b5, b6, aj, o, b7, p, E, b8, ak, al, am int32
	var b9, ca, cb, cc, cd, an, q, ce, r, F, cf, ao, ap, aq, cg, ch int32
	var ar, s, ci, t, G, cj, as, at, au, ck, cl, av, u, cm, v, H int32
	var cn, aw, ax, ay, co, cp, az, w, cq, x, I, cr, aA, aB, aC, cs int32
	var ct, cu, aD, y, cv, z, J, cw, aE, aF, aG, cx, cy, cz int32
	var d, cA, cB, cC, cD, cE, cF, aH, aI, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, aJ, cO, cP, cQ, aK, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, aL, dp, aM, dq, dr, ds, aN, dt int64
	var du, dv, dw, aO, aP, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, aQ int64
	var aR, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, aS, aT, d5, d6, aU, aV, d7 int64
	var d8, d9, ea, eb, ec, aW, ed, ee, ef, eg, eh, ei, ej, ek, K, L int64
	var aX, aY, el, em, en, eo, N, ep, eq, er, es, et, eu, ev, ew, ex int64
	var O, P, aZ, a0, ey, ez, eA, eB, eC, eD, eE, eF, a1, a2, eG, eH int64
	var a3, a4, eI, eJ, eK, eL, eM, eN, Q, eO, eP, eQ, eR, eS, eT, eU int64
	var a5, a6, eV, eW, eX, eY, eZ, e0, e1, e2, R, S, a7, a8, e3, e4 int64
	var e5, e6, e7, e8, a9, ba, e9, fa, fb, fc, fd, fe, bb, bc, ff, fg int64
	var bd, be, fh, fi, fj, fk, fl, fm, fn, fo, bf, bg, fp, fq, fr, fs int64
	var bh int64
	var ft, fu, bi, fv, bj, bk, fw, bl, bm, fx, fy, bn, bo, fz, fA, bp float64
	var bq, fB, fC, fD, fE, br, bs, fF, fG, fH, fI, fJ, fK, fL, fM, fN float64
	var fO float64
	bt = m.G0
	b = bt - 3520
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bu-(b+1472)) < 131073 {
		goto e
	}
	Fn8678(m, b+1472)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cB
	T = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	ft = *(*float64)(unsafe.Add(a, uint32(l3)))
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cC == 7 {
		goto w
	}
	e = T
x:
	if e == 0 {
		f = T
		goto y
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bw
y:
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(A)>>16) != f {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	U = c + bx
	V = A & 65535
	W = V << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cD
	fu = *(*float64)(unsafe.Add(a, uint32(U+W+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fu
z:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aH
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cH
	Fn10157(m, b+1408, b+1232, 136208, 3962184)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cK
	Fn9870(m, b+1344, b+1216, b+1200, b+1184)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bi = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	g = c + l1
	fv = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fv
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aJ
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cO
	Fn10157(m, b+1424, b+1168, 445456, 3962256)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if bC != 6 {
		goto A
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cQ
	Fn8778(m, b+1328, b+1072)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(aK+-1) {
		goto B
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto g
	}
h:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dk
	Fn9870(m, b+1344, b+960, b+944, b+928)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dm
C:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = do
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	fw = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fw
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aL
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dp
	Fn10157(m, b+1344, b+912, 448152, 3962400)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aM
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dq
	if base.I32_wrap_i64(aM) != 6 {
		goto E
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ds
	Fn8778(m, b+1312, b+816)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aN+-1) {
		goto F
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto i
	}
j:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dU
	Fn9870(m, b+1344, b+704, b+688, b+672)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dW
G:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dY
H:
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d0
	X = 0
	fx = *(*float64)(unsafe.Add(a, uint32(l3)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d1 == 7 {
		goto I
	}
	h = X
J:
	if h == 0 {
		i = X
		goto K
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bQ
K:
	if i == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[46])))
	if int32(uint32(B)>>16) != i {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	Y = c + bR
	Z = B & 65535
	aa = Z << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d2
	fy = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fy
L:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aS
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d6
	Fn10157(m, b+1344, b+640, 130592, 3962616)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aV
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d9
	Fn9870(m, b+1344, b+624, b+608, b+592)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ec
	Fn10157(m, b+1456, b+576, 128088, 3962688)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(aW+-1) {
		goto M
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto l
	}
b:
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eo
	Fn10157(m, b+1344, b+480, 143928, 3962832)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = N
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ep
	if 1 < uint64(N+-1) {
		goto N
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto m
	}
c:
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eB
	aj = 0
	fD = *(*float64)(unsafe.Add(a, uint32(l3)))
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eC == 7 {
		goto O
	}
	o = aj
P:
	if o == 0 {
		p = aj
		goto Q
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = b7
Q:
	if p == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[47])))
	if int32(uint32(E)>>16) != p {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ak = c + b8
	al = E & 65535
	am = al << 3
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eD
	fE = *(*float64)(unsafe.Add(a, uint32(ak+am+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fE
R:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a1
	eG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eH
	Fn10157(m, b+1344, b+368, 127912, 3963048)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a4
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eK
	Fn9870(m, b+1344, b+352, b+336, b+320)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eN
	Fn10157(m, b+1344, b+304, 3152, 3963120)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Q
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eO
	if 1 < uint64(Q+-1) {
		goto S
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto o
	}
d:
	aD = 0
	fN = *(*float64)(unsafe.Add(a, uint32(l3)))
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fl == 7 {
		goto T
	}
	y = aD
U:
	if y == 0 {
		z = aD
		goto V
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cv
V:
	if z == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[48])))
	if int32(uint32(J)>>16) != z {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aE = c + cw
	aF = J & 65535
	aG = aF << 3
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fm
	fO = *(*float64)(unsafe.Add(a, uint32(aE+aG+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fO
W:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	Fn9881(m, b+1344, b+16, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cz == 0 {
		goto X
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fs
Y:
	m.G0 = b + 3520
	return
a:
	return
w:
	e = base.I32_trunc_sat_f64_u(ft)
	goto x
f:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cF
	Fn9162(m, b+1344, b+1248, 444960, 3962112)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto z
A:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c4
	Fn10157(m, b+1360, b+1152, 96720, 6225288)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dc
	Fn9876(m, b+1344, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = de
	goto D
g:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cU
	Fn10157(m, b+1376, b+1040, 96720, 3962328)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c2
	Fn9876(m, b+1392, b+1024, b+1008, b+992, b+976)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto C
B:
	if aK == 0 {
		goto h
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cS
	bD = Fn10003(m, b+1056)
	a = m.M
	if bD == 0 {
		goto h
	}
	goto g
E:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dG
	Fn10157(m, b+1344, b+896, 96720, 6225360)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aR
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aQ
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dM
	Fn9876(m, b+1344, b+880, b+864, b+848, b+832)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dO
	goto H
i:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dw
	Fn10157(m, b+1344, b+784, 96720, 3962472)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aP
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dC
	Fn9876(m, b+1344, b+768, b+752, b+736, b+720)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dE
	goto G
F:
	if aN == 0 {
		goto j
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = du
	bK = Fn10003(m, b+800)
	a = m.M
	if bK == 0 {
		goto j
	}
	goto i
I:
	h = base.I32_trunc_sat_f64_u(fx)
	goto J
k:
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d4
	Fn9162(m, b+1344, b+656, 443768, 3962544)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto L
l:
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eg
	ab = 0
	fz = *(*float64)(unsafe.Add(a, uint32(l3)))
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eh == 7 {
		goto Z
	}
	j = ab
aa:
	if j == 0 {
		k = ab
		goto ab
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bX
ab:
	if k == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[49])))
	if int32(uint32(C)>>16) != k {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ac = c + bY
	ad = C & 65535
	ae = ad << 3
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ei
	fA = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fA
ac:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = K
	aX = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	Fn9870(m, b+1344, b+528, b+512, b+496)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
M:
	if aW == 0 {
		goto b
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ee
	bW = Fn10003(m, b+560)
	a = m.M
	if bW == 0 {
		goto b
	}
	goto l
Z:
	j = base.I32_trunc_sat_f64_u(fz)
	goto aa
q:
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ek
	Fn9162(m, b+1344, b+544, 444056, 3962760)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ac
m:
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = et
	af = 0
	fB = *(*float64)(unsafe.Add(a, uint32(l3)))
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eu == 7 {
		goto ad
	}
	l = af
ae:
	if l == 0 {
		n = af
		goto af
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = b3
af:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[50])))
	if int32(uint32(D)>>16) != n {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ag = c + b4
	ah = D & 65535
	ai = ah << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ev
	fC = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fC
ag:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = O
	aZ = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	Fn9870(m, b+1344, b+432, b+416, b+400)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
N:
	if N == 0 {
		goto c
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = er
	b2 = Fn10003(m, b+464)
	a = m.M
	if b2 == 0 {
		goto c
	}
	goto m
ad:
	l = base.I32_trunc_sat_f64_u(fB)
	goto ae
r:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ex
	Fn9162(m, b+1344, b+448, 444056, 3962904)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ag
O:
	o = base.I32_trunc_sat_f64_u(fD)
	goto P
n:
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eF
	Fn9162(m, b+1344, b+384, 443768, 3962976)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto R
o:
	an = 0
	fF = *(*float64)(unsafe.Add(a, uint32(l3)))
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eR == 7 {
		goto ah
	}
	q = an
ai:
	if q == 0 {
		r = an
		goto aj
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = ce
aj:
	if r == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[51])))
	if int32(uint32(F)>>16) != r {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ao = c + cf
	ap = F & 65535
	aq = ap << 3
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eS
	fG = *(*float64)(unsafe.Add(a, uint32(ao+aq+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fG
ak:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eW
	Fn9881(m, b+1344, b+256, b+240)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eY
	ar = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eZ == 7 {
		goto al
	}
	s = ar
am:
	if s == 0 {
		t = ar
		goto an
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = ci
an:
	if t == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[52])))
	if int32(uint32(G)>>16) != t {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	as = c + cj
	at = G & 65535
	au = at << 3
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e0
	fI = *(*float64)(unsafe.Add(a, uint32(as+au+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fI
ao:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = R
	a7 = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	Fn9870(m, b+1344, b+208, b+192, b+176)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	av = 0
	fJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e5 == 7 {
		goto ap
	}
	u = av
aq:
	if u == 0 {
		v = av
		goto ar
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cm
ar:
	if v == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[53])))
	if int32(uint32(H)>>16) != v {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aw = c + cn
	ax = H & 65535
	ay = ax << 3
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e6
	fK = *(*float64)(unsafe.Add(a, uint32(aw+ay+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fK
as:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fa
	Fn9881(m, b+1344, b+144, b+128)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	az = 0
	fL = *(*float64)(unsafe.Add(a, uint32(l3)))
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fb == 7 {
		goto at
	}
	w = az
au:
	if w == 0 {
		x = az
		goto av
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cq
av:
	if x == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[54])))
	if int32(uint32(I)>>16) != x {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aA = c + cr
	aB = I & 65535
	aC = aB << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fc
	fM = *(*float64)(unsafe.Add(a, uint32(aA+aC+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = fM
aw:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bb
	ff = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fg
	Fn10157(m, b+1344, b+96, 3152, 3963480)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = be
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fj
	Fn9870(m, b+1344, b+80, b+64, b+48)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto d
S:
	if Q == 0 {
		goto d
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eQ
	cd = Fn10003(m, b+288)
	a = m.M
	if cd == 0 {
		goto d
	}
	goto o
ah:
	q = base.I32_trunc_sat_f64_u(fF)
	goto ai
s:
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eU
	Fn9162(m, b+1344, b+272, 444040, 3963192)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ak
al:
	s = base.I32_trunc_sat_f64_u(fH)
	goto am
t:
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e2
	Fn9162(m, b+1344, b+224, 444056, 3963264)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ao
ap:
	u = base.I32_trunc_sat_f64_u(fJ)
	goto aq
u:
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e8
	Fn9162(m, b+1344, b+160, 444040, 3963336)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto as
at:
	w = base.I32_trunc_sat_f64_u(fL)
	goto au
v:
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	Fn9162(m, b+1344, b+112, 443768, 3963408)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aw
T:
	y = base.I32_trunc_sat_f64_u(fN)
	goto U
p:
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fo
	Fn9162(m, b+1344, b+32, 268064, 3963552)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto W
X:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto Y
}
func Fn9727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a1, a, a2, a3, a4, a5, s, P, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, d, e, bj, bk, bl, bm, bn, Q, bo, bp, R int32
	var g, S, w, bq, br, bs, T, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, U, bD, V, t, bE, W, h, bF, bG, bH, X, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, x, Y, y, bT, bU, Z, bV, bW, bX int32
	var bY, bZ, z, aa, ab, ac, ad, u, ae, i, b0, b1, b2, af, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb int32
	var c, ag, ah, cc, cd, ce, cf, ai, aj, ak, al, am, cg, ch, an, ci int64
	var ao, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ap int64
	var cx, cy, r, aq, cz, cA, A, cB, ar, as, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, at, j, cP, B, au, cQ, cR, C, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, av, aw, da, db, dc, dd, ax, ay, de, df, az, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, aA, k, dp, D, aB, dq, dr, E, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var aC, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, F, dV, aD, aE, dW int64
	var dX, dY, dZ, d0, d1, d2, aF, v, d3, d4, d5, d6, d7, d8, d9, ea int64
	var aG, eb, ec, ed, ee, ef, eg, eh, ei, ej, G, ek, aH, aI, el, em int64
	var en, eo, ep, eq, l, er, H, aJ, es, et, I, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, aK, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var aL, aM, e4, e5, e6, e7 int64
	var aN, e8, e9, fa, fb, fc, fd, aO, aP, o, fe, ff, aQ, fg, J, fh float64
	var fi, K, fj, aR, aS, p, fk, aT, fl, L, fm, fn, fo, fp, fq, fr float64
	var aU, aV, aW, fs, ft, fu, q, aX, N, aY, aZ, n, f, fv, a0, fw float64
	var O, fx, fy float64
	_, _ = bj, bk
	a1 = m.G0
	a = a1 - 3728
	m.G0 = a
	if 33030144 <= uint32(a+1616) {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a2-(a+1616)) < 131073 {
		goto l
	}
	Fn8678(m, a+1616)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ag
	ah = 4698051488558088192
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ah
	cc = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ah
	Fn9677(m, a+1600, a+1248, a+1232)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cf
	Fn9673(m, a+1584, a+1216)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if ai != 1 {
		goto H
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	if base.F64_ne(aN, aN) != 0 {
		goto b
	}
f:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ch
	Fn9081(m, a+1568, a+1136)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
I:
	an = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = an
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = 0
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ao
	if an != ao {
		goto J
	}
	e8 = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.F64_lt(e8, float64(0)) == 0 {
		goto m
	}
g:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(b, uint32(l0))) = ap
K:
	m.G0 = a + 3728
	return
a:
	return
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = 0
	goto I
H:
	s = base.I32_wrap_i64(ai)
	P = s & -129
	if P != 67 {
		goto L
	}
	if P == 67 {
		goto M
	}
L:
	if s != s {
		goto b
	}
	if s != 4 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aj
	a6 = Fn10146(m, a+1200, a+1184)
	b = m.M
	if a6 != 0 {
		goto b
	}
	goto f
M:
	al = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = al
	a7 = Fn10130(m, a+1168, a+1152)
	b = m.M
	if a7 != 0 {
		goto f
	}
	goto b
n:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cy
	Fn10157(m, a+3712, a+1024, 1234184, 6349208)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = r
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aq
	d = *(*int32)(unsafe.Add(b, _consts[3]))
	e = base.I32_wrap_i64(r)
	bj = base.B2i32(e == 72)
	bk = base.B2i32(e&-129 != 67)
N:
	if e == 72 {
		goto O
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cA
	Fn9872(m, a+3712, a+1008)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = A
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cB
	if base.I32_wrap_i64(A) != 4 {
		goto P
	}
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ar
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = as
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = as
	Fn9070(m, a+3712, 1, a+976, a+960)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cF
Q:
	if e&-129 != 67 {
		goto o
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if cI != 1 {
		goto o
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cM
	Fn9060(m, a+3712, a+912, a+896)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cO
h:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if c4 != 1 {
		goto p
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if c5 != 1 {
		goto p
	}
	fh = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	fi = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	if base.F64_le(fh, fi) != 0 {
		goto q
	}
R:
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = 0
	if e != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	fn = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	bP = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(fn))))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(bP)
	x = a + 1568
r:
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	fo = *(*float64)(unsafe.Add(b, uint32(x)))
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_add(fo, float64(-1))
T:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d2
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aF
	fp = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	Y = base.I32_trunc_sat_f64_u(fp)
	y = d + Y
	fq = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	fr = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	v = aF
	aU = fr
	aV = float64(0)
	aW = fq
s:
	if base.I32_wrap_i64(v) != 4 {
		goto U
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d6
	Fn9070(m, a+3712, 1, a+384, a+368)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = d8
V:
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = 4607182418800017408
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aG
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if eb != aG {
		goto W
	}
	ft = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	if base.F64_gt(ft, float64(1)) != 0 {
		goto t
	}
X:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eX
	Fn9878(m, a+3712, a+320, a+304)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e3
	Fn9878(m, a+3712, a+288, a+272)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aM
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e7
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aL
	Fn9793(m, l0, a+256, a+240, a+224)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto K
m:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = co
	Fn10157(m, a+1552, a+1088, 2856, 6349136)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(b, uint32(a)+1560))
	if bc != 72 {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 1
	bd = *(*int32)(unsafe.Add(b, _consts[3]))
	e9 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	be = *(*int32)(unsafe.Add(b, uint32(bd+base.I32_trunc_sat_f64_u(e9))))
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(be)
Z:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if cr != 1 {
		goto u
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if cs != 1 {
		goto u
	}
	fa = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	fb = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	if base.F64_ge(fa, fb) != 0 {
		goto g
	}
	goto n
J:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cm
	a9 = Fn10149(m, a+1120, a+1104)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto g
	}
	goto m
Y:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cq
	Fn9872(m, a+1536, a+1072)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto Z
u:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cw
	bg = Fn10149(m, a+1056, a+1040)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if 1 < uint32(bg) {
		goto n
	}
	goto g
o:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c1
	Fn9878(m, a+3712, a+944, a+928)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c3
	goto h
O:
	at = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = at
	fd = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	bp = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(fd))))
	aO = base.F64_convert_i32_u(bp)
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = aO
	aP = float64(-1)
	o = base.F64_add(aO, aP)
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = o
	if base.F64_gt(o, aP) == 0 {
		goto v
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto v
	}
	g = base.I32_trunc_sat_f64_u(o)
aa:
	if 2147483646 < uint32(g) {
		goto w
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto w
	}
	fe = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	S = base.I32_trunc_sat_f64_u(fe)
	w = d + S
	bq = *(*int32)(unsafe.Add(b, uint32(w)))
	if uint32(bq) <= uint32(g) {
		goto c
	}
	br = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if uint32(br) <= uint32(g) {
		goto c
	}
	bs = *(*int32)(unsafe.Add(b, uint32(w)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bs+g<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto ab
	}
	C = 1
	J = base.F64_reinterpret_i64(j)
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = C
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = J
	goto h
P:
	if A == 1 {
		Q = a + 1568
		goto ac
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cH
	Fn9067(m, a+3712, a+992)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Q = a + 3712
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	fc = *(*float64)(unsafe.Add(b, uint32(Q)))
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_add(fc, float64(-1))
	goto Q
v:
	if base.F64_gt(o, float64(0)) != 0 {
		goto ad
	}
	R = 0
ae:
	g = R
	goto aa
ad:
	R = -1
	goto ae
w:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cV
	Fn9878(m, a+3712, a+880, a+864)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cX
	goto h
c:
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(S)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = au
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cQ
	Fn9424(m, a+3712, a+848, g)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	fg = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	C = cR
	J = fg
	goto x
ab:
	if j&4398046511104 == 0 {
		goto af
	}
	T = a + 3712
	*(*int64)(unsafe.Add(b, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	ff = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	B = cP
	aQ = ff
ag:
	if base.I32_wrap_i64(B) != 0 {
		C = B
		J = aQ
		goto x
	}
	goto c
af:
	B = int64(uint64(j)>>43) & 255
	aQ = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ag
q:
	av = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aw
	K = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	Fn10157(m, a+1488, a+800, 1110544, 6349280)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = db
	Fn10157(m, a+1472, a+784, 2856, 6349352)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if e == 72 {
		goto ah
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dd
	Fn9872(m, a+1456, a+768)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if base.I32_wrap_i64(ax) != 4 {
		goto ai
	}
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ay
	de = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = df
	az = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ay
	Fn9070(m, a+1440, 1, a+736, a+720)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
aj:
	if e&-129 != 67 {
		goto y
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if di != 1 {
		goto y
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dm
	Fn9060(m, a+3712, a+672, a+656)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = do
i:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dJ
	Fn9876(m, a+3712, a+592, a+576, a+560, a+544)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = dK
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = fm
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = aC
	if r&4294967295 != 72 {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = 1
	bM = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(K))))
	*(*float64)(unsafe.Add(b, uint32(a)+3712)) = base.F64_convert_i32_u(bM)
al:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dS
	Fn9873(m, a+3696, a+512, a+496, a+480)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto N
p:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c9
	bw = Fn10149(m, a+832, a+816)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 < bw {
		goto R
	}
	goto q
y:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dz
	Fn9878(m, a+3712, a+704, a+688)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dB
	goto i
ah:
	aA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aA
	V = base.I32_trunc_sat_f64_u(K)
	t = d + V
	bE = *(*int32)(unsafe.Add(b, uint32(t)))
	aR = base.F64_convert_i32_u(bE)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = aR
	aS = float64(-1)
	p = base.F64_add(aR, aS)
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = p
	if base.F64_gt(p, aS) == 0 {
		goto z
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto z
	}
	h = base.I32_trunc_sat_f64_u(p)
am:
	if 2147483646 < uint32(h) {
		goto A
	}
	if base.F64_ne(p, base.F64_convert_i32_u(h)) != 0 {
		goto A
	}
	bF = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(bF) <= uint32(h) {
		goto d
	}
	bG = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if uint32(bG) <= uint32(h) {
		goto d
	}
	bH = *(*int32)(unsafe.Add(b, uint32(t)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bH+h<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto an
	}
	E = 1
	L = base.F64_reinterpret_i64(k)
B:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = L
	goto i
ai:
	if ax == 1 {
		U = a + 1456
		goto ao
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dh
	Fn9067(m, a+3712, a+752)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	U = a + 3712
ao:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	fj = *(*float64)(unsafe.Add(b, uint32(U)))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_add(fj, float64(-1))
	goto aj
z:
	if base.F64_gt(p, float64(0)) != 0 {
		goto ap
	}
	W = 0
aq:
	h = W
	goto am
ap:
	W = -1
	goto aq
A:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dv
	Fn9878(m, a+1424, a+640, a+624)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
d:
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(V)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aB
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dq
	Fn9424(m, a+3712, a+608, h)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	fl = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	E = dr
	L = fl
	goto B
an:
	if k&4398046511104 == 0 {
		goto ar
	}
	X = a + 3712
	*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	fk = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	D = dp
	aT = fk
as:
	if base.I32_wrap_i64(D) != 0 {
		E = D
		L = aT
		goto B
	}
	goto d
ar:
	D = int64(uint64(k)>>43) & 255
	aT = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto as
ak:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dM
	Fn9872(m, a+3712, a+528)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto al
S:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dU
	Fn9872(m, a+3712, a+464)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = F
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dV
	if base.I32_wrap_i64(F) != 4 {
		goto at
	}
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aD
	aE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aE
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aE
	Fn9070(m, a+3712, 1, a+432, a+416)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dZ
	goto T
at:
	if F == 1 {
		x = a + 1568
		goto r
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d1
	Fn9067(m, a+3712, a+448)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	x = a + 3712
	goto r
U:
	if v == 1 {
		Z = a + 1392
		goto au
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ea
	Fn9067(m, a+3712, a+400)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Z = a + 3712
au:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	fs = *(*float64)(unsafe.Add(b, uint32(Z)))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_sub(fs, aW)
	goto V
t:
	if v != 1 {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_add(aV, aU)
	z = a + 1552
C:
	q = *(*float64)(unsafe.Add(b, uint32(z)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
ax:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 1
	aZ = base.F64_convert_i32_s(ab >> 1)
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = aZ
	n = aZ
ay:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto D
	}
	u = base.I32_trunc_sat_f64_s(n)
az:
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	f = base.F64_convert_i32_s(u)
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = f
	if e != 72 {
		goto aA
	}
	if -1 < u {
		i = u
		goto aB
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto aC
	}
	ae = 0
aD:
	i = ae
aB:
	if 2147483646 < uint32(i) {
		goto E
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(b0) <= uint32(i) {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(b1) <= uint32(i) {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(y)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+b2+i<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto aE
	}
	I = 1
	O = base.F64_reinterpret_i64(l)
F:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = O
j:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if eM != 1 {
		goto G
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if eN != 1 {
		goto G
	}
	fx = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	fy = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	if base.F64_le(fx, fy) != 0 {
		goto k
	}
aF:
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aK
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = f
	v = aK
	aU = f
	goto s
W:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ef
	bV = Fn10149(m, a+352, a+336)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 1 {
		goto X
	}
	goto t
av:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ej
	Fn9558(m, a+3712, a+208, a+192)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = G
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ek
	if base.I32_wrap_i64(G) != 4 {
		goto aG
	}
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aI
	el = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aI
	Fn9070(m, a+3712, 10, a+160, a+144)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eo
	fu = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	n = fu
	goto ay
aG:
	if G == 1 {
		z = a + 1552
		goto C
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eq
	Fn9067(m, a+3712, a+176)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	z = a + 3712
	goto C
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aa = 0
		goto aH
	}
	aX = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), aX)), q)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aI
	}
	aY = N
aJ:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
aH:
	ab = aa
	goto ax
aI:
	aY = base.F64_add(N, aX)
	goto aJ
D:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aK
	}
	ac = 2147483647
aL:
	if base.F64_ne(n, n) != 0 {
		goto aM
	}
	ad = ac
aN:
	u = ad
	goto az
aK:
	ac = -2147483648
	goto aL
aM:
	ad = 0
	goto aN
aA:
	if e&-129 != 67 {
		goto aO
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eD
	Fn9060(m, a+3712, a+96, a+80)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eF
	goto j
aC:
	ae = -1
	goto aD
E:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ex
	Fn9878(m, a+3712, a+64, a+48)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ez
	goto j
e:
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(Y)
	aJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aJ
	es = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = es
	Fn9424(m, a+3712, a+32, i)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	fw = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	I = et
	O = fw
	goto F
aE:
	if l&4398046511104 == 0 {
		goto aP
	}
	af = a + 3712
	*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	er = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	fv = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	H = er
	a0 = fv
aQ:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		O = a0
		goto F
	}
	goto e
aP:
	H = int64(uint64(l)>>43) & 255
	a0 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aQ
aO:
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eJ
	Fn9878(m, a+3712, a+128, a+112)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eL
	goto j
k:
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = f
	aV = f
	aW = f
	goto s
G:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a))) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eR
	b7 = Fn10149(m, a+16, a)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if 0 < b7 {
		goto aF
	}
	goto k
	goto k
}
