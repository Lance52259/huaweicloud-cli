# ShowStatusService

This API is used to monitor the CPCS service status.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/service/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    optional    string    query    Application ID, which is a null string by default. By default, all applications are queried.
  --cluster_id
    optional    string    query    Cluster ID, which is a null string by default. By default, all clusters are queried.
  --filter
    optional    string    query    Statistical type. The default value is **min**, indicating that the minimum value in the statistical period is used.
  --from
    optional    integer    query    Timestamp when the query starts, in ms. The default value is **0**, indicating that the query started three days ago.
  --instance_id
    optional    string    query    Cluster ID, which is a null string by default. By default, all clusters are queried.
  --period
    optional    integer    query    Statistical period. The default value is **0**, which indicates 5 minutes.
  --server_type
    optional    string    query    Service type, which is a null string by default. All service types are queried by default.
  --to
    optional    integer    query    Timestamp when the query ends, in ms. The default value is **0**, indicating that the query ends at the current time.
```

## Examples

1. Run `hcloud CPCS ShowStatusService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowStatusService --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "cluster_id": "value",
    "filter": "value",
    "from": 1,
    "instance_id": "value",
    "period": 1,
    "server_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CPCS ShowStatusService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    Resource name.
  server_list.[N].server_type
    string    Service type.
  server_list.[N].app_list.[N]
    array<string>    Application list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metric_name": "Service calling status.",
  "server_list": [
    {
      "app_list": [
        {
          "app_id": "609e2dca2a184dfda1e733f3749963f5",
          "app_name": "12",
          "average_value": 0,
          "fail_rate": 0,
          "status": "UNUSED",
          "success_count": 0,
          "success_rate": 0,
          "total_count": 0,
          "total_value": 0
        }
      ],
      "server_type": "ENCRYPT_DECRYPT"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
