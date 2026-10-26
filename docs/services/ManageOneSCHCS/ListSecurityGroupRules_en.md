# ListSecurityGroupRules

Querying the Security Group Rule List.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/securitygroups/{{security_group_id}}/security-group-rules`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --security_group_id
    required    string    path    Indicates the security group ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --limit
    optional    string    query    Indicates the number of data records displayed on each page. The value must be a positive integer.
  --start
    optional    string    query    Indicates the start position of the query. The value must be a non-negative integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListSecurityGroupRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListSecurityGroupRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "security_group_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "limit": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListSecurityGroupRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_group_rules": [
    {
      "direction": "0",
      "from_port": "15",
      "ip_protocol": "udp",
      "ip_ranges": "",
      "ip_version": "4",
      "rules_id": "4",
      "security_group_id": "1000000000000000090",
      "to_port": "20"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
