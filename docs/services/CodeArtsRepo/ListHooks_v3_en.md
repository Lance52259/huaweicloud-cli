# ListHooks

Get warehouse webhook

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v1/repositories/{{group_name}}/{{repository_name}}/hooks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_name
    required    string    path    Group Name (Example: git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git Group Name: Demo00228)
  --repository_name
    required    string    path    Repository name
  --hook_id
    optional    string    query    hook id
```

## Examples

```bash
hcloud CodeArtsRepo ListHooks/v3 --cli-profile=profileName --group_name=value --repository_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.hooks.[N].build_events
    boolean    Indicates whether to trigger the build_events event.
  result.hooks.[N].created_at
    string    Time when warehouse statistics are created.
  result.hooks.[N].enable_ssl_verification
    boolean    Indicates whether to use SSL authentication.
  result.hooks.[N].id
    integer    hook id
  result.hooks.[N].issues_events
    boolean    Trigger issues_events
  result.hooks.[N].merge_requests_events
    boolean    Whether to trigger the merge_requests_events event
  result.hooks.[N].note_events
    boolean    Indicates whether to trigger the note_events event.
  result.hooks.[N].pipeline_events
    boolean    Whether to trigger the pipeline_events event
  result.hooks.[N].project_id
    integer    Specifies the repository ID.
  result.hooks.[N].push_events
    boolean    Whether to trigger the push_events event
  result.hooks.[N].repository_update_events
    boolean    Whether to trigger the repository_update_events event
  result.hooks.[N].tag_push_events
    boolean    Whether to trigger the tag_push_events event
  result.hooks.[N].wiki_page_events
    boolean    Trigger wiki_page_events
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "hooks": [
      {
        "created_at": "2021-11-09 16:35:15",
        "enable_ssl_verification": false,
        "id": 2111600786,
        "issues_events": false,
        "merge_requests_events": false,
        "note_events": false,
        "pipeline_events": false,
        "project_id": 2111615967,
        "push_events": true,
        "repository_update_events": false,
        "tag_push_events": false,
        "wiki_page_events": false
      }
    ]
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
