# DeleteImageMember

This API is used to delete a shared image.

- Service: CPH (CPH)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/cloud-phone/images/{{image_id}}/members/{{member_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Specifies the image ID.
  --member_id
    required    string    path    Specifies the IDs of the projects that the image is shared with.
```

## Examples

```bash
hcloud CPH DeleteImageMember --cli-profile=profileName --project_id=value --image_id=value --member_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  error_msg
    string    Specifies the error message returned for the task.
  error_code
    string    Specifies the task error code.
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
