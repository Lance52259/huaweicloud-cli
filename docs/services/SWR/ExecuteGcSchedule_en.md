# ExecuteGcSchedule

Executing an Artifact Cleanup Schedule

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/system/gc/schedule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
  --parameters.workers
    required    integer    body    Number of workers for parallel execution of artifact cleanup tasks. Minimum value is 1, maximum value is 5.
  --schedule.type
    required    string    body    Schedule type. Valid value is 'Manual' (manual). 
    'Manual' means immediate triggering.
  --parameters.delete_untagged
    optional    boolean    body    Whether to delete artifacts without tags. The default value is false, which means artifacts without tags are not deleted.
  --parameters.dry_run
    optional    boolean    body    Whether to simulate task execution. The default value is false, which means non-simulation execution.
```

## Examples

1. Run `hcloud SWR ExecuteGcSchedule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ExecuteGcSchedule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "parameters": {
      "delete_untagged": true,
      "dry_run": true,
      "workers": 1
    },
    "schedule": {
      "type": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud SWR ExecuteGcSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  id
    integer    Artifact cleanup task ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
"{id: 1}"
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
