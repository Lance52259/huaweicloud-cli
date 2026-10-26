# ModifySecurityGroup

Modify information about the security group. Only the name and description of the security group can be changed.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcvpc/security-groups/{{security_group_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region
    required    string    header    Indicates a region.
  --X-Language
    optional    string    header    Indicates a language information.
  --security_group_id
    required    string    path    Indicates the security group ID.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --sgName
    required    string    body    Indicates the security group name. The value can contain 1 to 256 characters.
  --sgDescription
    optional    string    body    Indicates the security group description. The value can contain 0 to 1024 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifySecurityGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifySecurityGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "sgDescription": "value",
    "sgName": "value"
  },
  "path": {
    "security_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifySecurityGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
