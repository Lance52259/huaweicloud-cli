# DeleteDesktopSubResources

Deletes depended resources of a desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop/delete-sub-resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    required    array<string>    body    Desktop IDs.
  --sub_resource_type
    required    string    body    Type of the depended resource to be deleted. **DESKTOP_SHARER**: desktop collaboration resources
  --order_id
    optional    string    body    Order ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace DeleteDesktopSubResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace DeleteDesktopSubResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "order_id": "string",
    "sub_resource_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace DeleteDesktopSubResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the cloud desktop creation task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "3979904c-7beb-4f34-835f-2fa989a5550a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
