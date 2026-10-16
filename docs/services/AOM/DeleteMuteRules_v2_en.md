# DeleteMuteRules

This API is used to delete a silence rule.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/alert/mute-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N].name
    optional    string    body    Name of the silence rule to be deleted.
```

## Examples

```bash
hcloud AOM DeleteMuteRules/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.08015002",
  "error_msg": "the muteName is not exist",
  "error_type": "PARAM_INVALID",
  "trace_id": ""
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AOM.08001500",
  "error_message": "internal server error",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
