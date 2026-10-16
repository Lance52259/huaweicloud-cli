# CreateRecordingRule

This API is used to create a recording rule for a Prometheus instance.

- Service: AOM (AOM)
- API Version: v2
- Request: `POST /v1/{{project_id}}/{{prometheus_instance}}/aom/api/v1/rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --prometheus_instance
    required    string    path    Prometheus instance ID.
  --recording_rule
    required    string    body    Recording rule.
    Details of the recording rule to be created. The following sub-parameters are supported:
    - groups: rule group. You can set multiple rule groups in one **RecordingRule.yaml** file.
    - name: rule group name. Each rule group name must be unique.
    - interval: execution interval of a rule group. The default value is **60s**. (Optional)
    - rules: rules. A rule group can contain multiple rules.
    - record: rule name. Each recording rule name must comply with [Prometheus metric name specifications](https://prometheus.io/docs/concepts/data_model/#metric-names-and-labels).
    - expr: calculation expression. It is used to calculate metric values. The calculation expression must comply with [PromQL](https://prometheus.io/docs/prometheus/latest/querying/basics/).
    - labels: metric label. Each label must comply with [Prometheus metric label specifications](https://prometheus.io/docs/concepts/data_model/#metric-names-and-labels). (Optional)
```

## Examples

```bash
hcloud AOM CreateRecordingRule/v2 --cli-profile=profileName --project_id=value --prometheus_instance=value --recording_rule=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 204) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 204)

```json
""
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AOM.5001019",
  "error_msg": "recording rule exist for the prometheus instance"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
