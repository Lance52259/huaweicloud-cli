# ShowFlowTrend

This API is used to query the session trend.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/flow-trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --asset_type
    optional    string    query    **Definition**
    IP type.
    **Constraints**
    N/A
    **Range**
    **public**: EIP
    **private**: private IP address
    open_port
    **Default Value**
    N/A
  --direction
    optional    string    query    **Definition**
    Session direction.
    **Constraints**
    N/A
    **Range**
    **in2out** (outbound) or **out2in** (inbound)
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
    optional    array<string>    query    ips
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
  --vpc
    optional    array<string>    query    vpcs
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ShowFlowTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowFlowTrend --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_type": "value",
    "direction": "value",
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
    ],
    "vpc": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ShowFlowTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.records.[N].agg_time
    integer    **Definition**
    Aggregation time point.
    **Range**
    N/A
  data.records.[N].in_bps
    number    **Definition**
    Inbound bps.
    **Range**
    N/A
  data.records.[N].out_bps
    number    **Definition**
    Outbound bps.
    **Range**
    N/A
  data.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "records": [
      {
        "agg_time": 1751522040000,
        "in_bps": 0,
        "out_bps": 0
      }
    ],
    "total": 60
  }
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
