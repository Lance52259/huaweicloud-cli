# ListSmnTopics

List SMN topic list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/health-report/get-smn-topic-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## Examples

```bash
hcloud DAS ListSmnTopics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether successful
  request_id
    string    Unique identifier ID of the request
  topic_count
    integer    Number of returned Topics
  topics.[N].topic_urn
    string    Topic urn
  topics.[N].name
    string    Create topic name
  topics.[N].display_name
    string    Topic display name
  topics.[N].push_policy
    string    Message push strategy, 0 means keep failed messages to failure queue, 1 means directly discard failed messages
  topics.[N].enterprise_project_id
    string    Enterprise project ID
  topics.[N].topic_id
    string    Topic ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
