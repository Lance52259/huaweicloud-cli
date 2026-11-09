# ShowCdnInfo

查桶对应的CDN信息

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/objectstorage/buckets/cdn-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ak
    required    string    body    源端桶的AK（最大长度100个字符），task_type为非url_list时，本参数为必选。
  --bucket
    required    string    body    桶名
  --cloud_type
    required    string    body    云类型
    AWS：亚马逊
    Aliyun：阿里云
    Qiniu：七牛云
    QingCloud：青云
    Tencent：腾讯云
    Baidu：百度云
    KingsoftCloud：金山云
    Azure：微软云
    UCloud：优刻得
    HuaweiCloud：华为云
    URLSource：URL
    HEC：HEC
  --region
    required    string    body    区域
  --sk
    required    string    body    源端桶的SK（最大长度100个字符），task_type为非url_list时，本参数为必选。
  --source_cdn.authentication_type
    required    string    body    鉴权类型:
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
  --source_cdn.domain
    required    string    body    从指定域名获取对象。
  --source_cdn.protocol
    required    string    body    协议类型，支持http和https协议。
  --app_id
    optional    string    body    腾讯云APPID，当源端为腾讯云时，需要填写此参数，您可以在腾讯云控制台账号信息页面获取。
  --connection_string
    optional    string    body    连接字符串，用于微软云Blob鉴权
  --prefix.keys.[N]
    optional    array<string>    body    键
  --source_cdn.authentication_key
    optional    string    body    CDN鉴权密钥，如果CDN需要进行鉴权，则此选项为必选。
    
    无需授权：无需配置此项。
    Qiniu：无需配置此项。
    Aliyun：根据authentication_type指定的鉴权方式配置此项。
    KingsoftCloud：无需配置此项。
  --source_cdn.crypto_type
    optional    string    body    加解密类型，默认为DEFAULT，可选类型为DEFAULT、KMS
  --source_cdn.kms_key_id
    optional    string    body    KMS密钥ID，36个字符
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OMS ShowCdnInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS ShowCdnInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OMS ShowCdnInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_same_cloud_type
    boolean    是否相同云类型
  is_download_available
    boolean    是否下载可用
  checked_keys.[N].key
    string    键
  checked_keys.[N].is_etag_matching
    boolean    是否电子标签匹配
  checked_keys.[N].is_object_existing
    boolean    是否存在对象
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
