# UpdateServerMetadata

This API is used to update ECS metadata.

- If the metadata does not contain the target field, the field is automatically added.
- If the metadata contains the target field, the field value is automatically updated.
- If the field in the metadata is not requested, the field value remains unchanged.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/{{server_id}}/metadata`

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
    
    The data structure can be empty. If the value is empty, data is not updated.
    
    For a metadata tag:
    
    It contains a maximum of 255 Unicode characters and cannot be left blank. A tag can contain uppercase letters (A-Z), lowercase letters (a-z), digits (0-9), hyphens (-), underscores (_), colons (:), and periods (.).
    
    For a metadata value:
    
    It contains a maximum of 255 Unicode characters.
```

## Examples

```bash
hcloud ECS UpdateServerMetadata --cli-profile=profileName --project_id=value --server_id=value --metadata.{*}=value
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
    "key": "value"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
