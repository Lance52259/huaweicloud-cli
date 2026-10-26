# ListFlowStatistic

This API is used to query traffic log statistics.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/flow-statistic`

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
  --item
    required    string    query    **Definition**
    Aggregation type.
    **Constraints**
    N/A
    **Range**
    **src_ip**: source IP address
    **dst_ip**: destination IP address
    **dst_port**: destination port
    **protocol**: protocol
    **dst_host**: destination domain name
    **app**: application
    **dst_region_name**: destination region
    **src_region_name**: source region
    **risk_ip**: unsafe IP address
    **risk_host**: unsafe domain name
    **open_port**: open port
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
  --range
    optional    integer    query    **Definition**
    Time range.
    **Constraints**
    N/A
    **Range**
    **0** (last hour), **1** (last day), or **2** (last seven days)
    **Default Value**
    N/A
  --size
    optional    integer    query    **Definition**
    Number of aggregated records.
    **Constraints**
    N/A
    **Range**
    0 to 10
    **Default Value**
    5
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

Run `hcloud CFW ListFlowStatistic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListFlowStatistic --skeleton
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
    "item": "value",
    "log_type": "value",
    "range": 1,
    "size": 1,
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
hcloud CFW ListFlowStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.records.[N].apps.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.records.[N].apps.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.records.[N].apps.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.records.[N].associate_instance_type
    string    **Definition**
    Associated asset type.
    **Range**
    N/A
  data.records.[N].device_name
    string    **Definition**
    Associated asset name.
    **Range**
    N/A
  data.records.[N].item
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.records.[N].last_time
    integer    **Definition**
    Last access time.
    **Range**
    N/A
  data.records.[N].agg_start_time
    integer    **Definition**
    Aggregation start time.
    **Range**
    N/A
  data.records.[N].agg_end_time
    integer    **Definition**
    Aggregation end time.
    **Range**
    N/A
  data.records.[N].ports.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.records.[N].ports.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.records.[N].ports.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.records.[N].region
    string    **Definition**
    Region.
    **Range**
    N/A
  data.records.[N].request_byte
    number    **Definition**
    Number of bytes in a request.
    **Range**
    N/A
  data.records.[N].response_byte
    number    **Definition**
    Number of bytes in the response.
    **Range**
    N/A
  data.records.[N].sessions
    integer    **Definition**
    Number of sessions.
    **Range**
    N/A
  data.records.[N].tags
    string    **Definition**
    Tag.
    **Range**
    N/A
  data.records.[N].src_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.records.[N].src_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.records.[N].src_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.records.[N].dst_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.records.[N].dst_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.records.[N].dst_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.records.[N].protocol
    string    **Definition**
    Protocol.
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
        "apps": [
          {
            "key": "HTTP",
            "value": 11
          }
        ],
        "item": "www.test.com",
        "last_time": 1751355533000,
        "ports": [
          {
            "key": "8080",
            "value": 11
          }
        ],
        "request_byte": 5357,
        "response_byte": 4862,
        "sessions": 11
      }
    ],
    "total": 1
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
