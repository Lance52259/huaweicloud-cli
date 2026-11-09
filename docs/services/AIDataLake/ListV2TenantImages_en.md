# ListV2TenantImages

Show Tenant Image List. Users can query the created custom image list. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --category
    optional    string    query    **Parameter Description**: Search by custom image category.
    **Constraints**: N/A.
    **Value Range**: 
      - RAY_BASIC: Custom image based on Ray.
      - SPARK_JOB: Custom image based on SparkJob.
      - SPARK_SQL: Custom image based on SparkSql.
      - FLINK_JOB: Custom image based on FlinkJob.
      - AURA_JOB: Custom image based on AuraJobV2.
    **Default Value**: N/A.
  --id
    optional    string    query    **Parameter Description**: image ID search. Can be obtained through[Query custom image list]Obtain the image ID (ListV2TenantImages.xml).
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Page size.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
    **Default Value**: 100。
  --name
    optional    string    query    **Parameter Description**: Search by image name.
    **Constraints**: N/A.
    **Value Range**: String, length 0-128 characters.
    **Default Value**: N/A.
  --namespace
    optional    string    query    **Parameter Description**: Search by image organization.
    **Constraints**: N/A.
    **Value Range**: String, length 0-64 characters.
    **Default Value**: N/A.
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --order_by
    optional    string    query    **Parameter Description**: Sort order.
    **Constraints**: N/A.
    **Value Range**: 
      - ASC: Ascending sort.
      - DESC: Descending sort.
    **Default Value**: DESC。
  --sort_by
    optional    string    query    **Parameter Description**: Specifies the sort field.
    **Constraints**: N/A.
    **Value Range**: 
      - CREATE_TIME：Creation time，ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
      - UPDATE_TIME：Update time，ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Default Value**: N/A.
  --visibility
    optional    string    query    **Parameter Description**: Visibility search parameter.
    **Constraints**: N/A.
    **Value Range**: 
      - PRIVATE: Private, created by the user.
      - PUBLIC: Public, queries all public images, including those created by other users.
      - ALL: All.
    **Default Value**: Default is empty, not filling means no restriction. Under the current user includes PRIVATE and PUBLIC, not including those created by other users.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2TenantImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2TenantImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "category": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "namespace": "value",
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "visibility": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2TenantImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Parameter Description**: Total count matching the criteria.
    **Value Range**: Minimum value is 0, maximum value is 10000.
  images.[N].id
    string    **Parameter Description**: Image ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  images.[N].image_name
    string    **Parameter Description**: Image name.
    **Value Range**: String, length 0-128 characters.
  images.[N].category
    string    **Parameter Description**: Image category.
    **Value Range**: String, length 0-32 characters.
  images.[N].category
    string    **Parameter Description**: Custom image category.
    **Value Range**: 
      - RAY_BASIC: Custom image based on Ray.
      - SPARK_JOB: Custom image based on SparkJob.
      - SPARK_SQL: Custom image based on SparkSql.
      - FLINK_JOB: Custom image based on FlinkJob.
      - AURA_JOB: Custom image based on AuraJobV2.
  images.[N].image_registry
    string    **Parameter Description**: Image domain name.
    **Value Range**: String, length 0-255 characters.
  images.[N].image_namespace
    string    **Parameter Description**: Image namespace.
    **Value Range**: String, length 0-64 characters.
  images.[N].version_count
    integer    **Parameter Description**: Image version count.
    **Value Range**: Greater than or equal to 0.
  images.[N].create_time
    string    **Parameter Description**: Creation time,ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Value Range**: N/A.
  images.[N].create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  images.[N].update_time
    string    **Parameter Description**: Update time,ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ。
    **Value Range**: N/A.
  images.[N].update_time
    string    **Parameter Description**: Resource update time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  images.[N].visibility
    string    **Parameter Description**: Visibility.
    **Value Range**: 
      - PRIVATE: Private, created by the user.
      - PUBLIC: Public, queries all public images, including those created by other users.
  images.[N].description
    string    **Parameter Description**: Image description.
    **Value Range**: String, length 0-2000 characters.
  images.[N].instruction
    string    **Parameter Description**: Public image usage instructions.
    **Value Range**: String, length 0-20000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "images": [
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
