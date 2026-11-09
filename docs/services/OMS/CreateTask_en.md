# CreateTask

This API is used to create a migration task. After the migration task is created, it will be automatically started. You do not need to perform further operations

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dst_node.ak
    required    string    body    The AK for accessing the destination bucket. Enter a maximum of 100 characters.
  --dst_node.bucket
    required    string    body    The name of the destination bucket.
  --dst_node.region
    required    string    body    The region where the destination bucket is located. The value must be the same as that of the service endpoint.
  --dst_node.sk
    required    string    body    The SK for accessing the destination bucket. Enter a maximum of 100 characters.
  --bandwidth_policy.[N].end
    optional    string    body    The end time of traffic limiting. The format is hh:mm, for example, 12:03.
  --bandwidth_policy.[N].max_bandwidth
    optional    integer    body    The maximum bandwidth allowed in a time segment. The unit is byte/s. The value ranges from 1,048,576 bytes/s (equivalent to 1 MB/s) to 209,715,200 bytes/s (equivalent to 200 MB/s).
  --bandwidth_policy.[N].start
    optional    string    body    The start time of traffic limiting. The format is hh:mm, for example, 12:03.
  --consistency_check
    optional    string    body    The consistency check method, which is used to check whether objects are consistent before and after migration. All check methods take effect for only objects that are in the same encryption status in the source and destination buckets. The check method and results will be recorded in the object list. The default value is **size_last_modified**.
    **size_last_modified**: The default value. The system checks object consistency with object size and last modification time. If a source object is as large as but was last modified earlier than its paired destination object, the system considers the source object does not need to be migrated or has been already migrated successfully.
    **crc64**: This option is only available for migration on Huawei Cloud or from Alibaba Cloud or Tencent Cloud. If a source object and its paired destination object have CRC64 checksums, the checksums are checked. Otherwise, their sizes and last modification times are checked.
    **no_check**: This option is only available for migration of HTTP/HTTPS data. This option takes effect for source objects whose sizes cannot be obtained using the content-length field in the standard HTTP protocol. These source objects will overwrite their paired destination objects directly. If the size of a source object can be obtained, its size and last modification time will be checked.
  --description
    optional    string    body    Indicates supplementary information about the task, which cannot exceed 255 characters. The following special characters are not allowed:^<>&"'
  --dst_node.crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --dst_node.kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --dst_node.save_prefix
    optional    string    body    The prefix of the path in the destination bucket. The prefix is added before the object key to form a new key. The length of the new key cannot exceed 1,024 characters.
  --dst_node.security_token
    optional    string    body    The temporary token for accessing the destination bucket. Enter a maximum of 16,384 characters.
  --dst_storage_policy
    optional    string    body    Specifies the destination storage type. This parameter is required only when the destination is HUAWEI CLOUD OBS. The default value is Standard.
    **STANDARD**: HUAWEI CLOUD OBS standard storage
    **IA**: HUAWEI CLOUD OBS infrequently accessed storage
    **Archive**: HUAWEI CLOUD OBS
    **DEEP_ARCHIVE**: HUAWEI CLOUD OBS deep archive storage
    **SRC_STORAGE_MAPPING**: Retain the source storage class and map the source storage class to HUAWEI CLOUD OBS.
  --enable_failed_object_recording
    optional    boolean    body    Indicates whether to record failed objects. This function is enabled by default.
    If this function is enabled, information about objects that fail to be migrated will be stored in the destination bucket.
  --enable_metadata_migration
    optional    boolean    body    Indicates whether to enable metadata migration. The default value is **false**. If this function is disabled, the ContentType metadata will still be migrated to ensure the normal running of migration tasks.
  --enable_requester_pays
    optional    boolean    body    Indicates whether to let the requester make payment. After this function is enabled, the requester pays the request and data transmission fees.
  --enable_restore
    optional    boolean    body    Indicates whether to automatically restore archive data.
    If this function is enabled, archive data is automatically restored and migrated.
  --migrate_since
    optional    integer    body    The timestamp in second. The system migrates only the objects that are modified after the specified time. No time is specified by default.
  --object_overwrite_mode
    optional    string    body    The same name objects overwriting strategy，which is used to determine overwirte or skip object when source and destination object have same name, The default value is SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE.
    NO_OVERWRITE: Not overwrite. If the source and destination objects have the same name, this object migration is skipped without comparison.
    SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE: size/last modification time comparison overwrite. Default configuration. If the source and destination objects have the same name, compare the size and last modification time of the source and destination objects to determine whether to overwrite the destination object. Ensure that the encryption status of the source and destination objects is the same. The size of the object with the same name on the source end is different from that on the destination, or the last modification time of the object on the destination is later than the last modification time of the object on the source end (the last modification time of the object on the source end is later than that on the source end).
    CRC64_COMPARISON_OVERWRITE: CRC64 comparison coverage. Currently, only HuaweiCloud, Aliyun, and Tencent are supported. If the source and destination objects have the same name, check whether the CRC64 values in the source and destination object metadata are the same to determine whether to overwrite the destination object. Ensure that the encryption status of the source and destination objects is the same. If the source and destination object metadata does not contain CRC64 values, the system compares the value of SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE (size/last modification time) by default to determine whether to overwrite the object.
    FULL_OVERWRITE: full coverage. If the source and destination objects have the same name, overwirting destination objects without comparison.
  --smn_config.language
    optional    string    body    The management console language you selected.
    The value can be **zh-cn** or **en-us**.
  --smn_config.message_template_name
    optional    string    body    If this parameter is set, it indicates that SMN information is sent in template mode. 
    Template example:
    {
    	“Task_Status”: "",
        "Task_Name" : "",
        "Start_Time": "",
        "Total_Time_Used": "",
        "Transferred_Data": "",
        "Average_Speed": "",
        "Source_Bucket": "",
        "Destination_Bucket": "",
        "List_File_Bucket": "",
        "List_File_Key": "",
        "Success_object_list_path": "",
        "Skip_object_list_path": "",
        "Failed_object_list_path": ""
    }
  --smn_config.topic_urn
    optional    string    body    The SMN message topic URN bound to the migration task.
  --smn_config.trigger_conditions.[N]
    optional    array<string>    body    The trigger conditions for sending messages using SMN. The message varies depending on the status of the migration task. The migration task state can be **SUCCESS** or **FAILURE**. - **FAILURE**: indicates that an SMN message will be sent after the migration task fails. - **SUCCESS**: indicates that an SMN message will be sent after the migration task succeeds.
  --source_cdn.authentication_key
    optional    string    body    The CDN authentication key. If the CDN authentication is required, this parameter is mandatory. If no authorization is required, do not set this parameter.
    Qiniu: You do not need to set this parameter.
    Aliyun: Set this parameter based on the value of **authentication_type**.
    KingsoftCloud: You do not need to set this parameter.
  --source_cdn.authentication_type
    optional    string    body    The authentication type:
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
  --source_cdn.crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --source_cdn.domain
    optional    string    body    The domain name from which to obtain objects to be migrated.
  --source_cdn.kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --source_cdn.protocol
    optional    string    body    The protocol type, which can be **HTTP** or **HTTPS**.
  --src_node.ak
    optional    string    body    The AK for accessing the source bucket. Enter a maximum of 100 characters. This parameter is mandatory when **task_type** is not **url_list**.
  --src_node.app_id
    optional    string    body    Tencent Cloud AppID. This parameter is required when the source is Tencent Cloud. You can obtain the value from the account information page on the Tencent Cloud console.
  --src_node.bucket
    optional    string    body    The name of the source bucket. bucket is mandatory when task_type is not url_list.
  --src_node.cloud_type
    optional    string    body    The source cloud service provider. If **task_type** is not **url_list**, set this parameter to **URLSource**. The value can be **AWS**, **Azure**, **Aliyun**, **Tencent**, **HuaweiCloud**, **QingCloud**, **KingsoftCloud**, **Baidu**, **Qiniu**, **URLSource**, **Google** or **UCloud**. The default value is **Aliyun**.
  --src_node.connection_string
    optional    string    body    Connection string for Microsoft Cloud Blob authentication.
  --src_node.crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --src_node.json_auth_file
    optional    string    body    Used for Google Cloud Storage authentication.
  --src_node.kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --src_node.list_file.list_file_key
    optional    string    body    The object names in the object list file or URL list file.
  --src_node.list_file.list_file_num
    optional    string    body    The number of list file.
  --src_node.list_file.obs_bucket
    optional    string    body    The name of the OBS bucket for storing the object list files. Ensure that the OBS bucket is in the same region as the destination bucket, or the task will fail to be created.
  --src_node.object_key.[N]
    optional    array<string>    body    If **task-type** is set to **object**, this parameter indicates the names of the objects to be migrated.
    The character strings ending with a slash (/) indicate the folders to be migrated, and the character strings not ending with a slash (/) indicate the files to be migrated.
    If **task_type** is set to **prefix**, this parameter indicates the name prefixes of the objects to be migrated. If you want to migrate the entire bucket, set this parameter to **[""]**.
  --src_node.region
    optional    string    body    The region where the source bucket is located. **region** is mandatory when **task_type** is not **url_list**.
  --src_node.security_token
    optional    string    body    The temporary token for accessing the source bucket. Enter a maximum of 16,384 characters.
  --src_node.sk
    optional    string    body    The SK for accessing the destination bucket. Enter a maximum of 100 characters. This parameter is mandatory when **task_type** is not **url_list**.
  --task_priority
    optional    string    body    Task priority configuration. There are three priority levels: high, medium, and low. Only the tasks that are waiting, paused, and failed can be modified.
    HIGH: high priority
    MEDIUM: medium-priority
    LOW: low priority
  --task_type
    optional    string    body    The task type. The default value is **object**.
    **list**: indicates that the system will migrate the objects specified in the object list.
    **url_list**: indicates that the system will migrate the objects specified in the URL list.
    **object**: indicates that the system will migrate the selected files and folders. This is the default value.
    **prefix**: indicates that the system will migrate the objects with a specific prefix.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OMS CreateTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS CreateTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_policy": [
      {
        "end": "23:59",
        "max_bandwidth": 5242880,
        "start": "00:00"
      }
    ],
    "consistency_check": "size_last_modified",
    "description": "This is a migration task.",
    "dst_node": {
      "ak": "9NV6VOXXX...",
      "bucket": "dst_bucket",
      "crypto_type": "DEFAULT",
      "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "region": "cn-north-1",
      "save_prefix": "1000-files",
      "security_token": "HtqVaHv2cBxxxxxxx",
      "sk": "HTqVahv2cBXXXXXX..."
    },
    "dst_storage_policy": "STANDARD",
    "enable_failed_object_recording": true,
    "enable_metadata_migration": false,
    "enable_requester_pays": "true",
    "enable_restore": true,
    "migrate_since": 1586490079,
    "object_overwrite_mode": "SIZE_LAST_MODIFIED_COMPARISON_OVERWRITE",
    "smn_config": {
      "language": "en-us",
      "message_template_name": "string",
      "topic_urn": "urn:smn:region:4cf2090802d94440b4cdd72ef26857b2:OMS",
      "trigger_conditions": [
        {}
      ]
    },
    "source_cdn": {
      "authentication_key": "xxx",
      "authentication_type": "ALIYUN_OSS_A",
      "crypto_type": "DEFAULT",
      "domain": "xxx.xxx.xxx",
      "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "protocol": "https"
    },
    "src_node": {
      "ak": "src_ak",
      "app_id": "apptest123",
      "bucket": "src_bucket",
      "cloud_type": "HuaweiCloud",
      "connection_string": "string",
      "crypto_type": "DEFAULT",
      "json_auth_file": "string",
      "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "list_file": {
        "list_file_key": "object_list_file.txt",
        "list_file_num": 10,
        "obs_bucket": "obs_bucket"
      },
      "object_key": [
        {}
      ],
      "region": "cn-north-1",
      "security_token": "security_token",
      "sk": "src_sk"
    },
    "task_priority": "HIGH",
    "task_type": "object"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OMS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    The task ID.
  task_name
    string    The task name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": 200429548242937,
  "task_name": "task_name"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
