# ShowIntelligentDiagnosisAbnormalCountOfInstances

This API is used to query abnormal instances by each metric.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/diagnosis-instance-count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
```

## Examples

```bash
hcloud GaussDB ShowIntelligentDiagnosisAbnormalCountOfInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  diagnosis_info.[N].metric_name
    string    Metric name.
  diagnosis_info.[N].count
    integer    Number of instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "diagnosis_info": [
    {
      "count": 8,
      "metric_name": "high_pressure"
    },
    {
      "count": 0,
      "metric_name": "insufficient_capacity"
    },
    {
      "count": 0,
      "metric_name": "slow_sql_frequency"
    },
    {
      "count": 0,
      "metric_name": "mem_overrun"
    },
    {
      "count": 0,
      "metric_name": "connections_exceed"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
