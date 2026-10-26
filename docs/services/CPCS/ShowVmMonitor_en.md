# ShowVmMonitor

This API is used to obtain metrics of cryptographic service instances and VSM instances, such as CPU usage and memory usage.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/vm-monitor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --metric_name
    required    string    query    Metric name, which can be **mem_util**, **cpu_uttl**, or **network_outgoing_bytes_rate_inband**.
  --namespace
    required    string    query    Space from which monitoring data is obtained. The value can be **ECS** or **DHSM**.
  --filter
    optional    string    query    Statistical value type. The default value is **min**, indicating that the minimum value is queried.
  --from
    optional    integer    query    Timestamp when the query starts, in ms. The default value is **0**, indicating that the query started three days ago.
  --instance_id
    optional    string    query    Instance ID, which is a null string by default. By default, all instances are queried.
  --period
    optional    integer    query    Statistical period. The default value is **0**, indicating 5 minutes.
  --to
    optional    integer    query    Timestamp when the query ends, in ms. The default value is **0**, indicating that the query ends at the current time.
  --vsm_id
    optional    string    query    VM ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowVmMonitor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowVmMonitor --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "from": 1,
    "instance_id": "value",
    "metric_name": "value",
    "namespace": "value",
    "period": 1,
    "to": 1,
    "vsm_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowVmMonitor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datapoints.[N].max
    number    Maximum value. If it is not calculated, the default value is **0**.
  datapoints.[N].min
    number    Minimum value. If it is not calculated, the default value is **0**.
  datapoints.[N].average
    number    Average value. If it is not calculated, the default value is **0**.
  datapoints.[N].sum
    number    Total value. If it is not calculated, the default value is **0**.
  datapoints.[N].variance
    number    Variance. If it is not calculated, the default value is **0**.
  datapoints.[N].timestamp
    integer    Timestamp, in ms.
  datapoints.[N].unit
    string    Data unit, for example, % or count.
  metric_name
    string    Metric name, such as **cpu_util**.
  max
    number    Maximum value. If it is not calculated, the default value is **0**.
  average
    number    Average value. If it is not calculated, the default value is **0**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "average": 0,
  "datapoints": [
    {
      "average": 0,
      "max": 0,
      "min": 80,
      "sum": 0,
      "timestamp": 1736933523900,
      "unit": "%",
      "variance": 0
    },
    {
      "average": 0,
      "max": 0,
      "min": 0,
      "sum": 0,
      "timestamp": 1736937123900,
      "unit": "%",
      "variance": 0
    },
    {
      "average": 0,
      "max": 0,
      "min": 0,
      "sum": 0,
      "timestamp": 1737019923900,
      "unit": "%",
      "variance": 0
    }
  ],
  "max": 0,
  "metric_name": "cpu_util"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
