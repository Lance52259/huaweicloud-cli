# ListInstanceSubscription

get instance health report subscription list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/health-report/{{instance_id}}/get-instance-subscription-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DAS ListInstanceSubscription --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].subscribe_id
    string    subscription ID
  [N].instance_id
    string    Instance ID
  [N].project_id
    string    project ID of the tenant in a certain Region
  [N].protocol
    string    protocol
  [N].endpoint
    string    address
  [N].topic
    string    topic
  [N].topic_urn
    string    topic address
  [N].obs_bucket_name
    string    bucket name
  [N].level
    string    risk level
  [N].locale
    string    Language
  [N].extra
    object    extra information
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "string"
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
