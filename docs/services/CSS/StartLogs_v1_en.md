# StartLogs

This interface is used to enable or disable the log backup or log collection function for the cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/open`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose log function you want to enable.
  --action
    optional    string    query    Action supports two types: base_log_collect and real_time_log_collect. Base is the previous history capability, and real_time is the real-time collection capability. By default, base is not passed, which is compatible with previous logic.
  --agency
    optional    string    body    Agency name. You can create an agency to allow CSS to call other cloud services.
  --auto_enable
    optional    boolean    body    Automatic backup is enabled for cluster logs.
  --index_prefix
    optional    string    body    Index prefix for saving logs. Required when action is equal to real_time_log_collect
  --keep_days
    optional    integer    body    Log saving time. Required when action is equal to real_time_log_collect
  --log_base_path
    optional    string    body    Storage path of backed up logs in the OBS bucket.
  --log_bucket
    optional    string    body    Name of the OBS bucket for storing logs.
  --period
    optional    string    body    Cluster log backup start time.
  --target_cluster_id
    optional    string    body    The target cluster to save the logs to. Required when action is equal to real_time_log_collect
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS StartLogs/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS StartLogs/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency": "css_obs_agency",
    "auto_enable": true,
    "index_prefix": "css-log",
    "keep_days": 7,
    "log_base_path": "css/log",
    "log_bucket": "000-words",
    "period": "string",
    "target_cluster_id": "4f3deec3-efa8-4598-bf91-560aad1377a3"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS StartLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
