# DeleteSecurityGroupRules

Delete security group rules. A maximum of 50 security group rules can be deleted at a time.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/securitygroups/{{security_group_id}}/security-group-rules/delete`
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
    required    string    body    Indicates the cloud resource pool ID.
  --rule_ids.[N]
    required    array<string>    body    Delete security group rules. A maximum of 50 security group rules can be deleted at a time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS DeleteSecurityGroupRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS DeleteSecurityGroupRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "security_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS DeleteSecurityGroupRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "4724276009111655002"
}
```

## Common Error Codes

No built-in error code data for this service.
