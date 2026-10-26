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
  --description
    optional    string    body    **Parameter Description**: Resource description information.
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
      "avail_capacity": 1,
      "size": 1,
      "spec_code": "value",
      "type": "value"
    },
    "charge_mode": "value",
    "description": "value",
    "name": "value"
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
  capacity
    string    **Parameter Description**: Storage resource capacity configuration。
  capacity.avail_capacity
    number    **Parameter Description**: Resource storage available capacity size.
  capacity.size
    number    **Parameter Description**: Resource storage capacity size.
  capacity.spec_code
    string    **Parameter Description**: Resource specification.
  capacity.type
    string    **Parameter Description**: Resource type.
    **Value Range**: 
      - File: File storage.
      - Cache: Cache storage.
  charge_mode
    string    **Parameter Description**: Billing mode.
    **Value Range**: 
      - postPaid: Pay-per-use billing.
      - prePaid: Subscription billing.
  create_time
    string    -
  creator
    string    **Parameter Description**: Resource owner information.
  creator.domain_id
    string    **Parameter Description**: Tenant ID.
    **Value Range**: Length is 1-64 characters.
  creator.domain_name
    string    **Parameter Description**: Tenant name.
    **Value Range**: Length is 1-64 characters.
  creator.user_id
    string    **Parameter Description**: User ID.
    **Value Range**: Length is 1-64 characters.
  creator.user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters.
  description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Length is1~500。
  error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
  id
    string    **Parameter Description**: Storage resource ID.
    **Value Range**: Length is 1-64.
  name
    string    **Parameter Description**: Storage resource name.
    **Value Range**: Following RFC 1035 specification, length is 1-63, lowercase letters, numbers, hyphens; starts with a letter; ends with a letter or number.
  share_id
    string    **Parameter Description**: sfs Turbo file system ID.
    **Value Range**: Length is 1-64.
  status
    string    **Parameter Description**: Storage resource status.
  update_time
    string    -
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
  "charge_mode": "postPaid",
  "create_time": "2025-01-10T03:37:12.000+00:00",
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
  "status": "RUNNING",
  "update_time": "2025-01-10T03:37:12.000+00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
