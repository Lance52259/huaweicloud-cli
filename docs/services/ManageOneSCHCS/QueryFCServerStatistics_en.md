# QueryFCServerStatistics

Count the number of ECSs in a project.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/statistics`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1
}
```

## Common Error Codes

No built-in error code data for this service.
