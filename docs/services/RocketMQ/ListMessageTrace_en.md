# ListMessageTrace

This API is used to query the message trace.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/trace`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**
    Message engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    reliability
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --msg_id
    required    string    query    **Definition**
    Message ID.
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
    N/A
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListMessageTrace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListMessageTrace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "msg_id": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ListMessageTrace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    number    **Definition**
    Total number.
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
  trace.[N].success
    boolean    **Definition**
    Successful or not.
    **Constraints**
    N/A
    **Range**
    - **true**: successful
    - **false**: failed
    **Default Value**
    N/A
  trace.[N].trace_type
    string    **Definition**
    Trace type.
    **Constraints**
    N/A
    **Range**
    - **Pub**: The producer successfully sends messages.
    - **SubBefore**: The consumer is ready to consume messages.
    - **SubAfter**: The consumer finishes consuming messages.
    - **EndTransaction**: Transactional messages are committed or rolled back.
    - **Receive**: The service side receives messages.
    - **Ack**: The consumer manually acknowledges consumption.
    **Default Value**
    N/A
  trace.[N].timestamp
    number    **Definition**
    Time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].group_name
    string    **Definition**
    Producer group or consumer group.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].cost_time
    number    **Definition**
    Duration.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].consume_status
    number    **Definition**
    Consumption status.
    **Constraints**
    N/A
    **Range**
     - **0**: Successful
     - **1**: Timeout
     - **2**: Exception
     - **3**: Null
     - **5**: Failed
    **Default Value**
    N/A
  trace.[N].topic
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
  trace.[N].msg_id
    string    **Definition**
    Message ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].offset_msg_id
    string    **Definition**
    Offset message ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].tags
    string    **Definition**
    Message tag.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].keys
    string    **Definition**
    Message keys.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].store_host
    string    **Definition**
    IP address of the host that stores the message.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].client_host
    string    **Definition**
    IP address of the host that generates the message.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].retry_times
    integer    **Definition**
    Number of retry times.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].body_length
    number    **Definition**
    Message body length.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].msg_type
    string    **Definition**
    Message type.
    **Constraints**
    N/A
    **Range**
    - **Normal_Msg**: normal message
    - **Trans_Msg_Half**: half message
    - **Trans_msg_Commit**: delivered message
    - **Delay_Msg**: delayed message
    - **Order_Msg**: ordered message
    **Default Value**
    N/A
  trace.[N].transaction_state
    string    **Definition**
    Transaction status.
    **Constraints**
    N/A
    **Range**
    - COMMIT_MESSAGE
    - ROLLBACK_MESSAGE
    - UNKNOW
    **Default Value**
    N/A
  trace.[N].transaction_id
    string    **Definition**
    Transaction ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  trace.[N].from_transaction_check
    boolean    **Definition**
    Whether the response is a transaction check response.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "next_offset": -1,
  "previous_offset": -1,
  "total": 1,
  "trace": [
    {
      "body_length": 11,
      "client_host": "127.0.0.1",
      "consume_status": 0,
      "cost_time": 47,
      "from_transaction_check": false,
      "group_name": "ProducerGroupName",
      "keys": "OrderID188",
      "msg_id": "7F000001561018B4AAC26B9A0D1D0004",
      "msg_type": "Normal_Msg",
      "offset_msg_id": "C0A8011700002774000000000000BE12",
      "request_id": "644F0069C829287CBBF26B9A54390000",
      "retry_times": 0,
      "store_host": "192.168.0.1:10101",
      "success": true,
      "tags": "TagA",
      "timestamp": 1634822858013,
      "topic": "aaaaa",
      "trace_type": "Pub",
      "transaction_id": "xxxxxx",
      "transaction_state": "COMMIT_MESSAGE"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
