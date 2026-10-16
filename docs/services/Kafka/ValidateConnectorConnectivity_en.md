# ValidateConnectorConnectivity

This API is used to verify the connector connectivity.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/connector/validate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Kafka ValidateConnectorConnectivity --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ValidateConnectorConnectivity --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "task": {
      "bootstrap_servers": "value",
      "cluster_name": "value",
      "compression_type": "value",
      "consumer_strategy": "value",
      "current_cluster_name": "value",
      "direction": "value",
      "instance_id": "value",
      "provenance_header_enabled": true,
      "rename_topic_enabled": true,
      "replication_factor": 1,
      "sasl_mechanism": "value",
      "security_protocol": "value",
      "sync_consumer_offsets_enabled": true,
      "task_num": 1,
      "topics_mapping": "value",
      "user_name": "value"
    },
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka ValidateConnectorConnectivity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
