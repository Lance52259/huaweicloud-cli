# UpdateInstanceConsumerGroup

This API is used to modify a specified consumer group.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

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
  --group_desc
    optional    string    body    **Definition**
    Consumer group description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --group_name
    optional    string    body    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka UpdateInstanceConsumerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateInstanceConsumerGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_desc": "string",
    "group_name": "string"
  },
  "path": {
    "engine": "value",
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka UpdateInstanceConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
