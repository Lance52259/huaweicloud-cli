# ListInstanceWebhookJobs

List Trigger Execution Jobs

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/webhook/policies/{{policy_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --namespace_name
    required    string    path    Namespace Name
  --policy_id
    required    integer    path    Trigger Policy ID
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --status
    optional    string    query    Status, optional values: Initialized, Pending, InProgress, Succeed, Failed, Stopped
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceWebhookJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceWebhookJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "policy_id": 1,
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceWebhookJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].id
    integer    Task ID
  jobs.[N].policy_id
    integer    Webhook policy ID
  jobs.[N].event_type
    string    Event type
  jobs.[N].notify_type
    string    Notification type
  jobs.[N].status
    string    Task status
  jobs.[N].status_text
    string    Status reason
  jobs.[N].job_detail
    string    Task details
  jobs.[N].created_at
    string    Creation time
  jobs.[N].updated_at
    string    Update time
  total
    integer    Total number of webhook policy execution tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "created_at": "2020-12-02T00:28:06.145239Z",
      "event_type": "SCANNING_COMPLETED",
      "id": 30173,
      "job_detail": "",
      "notify_type": "http",
      "policy_id": 16,
      "status": "running",
      "updated_at": "2020-12-04T09:16:56.339681Z"
    },
    {
      "created_at": "2020-12-02T00:28:02.112598Z",
      "event_type": "PULL_ARTIFACT",
      "id": 30038,
      "job_detail": "",
      "notify_type": "http",
      "policy_id": 16,
      "status": "error",
      "updated_at": "2020-12-04T09:16:56.333639Z"
    }
  ],
  "total": 2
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
