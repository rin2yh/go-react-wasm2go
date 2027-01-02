const refuse = () => { throw new Error("browserslist is not included"); };
refuse.findConfigFile = () => undefined;
refuse.loadConfig = () => undefined;
module.exports = refuse;
