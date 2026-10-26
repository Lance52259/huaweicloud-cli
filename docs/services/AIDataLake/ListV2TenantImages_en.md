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


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
