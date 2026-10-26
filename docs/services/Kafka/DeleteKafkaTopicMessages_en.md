# DeleteKafkaTopicMessages

This API is used to delete Kafka messages.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/kafka/instances/{{instance_id}}/topics/{{topic}}/messages/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topic
    required    string    path    Topic name.
  --partitions.[N].offset
    optional    integer    body    Consumer offset.
  --partitions.[N].partition
    optional    integer    body    Partition.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka DeleteKafkaTopicMessages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka DeleteKafkaTopicMessages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "partitions": [
      {
        "offset": 1,
        "partition": 1
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka DeleteKafkaTopicMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  partitions.[N].partition
    integer    Partition.
  partitions.[N].result
    string    Returned result.
  partitions.[N].error_code
    string    Returned error code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "partitions": [
    {
      "error_code": null,
      "partition": 0,
      "result": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
