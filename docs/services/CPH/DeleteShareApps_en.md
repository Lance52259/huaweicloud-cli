# DeleteShareApps

This API is used to delete a shared application from the storage directory of shared applications. This function is available only on cloud phones that support shared applications.

- Service: CPH (CPH)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/cloud-phone/phones/share-apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --package_name
    required    string    body    Valid package name of the shared application to be deleted. The value contains a maximum of 128 bytes. The package name can contain only uppercase letters, lowercase letters, digits, underscores (_), and periods (.). The package name cannot start with a digit or underscore (_) or end with a period (.). The package name must contain at least one period (.).
  --server_ids.[N]
    required    array<string>    body    Specifies the ID list of cloud phone servers.
```

## Examples

1. Run `hcloud CPH DeleteShareApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH DeleteShareApps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "package_name": "value",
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
hcloud CPH DeleteShareApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  jobs.[N].server_id
    string    Specifies the unique ID of a cloud phone server. This parameter is contained in tasks related to cloud phone servers.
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
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "server_id": "1234567b8bab40ffb711234cb80d0234"
    },
    {
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "server_id": "1678567b8bab40f93711234cb80d0764"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
