# CreateSyncTask

创建同步任务，创建成功后，任务会被自动启动，不需要额外调用启动任务命令。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sync-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dst_ak
    required    string    body    目的端桶的AK（最大长度100个字符）。
  --dst_bucket
    required    string    body    目的端桶名
  --dst_region
    required    string    body    目的端region
  --dst_sk
    required    string    body    目的端桶的SK（最大长度100个字符）。
  --src_ak
    required    string    body    源端桶的AK（最大长度100个字符）。
  --src_bucket
    required    string    body    源端桶名
  --src_region
    required    string    body    源端桶所处的区域
  --src_sk
    required    string    body    源端桶的SK（最大长度100个字符）。
  --app_id
    optional    string    body    腾讯云APPID，当源端为腾讯云时，需要填写此参数，您可以在腾讯云控制台账号信息页面获取。
  --consistency_check
    optional    string    body    一致性校验方式，用于迁移前/后校验对象是否一致，所有校验方式需满足源端/目的端对象的加密状态一致，具体校验方式和校验结果可通过对象列表查看。默认size_last_modified。
    size_last_modified：默认配置。迁移前后，通过对比源端和目的端对象大小+最后修改时间，判断对象是否已存在或迁移后数据是否完整。源端与目的端同名对象大小相同，且目的端对象最后修改时间不早于源端对象最后修改时间，则代表该对象已存在/迁移成功。
    crc64：目前仅支持华为/阿里/腾讯。迁移前后，通过对比源端和目的端对象元数据中CRC64值是否相同，判断对象是否已存在/迁移完成。如果源端与目的端对象元数据中不存在CRC64值，则系统会默认使用大小/最后修改时间校验方式来校验。
    transmission：目前仅支持HTTP/HTTPS数据源。当源端对象无法通过标准http协议中content-length字段获取数据大小时，默认数据下载成功即迁移成功，不对数据做额外校验，且迁移时源端对象默认覆盖目的端同名对象。当源端对象能正常通过标准http协议中content-length字段获取数据大小时，则采用大小/最后修改时间校验方式来校验。
  --description
    optional    string    body    任务描述，不能超过255个字符，且不能包含<>()"'&等特殊字符。
  --dst_crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --dst_kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --dst_storage_policy
    optional    string    body    目的端存储类型设置，当且仅当目的端为华为云OBS时需要，默认为标准存储
    STANDARD：华为云OBS标准存储
    IA：华为云OBS低频存储
    ARCHIVE：华为云OBS归档存储
    DEEP_ARCHIVE：华为云OBS深度归档存储
    SRC_STORAGE_MAPPING：保留源端存储类型，将源端存储类型映射为华为云OBS存储类型
  --enable_metadata_migration
    optional    boolean    body    是否启用元数据迁移，默认否。不启用时，为保证迁移任务正常运行，仍将为您迁移ContentType元数据。
  --enable_restore
    optional    boolean    body    是否自动解冻归档数据，默认否。
    
    开启后，如果遇到归档类型数据，会自动解冻再进行迁移。
  --source_cdn.authentication_key
    optional    string    body    CDN鉴权密钥，如果CDN需要进行鉴权，则此选项为必选。
    
    无需授权：无需配置此项。
    Qiniu：无需配置此项。
    Aliyun：根据authentication_type指定的鉴权方式配置此项。
    KingsoftCloud：无需配置此项。
  --source_cdn.authentication_type
    optional    string    body    鉴权类型:
    NONE：公开访问，无安全限制,
    QINIU_PRIVATE_AUTHENTICATION：七牛自定义URL签名,
    ALIYUN_OSS_A：阿里云  URL携带签名，简单通用,
    ALIYUN_OSS_B：阿里云  Header携带签名，用于API调用,
    ALIYUN_OSS_C：阿里云  STS临时安全令牌，最安全,
    KSYUN_PRIVATE_AUTHENTICATION：金山云  金山云自定义URL签名,
    AZURE_SAS_TOKEN：微软Azure  灵活安全的共享访问签名,
    TENCENT_COS_A:腾讯云  多次有效签名（不推荐）,
    TENCENT_COS_B:腾讯云  单次有效签名，安全性最高,
    TENCENT_COS_C:腾讯云  Header携带签名，用于API调用,
    TENCENT_COS_D:腾讯云  Header携带签名，用于API调用.
  --source_cdn.crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --source_cdn.domain
    optional    string    body    从指定域名获取对象。
  --source_cdn.kms_key_id
    optional    string    body    KMS密钥ID，36个字符
  --source_cdn.protocol
    optional    string    body    协议类型，支持http和https协议。
  --src_cloud_type
    optional    string    body    源端云服务提供商。
    
    可选值有AWS、Azure、Aliyun、Tencent、HuaweiCloud、QingCloud、KingsoftCloud、Baidu、Qiniu、UCloud。默认值为Aliyun。
  --src_crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --src_kms_key_id
    optional    string    body    KMS密钥ID，36个字符
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OMS CreateSyncTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS CreateSyncTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OMS CreateSyncTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sync_task_id
    string    同步任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sync_task_id": "xxxxxxxxxxxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
