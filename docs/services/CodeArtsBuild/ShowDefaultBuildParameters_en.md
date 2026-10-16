# ShowDefaultBuildParameters

Obtaining Default Parameters

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/default-parameters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CodeArtsBuild ShowDefaultBuildParameters --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].name
    string    Parameter definition.
  result.[N].params.[N].name
    string    Parameter metadata.
  result.[N].params.[N].value
    string    Value.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "name": "hudson.model.StringParameterDefinition",
      "params": [
        {
          "name": "name",
          "value": "codeBranch"
        },
        {
          "name": "type",
          "value": "normalparam"
        },
        {
          "name": "defaultValue",
          "value": "master"
        },
        {
          "name": "description",
          "value": "Code branch, predefined parameters"
        },
        {
          "name": "deletion",
          "value": "false"
        },
        {
          "name": "defaults",
          "value": "true"
        }
      ]
    }
  ],
  "status": "success"
}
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
