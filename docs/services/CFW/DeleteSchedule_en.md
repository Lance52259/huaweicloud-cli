# DeleteSchedule

This API is used to delete a schedule.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/schedule/{{schedule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --schedule_id
    required    string    path    **Definition**
    Schedule ID. It can be obtained by calling the API for [querying the schedule list]. The value is obtained from **data.records.schedule_id** in the return value.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW DeleteSchedule --cli-profile=profileName --project_id=value --schedule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Schedule ID.
    **Range**
    N/A
  data.name
    string    **Definition**
    Name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "3ed296c8-96f7-4a6d-a1f8-746d4a8f867a",
    "name": "test"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
