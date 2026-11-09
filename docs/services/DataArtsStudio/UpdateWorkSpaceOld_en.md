# UpdateWorkSpaceOld

This API is used to modify a workspace.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/{{instance_id}}/workspace/{{workspace_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DataArts Studio instance ID. For details about how to obtain it, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --workspace_id
    required    string    path    Workspace ID.
  --name
    required    string    body    Workspace name.
  --bad_record_location_name
    optional    string    body    OBS path for DLI dirty data.
  --description
    optional    string    body    Workspace description.
  --eps_id
    optional    string    body    Enterprise project ID.
  --job_log_location_name
    optional    string    body    Job log OBS path.
  --mode
    optional    string    body    Workspace mode. Options: **0**: Basic mode; **1**: Enterprise mode.
  --status
    optional    string    body    Workspace status. Options: **0**: Normal; **5**: Frozen.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateWorkSpaceOld --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateWorkSpaceOld --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bad_record_location_name": "string",
    "description": "string",
    "eps_id": "string",
    "job_log_location_name": "string",
    "mode": "string",
    "name": "string",
    "status": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateWorkSpaceOld --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
