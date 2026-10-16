# SaveCredentialForBatchInspection

Save AK/SK for backend tasks to access OBS and upload instance diagnostic reports.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/batch-inspection/save-credential`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ak
    required    string    body    AK
  --sk
    required    string    body    SK
```

## Examples

```bash
hcloud DAS SaveCredentialForBatchInspection --cli-profile=profileName --project_id=value --ak=value --sk=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the AK/SK saved successfully
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
