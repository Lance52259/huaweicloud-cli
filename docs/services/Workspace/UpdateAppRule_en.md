# UpdateAppRule

Modifies an application rule.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PATCH /v1/{{project_id}}/app-center/app-rules/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_id
    required    string    path    Rule ID.
  --description
    optional    string    body    Rule description:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
  --name
    optional    string    body    Rule name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 1 to 64 characters.
  --rule.path_rule.path
    optional    string    body    Complete path:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 512 characters.
  --rule.product_rule.identify_condition
    optional    string    body    Identification condition.
  --rule.product_rule.process_name
    optional    string    body    Process name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  --rule.product_rule.product_name
    optional    string    body    Product name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  --rule.product_rule.product_version
    optional    string    body    Product version:
    1. Contains visible characters.
    2. Contains 0 to 128 characters.
  --rule.product_rule.publisher
    optional    string    body    Publisher name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 1,024 characters.
    3. If the value is empty or *, any match is supported.
  --rule.product_rule.support_os
    optional    string    body    OS type. This field exists only for built-in rules.
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
  --rule.product_rule.version
    optional    string    body    Version:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  --rule.scope
    optional    string    body    Application scope of a rule:
    **PRODUCT**: product
    **PATH**: path
```

## Examples

1. Run `hcloud Workspace UpdateAppRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAppRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "rule": {
      "path_rule": {
        "path": "value"
      },
      "product_rule": {
        "identify_condition": "value",
        "process_name": "value",
        "product_name": "value",
        "product_version": "value",
        "publisher": "value",
        "support_os": "value",
        "version": "value"
      },
      "scope": "value"
    }
  },
  "path": {
    "project_id": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateAppRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID.
  name
    string    Rule name.
  description
    string    Rule description.
  rule.scope
    string    Application scope of a rule:
    **PRODUCT**: product
    **PATH**: path
  rule.product_rule.identify_condition
    string    Identification condition.
  rule.product_rule.publisher
    string    Publisher name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 1,024 characters.
    3. If the value is empty or *, any match is supported.
  rule.product_rule.product_name
    string    Product name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  rule.product_rule.process_name
    string    Process name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  rule.product_rule.support_os
    string    OS type. This field exists only for built-in rules.
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
  rule.product_rule.version
    string    Version:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  rule.product_rule.product_version
    string    Product version:
    1. Contains visible characters.
    2. Contains 0 to 128 characters.
  rule.path_rule.path
    string    Complete path:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 512 characters.
  rule_source
    string    Rule source.
  create_time
    string    Creation time.
  update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2025-05-24T10:42:12.338Z",
  "description": "string",
  "id": "string",
  "name": "string",
  "rule": {},
  "rule_source": "string",
  "update_time": "2025-05-24T10:42:12.338Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
