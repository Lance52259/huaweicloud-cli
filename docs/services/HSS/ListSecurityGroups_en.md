# ListSecurityGroups

This API is used to query all security groups in an enterprise project.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container-network/security-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ListSecurityGroups --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].security_group_id
    string    **Definition**
    Unique ID of a security group in the cloud native network model, which is used to associate a specific security group with a policy.
    **Constraints**
    The security group must be in the same VPC network as the cluster. Otherwise, the association fails.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None
  [N].security_group_name
    string    **Definition**
    Name of a security group.
    **Constraints**
    If this parameter is specified, its value must be the same as the name of the security group corresponding to security_group_id. Otherwise, the display may be abnormal. (Functions are not affected.)
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None. By default, the system name corresponding to the security group ID is used.
  [N].security_group_description
    string    **Definition**
    Description of the security group, which is used to record the purpose and permission scope of the security group.
    **Constraints**
    The description cannot contain special characters such as HTML tags.
    **Range**
    The value can contain 0 to 256 characters, including Chinese characters, letters, numbers, common punctuations, and spaces.
    **Default Value**
    None. Do not modify the security group description. (If the original description is empty, keep it empty).
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "security_group_description": "General-purpose web server. It allows ICMP traffic over ports 22, 3389, 80, and 443. It applies to cloud servers for remote login, public network ping, and website services.",
    "security_group_id": "03b46bce-b0b7-42d3-992d-ddfb567106f0",
    "security_group_name": "sg-4a7d"
  },
  {
    "security_group_description": "General-purpose web server. It allows ICMP traffic over ports 22, 3389, 80, and 443. It applies to cloud servers for remote login, public network ping, and website services.",
    "security_group_id": "090cef69-1b90-4f86-9e10-ba593811fcf4",
    "security_group_name": "sg-df44"
  },
  {
    "security_group_description": "Inbound ICMP and other traffic are allowed over ports 22, 80, 443, and 3389. It applies to cloud servers for remote login, public network ping, and website services.",
    "security_group_id": "110a7b73-7fae-4c28-bae8-535f6a853613",
    "security_group_name": "hss-test-block"
  },
  {
    "security_group_description": "The security group is created by CCE cluster c0276ccf-aaf4-11ee-9d4a-0255ac100b0f for the node",
    "security_group_id": "11e58259-ee22-4cc7-9f67-73e49d670d43",
    "security_group_name": "test111-cce-node-5i32n"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
