# ListStreams

This API is used to query all the streams created by the current tenant.

During query, you need to specify the stream from which the stream list is returned and the maximum number of streams returned in a single request.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/streams`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The maximum number of DIS streams to list in a single API call
  --start_stream_name
    optional    string    query    Name of the DIS stream to start the stream list with. The returned stream list does not contain this DIS stream name.If pagination query is required, this parameter is not transferred when you query data on the first page. If the value of **has_more_streams** is **true**, the query is performed on the next page. The value of **start_stream_name** is the name of the last stream in the query result of the first page.
```

## Examples

```bash
hcloud DIS ListStreams --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_number
    integer    Total number of all the DIS streams created by the current tenant
  stream_names.[N]
    array<string>    List of the streams meeting the current requests
  has_more_streams
    boolean    Whether there are more matching DIS streams
    
    - **true**: The disk will be deleted.
    - **false**: The disk will not be deleted.
  stream_info_list.[N].stream_name
    string    Stream name
  stream_info_list.[N].create_time
    integer    Time when the stream is created. The value is a 13-bit timestamp.
  stream_info_list.[N].retention_period
    integer    Period for storing data in units of hours
  stream_info_list.[N].status
    string    Current status of the stream.
    
    - **CREATING**
    - **RUNNING**
    - **TERMINATING**
    - **TERMINATED**
  stream_info_list.[N].stream_type
    string    Stream type
    
    - **COMMON**: a common stream with a bandwidth of 1 Mbit/s
    - **ADVANCED**: an advanced stream with a bandwidth of 5 Mbit/s
  stream_info_list.[N].data_type
    string    Source data type.
    
    - **BLOB**: a collection of binary data stored as a single entity in a database management system
    - **JSON**: an open-standard file format that uses human-readable text to transmit data objects consisting of attribute-value pairs and array data types
    - **CSV**: a simple text format for storing tabular data in a plain text file. Commas are used as delimiters.
    
    Default value: **BLOB**
  stream_info_list.[N].partition_count
    integer    Number of partitions.
    
    Partitions are the base throughput unit of the DIS stream.
  stream_info_list.[N].auto_scale_enabled
    boolean    Whether to enable auto scaling.
    
    - **true**: Auto scaling is enabled.
    - **false**: Auto scaling is disabled.
    
    By default, auto scaling is disabled.
  stream_info_list.[N].auto_scale_min_partition_count
    integer    Minimum number of partitions for automatic scale-down when auto scaling is enabled
  stream_info_list.[N].auto_scale_max_partition_count
    integer    Maximum number of partitions for automatic scale-up when auto scaling is enabled
  stream_info_list.[N].tags.[N].key
    string    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  stream_info_list.[N].tags.[N].value
    string    Value.
    
    - It can contain a maximum of 43 characters.
    
    - It can contain uppercase and lowercase letters, digits, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
    
    - It can only contain digits, letters, hyphens (-), and underscores (_).
  stream_info_list.[N].sys_tags.[N].key
    string    Tag key.
    
    - It cannot be left blank.
    
    - Its value must be **_sys_enterprise_project_id**.
  stream_info_list.[N].sys_tags.[N].status
    string    -
  stream_info_list.[N].sys_tags.[N].value
    string    Value.
    
    The value is the enterprise project ID, which needs to be obtained on the enterprise management page.
    
    - It is a 36-digit UUID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "has_more_streams": false,
  "stream_info_list": [
    {
      "auto_scale_enabled": false,
      "auto_scale_max_partition_count": 0,
      "auto_scale_min_partition_count": 0,
      "create_time": 1593569685875,
      "data_type": "BLOB",
      "partition_count": 1,
      "retention_period": 24,
      "status": "RUNNING",
      "stream_id": "8QM3Nt9YTLOwtUVYJhO",
      "stream_name": "newstream",
      "stream_type": "COMMON",
      "tags": []
    }
  ],
  "stream_names": [
    "newstream"
  ],
  "total_number": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
