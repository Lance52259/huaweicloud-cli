# UpdateMetadataOptions

This API is used to update specified BMS metadata options.
You can use this API to enable or disable the IMDS service or select an IMDS service version.

- Service: BMS (BMS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/baremetalservers/{{server_id}}/metadata-options`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID.
  --http_endpoint
    optional    string    body    Whether to disable the IMDS service.
  --http_tokens
    optional    string    body    Whether a token is required.
```

## Examples

```bash
hcloud BMS UpdateMetadataOptions --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
