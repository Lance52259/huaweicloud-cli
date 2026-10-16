# ListSyncTasks

This API is used to query information about all synchronization tasks of a tenant. Currently, this API is available in regions CN North-Beijing4 and CN East-Shanghai1.

- Service: OMS (OMS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/sync-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The maximum number of synchronization tasks displayed on one page. By default, 10 synchronization tasks are displayed on one page. A maximum of 100 synchronization tasks can be displayed.
  --offset
    optional    integer    query    The start serial number of synchronization tasks. The value must be greater than or equal to 0. If offset is set to 0, the query starts from the first record.
  --status
    optional    string    query    The synchronization task status. If this parameter is not specified, tasks in all statuses are queried.
    SYNCHRONIZING: The task is being synchronized.
    STOPPED: The task was stopped.
```

## Examples

```bash
hcloud OMS ListSyncTasks --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].sync_task_id
    string    The synchronization task ID.
  tasks.[N].src_cloud_type
    string    The source cloud service provider. The value can be AWS, Azure, Aliyun, Tencent, HuaweiCloud, QingCloud, KingsoftCloud, Baidu, Qiniu, or UCloud. The default value is Aliyun. Default value: Aliyun
  tasks.[N].src_region
    string    The region where the source bucket is located.
  tasks.[N].src_bucket
    string    The name of the source bucket.
  tasks.[N].create_time
    integer    The time (Unix timestamp, in milliseconds) when the synchronization task was created.
  tasks.[N].last_start_time
    integer    The last time (Unix timestamp, in milliseconds) when the synchronization task was started.
  tasks.[N].dst_bucket
    string    The name of the destination bucket.
  tasks.[N].dst_region
    string    The region where the destination bucket is located.
  tasks.[N].description
    string    The task description, which cannot exceed 255 characters. The following special characters are not allowed:<>()"'&
  tasks.[N].status
    string    The status of the synchronization task.
    The value can be:
    	SYNCHRONIZING
    	STOPPED
  tasks.[N].enable_metadata_migration
    boolean    Indicates whether metadata migration is enabled. The default value is false. Even if this function is disabled, the ContentType metadata will still be migrated to ensure a successful migration.
  tasks.[N].enable_restore
    boolean    Indicates whether archive data restoration is enabled. If this function is enabled, archive data is automatically restored and migrated.
  tasks.[N].app_id
    string    Tencent Cloud AppID. This parameter is returned when the source is Tencent Cloud.
  tasks.[N].source_cdn.domain
    string    The domain name from which to obtain objects to be migrated.
  tasks.[N].source_cdn.protocol
    string    The protocol type, which can be **HTTP** or **HTTPS**.
  tasks.[N].source_cdn.authentication_type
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
  tasks.[N].object_overwrite_mode
    string    The same name objects overwriting strategy，which is used to determine overwirte or skip object when source and destination object have same name, The default value is SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE.
    NO_OVERWRITE: Not overwrite. If the source and destination objects have the same name, this object migration is skipped without comparison.
    SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE: size/last modification time comparison overwrite. Default configuration. If the source and destination objects have the same name, compare the size and last modification time of the source and destination objects to determine whether to overwrite the destination object. Ensure that the encryption status of the source and destination objects is the same. The size of the object with the same name on the source end is different from that on the destination, or the last modification time of the object on the destination is later than the last modification time of the object on the source end (the last modification time of the object on the source end is later than that on the source end).
    CRC64_COMPARISON_OVERWRITE: CRC64 comparison coverage. Currently, only HuaweiCloud, Aliyun, and Tencent are supported. If the source and destination objects have the same name, check whether the CRC64 values in the source and destination object metadata are the same to determine whether to overwrite the destination object. Ensure that the encryption status of the source and destination objects is the same. If the source and destination object metadata does not contain CRC64 values, the system compares the value of SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE (size/last modification time) by default to determine whether to overwrite the object.
    FULL_OVERWRITE: full coverage. If the source and destination objects have the same name, overwirting destination objects without comparison.
  tasks.[N].dst_storage_policy
    string    Specifies the destination storage type. This parameter is required only when the destination is HUAWEI CLOUD OBS. The default value is Standard.
    STANDARD：HUAWEI CLOUD OBS Standard Storage
    IA：HUAWEI CLOUD OBS infrequently accessed storage
    ARCHIVE：HUAWEI CLOUD OBS Archive Storage
    DEEP_ARCHIVE：HUAWEI CLOUD OBS Deep Archive Storage
    SRC_STORAGE_MAPPING：Retain the source storage class and map the source storage class to HUAWEI CLOUD OBS.
  tasks.[N].consistency_check
    string    The consistency check method, which is used to check whether objects are consistent before and after migration. The selected check method and results will be recorded in the object list. The default value is size_last_modified. size_last_modified: It is the default setting. The system checks object consistency with object size and last modification time. If a source object is as large as but was last modified earlier than its paired destination object, the system considers the source object does not need to be migrated or has been already migrated successfully. crc64: This option is only available for migration on Huawei Cloud or from Alibaba Cloud or Tencent Cloud. If a source object and its paired destination object have CRC64 checksums, the checksums are checked. Otherwise, their sizes and last modification times are checked. no_check: This option is only available for migration of HTTP/HTTPS data. This option takes effect for source objects whose sizes cannot be obtained using the content-length field in the standard HTTP protocol. These source objects will overwrite their paired destination objects directly. If the size of a source object can be obtained, its size and last modification time will be checked. Default value: size_last_modified The value can be: 	size_last_modified 	crc64 	transmission
    no_check：Currently, only HTTP/HTTPS data sources are supported. If the source object cannot obtain the data size using the content-length field in the standard HTTP protocol, the migration is successful when the data is downloaded by default, and no additional data verification is performed. If the source object can obtain the data size using the content-length field in the standard HTTP protocol, the size/last modification time verification mode is used.
  count
    integer    The total number of the synchronization tasks that meet the query criteria.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "tasks": [
    {
      "app_id": null,
      "consistency_check": "size_last_modified",
      "create_time": 1700639560751,
      "description": "sync task test",
      "dst_bucket": "oms-sdk-test-dst",
      "dst_region": "cn-north-7",
      "dst_storage_policy": null,
      "enable_metadata_migration": false,
      "enable_restore": false,
      "last_start_time": 1700639560751,
      "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
      "source_cdn": null,
      "src_bucket": "oms-sdk-test-src",
      "src_cloud_type": "HuaweiCloud",
      "src_region": "cn-north-7",
      "status": "SYNCHRONIZING",
      "sync_task_id": "d18befdd-eb82-41f3-8019-bbb593d74a3e"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
