# UpdateTenantUpgradeStrategy

Modifies an upgrade policy and updates the associated application object information.
- Only the transferred fields are updated. The fields that are not transferred remain unchanged.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/upgrade-strategy/{{strategy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --strategy_id
    required    string    path    Policy ID.
  --apply_objects.[N].object_id
    optional    string    body    Object ID. This value can be **null** when **object_type** is set to **ALL_DESKTOPS** or **ALL_USERS**.
  --apply_objects.[N].object_type
    optional    string    body    Application object type. The value can be **DESKTOP** (single desktop), **ALL_DESKTOPS** (all desktops), **DESKTOP_POOL** (desktop pool), **DESKTOP_TAG** (desktop tag), **ALL_USERS** (all users), **USER** (single user), and **USER_GROUP** (user group).
  --is_force_upgrade
    optional    integer    body    Whether to forcibly upgrade the version. The value can be **0** (no) or **1** (yes).
  --min_version
    optional    string    body    Upgrade is required if the version is earlier than this version.
  --status
    optional    integer    body    Status. The value can be **0** (disabled) or **1** (enabled).
  --strategy_desc
    optional    string    body    Policy description.
  --strategy_name
    optional    string    body    Policy name.
  --strategy_priority
    optional    integer    body    Priority. A smaller value indicates a higher priority.
  --target_version
    optional    string    body    Target version.
```

## Examples

1. Run `hcloud Workspace UpdateTenantUpgradeStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateTenantUpgradeStrategy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "apply_objects": [
      {
        "object_id": "value",
        "object_type": "value"
      }
    ],
    "is_force_upgrade": 1,
    "min_version": "value",
    "status": 1,
    "strategy_desc": "value",
    "strategy_name": "value",
    "strategy_priority": 1,
    "target_version": "value"
  },
  "path": {
    "project_id": "value",
    "strategy_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateTenantUpgradeStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
