# DeleteScript

Delete job scripts: Customized scripts.

- Service: COC (COC)
- API Version: v1
- Request: `DELETE /v1/job/scripts/{{script_uuid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --script_uuid
    required    string    path    Script UUID.
```

## Examples

1. Run `hcloud COC DeleteScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC DeleteScript --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "script_uuid": "value"
  }
}
```

```bash
hcloud COC DeleteScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    UUID of the deleted script.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "SC2023102521413701c4a8a62"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "COC.00040701",
  "error_msg": "error_msg"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
