# AddHooks

Submit code to automatically trigger compilation and building and add a repository hook.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v1/repositories/{{group_name}}/{{repository_name}}/hooks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_name
    required    string    path    Group Name (Example: git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git Group Name: Demo00228)
  --repository_name
    required    string    path    Repository name
  --hook_events.[N]
    required    array<string>    body    Trigger
  --hook_url
    required    string    body    Trigger URL
  --service
    required    string    body    Event Source
  --token
    optional    string    body    Security Token
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo AddHooks/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddHooks/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "hook_events": [
      {}
    ],
    "hook_url": "string",
    "service": "string",
    "token": "string"
  },
  "path": {
    "group_name": "value",
    "repository_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo AddHooks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.build_events
    boolean    Indicates whether to trigger the build_events event.
  result.created_at
    string    Time when warehouse statistics are created.
  result.enable_ssl_verification
    boolean    Indicates whether to use SSL authentication.
  result.id
    integer    hook id
  result.issues_events
    boolean    Trigger issues_events
  result.merge_requests_events
    boolean    Whether to trigger the merge_requests_events event
  result.note_events
    boolean    Indicates whether to trigger the note_events event.
  result.pipeline_events
    boolean    Whether to trigger the pipeline_events event
  result.project_id
    integer    Specifies the repository ID.
  result.push_events
    boolean    Whether to trigger the push_events event
  result.repository_update_events
    boolean    Whether to trigger the repository_update_events event
  result.tag_push_events
    boolean    Whether to trigger the tag_push_events event
  result.wiki_page_events
    boolean    Trigger wiki_page_events
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "build_events": null,
    "created_at": "2019-10-23 17:29:56",
    "enable_ssl_verification": false,
    "id": 5609,
    "issues_events": false,
    "merge_requests_events": false,
    "note_events": false,
    "pipeline_events": false,
    "project_id": 453489,
    "push_events": true,
    "repository_update_events": false,
    "tag_push_events": false,
    "wiki_page_events": false
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
