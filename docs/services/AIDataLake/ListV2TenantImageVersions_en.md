# ListV2TenantImageVersions

Show Tenant Image Version list. Users can query all version information under a specified image. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/images/{{image_id}}/versions`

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
  --architectures
    optional    string    query    **Parameter Description**: Image architecture, multiple architectures separated by commas.
    **Constraints**: N/A.
    **Value Range**: 
      - x86_64: x86 architecture.
      - aarch64: ARM architecture.
    **Default Value**: N/A
  --endpoint_id
    optional    string    query    **Parameter Description**: Endpoint ID, used for querying and filtering images supported by the endpoint version. Can be obtained through[List Endpoints](ListV2Endpoints.xml) to get endpoint ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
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
  --tenantId
    optional    string    query    **Parameter Description**: tenant id。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --type
    optional    string    query    **Parameter Description**: Image version type.
    **Constraints**: N/A.
    **Value Range**: 
      - STABLE: Stable version.
      - RECOMMEND: Recommended version.
      - BETA: Beta version.
    **Default Value**: N/A
  --version
    optional    string    query    **Parameter Description**: Image version name (TAG).
    **Constraints**: N/A.
    **Value Range**: Length is 2-32 characters, combination of English letters, numbers, hyphens, dots and underscores.
    **Default Value**: N/A.
  --workspace_id
    optional    string    query    **Parameter Description**: Workspace ID, used for querying and filtering images supported by the workspace version. Can be obtained through[Obtain workspace ID](aidatalake_02_0044.xml).
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2TenantImageVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2TenantImageVersions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "image_id": "value"
  },
  "query": {
    "architectures": "value",
    "endpoint_id": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "tenantId": "value",
    "type": "value",
    "version": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2TenantImageVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
