# CreateTracker

When you enable CTS, a tracker is automatically created to associate with the cloud services you are using and record all operations on the services. A management tracker and multiple data trackers can be created by an account in a region.Operation records (traces) are retained for 7 days and you can check them on the CTS console. To store traces for a longer period, you can transfer them to an Object Storage Service (OBS) bucket in real time.

- Service: CTS (CTS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/tracker`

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
    optional    string    body    Name of a cloud service agency. If this parameter is set to cts_admin_trust, a cloud service agency named cts_admin_trust is automatically created during tracker creation.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CTS CreateTracker --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CTS CreateTracker --skeleton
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
hcloud CTS CreateTracker --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    Unique tracker ID.
  create_time
    integer    Timestamp when the tracker was created.
  kms_id
    string    ID of the key used for trace file encryption. The key ID is obtained from Key Management Service (KMS).This parameter is mandatory when **tracker_type** is **system** and **is_support_trace_files_encryption** is **true**.
  is_support_validate
    boolean    Whether trace file verification is enabled.
  is_organization_tracker
    boolean    Whether system tracker to apply to my organization.
    This parameter is only for management trackers. When **is_organization_tracker** is set to **true**, traces of all ORG members in the current region will be dumped to the OBS bucket or LTS log stream configured for the tracker. However, audit logs of other ORG members cannot be viewed on the trace list page.
  management_event_selector.exclude_service.[N]
    array<string>    Indicates the cloud service that is not dumped.
    Currently, this parameter can only be KMS, indicating that the createDatakey event of the KMS will not be dumped to OBS and LTS.
  lts.is_lts_enabled
    boolean    Whether traces are synchronized to LTS for trace search and analysis.
  lts.log_group_name
    string    Name of the log group that CTS creates in LTS.
  lts.log_topic_name
    string    Name of the log stream that CTS creates in LTS.
  tracker_type
    string    Tracker type.
    The value can be **system** (management tracker) or **data** (data tracker).
  domain_id
    string    Account ID. For details, see section "Obtaining the Account ID and Project ID" in *Cloud Trace Service API Reference*.
  project_id
    string    Project ID
  tracker_name
    string    Tracker name. The value is **system**.
  agency_name
    string    Name of a cloud service agency.
  status
    string    Tracker status. The value can be **enabled**, **disabled**, or **error**. If the value is **error**, the **detail** field is required for specifying the source of the error.
  detail
    string    This parameter is returned only when the tracker status is **error**. It indicates the cause of the abnormal status, and its value can be **bucketPolicyError**, **noBucket**, or **arrears**.
  is_support_trace_files_encryption
    boolean    Whether trace files are encrypted during transfer to an OBS bucket.
    This parameter must be used together with **kms_id**.
    This function is supported only when the value of **tracker_type** is **system**.
  obs_info.bucket_name
    string    OBS bucket name. The value contains 3 to 63 characters and must start with a number or lowercase letter. Only lowercase letters, numbers, hyphens (-), and periods (.) are allowed.
  obs_info.file_prefix_name
    string    File name prefix to mark trace files that need to be stored in an OBS bucket. The value contains 0 to 64 characters. Only letters, numbers, hyphens (-), underscores (_), and periods (.) are allowed.
  obs_info.is_obs_created
    boolean    Whether the OBS bucket is automatically created by the tracker.
  obs_info.is_authorized_bucket
    boolean    Whether CTS has been granted permissions to perform operations on the OBS bucket.
  obs_info.bucket_lifecycle
    integer    Duration that traces are stored in the OBS bucket.
    This parameter is valid only when **tracker_type** is set to **data**.
  obs_info.compress_type
    string    Compression type, which can be JSON (no compression) or GZIP (compression). The default format is GZIP.
  obs_info.is_sort_by_service
    boolean    Whether to sort the path by cloud service. If this option is enabled, the cloud service name is added to the transfer file path. The default value is true.
  data_bucket.data_bucket_name
    string    OBS bucket name. The value contains 3 to 63 characters and must start with a number or lowercase letter. Only lowercase letters, numbers, hyphens (-), and periods (.) are allowed.
  data_bucket.search_enabled
    boolean    Whether the logs of the tracked bucket can be searched.
  data_bucket.data_event.[N]
    array<string>    Name of the bucket tracked by a data tracker.
    - This parameter is mandatory when you enable or disable a data tracker.
    - This parameter is unavailable for a management tracker.
    - Once a tracker is created, the bucket that it tracks cannot be changed.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "create_time": 1587958482923,
  "domain_id": "aexxxxxxxx4d4fb4bexxxxxxx791fbf",
  "id": "2e6fa9b8-8c6e-456d-b5d3-77be972d220b",
  "is_support_trace_files_encryption": true,
  "kms_id": "13a4207c-7abe-4b68-8510-16b84c3b5504",
  "log_file_validate": {
    "is_support_validate": true
  },
  "lts": {
    "is_lts_enabled": true,
    "log_group_name": "CTS",
    "log_topic_name": "system-trace"
  },
  "obs_info": {
    "bucket_lifecycle": 30,
    "bucket_name": "test-bucket",
    "file_prefix_name": "11",
    "is_authorized_bucket": false,
    "is_obs_created": false
  },
  "project_id": "bb1xxxxxxxxe4f498cbxxxxxxxx35634",
  "status": "enabled",
  "tracker_name": "system",
  "tracker_type": "system"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
