# ListInstanceConsumerGroupMembers

This API is used to query consumers in a specified consumer group.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/members`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Engine.
  --group
    required    string    path    Consumer group ID.
  --instance_id
    required    string    path    Instance ID.
  --host
    optional    string    query    Consumer address.
  --limit
    optional    integer    query    Maximum number of consumers returned in the current query. The default value is **10**. The value ranges from 1 to 50.
  --member_id
    optional    string    query    Consumer ID.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. Run `hcloud Kafka ListInstanceConsumerGroupMembers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListInstanceConsumerGroupMembers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "engine": "value",
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "host": "value",
    "limit": 1,
    "member_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud Kafka ListInstanceConsumerGroupMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  members.[N].member_id
    string    Consumer ID.
  members.[N].client_id
    string    Client ID.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "client_id": "consumer-1",
      "member_id": "consumer-1-6b8ee551-d499-47d4-9beb-ba1527496785"
    },
    {
      "client_id": "consumer-2",
      "member_id": "consumer-2-6b8ee551-d499-47d4-9beb-ba1527491125"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
