# ListInstanceConsumerGroupMembers

This API is used to query consumers in a specified consumer group.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ListInstanceConsumerGroupMembers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListInstanceConsumerGroupMembers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ListInstanceConsumerGroupMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
