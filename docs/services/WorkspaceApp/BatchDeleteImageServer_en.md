# BatchDeleteImageServer

Deletes image instances in batches.
* Ignore image instances that do not exist. The response is normal.
* Instances that are being created or creating images are not supported. The response is abnormal.
* If the associated resources of an image instance change, the request for deleting the associated resources fails. The task response is abnormal.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/image-servers/actions/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --items.[N]
    required    array<string>    body    Unique ID.
  --recursive
    optional    boolean    body    Whether to delete resources associated with the image instance.
    **⚠ Warning: If associated resources are deleted, the corresponding application will be unavailable.**
    * **true**: Deletes associated resources, including APS server groups, APS servers, and application group resources. Information about the image product is retained.
    * **false**: Deletes only the image instance record and retains associated resources.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp BatchDeleteImageServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp BatchDeleteImageServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "items": [
      {}
    ],
    "recursive": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp BatchDeleteImageServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
