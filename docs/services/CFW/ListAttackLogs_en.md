# ListAttackLogs

This API is used to query attack logs.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/attack`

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
  --attack_rule
    optional    string    query    Intrusion event rule.
  --attack_rule_id
    optional    string    query    Intrusion event ID.
  --attack_type
    optional    string    query    **Definition**
    Intrusion event type.
    **Constraints**
    N/A
    **Range**
    **Access Control**: access control
    **Vulnerability scanning**: vulnerability scan
    **Email attack**: email attack
    **Vulnerability Attack**: vulnerability exploit
    **Web attack**: web attack
    **password attack**: password attack
    **Hijacking attack**: hijacking attack
    **Protocol exception**: protocol exception
    **Trojan horse**: Trojan
    **worms**: worms
    **Buffer Overflow**: buffer overflow
    **Hacking tools**: hacking tools
    **Spyware**: spyware
    **DDoS flooding**: DDoS flooding
    **Application-layer DDoS attacks**: application-layer DDoS attack
    **Other suspicious behavior**: other suspicious behavior
    **Suspicious DNS activity**: suspicious DNS activity
    **Phishing**: phishing
    **Spam**: spam
    **Others**: other attacks
    **Default Value**
    N/A
  --direction
    optional    string    query    Direction. Its value can be **in2out** or **out2in**.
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
  --level
    optional    string    query    Threat level. Its value can be **CRITICAL**, **HIGH**, **MEDIUM**, or **LOW**.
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
    optional    integer    query    Next date. For the first page, its value is null. For other pages, its value can be the **event_time** of the last record in the last query.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number greater than 0. For the first page, its value is null. For other pages, its value is not null.
  --protocol
    optional    string    query    Protocol type. Its value can be **TCP**, **UDP**, **ICMP**, or **ICMPv6**.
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

Run `hcloud CFW ListAttackLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAttackLogs --skeleton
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
    "attack_rule": "value",
    "attack_rule_id": "value",
    "attack_type": "value",
    "direction": "value",
    "dst_city_name": "value",
    "dst_host": "value",
    "dst_ip": "value",
    "dst_port": 1,
    "dst_province_name": "value",
    "dst_region_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "level": "value",
    "limit": 1,
    "log_id": "value",
    "log_type": "value",
    "next_date": 1,
    "offset": 1,
    "protocol": "value",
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
hcloud CFW ListAttackLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.total
    integer    Total number of returned attack data records.
  data.limit
    integer    Number of records displayed on each page. The value ranges from 1 to 1024.
  data.records.[N].direction
    string    Direction. Its value can be **in2out** or **out2in**.
  data.records.[N].action
    string    Action. Its value can be **permit** or **deny**.
  data.records.[N].event_time
    integer    Event time, in milliseconds. The value is a timestamp, for example, 1718936272648.
  data.records.[N].attack_type
    string    **Definition**
    Intrusion event type.
    **Constraints**
    N/A
    **Range**
    **Access Control**: access control
    **Vulnerability scanning**: vulnerability scan
    **Email attack**: email attack
    **Vulnerability Attack**: vulnerability exploit
    **Web attack**: web attack
    **password attack**: password attack
    **Hijacking attack**: hijacking attack
    **Protocol exception**: protocol exception
    **Trojan horse**: Trojan
    **worms**: worms
    **Buffer Overflow**: buffer overflow
    **Hacking tools**: hacking tools
    **Spyware**: spyware
    **DDoS flooding**: DDoS flooding
    **Application-layer DDoS attacks**: application-layer DDoS attack
    **Other suspicious behavior**: other suspicious behavior
    **Suspicious DNS activity**: suspicious DNS activity
    **Phishing**: phishing
    **Spam**: spam
    **Others**: other attacks
    **Default Value**
    N/A
  data.records.[N].attack_rule
    string    Attack rule.
  data.records.[N].level
    string    Threat level. Its value can be **CRITICAL**, **HIGH**, **MEDIUM**, or **LOW**.
  data.records.[N].source
    string    Source.
  data.records.[N].packet_length
    integer    Packet length.
  data.records.[N].attack_rule_id
    string    Attack rule ID.
  data.records.[N].hit_time
    integer    Hit time, in milliseconds. The value is a timestamp, for example, 1718936272648.
  data.records.[N].log_id
    string    Log ID.
  data.records.[N].src_ip
    string    Source IP address.
  data.records.[N].src_port
    integer    Source port.
  data.records.[N].dst_ip
    string    Destination IP address.
  data.records.[N].dst_port
    integer    Destination port.
  data.records.[N].protocol
    string    Protocol type. Its value can be **TCP**, **UDP**, **ICMP**, or **ICMPv6**.
  data.records.[N].packet
    string    Attack log packet.
  data.records.[N].app
    string    Rule application type. Its value can be **HTTP**, **HTTPS**, **TLS1**, **DNS**, **SSH**, **MYSQL**, **SMTP**, **RDP**, **RDPS**, **VNC**, **POP3**, **IMAP4**, **SMTPS**, **POP3S**, **FTPS**, **ANY**, or **BGP**.
  data.records.[N].packetMessages.[N].hex_index
    string    Hexadecimal index.
  data.records.[N].packetMessages.[N].hexs.[N]
    array<string>    Hexadecimal number sequence.
  data.records.[N].packetMessages.[N].utf8_String
    string    UTF-8 string.
  data.records.[N].src_region_id
    string    Source region ID.
  data.records.[N].src_region_name
    string    Source region name.
  data.records.[N].dst_region_id
    string    Destination region ID.
  data.records.[N].dst_region_name
    string    Destination region name.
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
        "app": "HTTP",
        "attack_rule": "Tool Nmap Web Server Probe Detected",
        "attack_rule_id": "336154",
        "attack_type": "Web Attack",
        "direction": "out2in",
        "dst_city_id": "dst city id",
        "dst_city_name": "dst city name",
        "dst_ip": "100.95.148.49",
        "dst_port": 8080,
        "dst_province_id": "dst province id",
        "dst_province_name": "dst province name",
        "event_time": 1664146216000,
        "level": "MEDIUM",
        "log_id": "15591",
        "packet": "+hZUZMhV+hY/AaHMCABFKABpXPNAADAGof1kVe6QZF+UMcTQH5B0wdaz888+uoAYAOVyNQAAAQEICjrmikVb9JLCR0VUIC9uaWNlJTIwcG9ydHMlMkMvVHJpJTZFaXR5LnR4dCUyZWJhayBIVFRQLzEuMA0KDQo=",
        "packetMessages": [
          {
            "hex_index": "00000000",
            "hexs": [
              "16",
              "54",
              "64",
              "55",
              "16",
              "01",
              "08",
              "00",
              "45",
              "28"
            ],
            "utf8_String": ".\u0016Td.U.\u0016?.....E("
          },
          {
            "hex_index": "00000010",
            "hexs": [
              "00",
              "69",
              "5c",
              "f3",
              "40",
              "00",
              "30",
              "06",
              "a1",
              "fd",
              "64",
              "55",
              "ee",
              "90",
              "64",
              "5f"
            ],
            "utf8_String": ".i\\.@.0...dU.d_"
          },
          {
            "hex_index": "00000020",
            "hexs": [
              "94",
              "31",
              "c4",
              "d0",
              "1f",
              "90",
              "74",
              "c1",
              "d6",
              "b3",
              "f3",
              "cf",
              "3e",
              "ba",
              "80",
              "18"
            ],
            "utf8_String": ".1..?.t.ֳ..\u003e..."
          },
          {
            "hex_index": "00000030",
            "hexs": [
              "00",
              "e5",
              "72",
              "35",
              "00",
              "00",
              "01",
              "01",
              "08",
              "0a",
              "3a",
              "e6",
              "8a",
              "45",
              "5b",
              "f4"
            ],
            "utf8_String": "..r5......:.E[."
          },
          {
            "hex_index": "00000040",
            "hexs": [
              "92",
              "c2",
              "47",
              "45",
              "54",
              "20",
              "2f",
              "6e",
              "69",
              "63",
              "65",
              "25",
              "32",
              "30",
              "70",
              "6f"
            ],
            "utf8_String": "..GET /nice%20po"
          },
          {
            "hex_index": "00000050",
            "hexs": [
              "72",
              "74",
              "73",
              "25",
              "32",
              "43",
              "2f",
              "54",
              "72",
              "69",
              "25",
              "36",
              "45",
              "69",
              "74",
              "79"
            ],
            "utf8_String": "rts%2C/Tri%6Eity"
          },
          {
            "hex_index": "00000060",
            "hexs": [
              "2e",
              "74",
              "78",
              "74",
              "25",
              "32",
              "65",
              "62",
              "61",
              "6b",
              "20",
              "48",
              "54",
              "54",
              "50",
              "2f"
            ],
            "utf8_String": ".txt%2ebak HTTP/"
          },
          {
            "hex_index": "00000070",
            "hexs": [
              "31",
              "2e",
              "30",
              "0d",
              "0a",
              "0d",
              "0a"
            ],
            "utf8_String": "1.0\r.\r."
          }
        ],
        "packet_length": 119,
        "protocol": "TCP",
        "source": "0",
        "src_city_id": "source city id",
        "src_city_name": "source city name",
        "src_ip": "100.85.238.144",
        "src_port": 50384,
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
  "error_code": "00500002",
  "error_msg": "Invalid interval."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
