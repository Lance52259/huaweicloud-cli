# ListDetailsConsumerGroup

Query Consumer Group Details

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/consumer-groups/{{consumer_group_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --consumer_group_name
    required    string    path    Consumer group name
  --group_id
    required    string    path    Log group ID. See how to obtain the project ID, account ID, log group ID, and log stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
  --stream_id
    required    string    path    Log stream ID. See how to obtain the project ID, account ID, log group ID, and log stream ID.
    Default value: None
    Minimum length: 36
    Maximum length: 36
```

## Examples

```bash
hcloud LTS ListDetailsConsumerGroup --cli-profile=profileName --project_id=value --consumer_group_name=value --group_id=value --stream_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "checkpoint": 1718863200000000500,
    "consumer_group_name": "test-1",
    "consumer_name": "51b9edf9-8854-490d-bbbf-2f9f3815d0cd",
    "project_id": "2a473356cca5487f8373be891bffc1cf",
    "shard_id": "lts-1",
    "update_time": 1718866370187
  }
]
```
### Error response example (HTTP 404)

```json
{
  "message": {
    "code": "LTS.2452",
    "details": "Failed to fetch consumer group"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.2452",
    "details": "Failed to fetch consumer group"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
