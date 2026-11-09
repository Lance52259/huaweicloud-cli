# CreateSinkTask

This API is used to create a dumping task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Instance dump ID.
    
    For details, see the data returned by the API for [querying an instance](ShowInstance.xml).
  --destination_type
    required    string    body    Storage type. Currently, only OBS is supported.
  --obs_destination_descriptor.access_key
    required    string    body    Access key ID (AK).
  --obs_destination_descriptor.consumer_strategy
    required    string    body    Dump start offset:
    
      - **latest**: Messages are consumed from the end of the topic.
    
      - **earliest**: Messages are consumed from the start of the topic.
    
    The default value is **latest**.
  --obs_destination_descriptor.deliver_time_interval
    required    integer    body    User-defined interval at which data is imported into OBS. If no data is pushed during the current interval, no dump file package will be generated.
    
    Value range: 30 to 900
    
    Unit: second
    
    > This parameter is mandatory if streaming data is dumped to OBS.
  --obs_destination_descriptor.destination_file_type
    required    string    body    **Definition**
    Dump file format. Only text is supported.
    **Range**
    TEXT
  --obs_destination_descriptor.obs_bucket_name
    required    string    body    Name of the OBS bucket used to store the data.
  --obs_destination_descriptor.partition_format
    required    string    body    Directory structure of the object file written into OBS. The directory structure is in the format of yyyy/MM/dd/HH/mm (time at which the dumping task was created).
    
      - **yyyy**: year.
    
      - **yyyy/MM**: year and month.
    
      - **yyyy/MM/dd**: year, month, and day.
    
      - **yyyy/MM/dd/HH**: year, month, day, and hour.
    
      - **yyyy/MM/dd/HH/mm**: year, month, day, hour, and minute. For example, 2017/11/10/14/49 means that the directory structure is 2017 > 11 > 10 > 14 > 49, where 2017 is the outermost folder.
    
    > After the data is dumped successfully, the storage directory structure is **obs_bucket_path/file_prefix/partition_format**. The default time zone is GMT+08:00.
  --obs_destination_descriptor.secret_key
    required    string    body    Secret access key (SK).
  --obs_destination_descriptor.topics
    required    string    body    Name of the topic list to be dumped. You can enter multiple topics and separate them with commas (,). Regular expressions are supported.
  --source_type
    required    string    body    Source data type. Currently, only BLOB is supported.
  --task_name
    required    string    body    Name of the dumping task.
  --obs_destination_descriptor.obs_path
    optional    string    body    OBS path. This parameter can be left blank by default.
    The value can contain a maximum of 64 characters, including letters, digits, underscores (_), hyphens (-), and slashes (/).
    This parameter is left blank by default.
  --obs_destination_descriptor.record_delimiter
    optional    string    body    Delimiter for the dump file, which is used to separate the user data that is written into the dump file.
    Options:
      - Comma (,)
      - Semicolon (;)
      - Vertical bar (|)
      - Newline (\n)
      - NULL
    
    Default value: newline (\n).
  --obs_destination_descriptor.topics_regex
    optional    string    body    Regular expression of the topics to be dumped. Set either the **topics_regex** parameter or **topics** parameter. Do not set both of them. Do not set it to ".*".
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka CreateSinkTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreateSinkTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "destination_type": "OBS",
    "obs_destination_descriptor": {
      "access_key": "string",
      "consumer_strategy": "latest",
      "deliver_time_interval": 0,
      "destination_file_type": "TEXT",
      "obs_bucket_name": "string",
      "obs_path": "string",
      "partition_format": "yyyy",
      "record_delimiter": "string",
      "secret_key": "string",
      "topics": "string",
      "topics_regex": "string"
    },
    "source_type": "BLOB",
    "task_name": "string"
  },
  "path": {
    "connector_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka CreateSinkTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "2962882a-386c-4c9d-bb59-3b4f55d82961"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
