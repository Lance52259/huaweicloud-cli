# ExecuteApiToInstance

This API is used to bring the API offline, disable an API or restore the API.
- Bring the API offline. Take a published API offline. After the API is unpublished, its authorization will be canceled and the API cannot be called.
- Disable an API. Temporarily take a published API offline. After the API is suspended, its authorization will be retained. The API cannot be called during the suspension.
- Restore the API. This API is used to resume a disabled API. After the API is restored, it can be called again.
> * If the initiator of the resumption request is not the reviewer, the API reviewer needs to review the application.
> * Initiator of the request for bringing an API offline or disabling an API. The initiator must be the API reviewer.
> * The offline/disable function requires sufficient preparation time for authorized applications. A request must be initiated at least two days in advance. If you need to unpublish or suspend an API immediately, your requested action will be taken only after all apps finish processing messages.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/apis/{{api_id}}/instances/{{instance_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_id
    required    string    path    API ID.
  --instance_id
    required    string    path    Cluster ID
  --action
    optional    string    body    Operation type
  --time
    optional    string    body    End time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ExecuteApiToInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ExecuteApiToInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "UNPUBLISH",
    "time": "2021-01-01T10:00:00.000Z"
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ExecuteApiToInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
