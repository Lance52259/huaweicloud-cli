# UpdateV2RayFederation

Update Federation. Users can update through this API Federation's name, description, add or remove RayCluster endpoints. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `PUT /v2/workspaces/{{workspace_id}}/ray-federations/{{ray_federation_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ray_federation_id
    required    string    path    **Parameter Description**: Can be obtained through[Query Ray federation endpoint list](ListV2RayFederations.xml) API.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: RayFederation endpoint description.
    **Constraints**: N/A.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, single quotes, at signs, hash signs, percent signs, semicolons, left parentheses, right parentheses, vertical bars, asterisks, backslashes. Length is 0-1024 characters.
    **Default Value**: N/A.
  --display_name
    optional    string    body    **Parameter Description**: Rayfederation endpoint display name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
    **Default Value**: N/A.
  --name
    optional    string    body    **Parameter Description**: Rayfederation endpoint name.
    **Constraints**: Cannot be modified.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
    **Default Value**: N/A.
  --ray_cluster_list.[N].id
    optional    string    body    **Parameter Description**: RayClusterEndpoint ID, can be obtained through[Query Ray federation endpoint list](ListV2RayFederations.xml) API.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake UpdateV2RayFederation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake UpdateV2RayFederation --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "display_name": "string",
    "name": "string",
    "ray_cluster_list": [
      {
        "id": "string"
      }
    ]
  },
  "path": {
    "ray_federation_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake UpdateV2RayFederation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Parameter Description**: Rayfederation endpoint ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  name
    string    **Parameter Description**: Rayfederation endpoint name.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
  display_name
    string    **Parameter Description**: Rayfederation endpoint display name.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
  description
    string    **Parameter Description**: RayFederation endpoint description.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, or single quotes. Character length is 0-1024 characters.
  status
    string    **Parameter Description**: Ray federation endpoint status.
    **Value Range**: 
      - RUNNING: Running.
      - LIMITED_AVAILABLE: Some endpoints available.
      - FAULT: Fault.
      - WAITING: Waiting.
  error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
  ray_cluster_list.[N].id
    string    **Parameter Description**: RayClusterEndpoint ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  ray_cluster_list.[N].name
    string    **Parameter Description**: RayClusterEndpoint name.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
  ray_cluster_list.[N].status
    string    **Parameter Description**: RayCluster endpoint status.
    **Value Range**: 
      - CREATING: Creating.
      - RUNNING: Running.
      - CREATE_FAILED: Creation failed.
      - DELETING: Deleting.
      - DELETED: Deleted.
      - UPDATING: Updating.
      - UPDATE_FAILED: Update failed.
      - DELETE_FAILED: Deletion failed.
      - FROZEN：Frozen.
      - INACTIVE: Inactive.
      - ON_DEMAND_FROZEN: On-demand frozen.
      - ABNORMAL: Abnormal.
  create_time
    string    -
  create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  update_time
    string    -
  update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  creator
    string    **Parameter Description**: Resource owner information.
  creator.domain_name
    string    **Parameter Description**: Tenant name.
    **Value Range**: Length is 1-64 characters.
  creator.domain_id
    string    **Parameter Description**: Tenant ID.
    **Value Range**: Length is 1-64 characters.
  creator.user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters.
  creator.user_id
    string    **Parameter Description**: User ID.
    **Value Range**: Length is 1-64 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": {},
  "creator": {
    "domain_id": "string",
    "domain_name": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "description": "string",
  "display_name": "string",
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "id": "string",
  "name": "string",
  "ray_cluster_list": [
    {
      "id": "string",
      "name": "string",
      "status": "CREATING"
    }
  ],
  "status": "RUNNING",
  "update_time": {}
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
