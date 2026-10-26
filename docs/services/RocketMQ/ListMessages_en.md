# ListMessages

This API is used to query messages.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/messages`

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
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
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
  --topic
    required    string    query    Topic name.
  --end_time
    optional    string    query    End time. This parameter is mandatory when msg_id is not used for query.
  --key
    optional    string    query    Key of a message.
  --limit
    optional    integer    query    Number of records to query.
  --msg_id
    optional    string    query    **Definition**
    Message ID.
    **Constraints**
    Mandatory when a time range is not used for query.
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --queue
    optional    string    query    Queue.
  --start_time
    optional    string    query    Start time. This parameter is mandatory when msg_id is not used for query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListMessages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListMessages --skeleton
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
    "end_time": "value",
    "key": "value",
    "limit": 1,
    "msg_id": "value",
    "offset": 1,
    "queue": "value",
    "start_time": "value",
    "topic": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ListMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  messages.[N].msg_id
    string    **Definition**
    Message ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].instance_id
    string    **Definition**
    Instance ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].topic
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].store_timestamp
    number    **Definition**
    Time when the message is stored.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].born_timestamp
    number    **Definition**
    Time when the message is generated.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].reconsume_times
    integer    Number of retry times.
  messages.[N].body
    string    **Definition**
    Message body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].body_crc
    number    **Definition**
    Message body checksum.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].store_size
    number    **Definition**
    Storage size.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].property_list.[N].name
    string    **Definition**
    Attribute name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].property_list.[N].value
    string    **Definition**
    Attribute value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].born_host
    string    **Definition**
    IP address of the host that generates the message.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].store_host
    string    **Definition**
    IP address of the host that stores the message.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].queue_id
    integer    **Definition**
    Queue ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  messages.[N].queue_offset
    integer    **Definition**
    Offset in the queue.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total
    number    **Definition**
    Total number of messages.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "messages": [
    {
      "body": "xxxx",
      "body_crc": 1932557065,
      "born_host": "192.168.0.66:50098",
      "born_timestamp": 1648888166275,
      "instance_id": "11c45539-xxxx-xxxx-xxxx-812c41f61f30",
      "msg_id": "C0A807C9000027740000000000000030",
      "property_list": [
        {
          "name": "KEYS",
          "value": ""
        },
        {
          "name": "UNIQ_KEY",
          "value": "7F00000123DC6E0BE85808B037820000"
        },
        {
          "name": "CLUSTER",
          "value": "DmsCluster"
        },
        {
          "name": "TAGS",
          "value": ""
        }
      ],
      "queue_id": 2,
      "queue_offset": 0,
      "reconsume_times": 0,
      "store_host": "192.168.7.201:10100",
      "store_size": 175,
      "store_timestamp": 1648888166319,
      "topic": "topic-test"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
