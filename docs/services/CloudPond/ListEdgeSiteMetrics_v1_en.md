# ListEdgeSiteMetrics

This API is used to view resource capacity at an edge site.
- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSite:getMetricData.

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/edge-sites/{{site_id}}/metric-data`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --site_id
    required    string    path    Edge site ID
  --dim
    optional    string    query    Query by specified dimension.
    - site_id: Compute and storage resource capacities queried by site ID
    - flavor: Compute resource usage queried by flavor
    - storage: Usage of each storage type queried
    - flavor_capacity: the predicted number of available instances of each flavor queried
    - storage_pool: Usage of each storage pool queried
```

## Examples

```bash
hcloud CloudPond ListEdgeSiteMetrics/v1 --cli-profile=profileName --domain_id=value --site_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metric_data.[N].name
    string    Metrics.
    - **cpu_used**: Number of used vCPU cores by site ID or flavor.
    - **cpu_available_total**: Total number of vCPU cores available by site_id or flavor.
    - **cpu_total**: Total number of vCPU cores (including the cores reserved for HA) by site ID or flavor.
    - **memory_used**: Used memory by site ID or flavor. The unit is GB.
    - **memory_available_total**: Total memory available by site ID or flavor. The unit is GB.
    - **memory_total**: Total memory (including the memory reserved for HA) by site ID and flavor. The unit is GB.
    - **capacity_used**: Used block storage by site ID or storage type. The unit is GiB.
    - **capacity_available_total**: Total block storage available (storage subscribed by users) by site ID or storage type. The unit is GiB.
    - **capacity_total**: Maximum block storage subscribed (it may be greater than the enabled storage) by site ID or storage type. The unit is GiB.
    - **available**: Number of remaining available racks of corresponding flavor by flavor capacity.
  metric_data.[N].value
    integer    Monitored value.
  metric_data.[N].read_at
    string    Time when the record was last modified.
  metric_data.[N].dimension.name
    string    Dimension name.
  metric_data.[N].dimension.value
    string    Dimension value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metric_data": [
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "cpu_used",
      "read_at": "2022-04-28T08:15:00.428Z",
      "value": 136
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "cpu_total",
      "read_at": "2022-04-28T08:15:00.428Z",
      "value": 184
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "memory_used",
      "read_at": "2022-04-28T08:15:00.428Z",
      "value": 272
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "memory_total",
      "read_at": "2022-04-28T08:15:00.428Z",
      "value": 648
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "capacity_used",
      "read_at": "2022-04-28T08:15:00.501Z",
      "value": 5707
    },
    {
      "dimension": {
        "name": "site_id",
        "value": "7db2702e-4d18-478f-856b-11cbcf5f1dbc"
      },
      "name": "capacity_total",
      "read_at": "2022-04-28T08:15:00.501Z",
      "value": 113090
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
