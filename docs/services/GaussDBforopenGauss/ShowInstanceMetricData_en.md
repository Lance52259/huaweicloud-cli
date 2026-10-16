# ShowInstanceMetricData

This API is used to query metrics of a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/metric-data`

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
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --end_time
    required    string    query    **Definition**:
    End time in timestamp format, for example, 1756975283303.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --metric
    required    string    query    **Definition**:
    Metric ID, which can be obtained by calling the "Querying Metrics of a Metric Group" API. For example, to query the CPU usage, set this parameter value to rds001_cpu_util.
    **Constraints**:
    N/A
  --node_id
    required    string    query    **Definition**:
    Node ID.
    **Constraints**:
    N/A
  --start_time
    required    string    query    **Definition**:
    Start time in timestamp format, for example, 1756971683303.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --component_id
    optional    string    query    **Definition**:
    Component ID, for example, dn_6001.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ShowInstanceMetricData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowInstanceMetricData --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "component_id": "value",
    "end_time": "value",
    "metric": "value",
    "node_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ShowInstanceMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**:
    Instance ID.
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
  metrics.[N].metric
    string    **Definition**:
    Metric ID.
    **Range**:
    N/A
  metrics.[N].type
    string    **Definition**
    Metric type.
    **Range**
    - INSTANCE：instance-level.
    - NODE：node-level.
    - COMPONENT：component-level.
  metrics.[N].unit
    string    **Definition**:
    Metric unit.
    **Range**:
    N/A
  metrics.[N].datapoints.[N].datapoint_name
    string    **Definition**:
    Metric item. It can be instance ID, node name, or component name.
    **Range**:
    N/A
  metrics.[N].datapoints.[N].datapoint_values.[N]
    array<string>    **Definition**:
    Metric value set.
  metrics.[N].timestamps.[N]
    array<string>    **Definition**:
    Timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "f7fb5cda6f134275830e4e3af80788aein14",
  "metrics": [
    {
      "datapoints": [
        {
          "datapoint_name": "f7fb5cda6f134275830e4e3af80788aein14",
          "datapoint_values": [
            0,
            1
          ]
        }
      ],
      "metric": "rds036_deadlocks",
      "timestamps": [
        1699495140000,
        1699495200000
      ],
      "type": "INSTANCE",
      "unit": "Count"
    },
    {
      "datapoints": [
        {
          "datapoint_name": "node_01",
          "datapoint_values": [
            24.29,
            37.81
          ]
        },
        {
          "datapoint_name": "node_02",
          "datapoint_values": [
            18.8,
            17.69
          ]
        }
      ],
      "metric": "rds001_cpu_util",
      "timestamps": [
        1699495140000,
        1699495200000
      ],
      "type": "NODE",
      "unit": "%"
    },
    {
      "datapoints": [
        {
          "datapoint_name": "dn_6001",
          "datapoint_values": [
            1.61,
            1.62
          ]
        },
        {
          "datapoint_name": "dn_6002",
          "datapoint_values": [
            1.64,
            1.66
          ]
        }
      ],
      "metric": "rds008_disk_used_size",
      "timestamps": [
        1699495140000,
        1699495200000
      ],
      "type": "COMPONENT",
      "unit": "GB"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
