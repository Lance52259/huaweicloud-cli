# ShowAvailableInnerSpec

This API is used to query the specifications of the built-in executor.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v2/resource/spec`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --arch
    required    string    query    CPU architecture of the server. x86-64 or arm.
  --project_id
    required    string    query    CodeArts project ID, a combination of 32 digits and lowercase letters.
```

## Examples

```bash
hcloud CodeArtsBuild ShowAvailableInnerSpec --cli-profile=profileName --arch=value --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<string>    **Definition**: 
    Specifications of the built-in executor.
    **Range**: 
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "DEFAULT",
  "2U8G"
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
