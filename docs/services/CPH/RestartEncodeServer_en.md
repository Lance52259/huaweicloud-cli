# RestartEncodeServer

This API is used to restart encoding services.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/encode-servers/batch-restart`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --encode_server_ids.[N]
    required    array<string>    body    Specifies the ID of the encoding service to be restarted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH RestartEncodeServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH RestartEncodeServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "encode_server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH RestartEncodeServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  jobs.[N].encode_server_id
    string    Specifies the unique ID of the encoding service. This parameter is contained in tasks related to the encoding service.
  jobs.[N].job_id
    string    Specifies the unique ID of a task.
  jobs.[N].error_code
    string    Specifies the error code.
  jobs.[N].error_msg
    string    Specifies the error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "encode_server_id": "d5cfa92995da40168c39b38d2aa478b3",
      "job_id": "e9d7b1a2572c4f2c9bf056a3d1b35e39"
    },
    {
      "encode_server_id": "00b00d1b35094f13b360cdfe15a9bfee",
      "job_id": "4d0a42447cac4c9697b97f07934b74bd"
    }
  ],
  "request_id": "c775bdf09bc0400a9138199b346cab62"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
