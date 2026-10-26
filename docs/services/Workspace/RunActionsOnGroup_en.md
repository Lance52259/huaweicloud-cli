# RunActionsOnGroup

Perform operations on user groups, such as adding and deleting users.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/groups/{{group_id}}/actions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Desktop user group ID.
  --op_type
    required    string    body    Operation type.
    * ADD: adding
    * DELETE: deleting
  --user_ids.[N]
    required    array<string>    body    IDs of users to be added or removed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace RunActionsOnGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace RunActionsOnGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "op_type": "value",
    "user_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace RunActionsOnGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
