# UpdateGaussMySqlInstanceOpsWindow

This API is used to configure the maintenance window. To prevent service interruption, you are advised to set the maintenance window to off-peak hours.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/ops-window`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID of a tenant in a project.
  --end_time
    required    string    body    End time for a maintenance window (UTC time).
    
    The start time and end time of a maintenance window must be on the hour, and the interval between them must be four hours.
  --start_time
    required    string    body    Start time for a maintenance window (UTC time).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateGaussMySqlInstanceOpsWindow --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateGaussMySqlInstanceOpsWindow --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "string",
    "start_time": "string"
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
hcloud GaussDB UpdateGaussMySqlInstanceOpsWindow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
