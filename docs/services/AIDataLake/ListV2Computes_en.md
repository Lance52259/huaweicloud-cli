# ListV2Computes

Query the compute resource list under the workspace. Users can get the compute resource list matching the filter conditions through this API. The API supports pagination and filtering by name, ID, etc. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/computes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --compute_id
    optional    string    query    **Parameter Description**: Compute resource ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Page size.
    **Constraints**: N/A.
    **Value Range**: 1~200。
    **Default Value**: 100。
  --name
    optional    string    query    **Parameter Description**: Compute resource name, fuzzy query.
    **Constraints**: N/A
    **Value Range**: Following RFC 1035 specification. Lowercase letters, numbers, hyphens; starts with a letter; ends with a letter or number; length is 1-63 characters.
    **Default Value**: N/A.
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --tags
    optional    array    query    **Parameter Description**: Tag filter conditions, supports multiple tags.
    **Constraints**: Maximum 10 tags.
    **Value Range**: Format is key#value1,value2, multiple values separated by commas.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2Computes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2Computes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "compute_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "tags": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2Computes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Parameter Description**: Total record count.
    **Value Range**: 0~10000。
  computes.[N]
    array<string>    **Parameter Description**: Compute resource detailed information (returned by Create/Show).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "computes": [
    {
      "capacity": [
        {
          "capacity": 0,
          "resource_id": "string",
          "spec_code": "string",
          "type": "string"
        }
      ],
      "charge_mode": {},
      "create_time": {},
      "creator": {
        "domain_id": "string",
        "domain_name": "string",
        "user_id": "string",
        "user_name": "string"
      },
      "description": {},
      "error": {
        "error_code": "string",
        "error_msg": "string"
      },
      "id": {},
      "name": {},
      "prometheus_config": {
        "aom_prometheus_id": "prometheus-001",
        "enable": false
      },
      "properties": {
        "{*}": "string"
      },
      "status": {},
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "update_time": {}
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Enter correct resource and project IDs."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
