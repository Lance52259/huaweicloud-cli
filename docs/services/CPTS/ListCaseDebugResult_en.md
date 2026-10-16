# ListCaseDebugResult

This API is used to query test case debugging records.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/debug/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --author
    optional    string    query    Project ID of a user.
  --script_type
    optional    string    query    Case type. The value can be **GO** or **JAVA**.
  --test_suite_id
    optional    string    query    Project ID.
```

## Examples

```bash
hcloud CPTS ListCaseDebugResult --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  values
    array    Debugging result record list.
  values.error
    string    Error message about a case.
  values.exec_finish
    string    Time when a case is completed.
  values.exec_start
    string    Time when a case starts to be executed.
  values.name
    string    Case name.
  values.result
    string    Case debugging result.
  values.task_id
    string    Task ID.
  values.uri
    string    Case URI.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "values": [
    {
      "error": null,
      "exec_finish": null,
      "exec_start": null,
      "name": "Creating a case.",
      "result": null,
      "task_id": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
      "uri": 45793
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
