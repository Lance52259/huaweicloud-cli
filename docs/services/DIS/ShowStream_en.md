# ShowStream

This API is used to query details about a specified stream.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/streams/{{stream_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Name of the stream to be queried
  --limit_partitions
    optional    integer    query    Max. number of partitions to list in a single API call.
  --start_partitionId
    optional    string    query    Name of the partition to start the partition list with. The returned partition list does not contain this partition.
```

## Examples

```bash
hcloud DIS ShowStream --cli-profile=profileName --project_id=value --stream_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  stream_name
    string    Stream name
  create_time
    integer    Time when the stream is created. The value is a 13-bit timestamp.
  last_modified_time
    integer    Time when a stream is the most recently modified. The value is a 13-bit timestamp.
  status
    string    Current status of the stream.
    
    - **CREATING**
    - **RUNNING**
    - **TERMINATING**
    - **TERMINATED**
  stream_type
    string    Stream type
    
    - **COMMON**: a common stream with a bandwidth of 1 Mbit/s
    - **ADVANCED**: an advanced stream with a bandwidth of 5 Mbit/s
  partitions.[N].status
    string    Current status of the partition
    
    - **CREATING**
    - **ACTIVE**
    - **DELETED**
    - **EXPIRED**
  partitions.[N].partition_id
    string    Unique identifier of the partition
  partitions.[N].hash_range
    string    Possible value range of the hash key used by the partition
  partitions.[N].sequence_number_range
    string    Sequence number range of the partition
  partitions.[N].parent_partitions
    string    Parent partition
  has_more_partitions
    boolean    Whether there are more matching partitions.
    
    - **true**: yes
    - **false**: no
  retention_period
    integer    Period for storing data in units of hours
  stream_id
    string    Unique identifier of the stream
  data_type
    string    Source data type.
    
    - **BLOB**: a collection of binary data stored as a single entity in a database management system
    - **JSON**: an open-standard file format that uses human-readable text to transmit data objects consisting of attribute-value pairs and array data types
    - **CSV**: a simple text format for storing tabular data in a plain text file. Commas are used as delimiters.
    
    Default value: **BLOB**
  data_schema
    string    Source data structure that defines JSON and CSV formats. It is described in the syntax of the Avro schema. For details about Avro, go to http://avro.apache.org/docs/current/#schemas.
  compression_format
    string    Data compression type. Currently, the following compression types are supported:
    
    - snappy
    - gzip
    - zip
    
    By default, data is not compressed.
  csv_properties.delimiter
    string    Data separator
  writable_partition_count
    integer    Total number of writable partitions (including partitions in ACTIVE state only)
  readable_partition_count
    integer    Total number of readable partitions (including partitions in ACTIVE and DELETED state).
  update_partition_counts.[N].create_timestamp
    integer    Scaling execution timestamp, which is a 13-digit timestamp.
  update_partition_counts.[N].src_partition_count
    integer    Number of partitions before scaling
  update_partition_counts.[N].target_partition_count
    integer    Number of partitions after scaling
  update_partition_counts.[N].result_code
    integer    Response code of the scaling operation
  update_partition_counts.[N].result_msg
    integer    Response to the scaling operation
  update_partition_counts.[N].auto_scale
    boolean    Whether the scaling operation is automatic
    
    - **true**: auto scaling
    - **false**: manual scaling
  tags.[N].key
    string    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  tags.[N].value
    string    Value.
    
    - It can contain a maximum of 43 characters.
    
    - It can contain uppercase and lowercase letters, digits, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
    
    - It can only contain digits, letters, hyphens (-), and underscores (_).
  sys_tags.[N].key
    string    Tag key.
    
    - It cannot be left blank.
    
    - Its value must be **_sys_enterprise_project_id**.
  sys_tags.[N].status
    string    -
  sys_tags.[N].value
    string    Value.
    
    The value is the enterprise project ID, which needs to be obtained on the enterprise management page.
    
    - It is a 36-digit UUID.
  auto_scale_enabled
    boolean    Whether to enable auto scaling.
    
    - **true**: Auto scaling is enabled.
    - **false**: Auto scaling is disabled.
    
    By default, auto scaling is disabled.
  auto_scale_min_partition_count
    integer    Minimum number of partitions for automatic scale-down when auto scaling is enabled.
  auto_scale_max_partition_count
    integer    Maximum number of partitions for automatic scale-up when auto scaling is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_scale_enabled": false,
  "auto_scale_max_partition_count": 0,
  "auto_scale_min_partition_count": 0,
  "create_time": 1593569685875,
  "data_type": "BLOB",
  "has_more_partitions": false,
  "last_modified_time": "1599050091026,",
  "partitions": [
    {
      "hash_range": "[0 : 9223372036854775807]",
      "partition_id": "shardId-0000000000",
      "sequence_number_range": "[289911 : 289927]",
      "status": "ACTIVE"
    }
  ],
  "readable_partition_count": 1,
  "retention_period": 24,
  "status": "RUNNING",
  "stream_id": "8QM3Nt9YTLOwtUVYJhO",
  "stream_name": "newstream",
  "stream_type": "COMMON",
  "tags": [],
  "writable_partition_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
