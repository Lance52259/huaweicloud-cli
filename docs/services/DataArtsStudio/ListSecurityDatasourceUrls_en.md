# ListSecurityDatasourceUrls

This API is used to query URLs.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-sets/datasource/urls`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DataArtsStudio ListSecurityDatasourceUrls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityDatasourceUrls --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DataArtsStudio ListSecurityDatasourceUrls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
