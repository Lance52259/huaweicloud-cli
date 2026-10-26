# ListAllCatalogList

This API is used to obtain the list of APIs and catalogs in the current catalog. The list is displayed in the data format of the catalog.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/servicecatalogs/{{catalog_id}}/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --catalog_id
    required    string    path    Catalog ID
  --limit
    optional    integer    query    Number of records to be queried, that is, Y records to be queried.
  --offset
    optional    integer    query    Query start coordinate, that is, skipping the first X records.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListAllCatalogList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListAllCatalogList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "catalog_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListAllCatalogList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records that match the query conditions
  api_catalogs.[N].catalog_id
    string    Catalog ID
  api_catalogs.[N].pid
    string    Parent catalog ID
  api_catalogs.[N].name
    string    Name
  api_catalogs.[N].description
    string    Catalog description
  api_catalogs.[N].api_catalog_type
    string    Catalog type
  api_catalogs.[N].create_time
    integer    Creation time
  api_catalogs.[N].create_user
    string    Creator
  api_catalogs.[N].update_time
    integer    Update time
  api_catalogs.[N].update_user
    string    User who performs an update
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_catalogs": [
    {
      "api_catalog_type": "CATALOG",
      "catalog_id": "2847131b4d5a26c5bd4bfd9d8f63f577",
      "create_time": 1578284788000,
      "create_user": "Tom",
      "description": "this is a demo",
      "name": "demo",
      "pid": "8c9850726a1ee050be2b67e43c688870",
      "update_time": 1578284788000,
      "update_user": "Tom"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
