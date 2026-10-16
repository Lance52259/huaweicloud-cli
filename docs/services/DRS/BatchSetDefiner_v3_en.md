# BatchSetDefiner

The API is used to set whether to migrate all Definers to the user in batches.- If you select **Yes**, the Definers of all source database objects will be migrated to the user. Other users do not have permissions on database objects unless they are authorized.- If you select **No**, the Definers of all source database objects will not be changed. You need to migrate all accounts and permissions of the source database in the next step.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-replace-definer`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].replace_definer
    required    boolean    body    Whether to replace the definer with the user of the destination database.
```

## Examples

```bash
hcloud DRS BatchSetDefiner/v3 --cli-profile=profileName --project_id=value --jobs.[N].job_id=value --jobs.[N].replace_definer=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  count
    integer    Total number.
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Indicates the status.
    - success: success
    - failed: failed
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "count": 1,
  "results": [
    {
      "id": "7c685701-bfb5-4bb9-89f1-d0567f5jb502",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
