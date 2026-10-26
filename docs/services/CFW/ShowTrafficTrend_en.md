# ShowTrafficTrend

This API is used to query the traffic trends, including north-south, east-west, and EIP traffic trends.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/traffic-trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agg_type
    required    string    query    **Definition**
    Aggregation type.
    **Constraints**
    N/A
    **Range**
    **avg** (average) or **max** (maximum value)
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --log_type
    required    string    query    **Definition**
    Log type.
    **Constraints**
    N/A
    **Range**
    **internet** (north-south logs), **nat** (NAT logs), **vpc** (east-west logs), or **vgw** (VGW logs)
    **Default Value**
    N/A
  --end_time
    optional    integer    query    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --ip
    optional    array<string>    query    **Definition**
    IP address list, which is used to check the traffic trend of IP addresses.
    **Constraints**
    N/A
    **Range**
    IP address.
    **Default Value**
    N/A
  --range
    optional    integer    query    **Definition**
    Time range.
    **Constraints**
    N/A
    **Range**
    **0** (last hour), **1** (last day), or **2** (last seven days)
    **Default Value**
    N/A
  --start_time
    optional    integer    query    **Definition**
    Start time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --vgw_id
    optional    array<string>    query    **Definition**
    VGW ID
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ShowTrafficTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowTrafficTrend --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agg_type": "value",
    "end_time": 1,
    "fw_instance_id": "value",
    "ip": [
      "value1"
    ],
    "log_type": "value",
    "range": 1,
    "start_time": 1,
    "vgw_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ShowTrafficTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].agg_time
    integer    **Definition**
    Aggregation time point.
    **Range**
    N/A
  data.[N].bps
    number    **Definition**
    bps
    **Range**
    N/A
  data.[N].in_bps
    number    **Definition**
    Inbound bps.
    **Range**
    N/A
  data.[N].out_bps
    number    **Definition**
    Outbound bps.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "agg_time": 1750299480000,
      "bps": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200007",
  "error_msg": "Incorrect time range."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
