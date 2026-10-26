# UpdateTransfer

This API is used to update OBS dump, DIS dump, and DMS dump.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/transfers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_transfer_id
    required    string    body    Log dump ID.
  --log_transfer_info.log_storage_format
    required    string    body    Log dump format. Only RAW is supported, "JSON". RAW indicates the original log format, and JSON indicates the JSON log format. OBS dump and DIS dump support JSON and RAW. DMS dump supports RAW only.
  --log_transfer_info.log_transfer_detail.obs_bucket_name
    required    string    body    -
  --log_transfer_info.log_transfer_detail.obs_period
    required    integer    body    -
  --log_transfer_info.log_transfer_detail.obs_period_unit
    required    string    body    -
  --log_transfer_info.log_transfer_status
    required    string    body    Indicates the log dump status. ENABLE indicates that log dump is enabled, DISABLE indicates that log dump is disabled, and Exception indicates that log dump is abnormal.
  --log_group_id
    optional    string    body    -
  --log_streams.[N].log_stream_id
    optional    string    body    -
  --log_streams.[N].log_stream_name
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.dis_id
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.dis_name
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.invalid_field_value
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.kafka_id
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.kafka_topic
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.lts_tags.[N]
    optional    array<string>    body    -
  --log_transfer_info.log_transfer_detail.obs_dir_pre_fix_name
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.obs_encrypted_enable
    optional    boolean    body    -
  --log_transfer_info.log_transfer_detail.obs_encrypted_id
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.obs_eps_id
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.obs_prefix_name
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.obs_time_zone
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.obs_time_zone_id
    optional    string    body    -
  --log_transfer_info.log_transfer_detail.stream_tags.[N]
    optional    array<string>    body    -
  --log_transfer_info.log_transfer_detail.struct_fields.[N]
    optional    array<string>    body    -
  --log_transfer_info.log_transfer_detail.tags.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS UpdateTransfer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateTransfer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "log_group_id": "value",
    "log_streams": [
      {
        "log_stream_id": "value",
        "log_stream_name": "value"
      }
    ],
    "log_transfer_id": "value",
    "log_transfer_info": {
      "log_storage_format": "value",
      "log_transfer_detail": {
        "dis_id": "value",
        "dis_name": "value",
        "invalid_field_value": "value",
        "kafka_id": "value",
        "kafka_topic": "value",
        "lts_tags": [
          {}
        ],
        "obs_bucket_name": "value",
        "obs_dir_pre_fix_name": "value",
        "obs_encrypted_enable": true,
        "obs_encrypted_id": "value",
        "obs_eps_id": "value",
        "obs_period": 1,
        "obs_period_unit": "value",
        "obs_prefix_name": "value",
        "obs_time_zone": "value",
        "obs_time_zone_id": "value",
        "stream_tags": [
          {}
        ],
        "struct_fields": [
          {}
        ],
        "tags": [
          {}
        ]
      },
      "log_transfer_status": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS UpdateTransfer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{\"log_group_id\":\"9a7e2183-2d6d-4732-9a9b-e897fd4e49e0\",\"log_group_name\":\"lts-group-kafka\",\"log_streams\":[{\"log_stream_id\":\"839dac89-35af-4db2-ab4a-a7dda0d0d3f8\",\"log_stream_name\":\"lts-topic-kafka\"}],\"log_transfer_id\":\"ddced522-233a-4181-a5fc-7b458c819afc\",\"log_transfer_info\":{\"log_create_time\":1634802241847,\"log_storage_format\":\"JSON\",\"log_agency_transfer\":{\"agency_domain_id\":\"1d26cc8c86a840e28a4f8d0d078xxxxx\",\"agency_domain_name\":\"paas_apm_z004xxxxx_xx\",\"agency_name\":\"test20210325\",\"agency_project_id\":\"2a473356cca5487f8373be891bfxxxxx\",\"be_agency_domain_id\":\"1d26cc8c86a840e28a4f8d0d078xxxxx\",\"be_agency_project_id\":\"2a473356cca5487f8373be891bfxxxxx\"},\"log_transfer_detail\":{// When creating an OBS dump, the following parameters are returned: \"obs_period\":2,\"obs_prefix_name\":\"\",\"obs_period_unit\":\"min\",\"obs_transfer_path\":\"/0002/LogTanks/cn-north-7/\",\"obs_eps_id\":\"0\",\"obs_bucket_name\":\"0002\",\"obs_encrypted_enable\":false,\"obs_dir_pre_fix_name\":\"\"// When creating a DIS dump, the following parameters are returned: \"dis_id\":\"xxxxx\",\"dis_name\":\"xxxxxx\",// When creating a DMS dump, the following parameters are returned: \"kafka_id\":\"xxxxxx\",\"kafka_topic\":\"xxxxx\"},\"log_transfer_mode\":\"cycle\",\"log_transfer_status\":\"ENABLE\",\"log_transfer_type\":\"OBS\"}}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.0207",
  "error_msg": "The log stream is associated by transfer"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
