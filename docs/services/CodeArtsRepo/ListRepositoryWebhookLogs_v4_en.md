# ListRepositoryWebhookLogs

This API is used to obtain the log lists of specified Webhooks in repositories.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/hooks/{{hook_id}}/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --hook_id
    required    integer    path    **Definition**
    Webhook ID.
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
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

Run `hcloud CodeArtsRepo ListRepositoryWebhookLogs/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryWebhookLogs/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "hook_id": 1,
    "repository_id": 1
  },
  "query": {
    "created_after": "value",
    "created_before": "value",
    "limit": 1,
    "offset": 1,
    "uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryWebhookLogs/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition:**
    Webhook log ID.
  [N].web_hook_id
    integer    **Definition:**
    Webhook ID.
  [N].trigger
    string    **Definition:**
    Trigger type.
  [N].url
    string    **Definition:**
    Request address.
  [N].response_status
    string    **Definition:**
    Response status. The default value is the response code. If the Webhook address does not return a response or other exceptions occur, internal error is recorded.
  [N].execution_duration
    number    **Definition:**
    Response duration, in seconds.
  [N].uuid
    string    **Definition:**
    Each time the Webhook sends a message, the request body contains the **uuid** field. The value here is the **uuid** field of the record.
  [N].created_at
    string    **Definition:**
    Creation time.
  [N].updated_at
    string    **Definition:**
    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2025-05-23T14:54:37.78+08:00",
    "execution_duration": 0.01,
    "id": 664135687,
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
