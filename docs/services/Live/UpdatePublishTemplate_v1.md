# UpdatePublishTemplate

新增、覆盖直播推流通知配置

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/notifications/publish`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --domain
    required    string    query    推流域名
  --url
    required    string    body    回调地址
  --auth_sign_key
    optional    string    body    鉴权密钥
  --call_back_area
    optional    string    body    接收回调通知服务器所在区域。
    包含如下取值：
    - mainland_china：中国大陆区域。
    - outside_mainland_china：中国大陆以外区域。
  --call_back_ssl_ca
    optional    string    body    客户端校验服务端的受信证书，call_back_ssl_verify为ture时必需
  --call_back_ssl_verify
    optional    boolean    body    是否开启ssl校验服务服务端证书，仅当回调url使用https协议时有效
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live UpdatePublishTemplate/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live UpdatePublishTemplate/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_sign_key": "string",
    "call_back_area": "mainland_china",
    "call_back_ssl_ca": "-----BEGIN CERTIFICATE-----\\r\\nMIID....\\r\\n-----END CERTIFICATE-----",
    "call_back_ssl_verify": true,
    "url": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live UpdatePublishTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
