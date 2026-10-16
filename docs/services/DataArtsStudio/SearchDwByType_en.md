# SearchDwByType

This API is used to obtain data connection information of a specified type.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/atlas/data-warehouses`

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
  --dw_type
    required    string    query    Data connection type.
  --force_refresh
    optional    boolean    query    Indicates whether to query the latest.
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    limit
```

## Examples

1. Run `hcloud DataArtsStudio SearchDwByType --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio SearchDwByType --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dw_type": "value",
    "force_refresh": true,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio SearchDwByType --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value.[N].dw_name
    string    Name of a data connection.
  data.value.[N].dw_id
    string    Data connection ID.
  data.value.[N].display_name
    string    Data connection name, which adapts to the existing implementation.
  data.value.[N].dw_type
    string    Data connection type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": [
      {
        "display_name": "string",
        "dw_id": "string",
        "dw_name": "string",
        "dw_type": "string"
      }
    ]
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
