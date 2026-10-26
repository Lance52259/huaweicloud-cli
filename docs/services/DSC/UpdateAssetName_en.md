# UpdateAssetName

This API is used to edit a data asset name.

- Service: DSC (DSC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/sdg/asset/{{asset_id}}/name`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_id
    required    string    path    Asset ID
  --name
    optional    string    body    Asset name
```

## Examples

```bash
hcloud DSC UpdateAssetName --cli-profile=profileName --project_id=value --asset_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    Returned message
  status
    string    Return status, for example, '200', '400'.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
