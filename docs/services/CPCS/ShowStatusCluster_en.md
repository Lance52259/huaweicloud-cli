# ShowStatusCluster

This API is used to monitor the status of clusters created by CPCS.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/cluster/status`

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

1. Run `hcloud CPCS ShowStatusCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowStatusCluster --skeleton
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
hcloud CPCS ShowStatusCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    Resource name.
  cluster_list.[N]
    array<string>    Cluster list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_list": [
    {
      "average_value": 0,
      "cluster_id": "1f5dc381828240f088c20f197973416e",
      "cluster_name": "test_xx",
      "fail_rate": 1,
      "limit": false,
      "success_count": 0,
      "success_rate": 0,
      "total_count": 1,
      "total_value": 0
    },
    {
      "average_value": 0,
      "cluster_id": "227c92f3b5e849e3bbff50f1b57c2143",
      "cluster_name": "fdsfs",
      "fail_rate": 0,
      "limit": false,
      "success_count": 0,
      "success_rate": 0,
      "total_count": 0,
      "total_value": 0
    }
  ],
  "metric_name": "Cluster health status."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
