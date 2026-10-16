# DeleteSecurityGroupRules

Delete security group rules. A maximum of 50 security group rules can be deleted at a time.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/securitygroups/{{security_group_id}}/security-group-rules/delete`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneSCHCS DeleteSecurityGroupRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS DeleteSecurityGroupRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneSCHCS DeleteSecurityGroupRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "4724276009111655002"
}
```

## Common Error Codes

No built-in error code data for this service.
