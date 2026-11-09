# UpdateStrategyApplyObjects

Performs batch operations on application objects associated with a specified policy.
- Two operation types are supported: batch deletion and batch addition.
- If **operate_type** is set to **1**, batch deletion is performed. If **operate_type** is set to **2**, batch addition is performed.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/upgrade-strategy/{{strategy_id}}/apply-objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --strategy_id
    required    string    path    Policy ID.
  --operate_type
    required    integer    body    Operation type. The value can be **1** (batch deletion) or **2** (batch addition).
  --add_objects.[N].object_id
    optional    string    body    Object ID. This value can be **null** when **object_type** is set to **ALL_DESKTOPS** or **ALL_USERS**.
  --add_objects.[N].object_type
    optional    string    body    Application object type. The value can be **DESKTOP** (single desktop), **ALL_DESKTOPS** (all desktops), **DESKTOP_POOL** (desktop pool), **DESKTOP_TAG** (desktop tag), **ALL_USERS** (all users), **USER** (single user), and **USER_GROUP** (user group).
  --delete_ids.[N]
    optional    array<string>    body    List of IDs of application objects to be deleted in batches (This parameter is mandatory when **operate_type** is set to **1**.)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateStrategyApplyObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateStrategyApplyObjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add_objects": [
      {
        "object_id": "string",
        "object_type": "DESKTOP"
      }
    ],
    "delete_ids": [
      {}
    ],
    "operate_type": 0
  },
  "path": {
    "project_id": "value",
    "strategy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateStrategyApplyObjects --cli-profile=profileName --cli-jsonInput=request.json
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
{
  "strategy_ids": [
    "strategy-001"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
