# ListSecurityGroups

Lists security groups.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/security-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListSecurityGroups --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  security_groups.[N].description
    string    Security group description.
  security_groups.[N].name
    string    Security group name.
  security_groups.[N].id
    string    Primary key of the security group.
  security_groups.[N].security_group_rules
    string    External gateway information.
  security_groups.[N].tenant_id
    string    Primary key of a tenant.
  security_groups.[N].project_id
    string    Primary key of the resource tenant.
  security_groups.[N].created_at
    string    Resource creation time.
  security_groups.[N].updated_at
    string    Resource update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_groups": [
    {
      "id": "0822226d-cfc3-4794-957d-e22ccf9d83c6",
      "name": "WorkspaceUserSecurityGroup"
    },
    {
      "id": "11b56ad7-3e13-499f-8abe-92b6b68fa613",
      "name": "WorkspaceManagerSecurityGroup"
    },
    {
      "id": "25f74f8a-e0e6-42a3-b192-a36a2da98c92",
      "name": "default"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
