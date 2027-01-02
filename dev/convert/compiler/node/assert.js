const check = (ok, message) => { if (!ok) throw new Error(message || "Assertion failed"); };
module.exports = check;
