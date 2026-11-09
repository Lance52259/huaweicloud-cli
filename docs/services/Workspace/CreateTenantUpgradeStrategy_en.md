# CreateTenantUpgradeStrategy

Creates an upgrade policy and associates it with an application object.
- The policy name must be unique in the current project.
- After the policy is created, it is used for upgrade matching by priority by default.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/upgrade-strategy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --is_force_upgrade
    required    integer    body    Whether to forcibly upgrade the version. The value can be **0** (no) or **1** (yes).
  --min_version
    required    string    body    Upgrade is required if the version is earlier than this version.
  --strategy_name
    required    string    body    Policy name.
  --strategy_type
    required    integer    body    Policy type. The value can be **0** (server) or **1** (client).
  --target_version
    required    string    body    Target version.
  --apply_objects.[N].object_id
    optional    string    body    Object ID. This value can be **null** when **object_type** is set to **ALL_DESKTOPS** or **ALL_USERS**.
  --apply_objects.[N].object_type
    optional    string    body    Application object type. The value can be **DESKTOP** (single desktop), **ALL_DESKTOPS** (all desktops), **DESKTOP_POOL** (desktop pool), **DESKTOP_TAG** (desktop tag), **ALL_USERS** (all users), **USER** (single user), and **USER_GROUP** (user group).
  --status
    optional    integer    body    Status. The value can be **0** (disabled) or **1** (enabled).
  --strategy_desc
    optional    string    body    Policy description.
  --strategy_priority
    optional    integer    body    Priority. A smaller value indicates a higher priority.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateTenantUpgradeStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateTenantUpgradeStrategy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apply_objects": [
      {
        "object_id": "string",
        "object_type": "DESKTOP"
      }
    ],
    "is_force_upgrade": 0,
    "min_version": "string",
    "status": 0,
    "strategy_desc": "string",
    "strategy_name": "string",
    "strategy_priority": 0,
    "strategy_type": 0,
    "target_version": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateTenantUpgradeStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
