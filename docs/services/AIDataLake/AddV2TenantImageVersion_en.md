# AddV2TenantImageVersion

Add a new version to an existing image. Users can add new version information to a registered image through this API. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/images/{{image_id}}/versions`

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
  --category
    required    string    body    **Parameter Description**: Custom image category。
    **Constraints**: N/A.
    **Value Range**: 
      - RAY_BASIC: Custom image based on Ray.
      - SPARK_JOB: Custom image based on SparkJob.
      - SPARK_SQL: Custom image based on SparkSql.
      - FLINK_JOB: Custom image based on FlinkJob.
      - AURA_JOB: Custom image based on AuraJobV2.
    **Default Value**: N/A.
  --category
    required    string    body    **Parameter Description**: Custom image category.
    **Value Range**: 
      - RAY_BASIC: Custom image based on Ray.
      - SPARK_JOB: Custom image based on SparkJob.
      - SPARK_SQL: Custom image based on SparkSql.
      - FLINK_JOB: Custom image based on FlinkJob.
      - AURA_JOB: Custom image based on AuraJobV2.
  --image_url
    required    string    body    **Parameter Description**: Custom image URL address. Composed of image address, image name,
    **Constraints**: N/A.
    **Value Range**: Consists of uppercase and lowercase English letters, numbers, ., /,:、-、_composed container image address. Length is1~2000characters.
    **Default Value**: N/A.
  --type
    required    string    body    **Parameter Description**: Version type.
    **Constraints**: N/A.
    **Value Range**: 
      - STABLE: Stable version.
      - RECOMMEND: Recommended version.
      - BETA: Beta version.
    **Default Value**: N/A.
  --architectures.[N]
    optional    array<string>    body    **Parameter Description**: List of architectures supported by the image.
    **Constraints**: N/A.
    **Value Range**: 
      - x86_64: x86 architecture.
      - aarch64: ARM architecture.
    **Default Value**: x86_64。
  --base_image_id
    optional    string    body    **Parameter Description**: Image ID, can be obtained through[Query custom image list]Obtain the image ID (ListV2TenantImages.xml).。
    **Constraints**: Required when registering Spark type custom image.
    **Value Range**: String, length 0-64 characters.
    **Default Value**: N/A.
  --base_image_version_id
    optional    string    body    **Parameter Description**: Image version ID, can be obtained through[Query custom image list]Obtain the image ID (ListV2TenantImages.xml).。
    **Constraints**: Required when registering Spark type custom image.
    **Value Range**: String, length 0-64 characters.
    **Default Value**: N/A.
  --container_softwares.[N].name
    optional    string    body    **Parameter Description**: Software name.
    **Constraints**: N/A.
    **Value Range**: String, 2-32 characters.
    **Default Value**: N/A.
  --container_softwares.[N].version
    optional    string    body    **Parameter Description**: Software version.
    **Constraints**: N/A.
    **Value Range**: String, 2-32 characters.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Description of the custom image.
    **Constraints**: N/A.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, or single quote characters. Length is0~2000characters.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake AddV2TenantImageVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake AddV2TenantImageVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "architectures": [
      {}
    ],
    "base_image_id": "string",
    "base_image_version_id": "string",
    "category": {},
    "container_softwares": [
      {
        "name": "jdk",
        "version": "1.8"
      }
    ],
    "description": "string",
    "image_url": "string",
    "type": "STABLE"
  },
  "path": {
    "image_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake AddV2TenantImageVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  version_id
    string    **Parameter Description**: Image version ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  image_version
    string    **Parameter Description**: Image version.
    **Value Range**: String, length 2-32 characters.
  category
    string    **Parameter Description**: Image category.
    **Value Range**: String, length 0-32 characters.
  image_registry
    string    **Parameter Description**: Image domain name.
    **Value Range**: String, length 0-255 characters.
  image_namespace
    string    **Parameter Description**: Image organization.
    **Value Range**: String, length 0-64 characters.
  image_name
    string    **Parameter Description**: Image name.
    **Value Range**: String, length 0-128 characters.
  architectures.[N]
    array<string>    **Parameter Description**: List of architectures supported by the image.
    **Value Range**: 
      - x86_64: x86 architecture.
      - aarch64: ARM architecture.
  container_softwares.[N].name
    string    **Parameter Description**: Software name.
    **Constraints**: N/A.
    **Value Range**: String, 2-32 characters.
    **Default Value**: N/A.
  container_softwares.[N].version
    string    **Parameter Description**: Software version.
    **Constraints**: N/A.
    **Value Range**: String, 2-32 characters.
    **Default Value**: N/A.
  status
    string    **Parameter Description**: Image version status.
    **Value Range**: 
      - AVAILABLE: Available.
      - UNAVAILABLE: Unavailable.
      - UNKNOWN: Unknown.
  status
    string    **Parameter Description**: Image version status.
    **Value Range**: 
      - AVAILABLE: Available.
      - UNAVAILABLE: Unavailable.
      - UNKNOWN: Unknown.
  type
    string    **Parameter Description**: Image version type.
    **Value Range**: 
      - STABLE: Stable version.
      - RECOMMEND: Recommended version.
      - BETA: Beta version.
  type
    string    **Parameter Description**: Version type.
    **Constraints**: N/A.
    **Value Range**: 
      - STABLE: Stable version.
      - RECOMMEND: Recommended version.
      - BETA: Beta version.
    **Default Value**: N/A.
  visibility
    string    **Parameter Description**: Image version visibility.
    **Value Range**: 
      - PRIVATE: Private, only visible within the workspace.
      - PUBLIC: Public, visible to all workspaces.
  create_time
    string    **Parameter Description**: Custom image version creation time，ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Value Range**: N/A.
  create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  update_time
    string    **Parameter Description**: Custom image version update time，ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Value Range**: N/A.
  update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  description
    string    **Parameter Description**: Image version description.
    **Value Range**: String, length 0-2000 characters.
  base_image_id
    string    **Parameter Description**: Associated preset base image ID.
    **Constraints**: Required when registering Spark type custom image.
    **Value Range**: String, length 0-64 characters.
    **Default Value**: N/A.
  base_image_version_id
    string    **Parameter Description**: Associated preset base image version ID.
    **Constraints**: Required when registering Spark type custom image.
    **Value Range**: String, length 0-64 characters.
    **Default Value**: N/A.
  image_snapshot
    string    **Parameter Description**: Matched image snapshot information, null when no snapshot.
    **Constraints**: N/A.
  image_snapshot.id
    string    **Parameter Description**: Image snapshot record ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  image_snapshot.image_id
    string    **Parameter Description**: Image ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  image_snapshot.image_version_id
    string    **Parameter Description**: Image version ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  image_snapshot.name
    string    **Parameter Description**: Image snapshot name (user-specified).
    **Constraints**: N/A.
    **Value Range**: Length is a string of 1-190 characters.
    **Default Value**: N/A.
  image_snapshot.image_address
    string    **Parameter Description**: Complete image address (including registry/namespace/name:version）。
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-1024 characters.
    **Default Value**: N/A.
  image_snapshot.image_name
    string    **Parameter Description**: Image name.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-128 characters.
    **Default Value**: N/A.
  image_snapshot.image_version
    string    **Parameter Description**: Image version.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-1024 characters.
    **Default Value**: N/A.
  image_snapshot.status
    string    **Parameter Description**: Image snapshot status.
    **Constraints**: N/A.
    **Value Range**: 
      - Creating: In progress.
      - Available: Available.
      - Unavailable: Unavailable.
    **Default Value**: N/A.
  image_snapshot.image_snapshot_size
    integer    **Parameter Description**: Snapshot size, in GiB.
    **Constraints**: N/A.
    **Value Range**: 20~400。
    **Default Value**: N/A.
  image_snapshot.creation_mode
    string    **Parameter Description**: Creation method.
    **Constraints**: N/A.
    **Value Range**: 
      - Created: Direct creation.
      - Associated: Associate existing CCI snapshot.
    **Default Value**: N/A.
  image_snapshot.reserved_days
    integer    **Parameter Description**: Image snapshot retention days. Automatically expires after retention days, 0 means permanent retention.
    **Constraints**: N/A.
    **Value Range**: 0~65536。
    **Default Value**: N/A.
  image_snapshot.expire_time
    string    **Parameter Description**: Image snapshot expiry time, null means permanently valid.ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  image_snapshot.expire_time
    string    **Parameter Description**: Expiry time, null means permanently valid.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  image_snapshot.failed_message
    string    **Parameter Description**: Image snapshot expiry hint information.
    **Constraints**: N/A.
    **Value Range**: Length is a string of 0-65535 characters.
    **Default Value**: N/A.
  image_snapshot.create_time
    string    **Parameter Description**: Creation time。ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  image_snapshot.create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  image_snapshot.update_time
    string    **Parameter Description**: Update time。ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  image_snapshot.update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "architectures": [
    "x86_64"
  ],
  "base_image_id": "string",
  "base_image_version_id": "string",
  "category": "string",
  "container_softwares": [
    {
      "name": "jdk",
      "version": "1.8"
    }
  ],
  "create_time": {},
  "description": "string",
  "image_name": "string",
  "image_namespace": "string",
  "image_registry": "string",
  "image_snapshot": {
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
  },
  "image_version": "string",
  "status": {},
  "type": {},
  "update_time": {},
  "version_id": "string",
  "visibility": "string"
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
