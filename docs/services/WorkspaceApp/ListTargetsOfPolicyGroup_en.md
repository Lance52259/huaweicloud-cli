# ListTargetsOfPolicyGroup

Queries application objects of a specified policy group.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/policy-groups/{{policy_group_id}}/target`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_group_id
    required    string    path    Policy group ID
  --target_type
    optional    string    query    Application object type. Options:
    **USER**: user
    **USERGROUP**: user group
    **APP_GROUP**: application group
    **OU**: organization unit
    **ALl**
```

## Examples

```bash
hcloud WorkspaceApp ListTargetsOfPolicyGroup --cli-profile=profileName --project_id=value --policy_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  targets.[N].target_id
    string    Object ID
  targets.[N].target_name
    string    Object name
  targets.[N].target_type
    string    Object type. Options:
    **USER**: user
    **target_id**: user ID
    **target_name**: username
    **USERGROUP**: user group
    **target_id**: user group ID
    **target_name**: user group name
    **APP_GROUP**: application group
    **target_id**: application group ID
    **target_name**: application group name
    **OU**: organization unit
    **target_id**: OU ID
    **target_name**: OU name
    **ALL**
    **target_id**: default-apply-all-targets
    **target_name**: All-Targets
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "targets": [
    {
      "target_id": "S-1-5-21-1065092785-1316984780-3147557180-9999",
      "target_name": "All-Targets-123",
      "target_type": "USER"
    },
    {
      "target_id": "192.168.1.1",
      "target_name": "192.168.1.1",
      "target_type": "CLIENTIP"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
