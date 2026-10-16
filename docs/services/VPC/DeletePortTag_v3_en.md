# DeletePortTag

This API is used to delete a tag from a specified port. This is an idempotent API. The tag key cannot be left blank or be an empty string. If the key of the tag to be deleted does not exist, 404 will be returned.

- Service: VPC (VPC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/ports/{{port_id}}/tags/{{tag_key}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --port_id
    required    string    path    The unique ID of a port.
    The value is a string in UUID format.
    The port with a given ID must exist.
  --tag_key
    required    string    path    Tag key
```

## Examples

```bash
hcloud VPC DeletePortTag/v3 --cli-profile=profileName --project_id=value --port_id=value --tag_key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
