# ListSecurityDatasourceUrls

This API is used to query URLs.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-sets/datasource/urls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --cluster_id
    optional    string    query    cluster id
  --datasource_type
    optional    string    query    datasource type,HIVE
  --parent_permission_set_id
    optional    string    query    Parent permission set ID. For details about how to obtain the ID, see [Querying the Permission Set List](ListSecurityPermissionSets.xml).
    Note:
    * If the value is the ID of the parent permission set rather than **0**, the query is performed based on the permissions in the parent permission set.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityDatasourceUrls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityDatasourceUrls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "datasource_type": "value",
    "parent_permission_set_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityDatasourceUrls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of URLs
  urls.[N].name
    string    URL name
  urls.[N].contains
    boolean    Whether the parent permission set contains the permission. Value **true** indicates yes, **false** indicates no, and **null** indicates that this item has not been checked.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "urls": [
    {
      "contains": true,
      "name": "obs:/root/tmp/test"
    }
  ]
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
