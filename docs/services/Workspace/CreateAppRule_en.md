# CreateAppRule

Creates an application rule.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v1/{{project_id}}/app-center/app-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Rule name:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 1 to 64 characters.
  --rule.scope
    required    string    body    Application scope of a rule:
    **PRODUCT**: product
    **PATH**: path
  --description
    optional    string    body    Rule description:
    1. Contains visible characters or spaces but cannot contain only spaces.
    2. Contains 0 to 128 characters.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateAppRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateAppRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "test",
    "name": "Huawei",
    "rule": {
      "path_rule": {
        "path": "D:\\\\tmp"
      },
      "product_rule": {
        "identify_condition": "productName",
        "process_name": "Huawei.exe",
        "product_name": "HUAWEI",
        "product_version": "1.0.0.1",
        "publisher": "string",
        "support_os": "Windows",
        "version": "1.0.0.1"
      },
      "scope": "PRODUCT"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateAppRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "create_time": "2024-12-25T07:03:30.065Z",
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
  "update_time": "2024-12-25T07:03:30.065Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
