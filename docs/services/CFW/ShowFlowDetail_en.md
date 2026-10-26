# ShowFlowDetail

This API is used to query traffic log statistics, for example, the access details of a source IP address.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/flow-detail`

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

Run `hcloud CFW ShowFlowDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowFlowDetail --skeleton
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
hcloud CFW ShowFlowDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.app_count
    integer    **Definition**
    Application statistics.
    **Range**
    N/A
  data.bytes
    number    **Definition**
    Number of bytes.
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
  data.end_time
    integer    **Definition**
    End time.
    **Range**
    N/A
  data.records.[N].app
    string    **Definition**
    Application.
    **Range**
    N/A
  data.records.[N].bytes
    number    **Definition**
    Number of bytes.
    **Range**
    N/A
  data.records.[N].dst_associate_instance_type
    string    **Definition**
    Asset type associated with the destination IP address.
    **Range**
    N/A
  data.records.[N].dst_device_name
    string    **Definition**
    Asset name associated with the destination IP address.
    **Range**
    N/A
  data.records.[N].dst_ip
    string    **Definition**
    Destination IP address.
    **Range**
    N/A
  data.records.[N].dst_port
    string    **Definition**
    Destination port.
    **Range**
    N/A
  data.records.[N].dst_host
    string    **Definition**
    Destination domain name.
    **Range**
    N/A
  data.records.[N].dst_region_id
    string    **Definition**
    Destination region ID.
    **Range**
    N/A
  data.records.[N].dst_region_name
    string    **Definition**
    Destination region.
    **Range**
    N/A
  data.records.[N].end_time
    integer    **Definition**
    End time.
    **Range**
    N/A
  data.records.[N].protocol
    string    **Definition**
    Protocol.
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
  data.records.[N].src_associate_instance_type
    string    **Definition**
    Asset type associated with the source IP address.
    **Range**
    N/A
  data.records.[N].src_device_name
    string    **Definition**
    Asset name associated with the source IP address.
    **Range**
    N/A
  data.records.[N].src_ip
    string    **Definition**
    Source IP address.
    **Range**
    N/A
  data.records.[N].src_region_id
    string    **Definition**
    Source region ID.
    **Range**
    N/A
  data.records.[N].src_region_name
    string    **Definition**
    Source region.
    **Range**
    N/A
  data.records.[N].start_time
    integer    **Definition**
    Session start time.
    **Range**
    N/A
  data.request_byte
    number    **Definition**
    Number of bytes in a request.
    **Range**
    N/A
  data.response_byte
    number    **Definition**
    Number of bytes in the response.
    **Range**
    N/A
  data.sessions
    integer    **Definition**
    Number of sessions.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "app_count": 1,
    "bytes": 10219,
    "dst_port_count": 1,
    "end_time": 1751355533000,
    "records": [
      {
        "app": "HTTP",
        "bytes": 10219,
        "dst_ip": "100.93.12.160",
        "dst_port": "8080",
        "end_time": 1751355533000,
        "protocol": "TCP",
        "request_byte": 5357,
        "response_byte": 4862,
        "sessions": 11,
        "src_associate_instance_type": "PORT",
        "src_device_name": "ecs_172",
        "src_ip": "100.93.2.30",
        "start_time": 1751355362000
      }
    ],
    "request_byte": 5357,
    "response_byte": 4862,
    "sessions": 11,
    "src_ip_count": 1,
    "start_time": 1751355362000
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
