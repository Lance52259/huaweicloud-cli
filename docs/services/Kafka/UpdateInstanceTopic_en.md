# UpdateInstanceTopic

This API is used to modify topics of a Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topics.[N].id
    optional    string    body    **Definition**
    Topic name, which cannot be modified.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].new_partition_brokers.[N]
    optional    array<integer>    body    **Definition**
    Broker list specified when partitions are added.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].new_partition_numbers
    optional    integer    body    **Definition**
    Number of partitions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].retention_time
    optional    integer    body    **Definition**
    Aging time in hour.
    **Constraints**
    N/A
    **Range**
    0–720
    **Default Value**
    N/A
  --topics.[N].sync_message_flush
    optional    boolean    body    **Definition**
    Whether synchronous flushing is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --topics.[N].sync_replication
    optional    boolean    body    **Definition**
    Whether synchronous replication is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --topics.[N].topic_desc
    optional    string    body    **Definition**
    Topic description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].topic_other_configs.[N].name
    optional    string    body    **Definition**
    Configuration name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --topics.[N].topic_other_configs.[N].value
    optional    string    body    **Definition**
    Configuration value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka UpdateInstanceTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka UpdateInstanceTopic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "topics": [
      {
        "id": "string",
        "new_partition_brokers": [
          {}
        ],
        "new_partition_numbers": 0,
        "retention_time": 0,
        "sync_message_flush": true,
        "sync_replication": true,
        "topic_desc": "string",
        "topic_other_configs": [
          {
            "name": "string",
            "value": "string"
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka UpdateInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
