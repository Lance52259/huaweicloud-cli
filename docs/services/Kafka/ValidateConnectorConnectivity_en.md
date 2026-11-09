# ValidateConnectorConnectivity

This API is used to verify the connector connectivity.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/connector/validate`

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
  --type
    required    string    body    **Definition**:
    Smart Connect task type.
    **Range**:
    - **OBS_SINK**: dump
    - **KAFKA_REPLICATOR_SOURCE**: Kafka data replication
  --task.bootstrap_servers
    optional    string    body    **Definition**:
    Target Kafka instance address. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --task.cluster_name
    optional    string    body    **Definition**:
    Target Kafka instance name. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --task.compression_type
    optional    string    body    **Definition**:
    Compression algorithm. (Displayed only when the source type is Kafka.)
    **Range**:
    - **none**
    - **gzip**
    - **snappy**
    - **lz4**
    - **zstd**
  --task.consumer_strategy
    optional    string    body    **Definition**:
    Start offset. (Displayed only when the source type is Kafka.)
    **Range**:
    - **latest**: obtains the latest data.
    - **earliest**: obtains the earliest data.
  --task.current_cluster_name
    optional    string    body    **Definition**:
    Current Kafka instance name. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --task.direction
    optional    string    body    **Definition**:
    Synchronization direction. (Displayed only when the source type is Kafka.)
    **Range**:
    - **pull**
    - **push**
    - **two-way**
  --task.instance_id
    optional    string    body    **Definition**:
    Target Kafka instance ID. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --task.provenance_header_enabled
    optional    boolean    body    **Definition**:
    Whether to add the source header. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  --task.rename_topic_enabled
    optional    boolean    body    **Definition**:
    Whether to rename a topic. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  --task.replication_factor
    optional    integer    body    **Definition**:
    Number of replicas. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --task.sasl_mechanism
    optional    string    body    **Definition**:
    Target Kafka authentication mode. (Displayed only when the source type is Kafka.)
    **Range**:
    - **PLAIN**
    - **SCRAM-SHA-512**
  --task.security_protocol
    optional    string    body    **Definition**:
    Target Kafka authentication mode. (Displayed only when the source type is Kafka.)
    **Range**:
    - **PLAINTEXT**: SSL is disabled and data is transmitted in plaintext.
    - **SASL_SSL**: SASL is used for authentication. Data is encrypted with an SSL certificate for high-security transmission.
    - **SASL_PLAINTEXT**: SASL is used for authentication. Data is transmitted in plaintext for better performance.
  --task.sync_consumer_offsets_enabled
    optional    boolean    body    **Definition**:
    Whether to synchronize the consumer offset. (Displayed only when the source type is Kafka.)
    **Range**:
    - **true**: Yes
    - **false**: No
  --task.task_num
    optional    integer    body    **Definition**:
    Number of tasks. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --task.topics_mapping
    optional    string    body    **Definition**:
    Topic mapping. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
  --task.user_name
    optional    string    body    **Definition**:
    Username of a target Kafka instance. (Displayed only when the source type is Kafka.)
    **Range**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ValidateConnectorConnectivity --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ValidateConnectorConnectivity --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "task": {
      "bootstrap_servers": "string",
      "cluster_name": "string",
      "compression_type": "string",
      "consumer_strategy": "string",
      "current_cluster_name": "string",
      "direction": "string",
      "instance_id": "string",
      "provenance_header_enabled": true,
      "rename_topic_enabled": true,
      "replication_factor": 0,
      "sasl_mechanism": "string",
      "security_protocol": "string",
      "sync_consumer_offsets_enabled": true,
      "task_num": 0,
      "topics_mapping": "string",
      "user_name": "string"
    },
    "type": "string"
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
hcloud Kafka ValidateConnectorConnectivity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
