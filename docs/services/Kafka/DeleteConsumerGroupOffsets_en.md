# DeleteConsumerGroupOffsets

This API is used to delete consumer offset in a specified topic.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/kafka/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/delete-offset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group
    required    string    path    Consumer group ID.
  --instance_id
    required    string    path    Instance ID.
  --topics.[N]
    optional    array<string>    body    Topic list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka DeleteConsumerGroupOffsets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka DeleteConsumerGroupOffsets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "topics": [
      {}
    ]
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka DeleteConsumerGroupOffsets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  topics.[N].name
    string    Topic name
  topics.[N].success
    boolean    Whether the consumer offset is deleted.
  topics.[N].error_code
    string    Error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topics": [
    {
      "error_code": "",
      "name": "topic-1",
      "success": true
    },
    {
      "error_code": "",
      "name": "topic-2",
      "success": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
