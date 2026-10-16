# ListInstanceJobs

List Tasks

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of results to return, default is 100, maximum is 100. **Note: offset and limit parameters must be used together.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together.**
  --status
    optional    string    query    Task status, supported statuses: Creating, Initializing, Running, Failed, Success
```

## Examples

```bash
hcloud SWR ListInstanceJobs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].id
    string    Task ID
  jobs.[N].instance_id
    string    Related instance ID
  jobs.[N].resource_id
    string    Resource ID
  jobs.[N].resource_name
    string    Resource name
  jobs.[N].type
    string    Type
  jobs.[N].status
    string    Status
  jobs.[N].reason
    string    Failure reason
  jobs.[N].created_at
    string    Instance creation time
  jobs.[N].updated_at
    string    Instance update time
  total
    integer    Total number of tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "created_at": "2021-05-12T03:50:38.305978Z",
      "id": "36db69c5-b2d5-11eb-b044-0255ac101219",
      "instance_id": "36ce7f50-b2d5-11eb-b044-0255ac101219",
      "reason": "failed to select cce cluster",
      "resource_id": "36ce7f50-b2d5-11eb-b044-0255ac101219",
      "resource_name": "test-public",
      "status": "Failed",
      "type": "CreateInstance",
      "updated_at": "2021-05-12T03:50:43.315473Z"
    }
  ],
  "total": 1
}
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
