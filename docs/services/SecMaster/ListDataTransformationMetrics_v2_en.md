# ListDataTransformationMetrics

This API is used to query data processing overview.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/data-transformations/metrics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ListDataTransformationMetrics/v2 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status.metric.{*}
    integer    Map<String, Integer> that stores integer indicators.
  status.category
    string    Directory status description.
  usage.metric.{*}
    number    Map<String, BigDecimal> that stores high-precision metrics.
  usage.category
    string    Directory status description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": {
    "category": "STATUS",
    "metric": {
      "ENABLED": 5
    }
  },
  "usage": {
    "category": "USAGE",
    "metric": {
      "UNUSED": 196.25,
      "USED": 33.75
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
