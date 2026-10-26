# ShowMessages

This API is used to query a message with a specified time period.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/management/topics/{{topic}}/messages`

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
    required    string    path    **Definition**:
    Topic name.
    **Constraints**:
    A topic name must start with a letter and can only contain letters, hyphens (-), underscores (_), and digits.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --end_time
    optional    string    query    **Definition**:
    Query end time as a Unix timestamp.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    Current system time.
  --limit
    optional    integer    query    **Definition**:
    Number of messages returned on a page.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**:
    Offset, which is the position where the query starts.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    N/A
  --partition
    optional    string    query    **Definition**:
    Partition ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    The default value is **-1**, indicating that all partitions are queried.
  --start_time
    optional    string    query    **Definition**:
    Query start time as a Unix timestamp.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ShowMessages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ShowMessages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "partition": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ShowMessages --cli-profile=profileName --cli-jsonInput=request.json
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
    Partition ID.
    **Range**:
    N/A
  messages.[N].message_offset
    integer    **Definition**:
    Message ID.
    **Range**:
    N/A
  messages.[N].size
    integer    **Definition**:
    Message size, in bytes.
    **Range**:
    N/A
  messages.[N].timestamp
    integer    **Definition**:
    Message production time.
    The value is a Unix timestamp. The unit is millisecond.
    **Range**:
    N/A
  messages_count
    integer    **Definition**:
    Total number of messages.
    **Range**:
    N/A
  offsets_count
    integer    **Definition**:
    Total number of pages.
    **Range**:
    N/A
  offset
    integer    **Definition**:
    Current page number.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "messages": [
    {
      "message_offset": 7,
      "partition": 0,
      "size": 6,
      "timestamp": 1568125036045,
      "topic": "mytest"
    }
  ],
  "messages_count": 1,
  "offset": 1,
  "offsets_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
