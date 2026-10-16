# ShowKafkaCluster

This API is used to query Kafka cluster information.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/manage/cluster`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud Kafka ShowKafkaCluster --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster.brokers.[N].health
    boolean    **Definition**
    Whether the cluster is healthy.
    **Range**
    - **true**: Yes
    - **false**: No
  cluster.brokers.[N].host
    string    **Definition**
    Host address.
    **Range**
    N/A
  cluster.brokers.[N].port
    integer    **Definition**
    Port.
    **Range**
    N/A
  cluster.brokers.[N].broker_id
    string    **Definition**
    Node ID.
    **Range**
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
        "health": true,
        "host": "192.168.0.1",
        "port": 9092
      },
      {
        "broker_id": "1",
        "health": true,
        "host": "192.168.0.2",
        "port": 9092
      },
      {
        "broker_id": "2",
        "health": true,
        "host": "192.168.0.3",
        "port": 9092
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
