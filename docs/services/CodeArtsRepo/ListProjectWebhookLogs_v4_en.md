# ListProjectWebhookLogs

This API is used to obtain the log lists of specified Webhooks in repository groups.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/hooks/{{hook_id}}/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --hook_id
    required    integer    path    **Definition**
    Webhook ID.
  --created_after
    optional    string    query    **Definition:**
    Start time of the search execution period.
  --created_before
    optional    string    query    **Definition:**
    End time of the search execution period.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --repository_id
    optional    integer    query    **Definition:**
    Repository ID.
  --uuid
    optional    string    query    **Definition:**
    Each time the Webhook sends a message, the request body contains the **uuid** field. UUIDs are unique. The UUID in the Webhook event related to a merge request will include the merge request IID. You can use the complete UUID or merge request IID.
    **Constraints:**
    Optional.
    **Value range:**
    1 to 100 characters.
    **Default value:**
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListProjectWebhookLogs/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListProjectWebhookLogs/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "hook_id": 1,
    "project_id": "value"
  },
  "query": {
    "created_after": "value",
    "created_before": "value",
    "limit": 1,
    "offset": 1,
    "repository_id": 1,
    "uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListProjectWebhookLogs/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<object>    **Definition:**
    Webhook execution log data, including the repository information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2025-05-23T14:54:37.78+08:00",
    "execution_duration": 0.01,
    "id": 664135687,
    "repository": {
      "id": 1,
      "namespace": "group/hello"
    },
    "response_status": "200",
    "trigger": "push_hooks",
    "updated_at": "2025-05-23T14:54:37.78+08:00",
    "url": "http://demo.com",
    "uuid": "161f36e5-fe6c-428d-9c17-1ce833f810e6",
    "web_hook_id": 990085
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
