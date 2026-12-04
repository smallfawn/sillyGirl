import ast
import inspect
import textwrap


def _normalize_form_field(value, path="field"):
    if isinstance(value, SchemaNode):
        return value.toJSON()
    raise RuntimeError(f"Form schema {path} must use plugin.Form/user.Form field helpers")


def normalize_config_schema(fields):
    if not isinstance(fields, dict):
        raise RuntimeError('Form(...) only accepts an object like {"token": plugin.Form.string().title("Token")}')
    properties = {
        key: _normalize_form_field(value, key)
        for key, value in fields.items()
        if not str(key).startswith("_")
    }
    return {"type": "object", "properties": properties, "propertyOrder": list(properties)}


def _schema_defaults(schema):
    schema = schema.toJSON() if isinstance(schema, SchemaNode) else (schema or {})
    if not isinstance(schema, dict):
        return None
    if "default" in schema:
        return schema["default"]
    if schema.get("type") == "object" or schema.get("properties"):
        result = {}
        for key, value in (schema.get("properties") or {}).items():
            default_value = _schema_defaults(value)
            if default_value is not None:
                result[key] = default_value
        return result
    if schema.get("type") == "array":
        return []
    return None


def _validator_source(callback):
    source = textwrap.dedent(inspect.getsource(callback)).strip()
    tree = ast.parse(source)
    first = tree.body[0] if tree.body else None
    if isinstance(first, (ast.FunctionDef, ast.AsyncFunctionDef)):
        return source
    for node in ast.walk(tree):
        if isinstance(node, ast.Lambda):
            return ast.get_source_segment(source, node)
    raise RuntimeError("test() callback source cannot be extracted")


class SchemaNode:
    def __init__(self, schema_type, extra=None):
        self.schema = {"type": schema_type}
        if extra:
            self.schema.update(extra)
        self.validators = []
        self._last_rule = ""

    def title(self, value):
        self.schema["title"] = value
        return self

    def description(self, value):
        self.schema["description"] = value
        return self

    def default(self, value):
        self.schema["default"] = value
        return self

    def options(self, value):
        return _apply_schema_options(self, value)

    def required(self, value=True):
        self.schema["required"] = bool(value)
        self._last_rule = "required"
        return self

    def match(self, value):
        self.schema["pattern"] = getattr(value, "pattern", str(value or ""))
        self._last_rule = "match"
        return self

    def test(self, callback):
        if not callable(callback):
            raise RuntimeError("test() requires a function")
        self.validators.append({"runtime": "python", "source": _validator_source(callback), "message": ""})
        self._last_rule = "test"
        return self

    def err(self, value):
        if not self._last_rule:
            raise RuntimeError("err() must follow required(), match() or test()")
        if self._last_rule == "test":
            self.validators[-1]["message"] = str(value or "")
        else:
            self.schema.setdefault("errorMessages", {})[self._last_rule] = str(value or "")
        return self

    def format(self, value):
        self.schema["format"] = value
        return self

    def min(self, value):
        self.schema["minimum"] = value
        return self

    def max(self, value):
        self.schema["maximum"] = value
        return self

    def widget(self, value):
        self.schema["ui:widget"] = value
        return self

    def visible(self, rule):
        if not isinstance(rule, (list, tuple)) or len(rule) not in (2, 3):
            raise TypeError("visible() requires a structured visibility rule")
        self.schema["ui:visible"] = rule
        return self

    def toJSON(self):
        return self.schema


def _apply_schema_options(node, options):
    if isinstance(options, list):
        values = []
        names = []
        for item in options:
            if isinstance(item, dict):
                value = item["value"] if "value" in item else (item.get("id") or item.get("key") or item.get("name") or item.get("label"))
                values.append(value)
                names.append(str(item.get("label") or item.get("name") or value))
            else:
                values.append(item)
                names.append(str(item))
        node.schema["enum"] = values
        if any(name != str(values[index]) for index, name in enumerate(names)):
            node.schema["enumNames"] = names
    elif isinstance(options, dict):
        values = list(options.keys())
        node.schema["enum"] = values
        node.schema["enumNames"] = [str(options[key]) for key in values]
    return node


class FormFields:
    def string(self):
        return SchemaNode("string")

    def number(self):
        return SchemaNode("number")

    def integer(self):
        return SchemaNode("integer")

    def boolean(self):
        return SchemaNode("boolean")

    def array(self, item=None):
        return SchemaNode("array", {} if item is None else {"items": _normalize_form_field(item, "array item")})

    def object(self, props=None):
        return SchemaNode(
            "object",
            {"properties": {key: _normalize_form_field(value, key) for key, value in (props or {}).items()}},
        )

    def select(self, options):
        return _apply_schema_options(SchemaNode("string"), options)

    def defaults(self, fields):
        return _schema_defaults(normalize_config_schema(fields))


def build_user_form_definition(fields):
    schema = normalize_config_schema(fields)
    validators = {str(key): fields[key].validators for key in schema["propertyOrder"] if fields[key].validators}
    return {"schema": schema, "multiple": 1, "key_by": [], "validators": validators}
