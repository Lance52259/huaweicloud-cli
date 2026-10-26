# ShowConsumerConnections

This API is used to query the consumer list of a consumer group.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/rocketmq/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/clients`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group
    required    string    path    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --is_detail
    optional    boolean    query    **Definition**
    Indicates whether to query the consumer details. The value **true** indicates that the detailed consumer list is queried. Otherwise, a simple consumer list is queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records to query.
    **Constraints**
    N/A
    **Range**
    1–50
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ShowConsumerConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ShowConsumerConnections --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_detail": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ShowConsumerConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_name
    string    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  online
    boolean    **Definition**
    Whether the consumer group is online.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  subscription_consistency
    boolean    **Definition**
    Whether subscriptions are consistent.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  total
    integer    **Definition**
    Total number of consumers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  next_offset
    integer    **Definition**
    Offset of the next page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  previous_offset
    integer    **Definition**
    Offset of the previous page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  clients.[N].language
    string    **Definition**
    Client language.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  clients.[N].version
    string    **Definition**
    Client version.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  clients.[N].client_id
    string    **Definition**
    Client ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  clients.[N].client_addr
    string    **Definition**
    Client address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  clients.[N].consume_type
    string    **Definition**
    Consumption type.
    **Constraints**
    N/A
    **Range**
    - **CONSUME_POP**: pop mode
    - **CONSUME_PASSIVELY**: push mode
    - **CONSUME_ACTIVELY**: pull mode
    **Default Value**
    N/A
  clients.[N].subscriptions.[N].topic
    string    **Definition**
    Name of the subscribed topic.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  clients.[N].subscriptions.[N].type
    string    **Definition**
    Subscription type.
    **Constraints**
    N/A
    **Range**
    - **TAG**: tag-based subscription.
    - **SQL92**: message-attribute-based subscription.
    **Default Value**
    N/A
  clients.[N].subscriptions.[N].expression
    string    Subscription tag.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clients": [
    {
      "client_addr": "192.168.0.1:65233",
      "client_id": "192.168.0.1@consumer1",
      "consume_type": "CONSUME_PASSIVELY",
      "language": "JAVA",
      "subscriptions": [
        {
          "expression": "tagA",
          "topic": "topicA",
          "type": "TAG"
        }
      ],
      "version": "V4_8_0"
    }
  ],
  "group_name": "test",
  "next_offset": -1,
  "online": true,
  "previous_offset": -1,
  "subscription_consistency": true,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
