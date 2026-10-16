# ShowTagStatus

Query cluster default tag status

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/tags/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
```

## Examples

```bash
hcloud MRS ShowTagStatus/v2 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "default_tags_enable": "true",
  "status": "succeed"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MRS.00000000",
  "error_msg": "Query tag failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
