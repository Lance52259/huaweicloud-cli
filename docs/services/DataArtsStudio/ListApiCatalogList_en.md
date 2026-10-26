# ListApiCatalogList

This API is used to obtain the list of APIs in a catalog.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/servicecatalogs/{{catalog_id}}/apis`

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

Run `hcloud DataArtsStudio ListApiCatalogList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListApiCatalogList --skeleton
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
hcloud DataArtsStudio ListApiCatalogList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of APIs
  apis.[N].id
    string    API ID
  apis.[N].name
    string    API name
  apis.[N].group_id
    string    API group ID of the shared version API
  apis.[N].description
    string    API description
  apis.[N].status
    string    API status of the shared version API
  apis.[N].debug_status
    string    API debugging status of the shared version API
  apis.[N].publish_messages.[N].id
    string    Publish ID
  apis.[N].publish_messages.[N].api_id
    string    API ID
  apis.[N].publish_messages.[N].instance_id
    string    Cluster ID
  apis.[N].publish_messages.[N].instance_name
    string    Cluster name
  apis.[N].publish_messages.[N].api_status
    string    API status
  apis.[N].publish_messages.[N].api_debug
    string    API debugging status
  apis.[N].type
    string    API type
  apis.[N].manager
    string    API reviewer
  apis.[N].create_user
    string    API creator
  apis.[N].create_time
    integer    API creation time
  apis.[N].authorization_status
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "create_time": 1579162215000,
      "debug_status": "API_DEBUG_WAITING",
      "id": "fd0beac79418d65e3b3ed24a6e33b24b",
      "manager": "admin",
      "name": "testApi",
      "status": "API_STATUS_CREATED",
      "type": null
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
