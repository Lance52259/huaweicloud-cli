# UpdateImageMember

This API is used to accept or reject images shared by others. The rejected images cannot be used.

- Service: CPH (CPH)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cloud-phone/images/{{image_id}}/members`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Specifies the image ID.
  --status
    required    string    body    Specifies the status of an image sharing.
    - **accepted**: The sharing is accepted.
    - **rejected**: The sharing is rejected.
```

## Examples

```bash
hcloud CPH UpdateImageMember --cli-profile=profileName --project_id=value --image_id=value --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "95f25ae6120643ac9e0effd633b37b98"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
