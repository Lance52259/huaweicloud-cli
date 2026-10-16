# ExportTopRiskInstances

Exporting the list of risk instances. The maximum query interval is one day.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/top-risk`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --datastore_type
    required    string    query    Datastore type
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
  --metric_code
    optional    string    query    metric code
  --num
    optional    integer    query    The number of return instances.
```

## Examples

1. Run `hcloud DAS ExportTopRiskInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportTopRiskInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "end_at": 1,
    "metric_code": "value",
    "num": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ExportTopRiskInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  top_risk_info.[N].instance_id
    string    Instance ID
  top_risk_info.[N].instance_name
    string    Instance name
  top_risk_info.[N].node_id
    string    Node ID
  top_risk_info.[N].metric_names.[N]
    array<string>    Metric name list
  top_risk_info.[N].metric_values.[N]
    array<number>    Metric value list. The unit is %.
  total_count
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_risk_info": [
    {
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "instance_name": "rds-sql",
      "metric_names": [],
      "metric_values": [],
      "node_id": "1a6bf163753d4c9b925b7d402c001a2eno01"
    },
    {
      "instance_id": "3d180b532b6146eb91ec48ba4267b765in01",
      "instance_name": "rds-acc1",
      "metric_names": [],
      "metric_values": [],
      "node_id": "fd340a4c1d9046ffb5c7e8c2b939e34ano01"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
