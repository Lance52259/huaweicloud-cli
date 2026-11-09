# CreateSyncTask

This API is used to create a synchronization task. After the synchronization task is created, it will be automatically started.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/sync-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dst_ak
    required    string    body    The AK for accessing the destination bucket.
  --dst_bucket
    required    string    body    The name of the destination bucket.
  --dst_region
    required    string    body    The region where the destination bucket is located.
  --dst_sk
    required    string    body    The SK for accessing the destination bucket.
  --src_ak
    required    string    body    The AK for accessing the source bucket.
  --src_bucket
    required    string    body    The name of the source bucket.
  --src_region
    required    string    body    The region where the source bucket is located.
  --src_sk
    required    string    body    The SK for accessing the source bucket.
  --app_id
    optional    string    body    Tencent Cloud AppID. This parameter is required when the source is Tencent Cloud. You can obtain the value from the account information page on the Tencent Cloud console.
  --consistency_check
    optional    string    body    The consistency check method, which is used to check whether objects are consistent before and after migration. The selected check method and results will be recorded in the object list. The default value is size_last_modified. size_last_modified: It is the default setting. The system checks object consistency with object size and last modification time. If a source object is as large as but was last modified earlier than its paired destination object, the system considers the source object does not need to be migrated or has been already migrated successfully. crc64: This option is only available for migration on Huawei Cloud or from Alibaba Cloud or Tencent Cloud. If a source object and its paired destination object have CRC64 checksums, the checksums are checked. Otherwise, their sizes and last modification times are checked. no_check: This option is only available for migration of HTTP/HTTPS data. This option takes effect for source objects whose sizes cannot be obtained using the content-length field in the standard HTTP protocol. These source objects will overwrite their paired destination objects directly. If the size of a source object can be obtained, its size and last modification time will be checked. Default value: size_last_modified The value can be: 	size_last_modified 	crc64 	transmission
  --description
    optional    string    body    The task description, which cannot exceed 255 characters. The following special characters are not allowed:<>()"'&
  --dst_crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --dst_kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
  --dst_storage_policy
    optional    string    body    Specifies the destination storage type. This parameter is required only when the destination is HUAWEI CLOUD OBS. The default value is Standard.
    **STANDARD**: HUAWEI CLOUD OBS standard storage
    **IA**: HUAWEI CLOUD OBS infrequently accessed storage
    **ARCHIVE**: HUAWEI CLOUD OBS
    **DEEP_ARCHIVE**: HUAWEI CLOUD OBS deep archive storage
    **SRC_STORAGE_MAPPING**: Retain the source storage class and map the source storage class to HUAWEI CLOUD OBS.
  --enable_metadata_migration
    optional    boolean    body    Indicates whether metadata migration is enabled. The default value is false. Even if this function is disabled, the ContentType metadata will still be migrated to ensure a successful migration.
  --enable_restore
    optional    boolean    body    Indicates whether archive data restoration is enabled.
    If this function is enabled, archive data is automatically restored and migrated.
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
  --src_cloud_type
    optional    string    body    The source cloud service provider. The value can be AWS, Azure, Aliyun, Tencent, HuaweiCloud, QingCloud, KingsoftCloud, Baidu, Qiniu, or UCloud. The default value is Aliyun. Default value: Aliyun
  --src_crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --src_kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OMS CreateSyncTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS CreateSyncTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "string",
    "consistency_check": "size_last_modified",
    "description": "string",
    "dst_ak": "string",
    "dst_bucket": "string",
    "dst_crypto_type": "DEFAULT",
    "dst_kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "dst_region": "string",
    "dst_sk": "string",
    "dst_storage_policy": "STANDARD",
    "enable_metadata_migration": false,
    "enable_restore": true,
    "source_cdn": {
      "authentication_key": "xxx",
      "authentication_type": "ALIYUN_OSS_A",
      "crypto_type": "DEFAULT",
      "domain": "xxx.xxx.xxx",
      "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "protocol": "https"
    },
    "src_ak": "string",
    "src_bucket": "string",
    "src_cloud_type": "string",
    "src_crypto_type": "DEFAULT",
    "src_kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "src_region": "string",
    "src_sk": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OMS CreateSyncTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sync_task_id
    string    The synchronization task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sync_task_id": "xxxxxxxxxxxxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
