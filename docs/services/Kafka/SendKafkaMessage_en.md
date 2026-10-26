# SendKafkaMessage

This API is used to send specific messages to a Kafka instance on the console.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/messages/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --action_id
    required    string    query    Action ID, which is **send** for production.
  --body
    required    string    body    Message content.
  --topic
    required    string    body    Kafka topic.
  --property_list.[N].name
    optional    string    body    Feature name.
  --property_list.[N].value
    optional    string    body    Feature value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka SendKafkaMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka SendKafkaMessage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "body": "value",
    "property_list": [
      {
        "name": "value",
        "value": "value"
      }
    ],
    "topic": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka SendKafkaMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  topic
    string    Kafka topic
  body
    string    Message content.
  property_list.[N]
    array<object>    Topic partition information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "body": "XXXX",
  "property_list": [],
  "topic": "XXXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
