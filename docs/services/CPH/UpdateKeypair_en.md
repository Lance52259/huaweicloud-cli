# UpdateKeypair

This API is used to update the key pair for connecting to the cloud phone.

- Service: CPH (CPH)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cloud-phone/servers/open-access`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --servers.[N].keypair_name
    required    string    body    Specifies the key pair name.
  --servers.[N].server_id
    required    string    body    Specifies the cloud phone server ID, which can contain a maximum of 32 bytes.
```

## Examples

```bash
hcloud CPH UpdateKeypair --cli-profile=profileName --project_id=value --servers.[N].keypair_name=value --servers.[N].server_id=value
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
      "server_id": "ae4d231e44d2a4ccf612660a473fe1e3"
    },
    {
      "job_id": "1564567b8bab40f34711234cb80d5678",
      "server_id": "2347275010d3440d963d3fcb8931ff55"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
