# CreateV2Storage

Create Storage, supporting name, description, capacity, storage configuration, returning storage resource details. This API is asynchronous. Can be obtained through List Storage Versions API to get operation results, see List Storage Versions。

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/storages`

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
  --capacity
    required    string    body    **Parameter Description**: Storage resource capacity configuration。
  --capacity.size
    required    number    body    **Parameter Description**: Resource storage capacity size.
  --capacity.spec_code
    required    string    body    **Parameter Description**: Resource specification.
  --name
    required    string    body    **Parameter Description**: Storage resource name.
    **Value Range**: Following RFC 1035 specification, lowercase letters, numbers, hyphens; starts with a letter; ends with a letter or number. Required, length is1~63。
  --capacity.avail_capacity
    optional    number    body    **Parameter Description**: Resource storage available capacity size.
  --capacity.type
    optional    string    body    **Parameter Description**: Resource type.
    **Value Range**: 
      - File: File storage.
      - Cache: Cache storage.
  --charge_mode
    optional    string    body    **Parameter Description**: Billing mode.
    **Value Range**: 
      - postPaid: Pay-per-use billing.
      - prePaid: Subscription billing.
    **Default Value**: postPaid。
  --charge_mode
    optional    string    body    **Parameter Description**: Billing mode.
    **Value Range**: 
      - postPaid: Pay-per-use billing.
      - prePaid: Subscription billing.
  --description
    optional    string    body    **Parameter Description**: Resource description information.
  --description
    optional    string    body    **Parameter Description**: User-entered description.
    **Constraints**: N/A.
    **Value Range**: Length is 0-512 characters.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateV2Storage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateV2Storage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "capacity": {
      "avail_capacity": 1228.8,
      "size": 1228.8,
      "spec_code": "aidatalake.storage.sfsturbo.40MBps",
      "type": "File"
    },
    "charge_mode": {},
    "description": {},
    "name": "test1"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateV2Storage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Parameter Description**: Storage resource ID.
    **Value Range**: Length is 1-64.
  share_id
    string    **Parameter Description**: sfs Turbo file system ID.
    **Value Range**: Length is 1-64.
  name
    string    **Parameter Description**: Storage resource name.
    **Value Range**: Following RFC 1035 specification, length is 1-63, lowercase letters, numbers, hyphens; starts with a letter; ends with a letter or number.
  description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Length is1~500。
  status
    string    **Parameter Description**: Storage resource status.
  status
    string    **Parameter Description**: Storagestatus。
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
      - EXPANDING: Expanding.
      - EXPANDING_FAILED: Expansion failed.
  charge_mode
    string    **Parameter Description**: Billing mode.
    **Value Range**: 
      - postPaid: Pay-per-use billing.
      - prePaid: Subscription billing.
  charge_mode
    string    **Parameter Description**: Billing mode.
    **Value Range**: 
      - postPaid: Pay-per-use billing.
      - prePaid: Subscription billing.
  capacity
    string    **Parameter Description**: Storage resource capacity configuration。
  capacity.type
    string    **Parameter Description**: Resource type.
    **Value Range**: 
      - File: File storage.
      - Cache: Cache storage.
  capacity.size
    number    **Parameter Description**: Resource storage capacity size.
  capacity.spec_code
    string    **Parameter Description**: Resource specification.
  capacity.avail_capacity
    number    **Parameter Description**: Resource storage available capacity size.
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
  error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capacity": {
    "avail_capacity": 1228.8,
    "size": 1228.8,
    "spec_code": "aidatalake.storage.sfsturbo.40MBps",
    "type": "File"
  },
  "charge_mode": {},
  "create_time": {},
  "creator": {
    "domain_id": "string",
    "domain_name": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "description": "string",
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "id": "string",
  "name": "string",
  "share_id": "string",
  "status": {},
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
