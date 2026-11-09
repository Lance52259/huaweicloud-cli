# CreateV2TenantImageSnapshot

Create a snapshot for the specified image version. This API is asynchronous. A maximum of one snapshot can be created per image version. After creation, the status is Creating, can be queried through[List Tenant Image Snapshots](ListV2TenantImageSnapshots.xml) to get the image snapshot creation result.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/images/{{image_id}}/versions/{{version_id}}/image-snapshots`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --image_id
    required    string    path    **Parameter Description**: Image ID. Can be obtained through[Query custom image list]Obtain the image ID (ListV2TenantImages.xml).
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --version_id
    required    string    path    **Parameter Description**: Image version ID. Can be obtained through[Query custom image version list]Obtain image version ID (ListV2TenantImageVersions.xml).
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: Snapshot name (user-specified, used to identify snapshot purpose).
    **Constraints**: N/A.
    **Value Range**: String of 1-190 characters starting with a lowercase letter, consisting of lowercase letters, numbers, and hyphens (-), ending with a lowercase letter or number.
    **Default Value**: N/A.
  --image_snapshot_size
    optional    integer    body    **Parameter Description**: Snapshot size, in GiB. If not passed, automatically estimated at 3x the image size.
    **Constraints**: N/A.
    **Value Range**: 20~400。
    **Default Value**: N/A.
  --reserved_days
    optional    integer    body    **Parameter Description**: Image validity days, 0 means never expires.
    **Constraints**: N/A.
    **Value Range**: 0-65536 days.
    **Default Value**: 0。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateV2TenantImageSnapshot --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateV2TenantImageSnapshot --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image_snapshot_size": 0,
    "name": "string",
    "reserved_days": 0
  },
  "path": {
    "image_id": "value",
    "version_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateV2TenantImageSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Parameter Description**: Image snapshot record ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  image_id
    string    **Parameter Description**: Image ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  image_version_id
    string    **Parameter Description**: Image version ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  name
    string    **Parameter Description**: Image snapshot name (user-specified).
    **Constraints**: N/A.
    **Value Range**: Length is a string of 1-190 characters.
    **Default Value**: N/A.
  image_address
    string    **Parameter Description**: Complete image address (including registry/namespace/name:version）。
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-1024 characters.
    **Default Value**: N/A.
  image_name
    string    **Parameter Description**: Image name.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-128 characters.
    **Default Value**: N/A.
  image_version
    string    **Parameter Description**: Image version.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-1024 characters.
    **Default Value**: N/A.
  status
    string    **Parameter Description**: Image snapshot status.
    **Constraints**: N/A.
    **Value Range**: 
      - Creating: In progress.
      - Available: Available.
      - Unavailable: Unavailable.
    **Default Value**: N/A.
  image_snapshot_size
    integer    **Parameter Description**: Snapshot size, in GiB.
    **Constraints**: N/A.
    **Value Range**: 20~400。
    **Default Value**: N/A.
  creation_mode
    string    **Parameter Description**: Creation method.
    **Constraints**: N/A.
    **Value Range**: 
      - Created: Direct creation.
      - Associated: Associate existing CCI snapshot.
    **Default Value**: N/A.
  reserved_days
    integer    **Parameter Description**: Image snapshot retention days. Automatically expires after retention days, 0 means permanent retention.
    **Constraints**: N/A.
    **Value Range**: 0~65536。
    **Default Value**: N/A.
  expire_time
    string    **Parameter Description**: Image snapshot expiry time, null means permanently valid.ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  expire_time
    string    **Parameter Description**: Expiry time, null means permanently valid.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  failed_message
    string    **Parameter Description**: Image snapshot expiry hint information.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-65535 characters.
    **Default Value**: N/A.
  create_time
    string    **Parameter Description**: Creation time。ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  update_time
    string    **Parameter Description**: Update time。ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": {},
  "creation_mode": "Created",
  "expire_time": {},
  "failed_message": "string",
  "id": "string",
  "image_address": "string",
  "image_id": "string",
  "image_name": "string",
  "image_snapshot_size": 0,
  "image_version": "string",
  "image_version_id": "string",
  "name": "string",
  "reserved_days": 0,
  "status": "Available",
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
