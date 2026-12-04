export type PluginConfigFieldVisibleField = { key: string; prop: Record<string, unknown> };

export type PluginConfigFieldVisibleCtx = {
  form: Record<string, any> | undefined;
};

function isVisibilityScalar(value: unknown): value is string | number | boolean | null | undefined {
  return value == null || ["string", "number", "boolean"].includes(typeof value);
}

function readVisibilityRule(rule: unknown, form: PluginConfigFieldVisibleCtx["form"], depth = 0): unknown {
  if (depth > 128 || !Array.isArray(rule)) throw new Error("Invalid visibility rule");
  const [operator, first, second] = rule;
  if (rule.length === 2) {
    if (operator === "literal" && isVisibilityScalar(first) && first !== undefined) return first;
    if (operator === "field" && typeof first === "string" && !["__proto__", "prototype", "constructor"].includes(first)) {
      return form && first in form && Object.prototype.hasOwnProperty.call(form, first) ? form[first] : undefined;
    }
    if (operator === "!") return !readVisibilityRule(first, form, depth + 1);
  }
  if (rule.length === 3) {
    const left = readVisibilityRule(first, form, depth + 1);
    if (operator === "&&") return left && readVisibilityRule(second, form, depth + 1);
    if (operator === "||") return left || readVisibilityRule(second, form, depth + 1);
    const right = readVisibilityRule(second, form, depth + 1);
    if (operator === "===") return left === right;
    if (operator === "!==") return left !== right;
    if (isVisibilityScalar(left) && isVisibilityScalar(right)) {
      const leftValue = typeof left === "string" && typeof right === "string" ? left : Number(left);
      const rightValue = typeof left === "string" && typeof right === "string" ? right : Number(right);
      if (operator === "<") return leftValue < rightValue;
      if (operator === "<=") return leftValue <= rightValue;
      if (operator === ">") return leftValue > rightValue;
      if (operator === ">=") return leftValue >= rightValue;
    }
  }
  throw new Error("Invalid visibility rule");
}

export function pluginConfigFieldVisible(
  field: PluginConfigFieldVisibleField,
  ctx: PluginConfigFieldVisibleCtx,
): boolean {
  const prop = (field && field.prop) || {};
  if (prop["ui:visible"] !== undefined) {
    try {
      return Boolean(readVisibilityRule(prop["ui:visible"], ctx.form));
    } catch {
      return true;
    }
  }
  return true;
}
