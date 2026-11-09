# ShowCdnInfo

This API is used to query the CDN information of a bucket.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/objectstorage/buckets/cdn-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ak
    required    string    body    The AK for accessing the source bucket. This parameter is mandatory when task_type is not url_list.
  --bucket
    required    string    body    The bucket name.
  --cloud_type
    required    string    body    The cloud service provider. The value can be AWS, Aliyun, Qiniu, QingCloud, Tencent, Baidu, KingsoftCloud, Azure, UCloud, Huawei Cloud, URLSource, or HEC.
  --region
    required    string    body    Region
  --sk
    required    string    body    The SK for accessing the destination bucket. This parameter is mandatory when task_type is not url_list.
  --source_cdn.authentication_type
    required    string    body    The authentication type:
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
  --source_cdn.domain
    required    string    body    The domain name from which to obtain objects to be migrated.
  --source_cdn.protocol
    required    string    body    The protocol type, which can be **HTTP** or **HTTPS**.
  --app_id
    optional    string    body    Tencent Cloud AppID. This parameter is required when the source is Tencent Cloud. You can obtain the value from the account information page on the Tencent Cloud console.
  --connection_string
    optional    string    body    Connection string for Microsoft Cloud Blob authentication.
  --prefix.keys.[N]
    optional    array<string>    body    key
  --source_cdn.authentication_key
    optional    string    body    The CDN authentication key. If the CDN authentication is required, this parameter is mandatory. If no authorization is required, do not set this parameter.
    Qiniu: You do not need to set this parameter.
    Aliyun: Set this parameter based on the value of **authentication_type**.
    KingsoftCloud: You do not need to set this parameter.
  --source_cdn.crypto_type
    optional    string    body    The encryption/decryption type. The default value is DEFAULT. The options are DEFAULT and KMS.
  --source_cdn.kms_key_id
    optional    string    body    The KMS key ID, which contains 36 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OMS ShowCdnInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS ShowCdnInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ak": "string",
    "app_id": "xxxxx",
    "bucket": "xxx",
    "cloud_type": "HuaweiCloud",
    "connection_string": "string",
    "prefix": {
      "keys": [
        {}
      ]
    },
    "region": "cn-north-x",
    "sk": "string",
    "source_cdn": {
      "authentication_key": "xxx",
      "authentication_type": "ALIYUN_OSS_A",
      "crypto_type": "DEFAULT",
      "domain": "xxx.xxx.xxx",
      "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
      "protocol": "https"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OMS ShowCdnInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_same_cloud_type
    boolean    Whether the CDN is provided by the source cloud vendor.
  is_download_available
    boolean    Whether source data can be downloaded from the CDN.
  checked_keys.[N].key
    string    The object name.
  checked_keys.[N].is_etag_matching
    boolean    Whether the etag is matched.
  checked_keys.[N].is_object_existing
    boolean    Whether the object is found.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "checked_keys": [
    {
      "is_etag_matching": false,
      "is_object_existing": false,
      "key": "xxx"
    },
    {
      "is_etag_matching": false,
      "is_object_existing": false,
      "key": "yyy"
    },
    {
      "is_etag_matching": false,
      "is_object_existing": false,
      "key": "ccc"
    },
    {
      "is_etag_matching": false,
      "is_object_existing": false,
      "key": "bbb"
    },
    {
      "is_etag_matching": false,
      "is_object_existing": false,
      "key": "nnnn"
    }
  ],
  "is_download_available": false,
  "is_same_cloud_type": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
