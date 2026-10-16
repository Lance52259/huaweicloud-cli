# ShowPackageDataDetail

This API is used to obtain package information of the current user.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /devreposerver/v5/data/package`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    optional    string    query    Project ID.
```

## Examples

```bash
hcloud CodeArtsArtifact ShowPackageDataDetail --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Result status
  trace_id
    string    Request id
  result
    object    Returned result of the request. The return value varies according to the API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "delete file success!",
  "status": "success",
  "trace_id": "143006-1700618253925-55"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
