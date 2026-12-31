export const createHandlers = (names, f) => Object.fromEntries(names.map((n) => ["on" + n, (e) => f(e, n)]));
