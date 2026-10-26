# BatchDeleteWorkspaces

This API is used to delete workspaces.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_id}}/workspaces/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DataArts Studio instance ID. For details about how to obtain it, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --workspace_ids.[N]
    required    array<string>    body    List of workspace IDs to be deleted. For details about how to obtain them, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchDeleteWorkspaces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchDeleteWorkspaces --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "workspace_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchDeleteWorkspaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    Response message.
  is_success
    boolean    Whether the operation is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
