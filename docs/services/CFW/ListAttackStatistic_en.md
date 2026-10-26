# ListAttackStatistic

This API is used to query attack statistics based on firewall attack logs.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/attack-statistic`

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
    **dst**: top attack destination statistics
    **src**: top attack source statistics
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
    0 to 100
    **Default Value**
    50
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

Run `hcloud CFW ListAttackStatistic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAttackStatistic --skeleton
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
hcloud CFW ListAttackStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].apps.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.[N].apps.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.[N].apps.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.[N].associated_name
    string    **Definition**
    Bound resource name.
    **Range**
    N/A
  data.[N].associated_type
    string    **Definition**
    Bound resource type.
    **Range**
    **PORT**: IPv4 cloud server
    **IPV6_PORT**: IPv6 cloud server
  data.[N].attack_count
    integer    **Definition**
    Number of attacks.
    **Range**
    N/A
  data.[N].attack_type
    string    **Definition**
    Attack type.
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
  data.[N].deny_count
    integer    **Definition**
    Number of interceptions.
    **Range**
    N/A
  data.[N].dst_ports.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.[N].dst_ports.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.[N].dst_ports.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.[N].ip
    string    **Definition**
    IP address.
    **Range**
    N/A
  data.[N].latest_time
    integer    **Definition**
    Last attack time.
    **Range**
    N/A
  data.[N].region_id
    string    **Definition**
    Region ID.
    **Range**
    N/A
  data.[N].region_name
    string    **Definition**
    Region name.
    **Range**
    N/A
  data.[N].src_type
    string    **Definition**
    Attack source type.
    **Range**
    N/A
  data.[N].vgw_id
    string    **Definition**
    vgw Id
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "apps": [
        {
          "count": 23,
          "item": "UDP-ANY"
        }
      ],
      "attack_count": 23,
      "attack_type": "Vulnerability Exploit Attack",
      "deny_count": 0,
      "dst_ports": [
        {
          "count": 23,
          "item": "9034"
        }
      ],
      "ip": "110.41.54.9",
      "latest_time": 1750675436000,
      "region_id": "US",
      "src_type": "out2in"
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
