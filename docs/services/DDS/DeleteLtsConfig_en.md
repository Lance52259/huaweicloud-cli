# DeleteLtsConfig

If you disassociate instance logs from the LTS log stream, the background will not upload instance logs to the LTS log stream.

- Service: DDS (DDS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/logs/lts-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --lts_configs.[N].instance_id
    optional    string    body    Specifies the instance ID.
  --lts_configs.[N].log_type
    optional    string    body    LTS log type, which cannot be empty. The options are as follows:
    - audit_log
```

## Examples

```bash
hcloud DDS DeleteLtsConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
