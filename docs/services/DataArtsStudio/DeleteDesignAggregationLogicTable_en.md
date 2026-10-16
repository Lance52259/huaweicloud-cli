# DeleteDesignAggregationLogicTable

You can delete summary tables in batches. Only tables in the Draft, Offline, or Rejected state can be deleted.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/design/aggregation-logic-tables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --ids.[N]
    required    array<string>    body    ID list, which is a string
  --del_types
    optional    string    body    Deletion type.
    Enumerated values:
      - **PHYSICAL_TABLE**: whether to delete physical database tables. This parameter is valid only for tables that can be materialized. (If this parameter is set, physical database tables are deleted.)
```

## Examples

1. Run `hcloud DataArtsStudio DeleteDesignAggregationLogicTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio DeleteDesignAggregationLogicTable --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "del_types": "value",
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio DeleteDesignAggregationLogicTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value
    integer    Number of successfully deleted objects
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": 1
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
