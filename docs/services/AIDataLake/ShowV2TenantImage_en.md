# ShowV2TenantImage

Query detailed information of the specified image. Users can get the complete configuration and metadata of a single image through this API. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/images/{{image_id}}`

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
```

## Examples

```bash
hcloud AIDataLake ShowV2TenantImage --cli-profile=profileName --image_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Parameter Description**: Image ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  image_name
    string    **Parameter Description**: Image name.
    **Value Range**: String, length 0-128 characters.
  category
    string    **Parameter Description**: Image category.
    **Value Range**: String, length 0-32 characters.
  category
    string    **Parameter Description**: Custom image category.
    **Value Range**: 
      - RAY_BASIC: Custom image based on Ray.
      - SPARK_JOB: Custom image based on SparkJob.
      - SPARK_SQL: Custom image based on SparkSql.
      - FLINK_JOB: Custom image based on FlinkJob.
      - AURA_JOB: Custom image based on AuraJobV2.
  image_registry
    string    **Parameter Description**: Image domain name.
    **Value Range**: String, length 0-255 characters.
  image_namespace
    string    **Parameter Description**: Image namespace.
    **Value Range**: String, length 0-64 characters.
  version_count
    integer    **Parameter Description**: Image version count.
    **Value Range**: Greater than or equal to 0.
  create_time
    string    **Parameter Description**: Creation time,ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Value Range**: N/A.
  create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  update_time
    string    **Parameter Description**: Update time,ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Value Range**: N/A.
  update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  visibility
    string    **Parameter Description**: Visibility.
    **Value Range**: 
      - PRIVATE: Private, created by the user.
      - PUBLIC: Public, queries all public images, including those created by other users.
  description
    string    **Parameter Description**: Image description.
    **Value Range**: String, length 0-2000 characters.
  instruction
    string    **Parameter Description**: Public image usage instructions.
    **Value Range**: String, length 0-20000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": {},
  "create_time": {},
  "description": "string",
  "id": "string",
  "image_name": "string",
  "image_namespace": "string",
  "image_registry": "string",
  "instruction": "string",
  "update_time": {},
  "version_count": 0,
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
