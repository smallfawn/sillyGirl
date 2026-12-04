"use strict";

const { compileVisibility } = require("./form-visibility");

function isSchemaNode(value) {
    return !!(value && value.__schemaNode && value.schema);
}

function normalizeFormField(value, path = "field") {
    if (isSchemaNode(value))
        return value.schema;
    throw new Error(`Form schema ${path} must use plugin.Form/user.Form field helpers`);
}

function normalizeConfigSchema(fields) {
    if (!fields || typeof fields !== "object" || Array.isArray(fields) || isSchemaNode(fields)) {
        throw new Error("Form(...) only accepts an object like { token: plugin.Form.string().title(\"Token\") }");
    }
    const properties = {};
    for (const key of Object.keys(fields)) {
        if (key.startsWith("_"))
            continue;
        properties[key] = normalizeFormField(fields[key], key);
    }
    return { type: "object", properties, propertyOrder: Object.keys(properties) };
}

function schemaDefaults(schema) {
    schema = isSchemaNode(schema) ? schema.schema : schema;
    if (!schema || typeof schema !== "object")
        return undefined;
    if (Object.prototype.hasOwnProperty.call(schema, "default"))
        return schema.default;
    if (schema.type === "object" || schema.properties) {
        const values = {};
        for (const key of Object.keys(schema.properties || {})) {
            const value = schemaDefaults(schema.properties[key]);
            if (value !== undefined)
                values[key] = value;
        }
        return values;
    }
    if (schema.type === "array")
        return [];
    return undefined;
}

function formDefaults(fields) {
    return schemaDefaults(normalizeConfigSchema(fields));
}

class SchemaNode {
    __schemaNode = true;
    schema;
    lastRule = "";
    validators = [];
    constructor(type, extra = {}) {
        this.schema = Object.assign({ type }, extra);
    }
    title(value) { this.schema.title = value; return this; }
    description(value) { this.schema.description = value; return this; }
    default(value) { this.schema.default = value; return this; }
    options(value) { return applySchemaOptions(this, value); }
    required(value = true) { this.schema.required = value; this.lastRule = "required"; return this; }
    match(value) { this.schema.pattern = value instanceof RegExp ? value.source : String(value || ""); this.lastRule = "match"; return this; }
    test(callback) {
        if (typeof callback !== "function")
            throw new Error("test() requires a function");
        this.validators.push({ runtime: "node", source: callback.toString(), message: "" });
        this.lastRule = "test";
        return this;
    }
    err(value) {
        if (!this.lastRule)
            throw new Error("err() must follow required(), match() or test()");
        if (this.lastRule === "test")
            this.validators[this.validators.length - 1].message = String(value || "");
        else
            (this.schema.errorMessages ||= {})[this.lastRule] = String(value || "");
        return this;
    }
    format(value) { this.schema.format = value; return this; }
    min(value) { this.schema.minimum = value; return this; }
    max(value) { this.schema.maximum = value; return this; }
    widget(value) { this.schema["ui:widget"] = value; return this; }
    visible(condition) {
        this.schema["ui:visible"] = compileVisibility(condition);
        return this;
    }
    toJSON() { return this.schema; }
}

function applySchemaOptions(node, options) {
    if (Array.isArray(options)) {
        const values = [];
        const names = [];
        for (const item of options) {
            if (item && typeof item === "object" && !Array.isArray(item)) {
                const value = Object.prototype.hasOwnProperty.call(item, "value") ? item.value : (item.id ?? item.key ?? item.name ?? item.label);
                values.push(value);
                names.push(String(item.label ?? item.name ?? value));
            } else {
                values.push(item);
                names.push(String(item));
            }
        }
        node.schema.enum = values;
        if (names.some((name, index) => name !== String(values[index])))
            node.schema.enumNames = names;
        return node;
    }
    if (options && typeof options === "object") {
        const values = Object.keys(options);
        node.schema.enum = values;
        node.schema.enumNames = values.map((key) => String(options[key]));
    }
    return node;
}

const formHelpers = {
    string: () => new SchemaNode("string"),
    number: () => new SchemaNode("number"),
    integer: () => new SchemaNode("integer"),
    boolean: () => new SchemaNode("boolean"),
    array: (item) => new SchemaNode("array", item === undefined ? {} : { items: normalizeFormField(item, "array item") }),
    object: (props) => {
        const properties = {};
        for (const key of Object.keys(props || {})) {
            properties[key] = normalizeFormField(props?.[key], key);
        }
        return new SchemaNode("object", { properties });
    },
    select: (options) => applySchemaOptions(new SchemaNode("string"), options),
};

function buildUserFormDefinition(fields) {
    const schema = normalizeConfigSchema(fields);
    const validators = {};
    for (const key of schema.propertyOrder) {
        if (fields[key].validators?.length)
            validators[key] = fields[key].validators;
    }
    return { schema, multiple: 1, key_by: [], validators };
}

module.exports = { normalizeConfigSchema, formDefaults, formHelpers, buildUserFormDefinition };
