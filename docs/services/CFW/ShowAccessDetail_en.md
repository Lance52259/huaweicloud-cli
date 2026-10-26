# ShowAccessDetail

This API is used to query details about access control statistics.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/top-access-detail`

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
    **top_deny_rule**: the blocking rule that was hit
    **dst_ip**: blocked destination IP address
    **src_ip**: blocked source IP address
    **dst_port**: blocked port
    **dst_region**: blocked destination region
    **src_region**: blocked source region
    **Default Value**
    N/A
  --item_id
    required    string    query    **Definition**
    Aggregated object.
    **Constraints**
    N/A
    **Range**
    N/A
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
  --log_type
    optional    string    query    **Definition**
    Log type.
    **Constraints**
    N/A
    **Range**
    **internet** (north-south logs), **nat** (NAT logs), **vpc** (east-west logs), or **vgw** (VGW logs)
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

Run `hcloud CFW ShowAccessDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowAccessDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "direction": "value",
    "end_time": 1,
    "fw_instance_id": "value",
    "item": "value",
    "item_id": "value",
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
hcloud CFW ShowAccessDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.all_session_count
    integer    **Definition**
    Total number of sessions.
    **Range**
    N/A
  data.session_count
    integer    **Definition**
    Number of sessions.
    **Range**
    N/A
  data.dst_ip_count
    integer    **Definition**
    Number of destination IP addresses.
    **Range**
    N/A
  data.dst_port_count
    integer    **Definition**
    Number of destination ports.
    **Range**
    N/A
  data.hit_count
    integer    **Definition**
    Number of hits.
    **Range**
    N/A
  data.protocol_count
    integer    **Definition**
    Number of protocols.
    **Range**
    N/A
  data.recent_end_time
    integer    **Definition**
    End time.
    **Range**
    N/A
  data.recent_start_time
    integer    **Definition**
    Start time.
    **Range**
    N/A
  data.record_total
    integer    **Definition**
    Number of records.
    **Range**
    N/A
  data.records.[N].action
    string    **Definition**
    Action.
    **Range**
    N/A
  data.records.[N].app
    string    **Definition**
    Application.
    **Range**
    N/A
  data.records.[N].url
    string    -
  data.records.[N].dst_host
    string    **Definition**
    Destination domain name.
    **Range**
    N/A
  data.records.[N].dst_ip
    string    **Definition**
    Destination IP address.
    **Range**
    N/A
  data.records.[N].dst_port
    integer    **Definition**
    Destination port.
    **Range**
    N/A
  data.records.[N].dst_region_id
    string    **Definition**
    Destination region ID.
    **Range**
    N/A
  data.records.[N].dst_region_name
    string    **Definition**
    Destination region name.
    **Range**
    N/A
  data.records.[N].dst_province_id
    string    **Definition**
    Destination province ID.
    **Range**
    N/A
  data.records.[N].dst_province_name
    string    **Definition**
    Destination province name.
    **Range**
    N/A
  data.records.[N].dst_city_id
    string    **Definition**
    Destination city ID.
    **Range**
    N/A
  data.records.[N].dst_city_name
    string    **Definition**
    Destination city name.
    **Range**
    N/A
  data.records.[N].hit_time
    integer    **Definition**
    Hit time.
    **Range**
    N/A
  data.records.[N].log_id
    string    -
  data.records.[N].protocol
    string    **Definition**
    Protocol.
    **Range**
    N/A
  data.records.[N].rule_id
    string    **Definition**
    Rule ID.
    **Range**
    N/A
  data.records.[N].rule_name
    string    **Definition**
    Rule name.
    **Range**
    N/A
  data.records.[N].rule_type
    integer    -
  data.records.[N].src_ip
    string    **Definition**
    Source IP address.
    **Range**
    N/A
  data.records.[N].src_port
    integer    **Definition**
    Source port.
    **Range**
    N/A
  data.records.[N].src_region_id
    string    **Definition**
    Source region ID.
    **Range**
    N/A
  data.records.[N].src_region_name
    string    **Definition**
    Source region name.
    **Range**
    N/A
  data.records.[N].src_province_id
    string    **Definition**
    Source province ID.
    **Range**
    N/A
  data.records.[N].src_province_name
    string    **Definition**
    Source province name.
    **Range**
    N/A
  data.records.[N].src_city_id
    string    **Definition**
    Source city ID.
    **Range**
    N/A
  data.records.[N].src_city_name
    string    **Definition**
    Source city name.
    **Range**
    N/A
  data.records.[N].vgw_id
    string    **Definition**
    VGW ID.
    **Range**
    N/A
  data.records.[N].qos_rule_id
    string    -
  data.records.[N].qos_rule_name
    string    -
  data.records.[N].qos_rule_type
    integer    -
  data.rule_hit_count
    integer    **Definition**
    Number of hit rules.
    **Range**
    N/A
  data.src_ip_count
    integer    **Definition**
    Number of source IP addresses.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "dst_ip_count": 1,
    "dst_port_count": 1,
    "hit_count": 3,
    "protocol_count": 1,
    "recent_end_time": 1751545553000,
    "recent_start_time": 1751545469000,
    "record_total": 3,
    "records": [
      {
        "action": "deny",
        "app": "HTTP",
        "dst_city_id": "Foshan",
        "dst_city_name": "Foshan",
        "dst_ip": "59.39.0.152",
        "dst_port": 80,
        "dst_province_id": "GD",
        "dst_province_name": "Guangdong",
        "dst_region_id": "CN",
        "dst_region_name": "China",
        "hit_time": 1751545498000,
        "protocol": "TCP",
        "rule_id": "1ceb7988-b11b-4f1e-b7f1-1a807e9e89f3",
        "rule_name": "deny",
        "src_city_id": "Guangzhou",
        "src_city_name": "Guangzhou",
        "src_ip": "121.37.223.24",
        "src_port": 39948,
        "src_province_id": "GD",
        "src_province_name": "Guangdong",
        "src_region_id": "CN",
        "src_region_name": "China"
      }
    ],
    "rule_hit_count": 1,
    "src_ip_count": 1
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
