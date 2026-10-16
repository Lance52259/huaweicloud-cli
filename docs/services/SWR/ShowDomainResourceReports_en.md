# ShowDomainResourceReports

Querying Tenant Resource Statistics

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/reports/{{resource_type}}/{{frequency}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --frequency
    required    string    path    Frequency type.
  --resource_type
    required    string    path    Resource type.
```

## Examples

```bash
hcloud SWR ShowDomainResourceReports --cli-profile=profileName --frequency=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].date
    string    Time point.
  [N].value
    number    Statistics.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "date": "2024-09-01",
    "value": 0
  },
  {
    "date": "2024-09-02",
    "value": 0
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
