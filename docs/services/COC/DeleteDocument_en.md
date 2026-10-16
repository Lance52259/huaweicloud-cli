# DeleteDocument

Deleting a Custom Job

- Service: COC (COC)
- API Version: v1
- Request: `DELETE /v1/documents/{{document_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --document_id
    required    string    path    Job UUID
```

## Examples

```bash
hcloud COC DeleteDocument --cli-profile=profileName --document_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    **Definition**:
    Job ID returned by the system when a job is deleted.
    **Value range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "DM20250607181512xxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
