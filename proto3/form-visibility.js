"use strict";

const precedence = new Map([
    ["||", 1], ["&&", 2], ["===", 3], ["!==", 3],
    ["<", 4], ["<=", 4], [">", 4], [">=", 4],
]);

function invalidVisibility() {
    return new TypeError("visible() requires an arrow expression reading form fields with supported comparisons or logical operators");
}

function compileVisibility(condition) {
    if (typeof condition !== "function") throw invalidVisibility();
    const source = Function.prototype.toString.call(condition);
    if (source.length > 4096) throw invalidVisibility();

    const pattern = /\s+|(?<string>"(?:[^"\\\r\n]|\\(?:['"\\bfnrt]|u[\da-fA-F]{4}))*"|'(?:[^'\\\r\n]|\\(?:['"\\bfnrt]|u[\da-fA-F]{4}))*')|(?<number>-?(?:(?:0|[1-9]\d*)(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)|(?<identifier>[$A-Z_a-z][$\w]*)|=>|===|!==|&&|\|\||[<>]=?|[!.()[\]]/y;
    const tokens = [];
    while (pattern.lastIndex < source.length) {
        const token = pattern.exec(source);
        if (!token) throw invalidVisibility();
        if (/^\s/.test(token[0])) continue;
        tokens.push(token);
        if (tokens.length > 128) throw invalidVisibility();
    }

    let position = 0;
    function consume(symbol) {
        if (tokens[position]?.[0] !== symbol) return false;
        position++;
        return true;
    }
    function expect(symbol) {
        if (!consume(symbol)) throw invalidVisibility();
    }
    const wrapped = consume("(");
    const parameter = tokens[position++]?.groups.identifier;
    if (!parameter) throw invalidVisibility();
    if (wrapped) expect(")");
    expect("=>");

    function readString(token) {
        return token.slice(1, -1).replace(/\\(?:['"\\bfnrt]|u[\da-fA-F]{4})/g,
            escape => escape === "\\'" ? "'" : JSON.parse('"' + escape + '"'));
    }
    function parseOperand() {
        if (consume("!")) return ["!", parseOperand()];
        if (consume("(")) {
            const inner = parseExpression(1);
            expect(")");
            return inner;
        }
        const token = tokens[position++];
        if (!token) throw invalidVisibility();
        if (token[0] === parameter) {
            let name;
            if (consume(".")) {
                name = tokens[position++]?.groups.identifier;
            } else if (consume("[")) {
                const quoted = tokens[position++]?.groups.string;
                if (quoted) name = readString(quoted);
                expect("]");
            }
            if (name === undefined || ["__proto__", "prototype", "constructor"].includes(name)) {
                throw invalidVisibility();
            }
            return ["field", name];
        }
        if (token.groups.string) return ["literal", readString(token[0])];
        if (token.groups.number && Number.isFinite(Number(token[0]))) return ["literal", Number(token[0])];
        if (token[0] === "true" || token[0] === "false") return ["literal", token[0] === "true"];
        if (token[0] === "null") return ["literal", null];
        throw invalidVisibility();
    }
    function parseExpression(minimum) {
        let left = parseOperand();
        for (;;) {
            const operator = tokens[position]?.[0];
            const priority = precedence.get(operator);
            if (priority === undefined || priority < minimum) return left;
            position++;
            left = [operator, left, parseExpression(priority + 1)];
        }
    }
    const expression = parseExpression(1);
    if (position !== tokens.length) throw invalidVisibility();
    return expression;
}

module.exports = { compileVisibility };
