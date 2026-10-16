# UpdateFederation

Update Federation. Users can update through this API Federation's name, description, add or remove RayCluster endpoints. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `PUT /v2/workspaces/{{workspace_id}}/ray-federations/{{ray_federation_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ray_federation_id
    required    string    path    **Parameter Description**: Ray federation endpoint ID, which can be obtained through the query Ray federation endpoint list API.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Ray federation endpoint description.
    **Constraints**: N/A.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, single quotes, at signs, hash signs, percent signs, semicolons, left parentheses, right parentheses, vertical bars, asterisks, or backslashes. Length is 0-1024 characters.
    **Default Value**: N/A.
  --display_name
    optional    string    body    **Parameter Description**: Ray federation endpoint display name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
    **Default Value**: N/A.
  --name
    optional    string    body    **Parameter Description**: Ray federation endpoint name.
    **Constraints**: Cannot be modified. This field is ignored and is only used for response consistency display; the update target is identified by the ray_federation_id path parameter.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
    **Default Value**: N/A.
  --ray_cluster_list.[N].id
    optional    string    body    **Parameter Description**: RayCluster endpoint ID, which can be obtained through the query Ray federation endpoint list API.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

1. Run `hcloud AIDataLake UpdateFederation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake UpdateFederation --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "display_name": "value",
    "name": "value",
    "ray_cluster_list": [
      {
        "id": "value"
      }
    ]
  },
  "path": {
    "ray_federation_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud AIDataLake UpdateFederation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    string    -
  creator
    string    **Parameter Description**: Resource owner information.
  creator.domain_id
    string    **Parameter Description**: Account ID.
    **Constraints**: N/A.
    **Value Range**: Length is[1,36]of numbers, English letters and hyphens (-).
    **Default Value**: N/A.
  creator.domain_name
    string    **Parameter Description**: Account name.
    **Constraints**: N/A.
    **Value Range**: Length is[0,64]characters.
    **Default Value**: N/A.
  creator.user_id
    string    **Parameter Description**: User ID.
    **Constraints**: N/A.
    **Value Range**: Length is[1,36]of numbers, English letters and hyphens (-).
    **Default Value**: N/A.
  creator.user_name
    string    **Parameter Description**: User name.
    **Constraints**: N/A.
    **Value Range**: Length is[0,64]characters.
    **Default Value**: N/A.
  description
    string    **Parameter Description**: Ray federation endpoint description.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, single quotes, at signs, hash signs, percent signs, semicolons, left parentheses, right parentheses, vertical bars, asterisks, or backslashes. Length is 0-1024 characters.
  display_name
    string    **Parameter Description**: Ray federation endpoint display name.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
  error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  error.error_code
    string    **Parameter Description**: Error code.
    **Value Range**: Length is 8-36 characters.
  error.error_msg
    string    **Parameter Description**: Error description.
    **Value Range**: Length is 2-4096 characters.
  error.solution_msg
    string    **Parameter Description**: Solution description.
    **Value Range**: Length is 2-4096 characters.
  id
    string    **Parameter Description**: Ray federation endpoint ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  name
    string    **Parameter Description**: Ray federation endpoint name.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
  ray_cluster_list
    array    **Parameter Description**: RayCluster endpoint information list.
  ray_cluster_list.id
    string    **Parameter Description**: RayCluster endpoint ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  ray_cluster_list.name
    string    **Parameter Description**: RayCluster endpoint name.
    **Value Range**: Supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number, length is 1-63 characters.
  ray_cluster_list.status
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
  status
    string    **Parameter Description**: Ray federation endpoint status.
    **Value Range**:
      - RUNNING: Running.
      - LIMITED_AVAILABLE: Some endpoints available.
      - FAULT: Fault.
      - WAITING: Waiting.
  update_time
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
