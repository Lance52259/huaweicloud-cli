# ConsumeRecords

This API is used to download data from DIS streams.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --partition-cursor
    required    string    query    Data cursor, which needs to be obtained through the API for obtaining data cursors.
    
    Value: 1 to 512 characters.
    
    Note:
    
    The validity period of a cursor is 5 minutes.
  --max_fetch_bytes
    optional    integer    query    Maximum number of bytes that can be obtained for each request.
    
    Note:
    
    If the value is less than the size of a single record in the partition, the record cannot be obtained.
```

## Examples

```bash
hcloud DIS ConsumeRecords --cli-profile=profileName --project_id=value --partition-cursor=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].partition_key
    string    Partition key set when data is being uploaded.Note:If **partition_key** is transferred when data is uploaded, **partition_key** is returned when data is downloaded. If **partition_id** instead of **partition_key** is transferred when data is uploaded, no **partition_key** is returned.
  records.[N].sequence_number
    string    Sequence number of the data record
  records.[N].data
    string    Downloaded data
    
    The downloaded data is the serialized binary data (Base64-encoded character string).
    
    For example, the data returned by the data download API is "ZGF0YQ==", which is "data" after Base64 decoding.
  records.[N].timestamp
    integer    Timestamp when the record is written to DIS
  records.[N].timestamp_type
    string    Timestamp type
    
    - **CreateTime**: creation time.
  next_partition_cursor
    string    Next iterator.
    
    Note:
    
    The validity period of a cursor is 5 minutes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "next_partition_cursor": "eyJpdGVyR2VuVGltZSI6MTQ5MDk1MDE1Nzc0NywiU3RyZWFtTmFtZSI6IjY2MCIsIlNoYXJkSWQiOiIwIiwiU2hhcmRJdGVyYXRvclR5cGUiOiJBVF9TRVFVRU5DRV9OVU1CRVIiLCJTdGFydGluZ1NlcXVlbmNlTnVtYmVyIjoiMjIiLCJUaW1lU3RhbXAiOjB9",
  "records": [
    {
      "data": "MTExMTExMTExMTExMTExMTExMTExMTExMTExMTExMTEx",
      "partition_key": "0",
      "sequence_number": "485",
      "timestamp": 1527577402541,
      "timestamp_type": "CreateTime"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
