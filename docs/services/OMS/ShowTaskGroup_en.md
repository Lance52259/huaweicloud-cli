# ShowTaskGroup

This API is used to obtain information about a migration task group by ID.

- Service: OMS (OMS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/taskgroups/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    The task group ID.
```

## Examples

```bash
hcloud OMS ShowTaskGroup --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    The task group ID.
  status
    integer    The migration task group status.
    **0**: Waiting
    **1**: Executing/Creating
    **2**: Executing
    **3**. Paused
    **4**: Creation failed
    **5**: Migration failed
    **6**: Succeeded
    **7**: Paused
    **8**: Waiting to be deleted
    **9**: Deleted
  error_reason.error_code
    string    The returned error code for a migration failure.
  error_reason.error_msg
    string    The migration failure cause.
  src_node.bucket
    string    The name of the source bucket.
  src_node.cloud_type
    string    The source cloud service provider.
    The value can be AWS、AZURE、ALIYUN、TENCENT、HUAWEICLOUD、QINGCLOUD、KINGSOFTCLOUD、BAIDU、QINIU、GOOGLE、URLSOURCE or UCLOUD。default value is ALIYUN。
  src_node.region
    string    The region where the source bucket is located.
  src_node.app_id
    string    Tencent Cloud AppID. This parameter is returned when the source is Tencent Cloud.
  src_node.object_key.[N]
    array<string>    If **task_type** is set to **prefix**, this parameter indicates the name prefixes of the objects to be migrated.
  src_node.list_file.list_file_key
    string    The object names in the object list file or URL list file.
  src_node.list_file.obs_bucket
    string    The name of the OBS bucket for storing the object list files. Ensure that the OBS bucket is in the same region as the destination bucket, or the task will fail to be created.
  src_node.list_file.list_file_num
    string    The number of list file.
  description
    string    Indicates supplementary information about the task, which cannot exceed 255 characters. The following special characters are not allowed:^<>&"'
  dst_node.bucket
    string    The name of the destination bucket.
  dst_node.region
    string    The region where the destination bucket is located.
  dst_node.save_prefix
    string    The prefix of the path in the destination bucket. The prefix is added before the object key to form a new key. The length of the new key cannot exceed 1,024 characters.
  enable_metadata_migration
    boolean    Indicates whether to enable metadata migration. The default value is **false**. If this function is disabled, the ContentType metadata will still be migrated to ensure the normal running of migration tasks.
  enable_failed_object_recording
    boolean    Indicates whether to record the objects that failed to be migrated.
  enable_restore
    boolean    Indicates whether to automatically restore archive data. If this function is enabled, archive data is automatically restored and migrated.
  task_type
    string    The task type. The default value is **PREFIX**.
    **list**: indicates that the system will migrate the objects specified in the object list.
    **url_list**: indicates that the system will migrate the objects specified in the URL list.
    **prefix**: indicates that the system will migrate the objects with a specific prefix.
  bandwidth_policy.[N].end
    string    The end time of traffic limiting. The format is hh:mm, for example, 12:03.
  bandwidth_policy.[N].max_bandwidth
    integer    The maximum bandwidth allowed in a time segment. The unit is byte/s. The value ranges from 1,048,576 bytes/s (equivalent to 1 MB/s) to 209,715,200 bytes/s (equivalent to 200 MB/s).
  bandwidth_policy.[N].start
    string    The start time of traffic limiting. The format is hh:mm, for example, 12:03.
  smn_config.notify_result
    boolean    Indicates whether the SMN messages are sent successfully after migration tasks are complete.
  smn_config.notify_error_message
    string    The error code that records why the SMN messages failed to be sent. The value is empty if migration tasks are successful.
  smn_config.topic_name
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
  migrate_since
    integer    The specified migration time (timestamp, in milliseconds). Only source objects that are modified after the specified time will be migrated. Default value **0** indicates that no time is specified.
  migrate_speed
    integer    The migration speed of the task group, in bytes/s.
  total_time
    integer    The total amount of time used by the migration task group, in ms.
  start_time
    integer    The start time (Unix timestamp, in millisecond) of the migration task group.
  total_task_num
    integer    The total number of migration tasks in the task group.
  create_task_num
    integer    The number of created migration tasks in the task group.
  failed_task_num
    integer    The number of failed migration tasks in the task group.
  complete_task_num
    integer    The number of completed migration tasks in the task group.
  paused_task_num
    integer    The number of pasued migration tasks in the task group.
  executing_task_num
    integer    The number of running migration tasks in the task group.
  waiting_task_num
    integer    The number of migration tasks in waiting state in the task group.
  total_num
    integer    The total number of objects to be migrated in the migration task group
  create_complete_num
    integer    The total number of objects that have been migrated in the migration task group.
  success_num
    integer    The number of migrated objects in the migration task group.
  fail_num
    integer    The number of failed objects.
  skip_num
    integer    The number of skipped objects
  total_size
    integer    The size (in bytes) of objects to be migrated.
  create_complete_size
    integer    The total size (in bytes) of objects contained in created migration tasks.
  complete_size
    integer    The total size of migrated objects, in bytes.
  failed_object_record.result
    boolean    Indicates whether to retransmit the failed objects.
  failed_object_record.list_file_key
    string    The path for storing the failed object list file.
  failed_object_record.error_code
    string    The error code returned when the list of failed objects fails to be uploaded.
  object_overwrite_mode
    string    The same name objects overwriting strategy，which is used to determine overwirte or skip object when source and destination object have same name, The default value is SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE.
    NO_OVERWRITE: Not overwrite. If the source and destination objects have the same name, this object migration is skipped without comparison.
    SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE: size/last modification time comparison overwrite. Default configuration. If the source and destination objects have the same name, compare the size and last modification time of the source and destination objects to determine whether to overwrite the destination object. Ensure that the encryption status of the source and destination objects is the same. The size of the object with the same name on the source end is different from that on the destination, or the last modification time of the object on the destination is later than the last modification time of the object on the source end (the last modification time of the object on the source end is later than that on the source end).
    CRC64_COMPARISON_OVERWRITE: CRC64 comparison coverage. Currently, only HuaweiCloud, Aliyun, and Tencent are supported. If the source and destination objects have the same name, check whether the CRC64 values in the source and destination object metadata are the same to determine whether to overwrite the destination object. Ensure that the encryption status of the source and destination objects is the same. If the source and destination object metadata does not contain CRC64 values, the system compares the value of SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE (size/last modification time) by default to determine whether to overwrite the object.
    FULL_OVERWRITE: full coverage. If the source and destination objects have the same name, overwirting destination objects without comparison.
  dst_storage_policy
    string    description: |-
    Specifies the destination storage type. This parameter is required only when the destination is HUAWEI CLOUD OBS. The default value is Standard.
    **STANDARD**: HUAWEI CLOUD OBS standard storage
    **IA**: HUAWEI CLOUD OBS infrequently accessed storage
    **Archive**: HUAWEI CLOUD OBS
    **DEEP_ARCHIVE**: HUAWEI CLOUD OBS deep archive storage
    **SRC_STORAGE_MAPPING**: Retain the source storage class and map the source storage class to HUAWEI CLOUD OBS.
  consistency_check
    string    The consistency check method, which is used to check whether objects are consistent before and after migration. All check methods take effect for only objects that are in the same encryption status in the source and destination buckets. The check method and results will be recorded in the object list. The default value is **size_last_modified**.
    
     **size_last_modified**: The default value. The system checks object consistency with object size and last modification time. If a source object is as large as but was last modified earlier than its paired destination object, the system considers the source object does not need to be migrated or has been already migrated successfully.
    
     **crc64**: This option is only available for migration on Huawei Cloud or from Alibaba Cloud or Tencent Cloud. If a source object and its paired destination object have CRC64 checksums, the checksums are checked. Otherwise, their sizes and last modification times are checked.
    
     **no_check**: This option is only available for migration of HTTP/HTTPS data. This option takes effect for source objects whose sizes cannot be obtained using the content-length field in the standard HTTP protocol. These source objects will overwrite their paired destination objects directly. If the size of a source object can be obtained, its size and last modification time will be checked.
  obs_system
    string    OBS system type
    BUCKET：General bucket
    PFS：Parallel file system
  enable_requester_pays
    boolean    Indicates whether to let the requester make payment. After this function is enabled, the requester pays the request and data transmission fees.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_policy": [],
  "complete_size": 0,
  "complete_task_num": null,
  "consistency_check": "size_last_modified",
  "create_complete_num": null,
  "create_complete_size": null,
  "create_task_num": null,
  "description": "",
  "dst_node": {
    "bucket": "assess-bucket-1",
    "region": "cn-north-7",
    "save_prefix": ""
  },
  "enable_failed_object_recording": true,
  "enable_metadata_migration": false,
  "enable_requester_pays": false,
  "enable_restore": false,
  "error_reason": null,
  "executing_task_num": null,
  "fail_num": 0,
  "failed_object_record": {
    "error_code": null,
    "list_file_key": null,
    "result": null
  },
  "failed_task_num": null,
  "group_id": "9522a7e5-b4fc-44b9-93e1-4dbadbd86e67",
  "migrate_since": 0,
  "migrate_speed": 0,
  "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
  "paused_task_num": null,
  "skip_num": 0,
  "smn_config": null,
  "source_cdn": null,
  "src_node": {
    "app_id": "",
    "bucket": "dst-test-001",
    "cloud_type": "HUAWEICLOUD",
    "list_file": null,
    "object_key": [
      ""
    ],
    "region": "cn-north-7"
  },
  "start_time": 1659937788779,
  "status": 3,
  "success_num": 0,
  "task_type": "PREFIX",
  "total_num": 4128588,
  "total_size": 27814708666,
  "total_task_num": null,
  "total_time": 7907369,
  "waiting_task_num": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
