# ShowMqsInstanceMessages

This API is used to query the offset and content of a message.
 This API queries the message offset based on the timestamp and then queries the message content based on the offset.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/mqs/instances/{{instance_id}}/messages`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topic
    required    string    query    Topic name.
  --asc
    optional    boolean    query    Whether to sort messages by time.
  --download
    optional    boolean    query    Whether download is required.
  --end_time
    optional    string    query    End time (Unix timestamp, in millisecond).
     This parameter is mandatory when querying the message offset.
  --key
    optional    string    query    Message key.
  --limit
    optional    string    query    Number of messages to query.
  --message_id
    optional    string    query    Message ID.
  --message_offset
    optional    string    query    Message offset.
     This parameter is mandatory when querying the message content.
     If **start_time** and **end_time** are not empty, this parameter is invalid.
  --offset
    optional    string    query    Offset of the pagination query.
  --partition
    optional    string    query    Partition.
     This parameter is mandatory when querying the message content.
     If **start_time** and **end_time** are not empty, this parameter is invalid.
  --start_time
    optional    string    query    Start time (Unix timestamp, in millisecond).
     This parameter is mandatory when querying the message offset.
  --tag
    optional    string    query    Message tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ShowMqsInstanceMessages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ShowMqsInstanceMessages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "download": true,
    "end_time": "value",
    "key": "value",
    "limit": "value",
    "message_id": "value",
    "message_offset": "value",
    "offset": "value",
    "partition": "value",
    "start_time": "value",
    "tag": "value",
    "topic": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ShowMqsInstanceMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  messages.[N].app_id
    string    Application ID.
  messages.[N].huge_message
    boolean    Big data flag.
  messages.[N].key
    string    Message key.
  messages.[N].message_id
    string    Message ID.
  messages.[N].message_offset
    integer    Message offset.
  messages.[N].partition
    integer    Partition where the message is located.
  messages.[N].size
    integer    Message size.
  messages.[N].tag
    string    Message tag.
  messages.[N].timestamp
    integer    Topic name.
  messages.[N].topic
    string    Topic name.
  messages.[N].value
    string    Message content.
  size
    number    Total number of returned messages.
  total
    number    Total number of messages.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "messages": [
    {
      "app_id": "",
      "huge_message": false,
      "message_id": "",
      "message_offset": 4,
      "partition": 0,
      "size": 21,
      "tag": "",
      "timestamp": 1607598463502,
      "topic": "topic-test",
      "value": "hello world"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
