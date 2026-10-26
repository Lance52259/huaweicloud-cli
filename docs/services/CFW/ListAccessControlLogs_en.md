# ListAccessControlLogs

This API is used to query access control logs.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/access-control`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    integer    query    End time, in milliseconds. The value is a timestamp, for example, 1718936272648.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --start_time
    required    integer    query    Start time, in milliseconds. The value is a timestamp, for example, 1718936272648.
  --action
    optional    string    query    Action. Its value can be **permit** or **deny**.
  --app
    optional    string    query    Rule application type. Its value can be **HTTP**, **HTTPS**, **TLS1**, **DNS**, **SSH**, **MYSQL**, **SMTP**, **RDP**, **RDPS**, **VNC**, **POP3**, **IMAP4**, **SMTPS**, **POP3S**, **FTPS**, **ANY**, or **BGP**.
  --dst_city_name
    optional    string    query    Destination city name.
  --dst_host
    optional    string    query    Destination host.
  --dst_ip
    optional    string    query    Destination IP address.
  --dst_port
    optional    integer    query    Destination port.
  --dst_province_name
    optional    string    query    Destination province name.
  --dst_region_name
    optional    string    query    Destination region name.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --log_id
    optional    string    query    Document ID. For the first page, its value is null. For other pages, its value can be the **log_id** of the last record in the last query.
  --log_type
    optional    string    query    **Definition**
    Log type.
    **Constraints**
    N/A
    **Range**
    **internet** (north-south logs), **nat** (NAT logs), **vpc** (east-west logs), or **vgw** (VGW logs)
    **Default Value**
    N/A
  --next_date
    optional    integer    query    Next date. For the first page, its value is null. For other pages, its value can be the **start_time** of the last record in the last query.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number greater than 0. For the first page, its value is null. For other pages, its value is not null.
  --protocol
    optional    string    query    Protocol type. Its value can be **TCP**, **UDP**, **ICMP**, or **ICMPv6**.
  --rule_id
    optional    string    query    Rule ID, which can be obtained by calling the [API for querying protection rules](ListAclRules.xml). Find the value in **data.records.rule_id** (The period [.] is used to separate different levels of objects).
  --rule_name
    optional    string    query    Rule name.
  --src_city_name
    optional    string    query    Source city name.
  --src_ip
    optional    string    query    Source IP address.
  --src_port
    optional    integer    query    Source port.
  --src_province_name
    optional    string    query    Source province name.
  --src_region_name
    optional    string    query    Source region name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListAccessControlLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAccessControlLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "app": "value",
    "dst_city_name": "value",
    "dst_host": "value",
    "dst_ip": "value",
    "dst_port": 1,
    "dst_province_name": "value",
    "dst_region_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "log_id": "value",
    "log_type": "value",
    "next_date": 1,
    "offset": 1,
    "protocol": "value",
    "rule_id": "value",
    "rule_name": "value",
    "src_city_name": "value",
    "src_ip": "value",
    "src_port": 1,
    "src_province_name": "value",
    "src_region_name": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListAccessControlLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.total
    integer    Query the total number of access control logs.
  data.limit
    integer    Number of records displayed on each page. The value ranges from 1 to 1024.
  data.records.[N].action
    string    Action: **0** (allow), **1** (deny).
  data.records.[N].rule_name
    string    Rule name.
  data.records.[N].rule_id
    string    Rule ID
  data.records.[N].hit_time
    integer    Hit time, in milliseconds. The value is a timestamp, for example, 1718936272648.
  data.records.[N].src_region_id
    string    Source region ID.
  data.records.[N].src_region_name
    string    Source region name.
  data.records.[N].dst_region_id
    string    Destination region ID.
  data.records.[N].dst_region_name
    string    Destination region name.
  data.records.[N].log_id
    string    Document ID.
  data.records.[N].src_ip
    string    Source IP address.
  data.records.[N].src_port
    integer    Source port.
  data.records.[N].dst_ip
    string    Destination IP address.
  data.records.[N].dst_port
    integer    Destination port.
  data.records.[N].protocol
    string    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  data.records.[N].app
    string    Rule application type. Its value can be **HTTP**, **HTTPS**, **TLS1**, **DNS**, **SSH**, **MYSQL**, **SMTP**, **RDP**, **RDPS**, **VNC**, **POP3**, **IMAP4**, **SMTPS**, **POP3S**, **FTPS**, **ANY**, or **BGP**.
  data.records.[N].dst_host
    string    Destination host.
  data.records.[N].src_province_id
    string    Source province ID.
  data.records.[N].src_province_name
    string    Source province name.
  data.records.[N].src_city_id
    string    Source city ID.
  data.records.[N].src_city_name
    string    Source city name.
  data.records.[N].dst_province_id
    string    Destination province ID.
  data.records.[N].dst_province_name
    string    Destination province name.
  data.records.[N].dst_city_id
    string    Destination city ID.
  data.records.[N].dst_city_name
    string    Destination city name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 10,
    "records": [
      {
        "action": "deny",
        "app": "PING",
        "dst_city_id": "dst city id",
        "dst_city_name": "dst city name",
        "dst_ip": "100.85.216.211",
        "dst_port": 59,
        "dst_province_id": "dst province id",
        "dst_province_name": "dst province name",
        "hit_time": 1664164255000,
        "log_id": "46032",
        "protocol": "ICMP: ECHO_REQUEST",
        "rule_id": "c755be1c-4b92-4ae7-a15e-c2d02b152538",
        "rule_name": "eip_ipv4_w_n_default_deny",
        "src_city_id": "source city id",
        "src_city_name": "source city name",
        "src_ip": "100.95.148.49",
        "src_port": 24954,
        "src_province_id": "source province id",
        "src_province_name": "source province name"
      }
    ],
    "total": 1
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00500002",
  "error_msg": "Invalid interval."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
