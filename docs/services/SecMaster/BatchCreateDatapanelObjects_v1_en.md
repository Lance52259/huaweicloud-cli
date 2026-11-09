# BatchCreateDatapanelObjects

This API is used to create data objects managed by data classes in batches on the data plane.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/datapanel/{{dataclass}}/data-objects/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataclass
    required    string    path    Data class ID. You can call the [Querying the Data Class List](ListDataclass.xml) API to obtain the data class ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --data_object_list.[N]
    optional    array<object>    body    JSON body of a single data object. The key value needs to be added based on the fields required by the corresponding data class.
  --format_version
    optional    integer    body    Version of the aligned template. The default value is 1.
  --id
    optional    string    body    Unique ID.
  --name
    optional    string    body    Name.
  --trigger_flag
    optional    boolean    body    Trigger flag.
  --type
    optional    string    body    Description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster BatchCreateDatapanelObjects/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster BatchCreateDatapanelObjects/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_object_list": [
      {}
    ],
    "format_version": 1,
    "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
    "name": "MyDemo",
    "trigger_flag": true,
    "type": "this is a demo"
  },
  "path": {
    "dataclass": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster BatchCreateDatapanelObjects/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    Unique ID.
  [N].event_id
    string    Unique incident ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "id": "c17d411f-a0c0-4645-a90e-7f133aaee10c"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
