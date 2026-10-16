# ListFederations

Query federation under the workspace endpoint list. Users can get the federation list matching the filter conditions through this API endpoint list, the API supports pagination and filtering by name. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/ray-federations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100.
    **Default Value**: 10.
  --name
    optional    string    query    **Parameter Description**: Federation endpoint name, fuzzy query.
    **Value Range**: Length is 1-63 characters.
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000.
    **Default Value**: 0.
```

## Examples

1. Run `hcloud AIDataLake ListFederations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListFederations --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud AIDataLake ListFederations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ray_federations
    array    **Parameter Description**: Ray federation endpoint list.
  ray_federations.create_time
    string    -
  ray_federations.creator
    string    **Parameter Description**: Resource owner information.
  ray_federations.creator.domain_id
    string    **Parameter Description**: Account ID.
    **Constraints**: N/A.
    **Value Range**: Length is[1,36]of numbers, English letters and hyphens (-).
    **Default Value**: N/A.
  ray_federations.creator.domain_name
    string    **Parameter Description**: Account name.
    **Constraints**: N/A.
    **Value Range**: Length is[0,64]characters.
    **Default Value**: N/A.
  ray_federations.creator.user_id
    string    **Parameter Description**: User ID.
    **Constraints**: N/A.
    **Value Range**: Length is[1,36]of numbers, English letters and hyphens (-).
    **Default Value**: N/A.
  ray_federations.creator.user_name
    string    **Parameter Description**: User name.
    **Constraints**: N/A.
    **Value Range**: Length is[0,64]characters.
    **Default Value**: N/A.
  ray_federations.description
    string    **Parameter Description**: Ray federation endpoint description.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, single quotes, at signs, hash signs, percent signs, semicolons, left parentheses, right parentheses, vertical bars, asterisks, or backslashes. Length is 0-1024 characters.
  ray_federations.display_name
    string    **Parameter Description**: Ray federation endpoint display name.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
  ray_federations.error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  ray_federations.error.error_code
    string    **Parameter Description**: Error code.
    **Value Range**: Length is 8-36 characters.
  ray_federations.error.error_msg
    string    **Parameter Description**: Error description.
    **Value Range**: Length is 2-4096 characters.
  ray_federations.error.solution_msg
    string    **Parameter Description**: Solution description.
    **Value Range**: Length is 2-4096 characters.
  ray_federations.id
    string    **Parameter Description**: Ray federation endpoint ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  ray_federations.name
    string    **Parameter Description**: Ray federation endpoint name.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
  ray_federations.ray_cluster_list
    array    **Parameter Description**: RayCluster endpoint information list.
  ray_federations.ray_cluster_list.id
    string    **Parameter Description**: RayCluster endpoint ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  ray_federations.ray_cluster_list.name
    string    **Parameter Description**: RayCluster endpoint name.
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
      - FROZEN: Frozen.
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
    integer    **Parameter Description**: Ray federation endpoint total record count.
    **Value Range**: Integer greater than or equal to 0.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ray_federations": [
    {
      "create_time": "2023-05-30T12:24:30.401Z",
      "creator": {
        "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
        "domain_name": "string",
        "user_id": "0b5633ba2b904511ad514346f4d23d4b",
        "user_name": "string"
      },
      "description": "Production federation for high-concurrency workloads",
      "display_name": "Federation endpoint - production 01",
      "error": {
        "error_code": "lakeformation.00010003",
        "error_msg": "failed",
        "solution_msg": "Please use correct instance id."
      },
      "id": "4e3a73ad-30a0-4379-a997-78e9a8112aa7",
      "name": "federation-prod-01",
      "ray_cluster_list": [
        {
          "id": "4e3a73ad-30a0-4379-a997-78e9a8112aa7",
          "name": "ray-cluster-01",
          "status": "RUNNING"
        }
      ],
      "status": "RUNNING",
      "update_time": "2023-05-30T12:24:30.401Z"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
