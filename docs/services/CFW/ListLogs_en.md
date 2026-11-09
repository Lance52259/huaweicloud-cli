# ListLogs

This API is used to query firewall logs.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --end_time
    required    integer    body    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --limit
    required    integer    body    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --log_type
    required    string    body    **Definition**
    Log type.
    **Constraints**
    N/A
    **Range**
    **internet** (north-south logs), **nat** (NAT logs), **vpc** (east-west logs), or **vgw** (VGW logs)
    **Default Value**
    N/A
  --start_time
    required    integer    body    **Definition**
    Start time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Log type.
    **Constraints**
    N/A
    **Range**
    **attack** (attack logs), **acl** (access control logs), **flow** (traffic logs), or **url** (URL logs)
    **Default Value**
    N/A
  --filters.[N].field
    optional    string    body    **Definition**
    Log field, for example, **src_ip**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --filters.[N].operator
    optional    string    body    **Definition**
    Operator.
    **Constraints**
    N/A
    **Range**
    **equal**
    **not_equal**
    **contain**
    **starts_with**
    **Default Value**
    N/A
  --filters.[N].values.[N]
    optional    array<string>    body    **Definition**
    Value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --log_id
    optional    string    body    **Definition**
    Document ID.
    **Constraints**
    The first page is empty, and other pages are not empty.
    **Range**
    log_id of the last record obtained in the last query.
    **Default Value**
    N/A
  --next_date
    optional    integer    body    **Definition**
    Next date.
    **Constraints**
    The first page is empty, and other pages are not empty.
    **Range**
    For a traffic log query, it indicates the **end_time** of the last record obtained in the last query.
    **Default Value**
    N/A
  --offset
    optional    integer    body    **Definition**
    Offset.
    **Constraints**
    The first page is empty, and other pages are not empty.
    **Range**
    Offset relative to the previous page.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1742442512000,
    "filters": [
      {
        "field": "protocol",
        "operator": "equals",
        "values": [
          {}
        ]
      }
    ],
    "limit": 10,
    "log_id": "string",
    "log_type": "internet",
    "next_date": 0,
    "offset": 0,
    "start_time": 1742442512000,
    "type": "attack"
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**
    Number of records.
    **Range**
    N/A
  data.records.[N].app
    string    **Definition**
    Application.
    **Range**
    N/A
  data.records.[N].bytes
    number    **Definition**
    Number of bytes in a stream. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].direction
    string    **Definition**
    Session direction.
    **Range**
    **out2in**: inbound access
    **in2out**: outbound access
  data.records.[N].dst_host
    string    **Definition**
    Number of bytes in a stream. It can be found in access control logs and traffic logs.
    **Range**
    Destination website.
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
  data.records.[N].end_time
    integer    **Definition**
    Session end time. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].log_id
    string    **Definition**
    Log ID, which is used for pagination query.
    **Range**
    N/A
  data.records.[N].packets
    number    **Definition**
    Number of packets in a stream. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].protocol
    string    **Definition**
    Protocol.
    **Range**
    N/A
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
  data.records.[N].start_time
    integer    **Definition**
    Session start time. It is a traffic log field.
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
    Virtual gateway ID.
    **Range**
    N/A
  data.records.[N].sctp_verification_tag
    integer    **Definition**
    SCTP verification tag. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].sctp_is_handshake_flow
    string    **Definition**
    SCTP handshake flow. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].qos_rule_id
    string    **Definition**
    QoS rule ID. It can be found in traffic logs and access control logs.
    **Range**
    N/A
  data.records.[N].qos_rule_name
    string    **Definition**
    QoS rule name. It can be found in traffic logs and access control logs.
    **Range**
    N/A
  data.records.[N].qos_channel_id
    string    **Definition**
    QoS channel ID. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].qos_channel_name
    string    **Definition**
    QoS channel name. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].qos_drop_packets
    number    **Definition**
    Number of discarded QoS packets. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].qos_drop_bytes
    number    **Definition**
    Number of discarded QoS bytes. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].qos_rule_type
    integer    **Definition**
    QoS rule type. It can be found in traffic logs and access control logs.
    **Range**
    N/A
  data.records.[N].qos_channel_type
    integer    **Definition**
    QoS channel type. It is a traffic log field.
    **Range**
    N/A
  data.records.[N].action
    string    **Definition**
    Action. It can be found in traffic logs, access control logs, and URL logs.
    **Range**
    N/A
  data.records.[N].url
    string    **Definition**
    URL. It is a URL log field.
    **Range**
    N/A
  data.records.[N].hit_time
    integer    **Definition**
    Hit time. It can be found in traffic logs and URL logs.
    **Range**
    N/A
  data.records.[N].rule_id
    string    **Definition**
    Rule ID. It can be found in traffic logs and URL logs.
    **Range**
    N/A
  data.records.[N].rule_name
    string    **Definition**
    Rule name. It can be found in traffic logs and URL logs.
    **Range**
    N/A
  data.records.[N].rule_type
    integer    **Definition**
    Rule type. It can be found in traffic logs and URL logs.
    **Range**
    N/A
  data.records.[N].attack_rule
    string    **Definition**
    Rule type. It is an attack log field.
    **Range**
    N/A
  data.records.[N].attack_rule_id
    string    **Definition**
    Attack rule ID. It is an attack log field.
    **Range**
    N/A
  data.records.[N].attack_type
    string    **Definition**
    Attack type. It is an attack log field.
    **Range**
    N/A
  data.records.[N].event_time
    integer    **Definition**
    Event time. It is an attack log field.
    **Range**
    N/A
  data.records.[N].level
    string    **Definition**
    Attack level. It is an attack log field.
    **Range**
    N/A
  data.records.[N].packet
    string    **Definition**
    Rule payload. It is an attack log field.
    **Range**
    N/A
  data.records.[N].source
    string    **Definition**
    Attack source. It is an attack log field.
    **Range**
    N/A
  data.records.[N].real_ip
    string    **Definition**
    Real IP address. It is an attack log field.
    **Range**
    N/A
  data.records.[N].tag
    integer    **Definition**
    Tag type. It is an attack log field.
    **Range**
    **1**: WAF back-to-source IP address
  data.total
    integer    **Definition**
    Total number of records.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 1000,
    "records": [
      {
        "app": "DNS",
        "bytes": 87,
        "direction": "in2out",
        "dst_ip": "100.85.219.117",
        "dst_port": 53,
        "end_time": 1751963431000,
        "log_id": "73861",
        "packets": 1,
        "protocol": "UDP",
        "src_ip": "100.93.2.30",
        "src_port": 55637,
        "start_time": 1751963369000
      }
    ],
    "total": 1
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
