# UpdatePublishTemplate

新增、覆盖直播推流通知配置

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/notifications/publish`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Live UpdatePublishTemplate/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live UpdatePublishTemplate/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth_sign_key": "value",
    "call_back_area": "value",
    "call_back_ssl_ca": "value",
    "call_back_ssl_verify": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

```bash
hcloud Live UpdatePublishTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
