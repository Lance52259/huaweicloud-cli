# ShowAccessTop

This API is used to obtain the top N statistics in access logs, such as the rules with the most hits.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cfw/logs/access-top`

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
    **strategy_hit_info**: policy hit trend
    **strategy_dashboard**: policy hit overview
    **top_deny_rule**: blocking rules with the most hits
    **dst_ip**: top blocked destination IP addresses
    **src_ip**: top blocked source IP addresses
    **dst_port**: top blocked ports
    **dst_region**: top blocked destination regions
    **src_region**: top blocked source regions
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
  --rule_id
    optional    array<string>    query    **Definition**
    Rule group ID list.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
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

Run `hcloud CFW ShowAccessTop --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowAccessTop --skeleton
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
    "rule_id": [
      "value1"
    ],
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
hcloud CFW ShowAccessTop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.all_hit_rule_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.all_hit_rule_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.all_hit_rule_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.deny_count
    integer    **Definition**
    Block count.
    **Range**
    N/A
  data.deny_top_one_acl_id
    string    **Definition**
    ID of a blocking policy that is frequently hit.
    **Range**
    N/A
  data.deny_top_one_acl_name
    string    **Definition**
    ID of a blocking policy that is frequently hit.
    **Range**
    N/A
  data.hit_count
    integer    **Definition**
    Number of hits.
    **Range**
    N/A
  data.in2out_deny_dst_ip_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.in2out_deny_dst_ip_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.in2out_deny_dst_ip_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.in2out_deny_dst_port_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.in2out_deny_dst_port_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.in2out_deny_dst_port_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.in2out_deny_dst_region_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.in2out_deny_dst_region_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.in2out_deny_dst_region_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.in2out_deny_src_ip_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.in2out_deny_src_ip_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.in2out_deny_src_ip_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.out2in_deny_dst_ip_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.out2in_deny_dst_ip_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.out2in_deny_dst_ip_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.out2in_deny_dst_port_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.out2in_deny_dst_port_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.out2in_deny_dst_port_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.out2in_deny_src_ip_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.out2in_deny_src_ip_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.out2in_deny_src_ip_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.out2in_deny_src_port_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.out2in_deny_src_port_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.out2in_deny_src_port_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.out2in_deny_src_region_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.out2in_deny_src_region_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.out2in_deny_src_region_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
  data.permit_count
    integer    **Definition**
    Allow count.
    **Range**
    N/A
  data.permit_top_one_acl_id
    string    **Definition**
    ID of an allow policy that is frequently hit.
    **Range**
    N/A
  data.permit_top_one_acl_name
    string    **Definition**
    Name of an allow policy that is frequently hit.
    **Range**
    N/A
  data.records.[N].agg_time
    integer    **Definition**
    Aggregation time.
    **Range**
    N/A
  data.records.[N].deny_access_top_counts
    integer    **Definition**
    Number of blocked objects.
    **Range**
    N/A
  data.records.[N].permit_access_top_counts
    integer    **Definition**
    Number of allowed objects.
    **Range**
    N/A
  data.records.[N].total_access_top_counts
    integer    **Definition**
    Number of hits.
    **Range**
    N/A
  data.top_deny_rule_list.[N].count
    string    **Definition**
    Number of times.
    **Range**
    N/A
  data.top_deny_rule_list.[N].item
    string    **Definition**
    Item.
    **Range**
    N/A
  data.top_deny_rule_list.[N].name
    string    **Definition**
    Item name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "deny_count": 27,
    "deny_top_one_acl_id": "1ceb7988-b11b-4f1e-b7f1-1a807e9e89f3",
    "deny_top_one_acl_name": "deny",
    "hit_count": 4404,
    "permit_count": 4377,
    "permit_top_one_acl_id": "d1de06f0-dfe1-46e5-a50d-81a423b157a8",
    "permit_top_one_acl_name": "23333"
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
