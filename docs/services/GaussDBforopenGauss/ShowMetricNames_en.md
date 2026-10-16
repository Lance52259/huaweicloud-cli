# ShowMetricNames

This API is used to query metrics of a metric group.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/metric-name`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --group_name
    required    string    query    **Definition**:
    Metric group name.
    **Constraints**:
    N/A
    **Range**:
    - CPUMEMORY：CPU/memory.
    - IOSTORAGE：I/O storage.
    - NETWORK：network.
    - CONNECTION：connection.
    - TRANSACTION：transaction.
    - LOCK：lock.
    - SYNCSTAT：synchronization status.
    - PROCESSRESOURCE：process resource.
    
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowMetricNames --cli-profile=profileName --project_id=value --group_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_name
    string    **Definition**:
    Metric group name.
    **Range**:
    N/A
  metric_names.[N].metric
    string    **Definition**:
    Metric ID.
    **Range**:
    N/A
  metric_names.[N].name
    string    **Definition**:
    Metric name.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_name": "CPUMEMORY",
  "metric_names": [
    {
      "metric": "rds001_cpu_util",
      "name": "CPU usage"
    },
    {
      "metric": "rds002_mem_util",
      "name": "Memory Usage"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
