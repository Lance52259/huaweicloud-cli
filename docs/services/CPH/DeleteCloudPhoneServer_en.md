# DeleteCloudPhoneServer

This API is used to delete pay-per-use cloud phone servers. A maximum of 10 cloud phone servers can be deleted.

- Service: CPH (CPH)
- API Version: v1
- Request: `DELETE /v2/{{project_id}}/cloud-phone/servers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_ids.[N]
    required    array<string>    body    Specifies the ID list of cloud phone servers.
```

## Examples

1. Run `hcloud CPH DeleteCloudPhoneServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH DeleteCloudPhoneServer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH DeleteCloudPhoneServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  job_id
    string    Specifies the task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "3648acdc113a44d39a95f95bf3b8b01e",
  "request_id": "1564567b8bab40f34711234cb80d8574"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
