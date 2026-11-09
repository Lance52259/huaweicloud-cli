# UpdateGroupWebhook

This API is used to update a Webhook in a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/groups/{{group_id}}/hooks/{{hook_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --hook_id
    required    integer    path    **Definition**
    Webhook ID.
  --name
    required    string    body    **Definition**
    Name.
    **Range**
    A maximum of 200 characters.
  --url
    required    string    body    **Definition**
    Webhook URL.
    **Range**
    A maximum of 500 characters.
  --description
    optional    string    body    **Definition**
    Description.
    **Range**
    A maximum of 200 characters.
  --merge_requests_events
    optional    boolean    body    **Definition**
    Whether to enable the merge request event.
    **Constraints**
    At least one of the following parameters must be transferred as **true**: **push_events**, **tag_push_events**, **merge_requests_events**, and **note_events**
  --note_events
    optional    boolean    body    **Definition**
    Whether to enable the comment event.
    **Constraints**
    At least one of the following parameters must be transferred as **true**: **push_events**, **tag_push_events**, **merge_requests_events**, and **note_events**
  --note_plain_text_filter.[N]
    optional    array<string>    body    **Definition**
    Filtering rules of event comment text.
    **Range**
    0 to 50 characters for each string. Max. 10 strings.
    **Constraints**
    **note_plain_text_filter** is associated with **note_events**. When **note_events** is set to **true**, the value of **note_plain_text_filter** must be a regular expression.
  --push_events
    optional    boolean    body    **Definition**
    Whether to enable the push event.
    **Constraints**
    At least one of the following parameters must be transferred as **true**: **push_events**, **tag_push_events**, **merge_requests_events**, and **note_events**
  --push_events_branch_regex_filter
    optional    string    body    **Definition**
    Regular expression for push event branches filtering.
    **Range**
    A maximum of 500 characters.
    **Constraints**
    **push_events_branch_regex_filter** is associated with **push_events**. When **push_events** is set to **true**, the value of **push_events_branch_regex_filter** must be a regular expression.
  --tag_push_events
    optional    boolean    body    **Definition**
    Whether to enable the tag push event.
    **Constraints**
    At least one of the following parameters must be transferred as **true**: **push_events**, **tag_push_events**, **merge_requests_events**, and **note_events**
  --token
    optional    string    body    **Definition**
    Token value. When it is used as the return value, the mask is used to replace the actual value.
    **Range**
    A maximum of 2,000 characters.
  --token_type
    optional    string    body    **Definition**
    Token type. The default value is **X-Repo-Token**.
    **Range**
    A maximum of 200 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateGroupWebhook/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateGroupWebhook/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "merge_requests_events": true,
    "name": "string",
    "note_events": true,
    "note_plain_text_filter": [
      {}
    ],
    "push_events": true,
    "push_events_branch_regex_filter": "string",
    "tag_push_events": true,
    "token": "string",
    "token_type": "string",
    "url": "string"
  },
  "path": {
    "group_id": 1,
    "hook_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateGroupWebhook/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  url
    string    **Definition**
    Webhook URL.
    **Range**
    Mandatory. Max. 500 characters.
  push_events
    boolean    **Definition**
    Whether to enable the push event.
  push_events_branch_regex_filter
    string    **Definition**
    Regular expression for push event branches filtering.
    **Range**
    Mandatory. Max. 500 characters.
  note_plain_text_filter.[N]
    array<string>    **Definition**
    Filtering rules of event comment text.
    **Range**
    0–50 characters for each string. Max. 10 strings.
  tag_push_events
    boolean    **Definition**
    Whether to enable the tag push event.
  merge_requests_events
    boolean    **Definition**
    Whether to enable the MR event.
  note_events
    boolean    **Definition**
    Whether to enable the comment event.
  token
    string    **Definition**
    Token value. When it is used as the return value, the mask is used to replace the actual value.
    **Range**
    Mandatory. Max. 2,000 characters.
  token_type
    string    **Definition**
    Token type. The default value is X-Repo-Token.
    **Range**
    Mandatory. Max. 200 characters.
  name
    string    **Definition**
    Name.
    **Range**
    Mandatory. Max. 200 characters.
  description
    string    **Definition**
    Description.
    **Range**
    Mandatory. Max. 200 characters.
  event_cfgs.[N].event_type
    string    **Definition**
    Event type.
    **Range**
    1 to 255 bytes.
  event_cfgs.[N].cfgs
    string    **Definition**
    Configuration information.
    **Range**
    1 to 255 bytes.
  project_cfgs.[N].branch_type
    integer    **Definition**
    Branch type.
    **Range**
    - **0**: Text.
    - **1**: Wildcard.
    - **2**: Regular expression.
  project_cfgs.[N].branch
    string    **Definition**
    Branch name configuration.
    **Range**
    1 to 255 bytes.
  project_cfgs.[N].project_type
    integer    **Definition**
    Repository name type.
    **Range**
    - **0**: Text.
    - **1**: Wildcard.
    - **2**: Regular expression.
  project_cfgs.[N].project
    string    **Definition**
    Repository name configuration.
    **Range**
    1 to 255 bytes.
  branch_cfgs.[N].branch_type
    integer    **Definition**
    Branch type.
    **Range**
    - **0**: Text.
    - **1**: Wildcard.
    - **2**: Regular expression.
  branch_cfgs.[N].branch
    string    **Definition**
    Branch name configuration.
    **Range**
    1 to 255 bytes.
  branch_cfgs.[N].project_type
    integer    **Definition**
    Repository name type.
    **Range**
    - **0**: Text.
    - **1**: Wildcard.
    - **2**: Regular expression.
  branch_cfgs.[N].project
    string    **Definition**
    Repository name configuration.
    **Range**
    1 to 255 bytes.
  id
    integer    **Definition**
    Webhook ID.
  created_at
    string    **Definition**
    Creation time.
    **Definition**
    yyyy-MM-dd'T'HH:mm:ss.SSSXXX
  updated_at
    string    **Definition**
    Update time.
    **Definition**
    yyyy-MM-dd'T'HH:mm:ss.SSSXXX
  service
    string    **Definition**
    Internal service name.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_at": "2024-10-15T22:30:24+08:00",
  "description": "Code check.",
  "event_cfgs": [
    {
      "cfgs": {
        "compare_type": null,
        "pattern": ""
      },
      "event_type": "cr-comment-added"
    }
  ],
  "id": 1,
  "merge_requests_events": false,
  "name": "Code check.",
  "note_events": false,
  "project_cfgs": [
    {
      "branch": "",
      "branch_type": null,
      "project": "",
      "project_type": 0
    }
  ],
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
