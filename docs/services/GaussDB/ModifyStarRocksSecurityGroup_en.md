# ModifyStarRocksSecurityGroup

This API is used to change the security group of a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/starrocks/security-group`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**. Value: **en-us** or **zh-cn**.
  --instance_id
    required    string    path    StarRocks instance ID, which is compliant with the UUID format.
  --security_group_id
    required    string    body    Security group ID. If a network ACL is enabled for the subnet used by the created instance, this parameter is optional. If a network ACL is not enabled, this parameter is mandatory. To obtain this value, use either of the following methods:
    
    Method 1: Log in to the VPC console. Choose **Access Control** > **Security Groups** in the navigation pane. On the displayed page, click the target security group. You can view the security group ID on the displayed page.
    
    Method 2: Query the security group ID through the VPC API. For details, see "Querying Security Groups."
```

## Examples

```bash
hcloud GaussDB ModifyStarRocksSecurityGroup --cli-profile=profileName --project_id=value --instance_id=value --security_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Workflow ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "467258e0-4e6e-4167-b072-7f4e23231bf3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
