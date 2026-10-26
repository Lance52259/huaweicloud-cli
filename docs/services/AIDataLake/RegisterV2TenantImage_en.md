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
    "base_image_id": "value",
    "base_image_version_id": "value",
    "category": "value",
    "container_softwares": [
      {
        "name": "value",
        "version": "value"
      }
    ],
    "description": "value",
    "image_url": "value",
    "type": "value"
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


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
