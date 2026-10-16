# UpdateBaremetalServerMetadata

This API is used to update BMS metadata. If the metadata does not contain the target field, the field is automatically added to the field. If the metadata contains the target field, the field value is automatically updated. If the field in the metadata is not requested, the field value remains unchanged.

- Service: BMS (BMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/baremetalservers/{{server_id}}/metadata`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID.
  --metadata.{*}
    required    string    body    Specifies the user-defined metadata key-value pair.
```

## Examples

```bash
hcloud BMS UpdateBaremetalServerMetadata --cli-profile=profileName --project_id=value --server_id=value --metadata.{*}=value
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
