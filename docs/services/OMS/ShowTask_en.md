# ShowTask

Querying a Migration Task

- Service: OMS (OMS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    Migration Task ID
```

## Examples

```bash
hcloud OMS ShowTask --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bandwidth_policy.[N].end
    string    The end time of traffic limiting. The format is hh:mm, for example, 12:03.
  bandwidth_policy.[N].max_bandwidth
    integer    The maximum bandwidth allowed in a time segment. The unit is byte/s. The value ranges from 1,048,576 bytes/s (equivalent to 1 MB/s) to 209,715,200 bytes/s (equivalent to 200 MB/s).
  bandwidth_policy.[N].start
    string    The start time of traffic limiting. The format is hh:mm, for example, 12:03.
  complete_size
    integer    The size (in bytes) of migrated data in the task.
  description
    string    Describes the migration task. This field can be left blank.
  dst_node.bucket
    string    The name of the destination bucket.
  dst_node.region
    string    The region where the destination bucket is located. The value must be the same as that of the service endpoint.
  dst_node.save_prefix
    string    The prefix of the path in the destination bucket. The prefix is added before the object key to form a new key. The length of the new key cannot exceed 1,024 characters.
  enable_failed_object_recording
    boolean    Indicates whether to record the objects that failed to be migrated. If this function is enabled, information about objects that fail to be migrated will be stored in the destination bucket.
  enable_metadata_migration
    boolean    Indicates whether to enable metadata migration. The default value is **false**. If this function is disabled, the ContentType metadata will still be migrated to ensure the normal running of migration tasks.
  enable_restore
    boolean    Indicates whether to restore archive data in the source bucket. If this function is enabled, it takes a long time to restore archive data in the source bucket, which will greatly slow the migration speed. You are advised to restore the archive objects before migration. After this function is enabled, archive objects will be automatically restored and then migrated. By default, this function is disabled. Archive objects will be ignored during the migration and the information about these objects will be recorded in the list of failed objects.
  error_reason.error_code
    string    The returned error code for a migration failure.
  error_reason.error_msg
    string    The migration failure cause.
  failed_num
    integer    The number of objects that failed to be migrated.
  failed_object_record.result
    boolean    Indicates whether to retransmit the failed objects.
  failed_object_record.list_file_key
    string    The path for storing the failed object list file.
  failed_object_record.error_code
    string    The error code returned when the list of failed objects fails to be uploaded.
  group_id
    string    The ID of the migration task group to which the task belongs. If a task is created by a migration task group, the ID of the migration task group is returned.
  id
    integer    The task ID.
  is_query_over
    boolean    Indicates whether the source object statistics are scanned for the migration task.
  left_time
    integer    The remaining time (in milliseconds) of the task.
  migrate_since
    integer    The specified migration time (timestamp, in milliseconds). Only source objects that are modified after the specified time will be migrated. Default value **0** indicates that no time is specified.
  migrate_speed
    integer    The migration speed (in bytes/s).
  name
    string    The task name.
  progress
    number    The task progress. For example, **0.522** represents the progress is 52.2%, and **1** represents the progress is 100%.
  real_size
    integer    The total size (in bytes) of the migrated objects. The size of ignored objects is not counted.
  skipped_num
    integer    The number of objects that are ignored during the migration. The following objects will be ignored:objects whose last modification time is earlier than the specified migration time, and objects that exist in the destination bucket.
  src_node.bucket
    string    The name of the source bucket.
  src_node.cloud_type
    string    The source cloud service provider. The value can be **AWS**, **AZURE**, **ALIYUN**, **TENCENT**, **HUAWEICLOUD**, **QINGCLOUD**, **KINGSOFTCLOUD**, **BAIDU**, **QINIU**, **URLSOURCE**, **GOOGLE**, or **UCLOUD**. The default value is **ALIYUN**.
  src_node.region
    string    The region where the source bucket is located.
  src_node.app_id
    string    Tencent Cloud AppID. This parameter is required when the source is Tencent Cloud.
  src_node.object_key.[N]
    array<string>    If **task_type** is set to **object**, this parameter indicates the names of the objects to be migrated
    If **task_type** is set to **prefix**, this parameter indicates the name prefixes of the objects to be migrated.
  src_node.list_file.list_file_key
    string    The object names in the object list file or URL list file.
  src_node.list_file.obs_bucket
    string    The name of the OBS bucket for storing the object list files. Ensure that the OBS bucket is in the same region as the destination bucket, or the task will fail to be created.
  src_node.list_file.list_file_num
    string    The number of list file.
  start_time
    integer    The start time (UNIX timestamp, in milliseconds) of the migration task.
  status
    integer    The task status.
    **1**: Waiting
    **2**: Migrating
    **3**: Paused
    **4**: Failed
    **5**: Succeeded
    **5**: Retrying
    **7**: Pausing
  successful_num
    integer    The number of successfully migrated objects.
  task_type
    string    The task type. The default value is **object**.
    **list**: indicates that the system will migrate the objects specified in the object list file.
    **object**: indicates that the system will migrate the selected files and folders.
    **prefix**: indicates that the system will migrate the objects with a specific prefix.
    **url_list**: indicates that the system will migrate the objects in the URL list.
  group_type
    string    The group type.
    **NORMAL_TASK**: Common migration tasks.
    **SYNC_TASK**: Migration tasks to which synchronization tasks belongs.
    GROUP_TASK: Migration tasks in a task group.
  total_num
    integer    The total number of the objects that have been migrated in the task.
  total_size
    integer    The size (in bytes) of objects to be migrated.
  total_time
    integer    The total time used (in milliseconds).
  smn_info.notify_result
    boolean    Indicates whether the SMN messages are sent successfully after migration tasks are complete.
  smn_info.notify_error_message
    string    The error code that records why the SMN messages failed to be sent. The value is empty if migration tasks are successful.
  smn_info.topic_name
    string    The SMN topic name. The value is empty if SMN messages are successfully sent.
  source_cdn.domain
    string    The domain name from which to obtain objects to be migrated.
  source_cdn.protocol
    string    The protocol type, which can be **HTTP** or **HTTPS**.
  source_cdn.authentication_type
    string    The authentication type:
    NONE,
    QINIU_PRIVATE_AUTHENTICATION,
    ALIYUN_OSS_A,
    ALIYUN_OSS_B,
    ALIYUN_OSS_C,
    KSYUN_PRIVATE_AUTHENTICATION,
    AZURE_SAS_TOKEN,
    TENCENT_COS_A,
    TENCENT_COS_B,
    TENCENT_COS_C,
    TENCENT_COS_D
  success_record_error_reason
    string    The error code returned for the failure in recording migrated objects in a list. If migrated objects are recorded in a list successfully, this parameter is left blank.
  skip_record_error_reason
    string    The error code returned for the failure in recording skipped objects in a list. If skipped objects are recorded in a list successfully, this parameter is left blank.
  object_overwrite_mode
    string    The same name objects overwriting strategy，which is used to determine overwirte or skip object when source and destination object have same name, The default value is SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE.
    NO_OVERWRITE: Not overwrite. If the source and destination objects have the same name, this object migration is skipped without comparison.
    SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE: size/last modification time comparison overwrite. Default configuration. If the source and destination objects have the same name, compare the size and last modification time of the source and destination objects to determine whether to overwrite the destination object. Ensure that the encryption status of the source and destination objects is the same. The size of the object with the same name on the source end is different from that on the destination, or the last modification time of the object on the destination is later than the last modification time of the object on the source end (the last modification time of the object on the source end is later than that on the source end).
    CRC64_COMPARISON_OVERWRITE: CRC64 comparison coverage. Currently, only HuaweiCloud, Aliyun, and Tencent are supported. If the source and destination objects have the same name, check whether the CRC64 values in the source and destination object metadata are the same to determine whether to overwrite the destination object. Ensure that the encryption status of the source and destination objects is the same. If the source and destination object metadata does not contain CRC64 values, the system compares the value of SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE (size/last modification time) by default to determine whether to overwrite the object.
    FULL_OVERWRITE: full coverage. If the source and destination objects have the same name, overwirting destination objects without comparison.
  dst_storage_policy
    string    Specifies the destination storage type. This parameter is required only when the destination is HUAWEI CLOUD OBS. The default value is Standard.
    **STANDARD**: HUAWEI CLOUD OBS standard storage
    **IA**: HUAWEI CLOUD OBS infrequently accessed storage
    **ARCHIVE**: HUAWEI CLOUD OBS
    **DEEP_ARCHIVE**: HUAWEI CLOUD OBS deep archive storage
    **SRC_STORAGE_MAPPING**: Retain the source storage class and map the source storage class to HUAWEI CLOUD OBS.
  consistency_check
    string    The consistency check method, which is used to check whether objects are consistent before and after migration. All check methods take effect for only objects that are in the same encryption status in the source and destination buckets. The check method and results will be recorded in the object list. The default value is **size_last_modified**.
    **size_last_modified**: The default value. The system checks object consistency with object size and last modification time. If a source object is as large as but was last modified earlier than its paired destination object, the system considers the source object does not need to be migrated or has been already migrated successfully.
    **crc64**: This option is only available for migration on Huawei Cloud or from Alibaba Cloud or Tencent Cloud. If a source object and its paired destination object have CRC64 checksums, the checksums are checked. Otherwise, their sizes and last modification times are checked.
    **no_check**: This option is only available for migration of HTTP/HTTPS data. This option takes effect for source objects whose sizes cannot be obtained using the content-length field in the standard HTTP protocol. These source objects will overwrite their paired destination objects directly. If the size of a source object can be obtained, its size and last modification time will be checked.
  enable_requester_pays
    boolean    Indicates whether to let the requester make payment. After this function is enabled, the requester pays the request and data transmission fees.
  obs_system
    string    OBS system type
    BUCKET：General bucket
    PFS：Parallel file system
  task_priority
    string    Task priority configuration. There are three priority levels: high, medium, and low. Only the tasks that are waiting, paused, and failed can be modified.
    HIGH: high priority
    MEDIUM: medium-priority
    LOW: low priority
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_policy": [
    {
      "end": "23:59",
      "max_bandwidth": 0,
      "start": "00:00"
    }
  ],
  "complete_size": 0,
  "description": "test log",
  "dst_node": {
    "bucket": "dst_bucket",
    "region": "cn-north-1"
  },
  "enable_failed_object_recording": true,
  "enable_restore": false,
  "error_reason": {
    "error_code": "string",
    "error_msg": "string"
  },
  "failed_num": 0,
  "failed_object_record": {
    "error_code": "string",
    "list_file_key": "string",
    "result": true
  },
  "group_id": "string",
  "id": 0,
  "is_query_over": true,
  "left_time": 0,
  "migrate_since": 0,
  "migrate_speed": 0,
  "name": "string",
  "progress": 0,
  "real_size": 0,
  "skipped_num": 0,
  "smn_info": {
    "notify_error_message": "string",
    "notify_result": true,
    "topic_name": "string"
  },
  "source_cdn": {
    "authentication_type": "string",
    "domain": "xxx.xxx.xxx",
    "protocol": "http"
  },
  "src_node": {
    "app_id": "string",
    "bucket": "src_bucket",
    "cloud_type": "AWS",
    "list_file": {
      "list_file_key": "object_list_file.txt",
      "obs_bucket": "obs_bucket"
    },
    "object_key": [
      "string",
      "string"
    ],
    "region": "cn-north-1"
  },
  "start_time": 0,
  "status": 0,
  "successful_num": 0,
  "task_type": "list",
  "total_num": 0,
  "total_size": 0,
  "total_time": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
