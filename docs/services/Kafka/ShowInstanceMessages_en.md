# ShowInstanceMessages

Kafka instances support two message query modes. The query scope and result are as follows:
- By creation time: If the creation time range of a message is known, use this mode. The message list and offset except the content are returned.
- By offset: If the partition and offset of the topic in which the message belongs are known, use this mode. The message list and complete content are returned.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/messages`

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
  --topic
    required    string    query    **Definition**:
    Topic name.
    **Constraints**:
    A topic name must start with a letter and can only contain letters, hyphens (-), underscores (_), and digits.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --asc
    optional    boolean    query    **Definition**:
    Whether to sort messages by time.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Yes
    - **false**: No
    **Default Value**:
    N/A
  --download
    optional    boolean    query    **Definition**:
    Whether to download messages to the local.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Yes
    - **false**: No
    **Default Value**:
    N/A
  --end_time
    optional    string    query    **Definition**
    End time.
    
    The value is a Unix timestamp, in millisecond.
    
    **Constraints**
    Mandatory for query by creation time.
    **Range**
    N/A
    **Default Value**
    N/A
  --exclude
    optional    string    query    **Definition**
    Setting a keyword excluded in the message body. All messages excluding the keyword are queried.
    **Constraints**
    Multiple keywords are separated by commas (,). The commas (,) are URL-encoded as %2C.
    **Range**
    The total number of included and excluded keywords cannot exceed 20.
    **Default Value**
    N/A
  --include
    optional    string    query    **Definition**
    Setting a keyword included in the message body. All messages including the keyword are queried.
    **Constraints**
    Multiple keywords are separated by commas (,). The commas (,) are URL-encoded as %2C.
    **Range**
    The total number of included and excluded keywords cannot exceed 20.
    **Default Value**
    N/A
  --key
    optional    string    query    **Definition**
    Setting a message key and all messages containing it are queried.
    **Constraints**
    A maximum of 10,000 messages within 200 MB can be queried. The top 10 messages can be returned.
    **Range**
    N/A
    **Default Value**
    N/A
  --keyword
    optional    string    query    **Definition**:
    Keyword for querying messages.
    **Constraints**:
    N/A
    **Range**:
    0 to 50 characters.
    **Default Value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Number of messages displayed on each page.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --message_offset
    optional    string    query    **Definition**
    Message offset.
    **Constraints**
    Mandatory for query by offset.
    
    If **start_time** and **end_time** are not empty, this parameter is invalid.
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    string    query    **Definition**:
    Page number.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --partition
    optional    string    query    **Definition**
    Partition.
    **Constraints**
    Mandatory for query by offset.
    
    If **start_time** and **end_time** are not empty, this parameter is invalid.
    **Range**
    N/A
    **Default Value**
    N/A
  --start_time
    optional    string    query    **Definition**
    Start time.
    
    The value is a Unix timestamp, in millisecond.
    
    **Constraints**
    Mandatory for query by creation time.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ShowInstanceMessages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ShowInstanceMessages --skeleton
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
    "exclude": "value",
    "include": "value",
    "key": "value",
    "keyword": "value",
    "limit": "value",
    "message_offset": "value",
    "offset": "value",
    "partition": "value",
    "start_time": "value",
    "topic": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ShowInstanceMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  messages.[N].topic
    string    **Definition**:
    Topic name.
    **Range**:
    N/A
  messages.[N].partition
    integer    **Definition**:
    Partition where the message is located.
    **Range**:
    N/A
  messages.[N].key
    string    **Definition**:
    Message key.
    **Range**:
    N/A
  messages.[N].value
    string    **Definition**:
    Message content.
    **Range**:
    N/A
  messages.[N].size
    integer    **Definition**:
    Message size.
    **Range**:
    N/A
  messages.[N].timestamp
    integer    **Definition**:
    Message production time. The value is a Unix timestamp. The unit is millisecond.
    **Range**:
    N/A
  messages.[N].huge_message
    boolean    **Definition**:
    Big data flag.
    **Range**:
    N/A
  messages.[N].message_offset
    integer    **Definition**:
    Message offset.
    **Range**:
    N/A
  messages.[N].message_id
    string    **Definition**:
    Message ID.
    **Range**:
    N/A
  messages.[N].app_id
    string    **Definition**:
    Application ID.
    **Range**:
    N/A
  messages.[N].tag
    string    **Definition**:
    Message tag.
    **Range**:
    N/A
  total
    integer    **Definition**:
    Total number of messages.
    **Range**:
    N/A
  size
    integer    **Definition**:
    Number of records on each page.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "messages": [
    {
      "app_id": "",
      "huge_message": false,
      "key": "test",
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
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
