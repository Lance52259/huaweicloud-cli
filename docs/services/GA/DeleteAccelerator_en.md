# DeleteAccelerator

This API is used to delete a global accelerator.

- Service: GA (GA)
- API Version: v1
- Request: `DELETE /v1/accelerators/{{accelerator_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --accelerator_id
    required    string    path    Specifies the global accelerator ID.
```

## Examples

```bash
hcloud GA DeleteAccelerator --cli-profile=profileName --accelerator_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
