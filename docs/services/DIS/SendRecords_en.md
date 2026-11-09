# SendRecords

This API is used to upload data to DIS streams.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --records.[N].data
    required    string    body    Data to be uploaded.
    
    The uploaded data is the serialized binary data (character string encoded using Base64).
    
    For example, if the character string data needs to be uploaded, the character string after Base64 encoding is **ZGF0YQ==**.
  --stream_name
    required    string    body    Name of the stream
  --records.[N].explicit_hash_key
    optional    string    body    Hash value of the data to be written to the partition. The hash value overwrites the hash value of **partition_key**.
    
    Value range: 0 to long.max
  --records.[N].partition_id
    optional    string    body    Partition identifier of the stream.Two partition ID formats are available:- shardId-0000000000- 0For example, if a stream has three partitions, the partition IDs are **0**, **1**, and **2**, or **shardId-0000000000**, **shardId-0000000001**, and **shardId-0000000002**.
  --records.[N].partition_key
    optional    string    body    Partition to which data is written to.Note:If **partition_id** is transferred, it is preferentially used. If it is not transferred, **partition_key** is used.
  --stream_id
    optional    string    body    Unique ID of the stream.
    
    If no stream is found based on stream_name and stream_id is not empty, stream_id is used to search for the stream.
    
    Note:
    
    This parameter is mandatory when you upload data to a stream that has been authorized.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS SendRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS SendRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "records": [
      {
        "data": "ZGF0YQ==",
        "explicit_hash_key": "string",
        "partition_id": "shardId-0000000000",
        "partition_key": "string"
      }
    ],
    "stream_id": "string",
    "stream_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS SendRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failed_record_count
    integer    Number of data records that fail to be uploaded
  records.[N].partition_id
    string    ID of the partition to which data is uploaded
  records.[N].sequence_number
    string    Sequence number of the data to be uploaded. A sequence number is the unique identifier of each record. DIS automatically allocates a sequence number when the data producer calls the PutRecords operation to add data to the DIS stream. The sequence number of the same partition key usually changes with time. A longer interval between PutRecords requests results in a larger sequence number.
  records.[N].error_code
    string    Error code
  records.[N].error_message
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_record_count": 0,
  "records": [
    {
      "error_code": "string",
      "error_message": "string",
      "partition_id": "string",
      "sequence_number": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
