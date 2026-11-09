# ModifyGroupAndStream

This API is used to update the LTS configuration of a task.

- Service: DRS (DRS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/jobs/{{job_id}}/lts-log-switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --job.log_group_id
    optional    string    body    Log group ID.
  --job.log_stream_id
    optional    string    body    Log stream ID.
  --job.lts_enabled
    optional    boolean    body    Whether to enable LTS.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ModifyGroupAndStream/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ModifyGroupAndStream/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job": {
      "log_group_id": "dfc5d3ee-ca8d-44c6-81b0-28f6c843048b",
      "log_stream_id": "f6774c34-73c0-4808-902e-952d83f4804b",
      "lts_enabled": true
    }
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ModifyGroupAndStream/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Missing response body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
