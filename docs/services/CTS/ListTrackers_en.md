# ListTrackers

This API is used to query tracker details, including the tracker name, name of OBS buckets for storing traces, and file name prefix of the traces files stored in OBS buckets.

- Service: CTS (CTS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/trackers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tracker_name
    optional    string    query    Tracker name.
    If this parameter is not specified, all trackers of a tenant will be queried.
  --tracker_type
    optional    string    query    Tracker type.
    The value can be **system** (management tracker) or **data** (data tracker).
```

## Examples

```bash
hcloud CTS ListTrackers --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  trackers.[N].id
    string    Unique tracker ID.
  trackers.[N].create_time
    integer    Timestamp when the tracker was created.
  trackers.[N].kms_id
    string    ID of the key used for trace file encryption. The key ID is obtained from Key Management Service (KMS).This parameter is mandatory when **tracker_type** is **system** and **is_support_trace_files_encryption** is **true**.
  trackers.[N].agency_name
    string    Name of a cloud service agency.
  trackers.[N].is_organization_tracker
    boolean    Whether system tracker to apply to my organization.
    This parameter is only for management trackers. When **is_organization_tracker** is set to **true**, traces of all ORG members in the current region will be dumped to the OBS bucket or LTS log stream configured for the tracker. However, audit logs of other ORG members cannot be viewed on the trace list page.
  trackers.[N].management_event_selector.exclude_service.[N]
    array<string>    Indicates the cloud service that is not dumped.
    Currently, this parameter can only be KMS, indicating that the createDatakey event of the KMS will not be dumped to OBS and LTS.
  trackers.[N].is_support_validate
    boolean    Whether trace file verification is enabled.
  trackers.[N].lts.is_lts_enabled
    boolean    Whether traces are synchronized to LTS for trace search and analysis.
  trackers.[N].lts.log_group_name
    string    Name of the log group that CTS creates in LTS.
  trackers.[N].lts.log_topic_name
    string    Name of the log stream that CTS creates in LTS.
  trackers.[N].tracker_type
    string    Tracker type.
    The value can be **system** (management tracker) or **data** (data tracker).
  trackers.[N].domain_id
    string    Account ID. For details, see section "Obtaining the Account ID and Project ID" in *Cloud Trace Service API Reference*.
  trackers.[N].project_id
    string    Project ID
  trackers.[N].tracker_name
    string    Tracker name. The value is **system**.
  trackers.[N].status
    string    Tracker status. The value can be **enabled**, **disabled**, or **error**. If the value is **error**, the **detail** field is required for specifying the source of the error.
  trackers.[N].detail
    string    This parameter is returned only when the tracker status is **error**. It indicates the cause of the abnormal status, and its value can be **bucketPolicyError**, **noBucket**, or **arrears**.
  trackers.[N].is_support_trace_files_encryption
    boolean    Whether trace files are encrypted during transfer to an OBS bucket.
    This parameter must be used together with **kms_id**.
    This function is supported only when the value of **tracker_type** is **system**.
  trackers.[N].obs_info.bucket_name
    string    OBS bucket name. The value contains 3 to 63 characters and must start with a number or lowercase letter. Only lowercase letters, numbers, hyphens (-), and periods (.) are allowed.
  trackers.[N].obs_info.file_prefix_name
    string    File name prefix to mark trace files that need to be stored in an OBS bucket. The value contains 0 to 64 characters. Only letters, numbers, hyphens (-), underscores (_), and periods (.) are allowed.
  trackers.[N].obs_info.is_obs_created
    boolean    Whether the OBS bucket is automatically created by the tracker.
  trackers.[N].obs_info.is_authorized_bucket
    boolean    Whether CTS has been granted permissions to perform operations on the OBS bucket.
  trackers.[N].obs_info.bucket_lifecycle
    integer    Duration that traces are stored in the OBS bucket.
    This parameter is valid only when **tracker_type** is set to **data**.
  trackers.[N].obs_info.compress_type
    string    Compression type, which can be JSON (no compression) or GZIP (compression). The default format is GZIP.
  trackers.[N].obs_info.is_sort_by_service
    boolean    Whether to sort the path by cloud service. If this option is enabled, the cloud service name is added to the transfer file path. The default value is true.
  trackers.[N].data_bucket.data_bucket_name
    string    OBS bucket name. The value contains 3 to 63 characters and must start with a number or lowercase letter. Only lowercase letters, numbers, hyphens (-), and periods (.) are allowed.
  trackers.[N].data_bucket.search_enabled
    boolean    Whether the logs of the tracked bucket can be searched.
  trackers.[N].data_bucket.data_event.[N]
    array<string>    Name of the bucket tracked by a data tracker.
    - This parameter is mandatory when you enable or disable a data tracker.
    - This parameter is unavailable for a management tracker.
    - Once a tracker is created, the bucket that it tracks cannot be changed.
  trackers.[N].group_id
    string    ID of the lts log group.
  trackers.[N].stream_id
    string    ID of the lts log stream.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "trackers": [
    {
      "create_time": 1589886034121,
      "domain_id": "2306579dc99f4c8690b14b68e734fcd9",
      "groupId": "26fa12ac-75f7-42ed-8118-ab9f2263042f",
      "id": "ebf8d1c3-762b-4ce3-b316-6b1aa32f8be3",
      "is_support_trace_files_encryption": true,
      "is_support_validate": false,
      "kms_id": "7dbbb3fa-93e4-4528-bc7b-9beb794b0229",
      "lts": {
        "is_lts_enabled": true,
        "log_group_name": "CTS",
        "log_topic_name": "system-trace"
      },
      "obs_info": {
        "bucket_lifecycle": 0,
        "bucket_name": "",
        "file_prefix_name": "",
        "is_authorized_bucket": false,
        "is_obs_created": false
      },
      "project_id": "24edf66e79d04187acb99a463e610764",
      "status": "enabled",
      "streamId": "4a1ef2b6-d79a-4dc6-90f0-48151cd5491b",
      "tracker_name": "system",
      "tracker_type": "system"
    },
    {
      "create_time": 1589276171198,
      "data_bucket": {
        "data_bucket_name": "cstest0423",
        "data_event": [
          "READ",
          "WRITE"
        ],
        "search_enabled": false
      },
      "domain_id": "2306579dc99f4c8690b14b68e734fcd9",
      "id": "c9a3961d-3aa0-4e60-8e63-dd4ce7f1a88a",
      "is_support_trace_files_encryption": false,
      "is_support_validate": false,
      "lts": {
        "is_lts_enabled": false,
        "log_group_name": "CTS",
        "log_topic_name": "sdsa"
      },
      "obs_info": {
        "bucket_lifecycle": 0,
        "bucket_name": "",
        "file_prefix_name": "",
        "is_authorized_bucket": false,
        "is_obs_created": false
      },
      "project_id": "24edf66e79d04187acb99a463e610764",
      "status": "enabled",
      "tracker_name": "sdsa",
      "tracker_type": "data"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
