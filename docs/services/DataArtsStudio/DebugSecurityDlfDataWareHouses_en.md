# DebugSecurityDlfDataWareHouses

This API is used to test the connectivity of a DataArts Factory data connection that supports fine-grained authentication.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/fgac/dlf/datawarehouses/{{dw_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --dw_id
    required    string    path    Data connection ID. For details about how to obtain it, see [Querying DataArts Factory Data Connections That Support Fine-grained Authentication](ListSecurityDlfDataWareHouses.xml).
```

## Examples

```bash
hcloud DataArtsStudio DebugSecurityDlfDataWareHouses --cli-profile=profileName --project_id=value --workspace=value --dw_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
