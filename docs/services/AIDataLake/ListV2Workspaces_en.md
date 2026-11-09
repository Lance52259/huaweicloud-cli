# ListV2Workspaces

List Workspaces. Users can get the workspace list matching the filter conditions through this API. The API supports pagination and filtering by name, ID, etc. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    optional    string    query    **Parameter Description**: Enterprise project ID.
    **Constraints**: Length is 1-36 characters, combination of English letters, numbers, hyphens and underscores.
    **Value Range**: N/A.
    **Default Value**: all_granted_eps。
  --id
    optional    string    query    **Parameter Description**: Workspace ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --name
    optional    string    query    **Parameter Description**: Workspace name.
    **Value Range**: Length is 4-32 characters, combination of English letters, numbers, underscores and hyphens.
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

Run `hcloud AIDataLake ListV2Workspaces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2Workspaces --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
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
hcloud AIDataLake ListV2Workspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Parameter Description**: Total record count.
    **Value Range**: 0~100。
  workspaces.[N].id
    string    **Parameter Description**: Workspace ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  workspaces.[N].name
    string    **Parameter Description**: Workspace name.
    **Value Range**: Length is 4-32 characters, combination of English letters, numbers, underscores and hyphens.
  workspaces.[N].description
    string    **Parameter Description**: User-entered description.
    **Value Range**: Length is 0-255 characters, combination of Chinese characters, English letters, numbers and special characters.
  workspaces.[N].create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  workspaces.[N].create_domain_name
    string    **Parameter Description**: Create account name.
    **Value Range**: Length is 0-64 characters, combination of English letters, numbers, underscores and hyphens.
  workspaces.[N].create_user_name
    string    **Parameter Description**: Create user name.
    **Value Range**: Length is 0-64 characters, combination of English letters, numbers, underscores and hyphens.
  workspaces.[N].metastore_id
    string    **Parameter Description**: LakeFormation service instance ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  workspaces.[N].enterprise_project_id
    string    **Parameter Description**: Enterprise project ID.
    **Value Range**: Length is 0-128 characters, combination of English letters, numbers, hyphens and underscores.
  workspaces.[N].enterprise_project_id
    string    **Parameter Description**: Enterprise project ID.
    **Value Range**: Length is 0-128 characters, combination of English letters, numbers, underscores and hyphens.
  workspaces.[N].tags.[N].key
    string    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  workspaces.[N].tags.[N].value
    string    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  workspaces.[N].cross_tenant_access
    boolean    **Parameter Description**: Whether cross-tenant access is allowed.
    **Value Range**: 
      - true: Cross-tenant access allowed.
      - false: Cross-tenant access not allowed.
  workspaces.[N].target_domain_id
    string    **Parameter Description**: Target tenant domain ID。
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
  workspaces.[N].target_project_id
    string    **Parameter Description**: Target tenant project ID。
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 0,
  "workspaces": [
    {
      "create_domain_name": "admin",
      "create_time": "2025-01-10T03:37:12.000+00:00",
      "create_user_name": "user",
      "cross_tenant_access": true,
      "description": "aidatalake",
      "enterprise_project_id": {},
      "id": "e935d0ef-f4eb-4b95-aff1-9d33ae9f57a6",
      "metastore_id": "2180518f-42b8-4947-b20b-adfc53981a25",
      "name": "aidatalake",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "target_domain_id": "string",
      "target_project_id": "string"
    }
  ]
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
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support"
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
