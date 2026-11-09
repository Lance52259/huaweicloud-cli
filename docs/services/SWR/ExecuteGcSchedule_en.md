# ExecuteGcSchedule

Executing an Artifact Cleanup Schedule

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/system/gc/schedule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ExecuteGcSchedule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ExecuteGcSchedule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "parameters": {
      "delete_untagged": true,
      "dry_run": true,
      "workers": 0
    },
    "schedule": {
      "type": "Manual"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ExecuteGcSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
