# NovaCreateServerMetadata

This API is used to configure ECS metadata.

When you call this API, all the metadata of this ECS will be deleted, and the ECS uses the value configured in the request.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v2.1/{{project_id}}/servers/{{server_id}}/metadata`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --metadata.{*}
    required    string    body    Specifies the user-defined metadata key-value pair.
    
    For a metadata key:
    
    It contains a maximum of 255 Unicode characters and cannot be left blank. A key can contain uppercase letters (A-Z), lowercase letters (a-z), digits (0-9), hyphens (-), underscores (_), colons (:), and periods (.).
    
    For a metadata value:
    
    A value contains a maximum of 255 Unicode characters.
```

## Examples

```bash
hcloud ECS NovaCreateServerMetadata --cli-profile=profileName --project_id=value --server_id=value --metadata.{*}=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metadata.{*}
    string    Specifies the user-defined metadata key-value pair.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metadata": {
    "key1": "value1",
    "key2": "value2"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
