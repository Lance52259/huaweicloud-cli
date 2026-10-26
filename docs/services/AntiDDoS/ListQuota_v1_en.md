# ListQuota

Query quota

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/antiddos/quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud AntiDDoS ListQuota/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ddos_quota.current
    integer    -
  ddos_quota.quota
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ddos_quota": {
    "current": 0,
    "quota": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
