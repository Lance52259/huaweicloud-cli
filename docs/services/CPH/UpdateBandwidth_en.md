# UpdateBandwidth

This API is used to modify the bandwidth used by a cloud phone. This API applies only to cloud phone servers that use system-defined networks.

- Service: CPH (CPH)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cloud-phone/bandwidths/{{band_width_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --band_width_id
    required    string    path    Specifies the bandwidth ID.
  --band_width_size
    required    integer    body    Specifies the increment step of a bandwidth.
    - ≤ 300 Mbit/s: The default minimum increment step is 1 Mbit/s.
    - 300 Mbit/s to 1,000 Mbit/s: The default minimum increment step is 50 Mbit/s.
    - > 1,000 Mbit/s: The default minimum increment step is 500 Mbit/s.
```

## Examples

```bash
hcloud CPH UpdateBandwidth --cli-profile=profileName --project_id=value --band_width_id=value --band_width_size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  error_msg
    string    Specifies the error message returned for the task.
  error_code
    string    Specifies the task error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "70bb40bef50e4a14b116a5a527fd7432"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
