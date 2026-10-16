# QueryFCServerStatistics

Count the number of ECSs in a project.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/statistics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    query    Indicates a Cloud Resource Pool ID.
  --project_id
    required    string    query    Indicates a Cloud Resource project ID.
```

## Examples

```bash
hcloud ManageOneSCHCS QueryFCServerStatistics --cli-profile=profileName --cloud_infra_id=value --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1
}
```

## Common Error Codes

No built-in error code data for this service.
