# ShowAttackDetail

This API is used to query attack log statistics.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/attack-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    integer    query    **Definition**
    Action.
    **Constraints**
    N/A
    **Range**
    **0**: all
    **1**: block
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
  --item
    required    string    query    **Definition**
    Aggregation type.
    **Constraints**
    N/A
    **Range**
    **src_region_id**: top external attack source regions
    **attack_type**: attack type
    **in_src_ip**: top internal attack source IP addresses
    **out_src_ip**: top external attack source IP addresses
    **dst_port**: top attacked ports
    **dst_ip**: top attacked IP addresses
    **attack_rule**: top attack rules
    **src_ip**: top attack source IP addresses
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
  --value
    required    string    query    **Definition**
    Statistical object.
    **Constraints**
    N/A
    **Range**
    N/A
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

Run `hcloud CFW ShowAttackDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowAttackDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": 1,
    "end_time": 1,
    "fw_instance_id": "value",
    "item": "value",
    "log_type": "value",
    "range": 1,
    "start_time": 1,
    "value": "value",
    "vgw_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ShowAttackDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.app_count
    integer    **Definition**
    Number of applications.
    **Range**
    N/A
  data.attack_rule_count
    integer    **Definition**
    Number of attack rules.
    **Range**
    N/A
  data.attack_type_count
    integer    **Definition**
    Number of attack types.
    **Range**
    N/A
  data.count
    integer    **Definition**
    Number of attacks.
    **Range**
    N/A
  data.dst_ip_count
    integer    **Definition**
    Number of destination IP addresses.
    **Range**
    N/A
  data.dst_port_count
    integer    **Definition**
    Number of attacked ports.
    **Range**
    N/A
  data.end_time
    integer    **Definition**
    End time.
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
  data.records.[N].attack_rule
    string    **Definition**
    Attack rule.
    **Range**
    N/A
  data.records.[N].attack_rule_id
    string    **Definition**
    Attack rule ID.
    **Range**
    N/A
  data.records.[N].attack_type
    string    **Definition**
    Attack type.
    **Range**
    N/A
  data.records.[N].direction
    string    **Definition**
    Attack direction.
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
  data.records.[N].event_time
    integer    **Definition**
    Occurrence time.
    **Range**
    N/A
  data.records.[N].level
    string    **Definition**
    Risk severity.
    **Range**
    N/A
  data.records.[N].protocol
    string    **Definition**
    Protocol.
    **Range**
    N/A
  data.records.[N].source
    string    **Definition**
    Source.
    **Range**
    N/A
  data.records.[N].src_ip
    string    **Definition**
    Source IP address.
    **Range**
    N/A
  data.records.[N].real_ip
    string    **Definition**
    Real IP address.
    **Range**
    N/A
  data.records.[N].tag
    integer    **Definition**
    Tag.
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
    Source city.
    **Range**
    N/A
  data.records.[N].vgw_id
    string    **Definition**
    VGW Id
    **Range**
    N/A
  data.src_ip_count
    integer    **Definition**
    Number of source IP addresses.
    **Range**
    N/A
  data.start_time
    integer    **Definition**
    Start time.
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
    "app_count": 1,
    "attack_rule_count": 1,
    "attack_type_count": 1,
    "count": 1,
    "dst_ip_count": 1,
    "dst_port_count": 1,
    "end_time": 1751014701000,
    "records": [
      {
        "action": "permit",
        "app": "UDP-ANY",
        "attack_rule": "Realtek Jungle SDK Command Injection Vulnerability (CVE-2021-35394)",
        "attack_rule_id": "806310",
        "attack_type": "Vulnerability Exploit Attack",
        "dst_city_id": "Guangzhou",
        "dst_city_name": "Guangzhou",
        "dst_ip": "121.37.223.24",
        "dst_port": 9034,
        "dst_province_id": "GD",
        "dst_province_name": "Guangdong",
        "dst_region_id": "CN",
        "dst_region_name": "China",
        "event_time": 1751014701000,
        "level": "CRITICAL",
        "protocol": "UDP",
        "source": "predefined",
        "src_ip": "92.112.125.103",
        "src_port": 43533,
        "src_region_id": "US",
        "src_region_name": "United States",
        "tag": -1
      }
    ],
    "src_ip_count": 1,
    "start_time": 1751014701000,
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
