# RenameInstanceNode

This API is used to change node names in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/nodes/name`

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
    required    string    path    Instance ID.
  --node_list.[N].name
    required    string    body    Node name. The value can contain 4 to 128 characters. Only digits, letters, hyphens (-), and underscores (_) are allowed.
  --node_list.[N].node_id
    required    string    body    Node ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB RenameInstanceNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB RenameInstanceNode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node_list": [
      {
        "name": "string",
        "node_id": "string"
      }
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
hcloud GaussDB RenameInstanceNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Workflow ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "dff1f289-4d23-4942-8d9f-463ea07c010d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
