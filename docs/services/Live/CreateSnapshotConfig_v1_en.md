# CreateSnapshotConfig

API for creating a snapshot capturing template

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/stream/snapshot`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --app_name
    required    string    body    Application name
  --domain
    required    string    body    Ingest domain name
  --object_write_mode
    required    integer    body    Method for storing snapshots in an OBS bucket:
    - **0**: Full storage. All snapshot files are stored in an OBS bucket and named after the timestamp, for example, **snapshot**/*{domain}/{app_name}/{stream_name}/{UnixTimestamp}*.**jpg**.
     - **1**: Instant storage. Only the latest snapshot is saved. The new snapshot overwrites the original one, for example, **snapshot**/*{domain}/{app_name}/{stream_name}*.**jpg**.
  --obs_location.bucket
    required    string    body    OBS bucket name
  --obs_location.location
    required    string    body    Region where the OBS bucket is located. The region must be the same as that of the Live service.
  --time_interval
    required    integer    body    Snapshot capturing frequency
    
    Value range: 5 to 3600
    
    Unit: second
  --auth_key
    optional    string    body    Callback authentication key value
    
    Length range: [32-128]
    
    If callback authentication is required, specify this parameter. Otherwise, leave it empty.
  --call_back_area
    optional    string    body    Region where the server for receiving callback notifications is located.
    - **mainland_china**: inside the Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    
    If this parameter is left empty, the default value is used.
  --call_back_enable
    optional    string    body    Whether to enable callback notification.
    - **on**: enabled
    - **off**: disabled
  --call_back_ssl_ca
    optional    string    body    The client verifies the trusted certificate of the server. This parameter is mandatory when **call_back_ssl_verify** is set to **true**.
  --call_back_ssl_verify
    optional    boolean    body    Whether to enable the SSL server certificate verification. This parameter is valid only when the callback URL uses HTTPS.
  --call_back_url
    optional    string    body    Address of the server for receiving callback notifications. The value must be a valid URL that contains a protocol, which can be HTTP or HTTPS. After snapshot capturing, Live pushes the snapshot status information to this address.
  --image_access_domain
    optional    string    body    Domain name for accessing snapshot storage files.
  --image_access_protocol
    optional    string    body    File access protocol for stored snapshots. Only HTTP and HTTPS formats are supported.
  --image_object_format
    optional    string    body    Naming rule of stored snapshots. Only JPG files are supported.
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
  --obs_location.object
    optional    string    body    OBS object path, which complies with the OSS Object definition.
    - If this parameter is used for an input, a specific object must be specified.
    - If this parameter is used for an output, only the directory for storing the output needs to be specified.
  --snapshot_mode
    optional    string    body    **Definition**
    Snapshot option.
    **Constraints**
    N/A
    **Range**
      - **keyframe**: only captures and saves I-frames that meet the specified conditions.
      - **nokeyframe**: only captures and saves non-I-frames that meet the specified conditions.
      - **random**: randomly captures and saves I-frames and non-I-frames that meet the specified conditions.
    **Default Value**
    keyframe
```

## Examples

1. Run `hcloud Live CreateSnapshotConfig/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateSnapshotConfig/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_name": "value",
    "auth_key": "value",
    "call_back_area": "value",
    "call_back_enable": "value",
    "call_back_ssl_ca": "value",
    "call_back_ssl_verify": true,
    "call_back_url": "value",
    "domain": "value",
    "image_access_domain": "value",
    "image_access_protocol": "value",
    "image_object_format": "value",
    "object_write_mode": 1,
    "obs_location": {
      "bucket": "value",
      "location": "value",
      "object": "value"
    },
    "snapshot_mode": "value",
    "time_interval": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live CreateSnapshotConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
