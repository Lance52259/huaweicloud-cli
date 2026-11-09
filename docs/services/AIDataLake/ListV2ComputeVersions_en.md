# ListV2ComputeVersions

List Compute Versions。This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/computes/versions`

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
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --operation_result
    optional    string    query    **Parameter Description**: Operation result, if not passed queries all status operations record。
    **Constraints**: N/A.
    **Value Range**: 
      - SUCCESS: Operation succeeded.
      - EXECUTING: Executing.
      - FAILED: Operation failed.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2ComputeVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2ComputeVersions --skeleton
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
    "offset": 1,
    "operation_result": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2ComputeVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Parameter Description**: Total record count.
    **Value Range**: 0~10000。
  compute_versions.[N].id
    string    **Parameter Description**: Compute resource record ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  compute_versions.[N].compute_id
    string    **Parameter Description**: Compute resource ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  compute_versions.[N].name
    string    **Parameter Description**: Compute resource name.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
  compute_versions.[N].capacity
    object    **Parameter Description**: Compute resource capacity configuration.
  compute_versions.[N].capacity.type
    string    **Parameter Description**: Resource type.
    **Constraints**: N/A.
    **Value Range**: 
      - CPU: CPU resource.
      - GPU: GPU resource.
      - NPU: NPU resource.
    **Default Value**: N/A.
  compute_versions.[N].capacity.capacity
    integer    **Parameter Description**: Resource count.
    **Constraints**: N/A.
    **Value Range**: 0~48000。
    **Default Value**: N/A.
  compute_versions.[N].capacity.target_capacity
    integer    **Parameter Description**: Target resource count.
    **Constraints**: N/A.
    **Value Range**: 0~48000。
    **Default Value**: N/A.
  compute_versions.[N].capacity.spec_code
    string    **Parameter Description**: Resource specification.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, obtained from the specification list query.
    **Default Value**: N/A.
  compute_versions.[N].create_time
    string    -
  compute_versions.[N].create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  compute_versions.[N].update_time
    string    -
  compute_versions.[N].update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  compute_versions.[N].creator
    string    **Parameter Description**: Resource owner information.
  compute_versions.[N].creator.domain_name
    string    **Parameter Description**: Tenant name.
    **Value Range**: Length is 1-64 characters.
  compute_versions.[N].creator.domain_id
    string    **Parameter Description**: Tenant ID.
    **Value Range**: Length is 1-64 characters.
  compute_versions.[N].creator.user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters.
  compute_versions.[N].creator.user_id
    string    **Parameter Description**: User ID.
    **Value Range**: Length is 1-64 characters.
  compute_versions.[N].error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  compute_versions.[N].error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  compute_versions.[N].error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
  compute_versions.[N].operation
    string    **Parameter Description**: Compute resource operation record, including operation type, operation result.
  compute_versions.[N].operation.operation_type
    string    **Parameter Description**: Operation type.
    **Value Range**: 
      - CREATE: Create.
      - SCALEIN: Scale in.
      - SCALEOUT: Scale out.
      - DELETE: Delete.
  compute_versions.[N].operation.operation_result
    string    **Parameter Description**: Operation result.
    **Value Range**: 
      - EXECUTING: Executing.
      - SUCCESS: Operation succeeded.
      - FAILED: Operation failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compute_versions": [
    {
      "capacity": {
        "capacity": 1000,
        "spec_code": "aidatalake.cpu.x86.general.1c4g",
        "target_capacity": 500,
        "type": "CPU"
      },
      "compute_id": "61eb192a-74de-416b-88d0-66eab567fec7",
      "create_time": "2025-01-10T03:37:12.000+00:00",
      "creator": {
        "domain_id": "test610f3a0a4c2c80c50bea7ddf18c1",
        "domain_name": "test_domain",
        "user_id": "test523342614e3e984e8b854a401ac4",
        "user_name": "test39176"
      },
      "error": {
        "error_code": "00011030",
        "error_msg": "task execute failed."
      },
      "id": "46d2d3aa-b28d-43da-b5b8-d7c1e9f46b9b",
      "name": "compute-id-test",
      "operation": {
        "operation_result": "FAILED",
        "operation_type": "SCALEIN"
      },
      "update_time": "2025-01-10T03:37:12.000+00:00"
    }
  ],
  "total": 1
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
