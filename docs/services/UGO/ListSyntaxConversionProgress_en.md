# ListSyntaxConversionProgress

This API is used to query syntax conversion progress of objects.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/migration-projects/{{migration_project_id}}/syntax-conversion-progress`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --migration_project_id
    required    string    path    Migration project ID.
```

## Examples

```bash
hcloud UGO ListSyntaxConversionProgress --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_objects_count
    integer    Total number of objects.
  completed_objects_count
    integer    Number of objects whose syntax conversion was complete.
  objects_list.[N].object_type
    string    Object type.
  objects_list.[N].total_count
    integer    Total number of objects of this type.
  objects_list.[N].succeed_count
    integer    Number of objects that were converted.
  objects_list.[N].failed_count
    integer    Number of objects that failed to be converted.
  objects_list.[N].ignored_count
    integer    Number of ignored objects.
  objects_list.[N].manual_count
    integer    Number of objects that need to be manually modified.
  objects_list.[N].success_rate
    string    Success rate.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "completed_objects_count": 11,
  "objects_list": [
    {
      "failed_count": 0,
      "ignored_count": 0,
      "manual_count": 0,
      "object_type": "FUNCTION",
      "succeed_count": 6,
      "success_rate": "100.00%",
      "total_count": 6
    },
    {
      "failed_count": 2,
      "ignored_count": 0,
      "manual_count": 0,
      "object_type": "GRANT",
      "succeed_count": 3,
      "success_rate": "60.00%",
      "total_count": 5
    }
  ],
  "total_objects_count": 11
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
