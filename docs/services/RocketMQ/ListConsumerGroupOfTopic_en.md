# ListConsumerGroupOfTopic

This API is used to query the topic consumer group list.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/topics/{{topic}}/groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topic
    required    string    path    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of records returned in a query.
    **Constraints**
    N/A
    **Range**
    1–50
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset where the query starts.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud RocketMQ ListConsumerGroupOfTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListConsumerGroupOfTopic --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RocketMQ ListConsumerGroupOfTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  groups.[N]
    array<string>    **Definition**
    Consumer group list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total
    integer    **Definition**
    Total number of topics.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    "CID_JODIE_1",
    "test_consumer"
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
