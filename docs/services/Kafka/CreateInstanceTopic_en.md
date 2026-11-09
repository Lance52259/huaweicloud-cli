# CreateInstanceTopic

This API is used to create a topic for a Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --id
    required    string    body    **Definition**:
    Topic name.
    **Constraints**:
    A topic name consists of 3 to 200 characters, starts with a letter, and contains only letters, hyphens (-), underscores (_), periods (.), and digits.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --partition
    optional    integer    body    **Definition**:
    Number of topic partitions, which is used to set the number of the consumption concurrency.
    **Constraints**:
    N/A
    **Range**:
    1–200
    **Default Value**:
    N/A
  --replication
    optional    integer    body    **Definition**:
    Number of replicas, which is configured to ensure data reliability.
    **Constraints**:
    The number of replicas is related to the number of brokers. If there are three brokers, the maximum number of replicas is 3.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --retention_time
    optional    integer    body    **Definition**:
    Message retention period.
    **Constraints**:
    N/A
    **Range**:
    1–720
    **Default Value**:
    72
  --sync_message_flush
    optional    boolean    body    **Definition**:
    Whether to enable synchronous flushing. Synchronous flushing causes performance deterioration.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Yes
    - **false**: No
    **Default Value**:
    **false**
  --sync_replication
    optional    boolean    body    **Definition**:
    Whether to enable synchronous replication.
    **Constraints**:
    N/A
    **Range**:
    - **true**: yes The **acks** parameter on the producer client must be set to **–1**. Otherwise, this parameter does not take effect.
    - **false**: no
    **Default Value**:
    **false**
  --topic_desc
    optional    string    body    **Definition**:
    Topic description.
    **Constraints**:
    N/A
    **Range**:
    0 to 200 characters
    **Default Value**:
    N/A
  --topic_other_configs.[N].name
    optional    string    body    **Definition**:
    Configuration name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --topic_other_configs.[N].value
    optional    string    body    **Definition**:
    Configuration value.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka CreateInstanceTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreateInstanceTopic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "id": "string",
    "partition": 0,
    "replication": 0,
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
hcloud Kafka CreateInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**:
    Topic name.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "test01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
