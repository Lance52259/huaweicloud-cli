# ListV2RayFederations

Query Ray federation under the workspace endpoint list. Users can get the federation list matching the filter conditions through this API endpoint list, the API supports pagination and filtering by name. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/ray-federations`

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
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --name
    optional    string    query    **Parameter Description**: federation endpoint name, fuzzy query.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters.
    **Default Value**: N/A.
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2RayFederations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2RayFederations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2RayFederations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ray_federations
    array    **Parameter Description**: Rayfederation endpoint list。
  ray_federations.create_time
    string    -
  ray_federations.creator
    string    **Parameter Description**: Resource owner information.
  ray_federations.creator.domain_id
    string    **Parameter Description**: Tenant ID.
    **Value Range**: Length is 1-64 characters.
  ray_federations.creator.domain_name
    string    **Parameter Description**: Tenant name.
    **Value Range**: Length is 1-64 characters.
  ray_federations.creator.user_id
    string    **Parameter Description**: User ID.
    **Value Range**: Length is 1-64 characters.
  ray_federations.creator.user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters.
  ray_federations.description
    string    **Parameter Description**: RayFederation endpoint description.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, or single quotes. Character length is 0-1024 characters.
  ray_federations.display_name
    string    **Parameter Description**: Rayfederation endpoint display name.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
  ray_federations.error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  ray_federations.error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  ray_federations.error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
  ray_federations.id
    string    **Parameter Description**: Rayfederation endpoint ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  ray_federations.name
    string    **Parameter Description**: Rayfederation endpoint name.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
  ray_federations.ray_cluster_list
    array    **Parameter Description**: RayCluster Endpoint information list.
  ray_federations.ray_cluster_list.id
    string    **Parameter Description**: RayClusterEndpoint ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  ray_federations.ray_cluster_list.name
    string    **Parameter Description**: RayClusterEndpoint name.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
  ray_federations.ray_cluster_list.status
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
  ray_federations.status
    string    **Parameter Description**: Ray federation endpoint status.
    **Value Range**: 
      - RUNNING: Running.
      - LIMITED_AVAILABLE: Some endpoints available.
      - FAULT: Fault.
      - WAITING: Waiting.
  ray_federations.update_time
    string    -
  total
    integer    **Parameter Description**: RayFederation endpoint total record count.
    **Value Range**: Integer greater than or equal to 0.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ray_federations": [
    {
      "create_time": "2025-01-10T03:37:12.000+00:00",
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
      "update_time": "2025-01-10T03:37:12.000+00:00"
    }
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
