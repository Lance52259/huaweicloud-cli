# ListQueues

This API is used to query queues of a virtual host.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/rabbitmq/{{project_id}}/instances/{{instance_id}}/vhosts/{{vhost}}/queues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for [querying all instances](ListInstancesDetails.xml) to obtain it. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --vhost
    required    string    path    **Definition**:
    Virtual host name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records on a page.
    **Constraints**:
    N/A
    **Range**:
    0–50
    **Default Value**:
    10.
  --offset
    optional    integer    query    **Definition**:
    Offset from which the query starts.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ ListQueues --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ ListQueues --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vhost": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RabbitMQ ListQueues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    **Definition**:
    Number of displayed records.
    **Range**:
    N/A
  total
    integer    **Definition**:
    Total number of queried records.
    **Range**:
    N/A
  items.[N].vhost
    string    **Definition**:
    Name of the virtual host to which the queue belongs.
    **Range**:
    N/A
  items.[N].name
    string    **Definition**:
    Queue name.
    **Range**:
    N/A
  items.[N].durable
    boolean    **Definition**:
    Whether to enable queue persistence.
    **Range**:
    - **true**: Yes
    - **false**: No
  items.[N].auto_delete
    boolean    **Definition**:
    Whether to enable automatic queue deletion.
    **Range**:
    - **true**: Yes
    - **false**: No
  items.[N].messages
    integer    **Definition**:
    Accumulated messages.
    **Range**:
    N/A
  items.[N].consumers
    integer    **Definition**:
    Connected consumers.
    **Range**:
    N/A
  items.[N].policy
    string    **Definition**
    Policy[ (The AMQP version does not support this parameter)](tag:hws,hws_hk,,hws_eu,srg).
    **Range**
    N/A
  items.[N].arguments.x-message-ttl
    integer    **Definition**:
    Message retention period. This parameter indicates for how long a message in this queue can be retained.
    **Range**:
    N/A
  items.[N].arguments.x-dead-letter-exchange
    string    **Definition**:
    Name of the dead letter exchange. Rejected and expired messages are re-sent to this exchange.
    **Range**:
    N/A
  items.[N].arguments.x-dead-letter-routing-key
    string    **Definition**:
    Routing key of the dead letter exchange. The dead letter exchange sends dead letter messages to the queue with a matching routing key.
    **Range**:
    N/A
  items.[N].arguments.x-queue-mode
    string    **Definition**
    Lazy queue[ (The AMQP version does not have this parameter because all messages are persisted by default)](tag:hws,hws_hk,hws_eu,srg).
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "arguments": {
        "x-dead-letter-exchange": "dead-exchange-deal",
        "x-dead-letter-routing-key": "dead-ex-routing-key",
        "x-message-ttl": 60000
      },
      "auto_delete": false,
      "consumers": 0,
      "durable": true,
      "messages": 0,
      "name": "queue10",
      "vhost": "test"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
