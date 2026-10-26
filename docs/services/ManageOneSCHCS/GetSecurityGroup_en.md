# GetSecurityGroup

Query details about a security group based on a specified ID.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/security-groups/{{security_group_id}}`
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
```

## Examples

```bash
hcloud ManageOneSCHCS GetSecurityGroup --cli-profile=profileName --security_group_id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_group": {
    "id": "123",
    "rules": "2",
    "sgDesc": "123",
    "sgId": "321",
    "sgName": "321",
    "vmList": [
      {
        "status": "",
        "vmId": "123",
        "vmName": "123"
      }
    ],
    "vmNum": "1"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
