# ListSnapshotConfigs

API for querying snapshot capturing templates

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/stream/snapshot`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    query    Domain name
  --app_name
    optional    string    query    Application name
  --limit
    optional    integer    query    Number of records on each page
    
    Value range: [1, 100]
    
    Default value: 10
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --page
    optional    integer    query    Page number
  --size
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListSnapshotConfigs/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListSnapshotConfigs/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "limit": 1,
    "offset": 1,
    "page": 1,
    "size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListSnapshotConfigs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records
  page
    integer    Page
  size
    integer    Size
  snapshot_config_list.[N].domain
    string    Ingest domain name
  snapshot_config_list.[N].app_name
    string    Application name
  snapshot_config_list.[N].auth_key
    string    Callback authentication key value
    
    Length range: [32-128]
    
    If callback authentication is required, specify this parameter. Otherwise, leave it empty.
  snapshot_config_list.[N].time_interval
    integer    Snapshot capturing frequency
    
    Value range: 5 to 3600
    
    Unit: second
  snapshot_config_list.[N].object_write_mode
    integer    Method for storing snapshots in an OBS bucket:
    - **0**: Full storage. All snapshot files are stored in an OBS bucket and named after the timestamp, for example, **snapshot**/*{domain}/{app_name}/{stream_name}/{UnixTimestamp}*.**jpg**.
     - **1**: Instant storage. Only the latest snapshot is saved. The new snapshot overwrites the original one, for example, **snapshot**/*{domain}/{app_name}/{stream_name}*.**jpg**.
  snapshot_config_list.[N].snapshot_mode
    string    **Definition**
    Snapshot option.
    **Constraints**
    N/A
    **Range**
      - **keyframe**: only captures and saves I-frames that meet the specified conditions.
      - **nokeyframe**: only captures and saves non-I-frames that meet the specified conditions.
      - **random**: randomly captures and saves I-frames and non-I-frames that meet the specified conditions.
    **Default Value**
    keyframe
  snapshot_config_list.[N].obs_location.bucket
    string    OBS bucket name
  snapshot_config_list.[N].obs_location.location
    string    Region where the OBS bucket is located. The region must be the same as that of the Live service.
  snapshot_config_list.[N].obs_location.object
    string    OBS object path, which complies with the OSS Object definition.
    - If this parameter is used for an input, a specific object must be specified.
    - If this parameter is used for an output, only the directory for storing the output needs to be specified.
  snapshot_config_list.[N].call_back_enable
    string    Whether to enable callback notification.
    - **on**: enabled
    - **off**: disabled
  snapshot_config_list.[N].call_back_url
    string    Address of the server for receiving callback notifications. The value must be a valid URL that contains a protocol, which can be HTTP or HTTPS. After snapshot capturing, Live pushes the snapshot status information to this address.
  snapshot_config_list.[N].call_back_area
    string    Region where the server for receiving callback notifications is located.
    - **mainland_china**: inside the Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    
    If this parameter is left empty, the default value is used.
  snapshot_config_list.[N].call_back_ssl_verify
    boolean    Whether to enable the SSL server certificate verification. This parameter is valid only when the callback URL uses HTTPS.
  snapshot_config_list.[N].call_back_ssl_ca
    string    The client verifies the trusted certificate of the server. This parameter is mandatory when **call_back_ssl_verify** is set to **true**.
  snapshot_config_list.[N].image_object_format
    string    Naming rule of stored snapshots. Only JPG files are supported.
    Including:
    - *{obs_object}*: OBS bucket path, that is, the value of **obs_location.object**
    - *{domain}*: domain name
    - *{app}*: application name
    - *{stream}*: stream name
    
    In the full storage mode:
    - *{unix_time}*: timestamp, in seconds
    - *{unix_time_milli}*: timestamp, in milliseconds
    - *{fmt_time_utc}*: UTC time in the format of YYYYMMDDhhmmss, for example, 20060102070405
    - *{fmt_time_local}*: local time in the format of YYYYMMDDhhmmss, for example, 20060102150405
    A time template is mandatory.
  snapshot_config_list.[N].image_access_protocol
    string    File access protocol for stored snapshots. Only HTTP and HTTPS formats are supported.
  snapshot_config_list.[N].image_access_domain
    string    Domain name for accessing snapshot storage files.
  limit
    integer    Number of records on each page
  offset
    integer    Offset
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "offset": 0,
  "snapshot_config_list": [
    {
      "app_name": "live",
      "domain": "testsnapshot.huawei.com",
      "object_write_mode": 1,
      "obs_location": {
        "bucket": "obs-d95a",
        "location": "region1",
        "object": "test1/"
      },
      "time_interval": 5
    },
    {
      "app_name": "src",
      "domain": "testsnapshot.huawei.com",
      "object_write_mode": 1,
      "obs_location": {
        "bucket": "obs-d95a",
        "location": "region1",
        "object": "test2/"
      },
      "time_interval": 5
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
