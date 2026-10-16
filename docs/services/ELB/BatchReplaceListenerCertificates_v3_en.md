# BatchReplaceListenerCertificates

This API is used to replace the certificate bound to different listeners.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/listeners/batch-replace-certificates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --listener_ids.[N]
    required    array<string>    body    **Definition**: Specifies the IDs of the listeners whose certificates will be replaced.
    **Constraints**: A maximum of 10 listeners' certificates can be replaced at a time.
    **Range**: N/A
    **Default value**: N/A
  --source_certificate_id
    required    string    body    **Definition**: Specifies the ID of the original certificate to be replaced.
    **Constraints**: N/A
    **Range**: N/A
    **Default value**: N/A
  --target_certificate_id
    required    string    body    **Definition**: Specifies the ID of the certificate that will replace the original one.
    **Constraints**: N/A
    **Range**: N/A
    **Default value**: N/A
```

## Examples

1. Run `hcloud ELB BatchReplaceListenerCertificates/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchReplaceListenerCertificates/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "listener_ids": [
      {}
    ],
    "source_certificate_id": "value",
    "target_certificate_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB BatchReplaceListenerCertificates/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**: Specifies the ID of the task for replacing the certificate bound to different listeners.
  listener_ids.[N]
    array<string>    **Definition**: Specifies the IDs of the listeners whose certificates will be replaced.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "6b76f5cb-cab8-48e2-919a-0ff55d230051",
  "listener_ids": [
    "5b2513ca-3290-46ad-b723-e47afb83b4d2",
    "c2d6bfd6-4eae-4995-8e5d-711fa592744c"
  ],
  "request_id": "8812a7b1-4201-45e9-8346-f12bf9a78f04"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
