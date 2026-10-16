# ListRestrictedRule

Queries management rules.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v1/{{project_id}}/app-center/app-restricted-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --name
    optional    string    query    Application rule name.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
```

## Examples

```bash
hcloud Workspace ListRestrictedRule --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  items.[N].id
    string    Rule ID.
  items.[N].name
    string    Rule name.
  items.[N].description
    string    Rule description.
  items.[N].rule.scope
    string    Application scope of a rule:
    **PRODUCT**: product
    **PATH**: path
  items.[N].rule.product_rule.identify_condition
    string    Identification condition.
  items.[N].rule.product_rule.publisher
    string    Publisher name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 1,024 characters.
    3. If the value is empty or *, any match is supported.
  items.[N].rule.product_rule.product_name
    string    Product name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  items.[N].rule.product_rule.process_name
    string    Process name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  items.[N].rule.product_rule.support_os
    string    OS type. This field exists only for built-in rules.
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
  items.[N].rule.product_rule.version
    string    Version:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
    3. If the value is empty or *, any match is supported.
  items.[N].rule.product_rule.product_version
    string    Product version:
    1. Contains visible characters.
    2. Contains 0 to 128 characters.
  items.[N].rule.path_rule.path
    string    Complete path:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 512 characters.
  items.[N].rule_source
    string    Rule source.
  items.[N].create_time
    string    Creation time.
  items.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "create_time": "2024-12-25T07:04:55.891Z",
      "description": "string",
      "id": "string",
      "name": "string",
      "rule": {
        "path_rule": {
          "path": "D:\\\\tmp"
        },
        "product_rule": {
          "identify_condition": "productName",
          "process_name": "Huawei.exe",
          "product_name": "HUAWEI",
          "product_version": "1.0.0.1",
          "support_os": "Windows",
          "version": "1.0.0.1"
        },
        "scope": "PRODUCT"
      },
      "rule_source": "string",
      "update_time": "2024-12-25T07:04:55.891Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
