# RegisterV2TenantImage

Register Tenant Image. Users register images from external image repositories to the tenant through this API for subsequent use. Used with[Add Tenant Image Version](AddV2ImageVersion.xml) API to complete image version addition. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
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

Run `hcloud AIDataLake RegisterV2TenantImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake RegisterV2TenantImage --skeleton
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
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake RegisterV2TenantImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  image_id
    string    **Parameter Description**: Image ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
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
  image_name
    string    **Parameter Description**: Image name.
    **Value Range**: String, length 0-128 characters.
  visibility
    string    **Parameter Description**: Visibility.
    **Value Range**: 
      - PRIVATE: Private. Created by the user.
      - PUBLIC: Public. Queries all public images, including those created by other users.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": {},
  "image_id": "string",
  "image_name": "string",
  "image_namespace": "string",
  "image_registry": "string",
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
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support"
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
