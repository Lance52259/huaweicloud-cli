# DeleteHistoryTransactionExportTask

After the historical transaction collection switch is turned on, delete the OBS file corresponding to the historical transaction export task record.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/transaction/{{instance_id}}/delete-export-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type
  --instance_id
    required    string    path    Instance ID
  --task_id
    required    integer    body    Export task id
```

## Examples

```bash
hcloud DAS DeleteHistoryTransactionExportTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    integer    Export task id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
