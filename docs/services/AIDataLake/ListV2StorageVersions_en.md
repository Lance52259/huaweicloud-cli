# ListV2StorageVersions

List Storage Versions。This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/storages/versions`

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
    optional    string    query    **Parameter Description**: Storage resource name.
    **Constraints**: Length is1~63。
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
    **Default Value**: N/A.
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
  --storage_id
    optional    string    query    **Parameter Description**: Storage resource ID, if not passed queries all storage operations record。
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --type
    optional    string    query    **Parameter Description**: Storage resource type.
    **Constraints**: N/A.
    **Value Range**: 
      - File: File storage.
      - Cache: Cache storage.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2StorageVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2StorageVersions --skeleton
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
    "offset": 1,
    "operation_result": "value",
    "storage_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2StorageVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Parameter Description**: Total record count.
  storages.[N].id
    string    **Parameter Description**: Storage resource version ID.
    **Value Range**: Length is 1-64.
  storages.[N].storage_id
    string    **Parameter Description**: Storage resource ID.
    **Value Range**: Length is 1-64.
  storages.[N].name
    string    **Parameter Description**: Storage resource name.
    **Value Range**: Following RFC 1035 specification, length is 1-63, lowercase letters, numbers, hyphens; starts with a letter; ends with a letter or number.
  storages.[N].capacity
    string    **Parameter Description**: Storage resource capacity configuration。
  storages.[N].capacity.type
    string    **Parameter Description**: Resource type.
    **Value Range**: 
      - File: File storage.
      - Cache: Cache storage.
  storages.[N].capacity.size
    number    **Parameter Description**: Resource storage capacity size.
  storages.[N].capacity.target_size
    number    **Parameter Description**: Resource storage capacity size.
  storages.[N].capacity.spec_code
    string    **Parameter Description**: Resource specification.
  storages.[N].create_time
    string    -
  storages.[N].create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  storages.[N].update_time
    string    -
  storages.[N].update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  storages.[N].creator
    string    **Parameter Description**: Resource owner information.
  storages.[N].creator.domain_name
    string    **Parameter Description**: Tenant name.
    **Value Range**: Length is 1-64 characters.
  storages.[N].creator.domain_id
    string    **Parameter Description**: Tenant ID.
    **Value Range**: Length is 1-64 characters.
  storages.[N].creator.user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters.
  storages.[N].creator.user_id
    string    **Parameter Description**: User ID.
    **Value Range**: Length is 1-64 characters.
  storages.[N].error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  storages.[N].error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  storages.[N].error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
  storages.[N].operation
    string    **Parameter Description**: Storage resource operation record, including operation type, operation result.
  storages.[N].operation.operation_type
    string    **Parameter Description**: Operation type.
    **Value Range**: 
      - CREATE: Create.
      - SCALEIN: Scale in.
      - SCALEOUT: Scale out.
      - DELETE: Delete.
  storages.[N].operation.operation_result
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
  "storages": [
    {
      "capacity": {
        "size": 1228.8,
        "spec_code": "aidatalake.storage.sfsturbo.40MBps",
        "target_size": 1228.8,
        "type": "File"
      },
      "create_time": {},
      "creator": {
        "domain_id": "string",
        "domain_name": "string",
        "user_id": "string",
        "user_name": "string"
      },
      "error": {
        "error_code": "string",
        "error_msg": "string"
      },
      "id": "string",
      "name": "string",
      "operation": {},
      "storage_id": "string",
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
