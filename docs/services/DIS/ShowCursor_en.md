# ShowCursor

This API is used to obtain data cursors.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cursors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --partition-id
    required    string    query    Partition identifier of the stream.Two partition ID formats are available:- shardId-0000000000- 0For example, if a stream has three partitions, the partition IDs are **0**, **1**, and **2**, or **shardId-0000000000**, **shardId-0000000001**, and **shardId-0000000002**.
  --stream-name
    required    string    query    Name of the stream
  --cursor-type
    optional    string    query    Cursor type.- **AT_SEQUENCE_NUMBER**: Data is read from the position denoted by a specific sequence number (that is defined by **starting-sequence-number**). This type is the default cursor type.- **AFTER_SEQUENCE_NUMBER**: Data is read right after the position denoted by a specific sequence number (that is defined by **starting-sequence-number**).- **TRIM_HORIZON**: Data is read from the earliest valid record stored in the partition. For example, a tenant used a DIS stream to upload three pieces of data A1, A2, and A3. Assuming that A1 expires but A2 and A3 are still valid after a period of time, if the tenant specifies **TRIM_HORIZON** for downloading data, only A2 and A3 can be downloaded.- **LATEST**: Data is read just after the most recent record in the partition. This setting ensures that you always read the most recent data in the partition.- **AT_TIMESTAMP**: Data is read from the position denoted by a specific timestamp.
  --starting-sequence-number
    optional    string    query    Sequence number. A sequence number is the unique identifier of each record. DIS automatically allocates a sequence number when the data producer calls the PutRecords operation to add data to the DIS stream. The sequence number of the same partition key usually changes with time. A longer interval between PutRecords requests results in a larger sequence number.The sequence number is closely related to cursor types **AT_SEQUENCE_NUMBER** and **AFTER_SEQUENCE_NUMBER**. The two parameters determine the location of the data to be accessed.Value range: 0 to 9223372036854775807
  --timestamp
    optional    integer    query    Timestamp when the data record starts to be read, which is closely related to cursor type **AT_TIMESTAMP**. The two parameters determine the position of the data to be read.
    
    Note:
    
    This timestamp is accurate to milliseconds.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS ShowCursor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS ShowCursor --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cursor-type": "value",
    "partition-id": "value",
    "starting-sequence-number": "value",
    "stream-name": "value",
    "timestamp": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS ShowCursor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  partition_cursor
    string    Data cursor
    
    Value: 1 to 512 characters.
    
    Note:
    
    The validity period of a cursor is 5 minutes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "partition_cursor": "eyJnZXRJdGVyYXRvclBhcmFtIjp7InN0cmVhbS1uYW1lIjoianpjIiwicGFydGl0aW9uLWlkIjoiMCIsImN1cnNvci10eXBlIjoiQVRfU0VRVUVOQ0VfTlVNQkVSIiwic3RhcnRpbmctc2VxdWVuY2UtbnVtYmVyIjoiMTAifSwiZ2VuZXJhdGVUaW1lc3RhbXAiOjE1MDYxNTk1NjM0MDV9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
