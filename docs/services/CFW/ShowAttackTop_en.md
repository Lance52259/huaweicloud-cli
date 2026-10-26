# ShowAttackTop

This API is used to query top attack log statistics.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/top-attack`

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
    required    array<string>    query    **Definition**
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
    **level**: top threat levels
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

Run `hcloud CFW ShowAttackTop --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowAttackTop --skeleton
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
    "item": [
      "value1"
    ],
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
hcloud CFW ShowAttackTop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.attack_rule.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.attack_rule.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.attack_rule.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.attack_type.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.attack_type.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.attack_type.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.dst_ip.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.dst_ip.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.dst_ip.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.dst_port.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.dst_port.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.dst_port.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.in_src_ip.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.in_src_ip.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.in_src_ip.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.level.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.level.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.level.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.out_src_ip.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.out_src_ip.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.out_src_ip.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.src_ip.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.src_ip.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.src_ip.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
  data.src_region_id.[N].count
    integer    **Definition**
    Number of times.
    **Range**
    N/A
  data.src_region_id.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.src_region_id.[N].item_id
    string    **Definition**
    Item ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "attack_type": [
      {
        "count": 51,
        "item": "Vulnerability Exploit Attack",
        "item_id": "Vulnerability Exploit Attack"
      }
    ]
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
