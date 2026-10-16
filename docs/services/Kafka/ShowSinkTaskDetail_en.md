# ShowSinkTaskDetail

This API is used to query a dumping task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Instance dump ID.
    
    For details, see the data returned by the API for [querying an instance](ShowInstance.xml).
  --task_id
    required    string    path    Dumping task ID.
  --topic-info
    optional    string    query    Whether topic information is contained. The default value is **false**.
```

## Examples

```bash
hcloud Kafka ShowSinkTaskDetail --cli-profile=profileName --project_id=value --connector_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_name
    string    Name of the dumping task.
  destination_type
    string    Type of the dumping task.
  create_time
    integer    Time when the dumping task is created.
  status
    string    **Definition**
    Dump task status.
    **Range**
    - **PAUSED**
    - **RUNNING**
    - **WAITING**
    - **RESTARTING**
  topics
    string    Topic list or topic regular expression of the dumping task.
  obs_destination_descriptor.consumer_strategy
    string    Message consumption policy:
     - **latest**: Messages are consumed from the end of the topic.
     - **earliest**: Messages are consumed from the start of the topic.
    
    The default value is **latest**.
  obs_destination_descriptor.destination_file_type
    string    **Definition**
    Dump file format. Only text is supported.
    **Range**
    TEXT
  obs_destination_descriptor.obs_bucket_name
    string    Name of the OBS bucket used to store the data.
  obs_destination_descriptor.obs_path
    string    OBS path.
  obs_destination_descriptor.partition_format
    string    Directory structure of the object file written into OBS. The directory structure is in the format of yyyy/MM/dd/HH/mm (time at which the dumping task was created).
      - **yyyy**: year.
      - **yyyy/MM**: year and month.
      - **yyyy/MM/dd**: year, month, and day.
      - **yyyy/MM/dd/HH**: year, month, day, and hour.
      - **yyyy/MM/dd/HH/mm**: year, month, day, hour, and minute. For example, 2017/11/10/14/49 means that the directory structure is 2017 > 11 > 10 > 14 > 49, where 2017 is the outermost folder.
    > After the data is dumped successfully, the storage directory structure is **obs_bucket_path/file_prefix/partition_format**. The default time zone is GMT+08:00.
  obs_destination_descriptor.record_delimiter
    string    Delimiter for the dump file, which is used to separate the user data that is written into the dump file.
    Options:
      - Comma (,)
      - Semicolon (;)
      - Vertical bar (|)
      - Newline (\n)
      - NULL
    
    Default value: newline (\n).
  obs_destination_descriptor.deliver_time_interval
    integer    User-defined interval at which data is imported into OBS. If no data is pushed during the current interval, no dump file package will be generated.
    Value range: 30 to 900
    Default value: 300
    Unit: second
    > This parameter is mandatory if streaming data is dumped to OBS.
  obs_destination_descriptor.obs_part_size
    integer    Size (in bytes) of each file to be uploaded.
    Default value: **5242880**.
  topics_info.[N].topic
    string    Topic name.
  topics_info.[N].partitions.[N].partition_id
    string    Partition ID.
  topics_info.[N].partitions.[N].status
    string    **Definition**
    Running status.
    **Range**
    The value is consistent with the instance status range. For details, see [Instance Status](kafka-api-180514012.xml).
  topics_info.[N].partitions.[N].last_transfer_offset
    string    Offset of dumped messages.
  topics_info.[N].partitions.[N].log_end_offset
    string    Message offset.
  topics_info.[N].partitions.[N].lag
    string    Number of stacked messages.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1628126621283,
  "destination_type": "OBS",
  "obs_destination_descriptor": {
    "consumer_strategy": "earliest",
    "deliver_time_interval": 300,
    "destination_file_type": "TEXT",
    "obs_bucket_name": "testobs",
    "obs_part_size": 5242880,
    "obs_path": "obsTransfer-56997523",
    "partition_format": "yyyy/MM/dd/HH/mm",
    "record_delimiter": "\n\n"
  },
  "status": "RUNNING",
  "task_name": "obsTransfer-56997523",
  "topics": "topic-sdk-no-delete",
  "topics_info": [
    {
      "partitions": [
        {
          "lag": "0",
          "last_transfer_offset": "3",
          "log_end_offset": "3",
          "partition_id": "2",
          "status": "RUNNING"
        },
        {
          "lag": "0",
          "last_transfer_offset": "3",
          "log_end_offset": "3",
          "partition_id": "1",
          "status": "RUNNING"
        },
        {
          "lag": "0",
          "last_transfer_offset": "3",
          "log_end_offset": "3",
          "partition_id": "0",
          "status": "RUNNING"
        }
      ],
      "topic": "topic-sdk-no-delete"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
