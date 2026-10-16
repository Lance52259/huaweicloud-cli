# DeleteCerts

This interface is used to delete certificate files.

- Service: CSS (CSS)
- API Version: v1
- Request: `DELETE /v1.0/{{project_id}}/clusters/{{cluster_id}}/certs/{{cert_id}}/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cert_id
    required    string    path    Specified certificate file ID for deletion.
  --cluster_id
    required    string    path    Specify the cluster ID for deleting the certificate file.
```

## Examples

```bash
hcloud CSS DeleteCerts/v1 --cli-profile=profileName --project_id=value --cert_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
