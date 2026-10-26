# UpdateRepositoryWebhook

This API is used to update data of a single webhook under a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/hooks/{{hook_id}}`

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
  --description
    optional    string    body    **Definition**
    Description.
    **Range**
    Mandatory. Max. 200 characters.
  --merge_requests_events
    optional    boolean    body    **Definition**
    Whether to enable the MR event.
  --name
    optional    string    body    **Definition**
    Name.
    **Range**
    Mandatory. Max. 200 characters.
  --note_events
    optional    boolean    body    **Definition**
    Whether to enable the comment event.
  --note_plain_text_filter.[N]
    optional    array<string>    body    **Definition**
    Filtering rules of event comment text.
    **Range**
    0–50 characters for each string. Max. 10 strings.
  --push_events
    optional    boolean    body    **Definition**
    Whether to enable the push event.
  --push_events_branch_regex_filter
    optional    string    body    **Definition**
    Regular expression for push event branches filtering.
    **Range**
    Mandatory. Max. 500 characters.
  --tag_push_events
    optional    boolean    body    **Definition**
    Whether to enable the tag push event.
  --token
    optional    string    body    **Definition**
    Token value. When it is used as the return value, the mask is used to replace the actual value.
    **Range**
    Mandatory. Max. 2,000 characters.
  --token_type
    optional    string    body    **Definition**
    Token type. The default value is X-Repo-Token.
    **Range**
    Mandatory. Max. 200 characters.
  --url
    optional    string    body    **Definition**
    Webhook URL.
    **Range**
    Mandatory. Max. 500 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateRepositoryWebhook/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateRepositoryWebhook/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "value",
    "merge_requests_events": true,
    "name": "value",
    "note_events": true,
    "note_plain_text_filter": [
      {}
    ],
    "push_events": true,
    "push_events_branch_regex_filter": "value",
    "tag_push_events": true,
    "token": "value",
    "token_type": "value",
    "url": "value"
  },
  "path": {
    "hook_id": 1,
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateRepositoryWebhook/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_at": "2024-10-15T22:30:24+08:00",
  "description": "Code check",
  "id": 1,
  "merge_requests_events": false,
  "name": "Code check",
  "note_events": false,
  "push_events": true,
  "push_events_branch_regex_filter": ".*",
  "tag_push_events": true,
  "token": "",
  "token_type": "X-Repo-Token",
  "updated_at": "2024-10-15T22:30:24+08:00",
  "url": "https://demo.com"
}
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
