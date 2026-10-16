# ExportInstanceListNew

Export instance list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instance/export-instance-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_group
    required    string    body    Database engine type
  --engine_type
    required    string    body    Database engine type
  --instance_status
    required    string    body    Instance status
  --metric_names.[N]
    optional    array<string>    body    Metric name
  --order_value
    optional    string    body    Order value
```

## Examples

1. Run `hcloud DAS ExportInstanceListNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportInstanceListNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_group": "value",
    "engine_type": "value",
    "instance_status": "value",
    "metric_names": [
      {}
    ],
    "order_value": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExportInstanceListNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  instance_infos.[N].instance_id
    string    Instance ID
  instance_infos.[N].instance_name
    string    Instance name
  instance_infos.[N].instance_status
    string    Instance status
  instance_infos.[N].metrics.{*}
    number    additional properties
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
