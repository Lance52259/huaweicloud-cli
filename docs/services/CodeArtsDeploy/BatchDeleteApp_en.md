# BatchDeleteApp

This API is used to delete applications from a project in batches.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v2/applications/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_ids.[N]
    required    array<string>    body    Application ID list
  --project_id
    required    string    body    Project ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy BatchDeleteApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy BatchDeleteApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "project_id": "88b579a84730447f9d0a6401d71df161"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy BatchDeleteApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].application_id
    string    Application ID
  result.[N].application_name
    string    Application name
  result.[N].status
    string    Deletion result: success or error
  result.[N].error_reason
    string    Causes of deletion failures
  total_num
    integer    Total number of applications deleted in batches
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "application_id": "eac65c10c5c34df1824af96ec93a9eea",
      "application_name": "Application name 1",
      "error_reason": "",
      "status": "success"
    },
    {
      "application_id": "eac65c10c5c34df1824af96ec93a9eeb",
      "application_name": "Application name 2",
      "error_reason": "No permission.",
      "status": "error"
    }
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
