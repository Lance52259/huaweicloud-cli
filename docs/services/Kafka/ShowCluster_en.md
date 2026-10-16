# ShowCluster

This API is used to query Kafka cluster metadata.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/management/cluster`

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
```

## Examples

```bash
hcloud Kafka ShowCluster --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster.controller
    string    **Definition**:
    Controller ID.
    **Range**:
    N/A
  cluster.brokers.[N].host
    string    **Definition**:
    Node IP address.
    **Range**:
    N/A
  cluster.brokers.[N].port
    integer    **Definition**:
    Port.
    **Range**:
    N/A
  cluster.brokers.[N].broker_id
    string    **Definition**:
    Node ID.
    **Range**:
    N/A
  cluster.brokers.[N].is_controller
    boolean    **Definition**:
    Whether the broker is a controller.
    **Range**:
    - **true**: Yes
    - **false**: No
  cluster.brokers.[N].version
    string    **Definition**
    Server version.
    **Range**
    [- **1.1.0**](tag:hws,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,sbc,hk_sbc,cmcc,ax,srg)
    [- **2.3.0**](tag:g42,tm,hk_g42,ctc,hk_tm,dt,cmcc,ocb,hws_ocb)
    - **2.7**
    [- **3.x**](tag:hws,hws_hk,dt,sbc,hk_sbc,hcs,fcs,ctc,tm,hk_tm,hws_eu,ax,cmcc,srg)
  cluster.brokers.[N].register_time
    integer    **Definition**:
    Broker registration time, which is a Unix timestamp.
    **Range**:
    N/A
  cluster.brokers.[N].is_health
    boolean    **Definition**:
    Whether Kafka brokers can be connected.
    **Range**:
    - **true**: Yes
    - **false**: No
  cluster.topics_count
    integer    **Definition**:
    Number of topics.
    **Range**:
    N/A
  cluster.partitions_count
    integer    **Definition**:
    Number of partitions.
    **Range**:
    N/A
  cluster.online_partitions_count
    integer    **Definition**:
    Number of online partitions.
    **Range**:
    N/A
  cluster.replicas_count
    integer    **Definition**:
    Number of replicas.
    **Range**:
    N/A
  cluster.isr_replicas_count
    integer    **Definition**:
    Total number of in-sync replicas (ISRs).
    **Range**:
    N/A
  cluster.consumers_count
    integer    **Definition**:
    Number of consumer groups.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster": {
    "brokers": [
      {
        "broker_id": "0",
        "host": "192.168.0.159",
        "is_controller": false,
        "is_health": true,
        "port": 9093,
        "register_time": 1588754647872,
        "version": "1.1.0"
      },
      {
        "broker_id": "1",
        "host": "192.168.0.48",
        "is_controller": false,
        "is_health": true,
        "port": 9093,
        "register_time": 1588754647653,
        "version": "1.1.0"
      },
      {
        "broker_id": "2",
        "host": "192.168.0.212",
        "is_controller": true,
        "is_health": true,
        "port": 9093,
        "register_time": 1588754647284,
        "version": "1.1.0"
      }
    ],
    "consumers_count": 0,
    "controller": "2",
    "isr_replicas_count": 27,
    "online_partitions_count": 9,
    "partitions_count": 9,
    "replicas_count": 27,
    "topics_count": 3
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
