# ListV2TenantImageSnapshots

Query all image snapshot list for the current tenant. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/image-snapshots`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Parameter Description**: Page size.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
    **Default Value**: 100。
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --status
    optional    string    query    **Parameter Description**: Image snapshot status.
    **Constraints**: N/A.
    **Value Range**: 
      - Creating: In progress.
      - Available: Available.
      - Unavailable: Unavailable.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ListV2TenantImageSnapshots --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Parameter Description**: Snapshot total count.
    **Constraints**: N/A.
    **Value Range**: 0~10000。
    **Default Value**: N/A.
  image_snapshots.[N].id
    string    **Parameter Description**: Image snapshot record ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  image_snapshots.[N].image_id
    string    **Parameter Description**: Image ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  image_snapshots.[N].image_version_id
    string    **Parameter Description**: Image version ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  image_snapshots.[N].name
    string    **Parameter Description**: Image snapshot name (user-specified).
    **Constraints**: N/A.
    **Value Range**: Length is a string of 1-190 characters.
    **Default Value**: N/A.
  image_snapshots.[N].image_address
    string    **Parameter Description**: Complete image address (including registry/namespace/name:version）。
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-1024 characters.
    **Default Value**: N/A.
  image_snapshots.[N].image_name
    string    **Parameter Description**: Image name.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-128 characters.
    **Default Value**: N/A.
  image_snapshots.[N].image_version
    string    **Parameter Description**: Image version.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-1024 characters.
    **Default Value**: N/A.
  image_snapshots.[N].status
    string    **Parameter Description**: Image snapshot status.
    **Constraints**: N/A.
    **Value Range**: 
      - Creating: In progress.
      - Available: Available.
      - Unavailable: Unavailable.
    **Default Value**: N/A.
  image_snapshots.[N].image_snapshot_size
    integer    **Parameter Description**: Snapshot size, in GiB.
    **Constraints**: N/A.
    **Value Range**: 20~400。
    **Default Value**: N/A.
  image_snapshots.[N].creation_mode
    string    **Parameter Description**: Creation method.
    **Constraints**: N/A.
    **Value Range**: 
      - Created: Direct creation.
      - Associated: Associate existing CCI snapshot.
    **Default Value**: N/A.
  image_snapshots.[N].reserved_days
    integer    **Parameter Description**: Image snapshot retention days. Automatically expires after retention days, 0 means permanent retention.
    **Constraints**: N/A.
    **Value Range**: 0~65536。
    **Default Value**: N/A.
  image_snapshots.[N].expire_time
    string    **Parameter Description**: Image snapshot expiry time, null means permanently valid.ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  image_snapshots.[N].expire_time
    string    **Parameter Description**: Expiry time, null means permanently valid.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  image_snapshots.[N].failed_message
    string    **Parameter Description**: Image snapshot expiry hint information.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-65535 characters.
    **Default Value**: N/A.
  image_snapshots.[N].create_time
    string    **Parameter Description**: Creation time。ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  image_snapshots.[N].create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  image_snapshots.[N].update_time
    string    **Parameter Description**: Update time。ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  image_snapshots.[N].update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image_snapshots": [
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
