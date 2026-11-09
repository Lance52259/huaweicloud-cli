# UpdateTracker

This API is used to modify configurations of a tracker, including trace transfer to OBS buckets, key event notifications, trace file encryption, management trace retrieval using Log Tank Service (LTS), trace file integrity check, and tracker enablement or disablement. Modifying tracker parameters does not affect the collected traces. After the modification is complete, the new rules are immediately applied to operation recording.

- Service: CTS (CTS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/tracker`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tracker_name
    required    string    body    Tracker name.
    When **tracker_type** is set to **system**, the default value **system** is used.
    When **tracker_type** is set to **data**, you need to set this parameter to a tracker name.
  --tracker_type
    required    string    body    Tracker type.
    The value can be **system** (management tracker) or **data** (data tracker).
    Both data and management trackers have the following parameters: **is_lts_enabled**, **obs_info**, and **is_support_validate**.
    Parameters for management trackers: **is_support_trace_files_encryption** and **kms_id**.
    Parameters for data trackers: **tracker_name** and **data_bucket**.
  --agency_name
    optional    string    body    Name of a cloud service agency. If this parameter is set to cts_admin_trust, a cloud service agency named cts_admin_trust is automatically created during tracker modification.
  --data_bucket.data_bucket_name
    optional    string    body    Name of the bucket tracked by a data tracker.
    - This parameter is mandatory when you enable or disable a data tracker.
    - This parameter is unavailable for a management tracker.
    - Once a tracker is created, the bucket that it tracks cannot be changed.
  --data_bucket.data_event.[N]
    optional    array<string>    body    Type of operations tracked by a data tracker.
    - This parameter is mandatory when you enable or disable a data tracker.
    - This parameter is unavailable for a management tracker.
  --is_lts_enabled
    optional    boolean    body    Whether trace analysis is enabled.
  --is_organization_tracker
    optional    boolean    body    Whether system tracker to apply to my organization.
    This parameter is only for management trackers. When **is_organization_tracker** is set to **true**, traces of all ORG members in the current region will be dumped to the OBS bucket or LTS log stream configured for the tracker. However, audit logs of other ORG members cannot be viewed on the trace list page.
  --is_support_trace_files_encryption
    optional    boolean    body    Whether trace files are encrypted during transfer to an OBS bucket.
    This parameter is valid only when **tracker_type** is set to **system**.
    It must be used together with **kms_id**.
  --is_support_validate
    optional    boolean    body    Whether trace file verification is enabled for trace transfer.
  --kms_id
    optional    string    body    ID of the key used for trace file encryption. The key ID is obtained from Key Management Service (KMS).
    This parameter is valid only when **tracker_type** is set to **system**.
    This parameter is mandatory when **is_support_trace_files_encryption** is set to **true**.
  --management_event_selector.exclude_service.[N]
    optional    array<string>    body    Indicates the cloud service that is not dumped.
    Currently, this parameter can only be KMS, indicating that the createDatakey event of the KMS will not be dumped to OBS and LTS.
  --obs_info.bucket_lifecycle
    optional    integer    body    Duration that traces are stored in the OBS bucket.
    This parameter is valid only when **tracker_type** is set to **data**.
  --obs_info.bucket_name
    optional    string    body    OBS bucket name. The value contains 3 to 63 characters and must start with a number or lowercase letter. Only lowercase letters, numbers, hyphens (-), and periods (.) are allowed.
  --obs_info.compress_type
    optional    string    body    Compression type, which can be JSON (no compression) or GZIP (compression). The default format is GZIP.
  --obs_info.file_prefix_name
    optional    string    body    File name prefix to mark trace files that need to be stored in an OBS bucket. The value contains 0 to 64 characters. Only letters, numbers, hyphens (-), underscores (_), and periods (.) are allowed.
  --obs_info.is_obs_created
    optional    boolean    body    Whether a new OBS bucket is created.
    When the value is **true**, you can create an OBS bucket to store trace files.
    When the value is **false**, you can select an existing OBS bucket to store trace files.
  --obs_info.is_sort_by_service
    optional    boolean    body    Whether to sort the path by cloud service. If this option is enabled, the cloud service name is added to the transfer file path. The default value is true.
  --status
    optional    string    body    Tracker status. The value can be **enabled** or **disabled**. If you change the value to **disabled**, the tracker stops recording traces.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CTS UpdateTracker --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CTS UpdateTracker --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "cts_admin_trust",
    "data_bucket": {
      "data_bucket_name": "string",
      "data_event": [
        {}
      ]
    },
    "is_lts_enabled": true,
    "is_organization_tracker": true,
    "is_support_trace_files_encryption": true,
    "is_support_validate": true,
    "kms_id": "13a4207c-7abe-4b68-8510-16b84c3b5504",
    "management_event_selector": {
      "exclude_service": [
        {}
      ]
    },
    "obs_info": {
      "bucket_lifecycle": "30",
      "bucket_name": "obs-f1da",
      "compress_type": "gzip",
      "file_prefix_name": "yO8Q",
      "is_obs_created": "true",
      "is_sort_by_service": true
    },
    "status": "disabled",
    "tracker_name": "data-tracker-name",
    "tracker_type": "system"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CTS UpdateTracker --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
