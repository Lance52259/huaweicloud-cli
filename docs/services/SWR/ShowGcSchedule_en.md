# ShowGcSchedule

Obtaining Artifact Cleanup Schedule Information

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/system/gc/schedule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
```

## Examples

```bash
hcloud SWR ShowGcSchedule --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  schedule.type
    string    Schedule type. Valid values are 'None' (none) and 'Custom' (custom). 
    'Custom' means triggering according to the specified cron schedule, while 'None' means canceling the scheduled plan.
  schedule.cron
    string    Cron expression, a time-based task scheduler. This value must be configured when type is set to Custom.
  schedule.next_scheduled_time
    string    Next scheduled execution time.
  parameters.delete_untagged
    boolean    Whether to delete artifacts without tags. The default value is false, which means artifacts without tags are not deleted.
  parameters.workers
    integer    Number of workers for parallel execution of artifact cleanup tasks. Minimum value is 1, maximum value is 5.
  parameters.dry_run
    boolean    Whether to simulate task execution. The default value is false, which means non-simulation execution.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"parameters\": {\"delete_untagged\":true,\"workers\":3}\",\n  \"schedule\": {\n    \"type\": \"Custom\",\n    \"cron\": \"0 2 * * *\",\n    \"next_scheduled_time\": \"2024-01-27T02:00:00Z\"\n  }\n}"
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
