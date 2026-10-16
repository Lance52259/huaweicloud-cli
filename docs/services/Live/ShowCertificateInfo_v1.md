# ShowCertificateInfo

根据项目ID、域名等信息查询HTTPS证书信息


- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/certificates`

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
  --limit
    optional    integer    query    每页显示的条目数量，取值范围[1,100]
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询
  --play_domain
    optional    string    query    播放域名
```

## 请求示例

1. 执行 `hcloud Live ShowCertificateInfo/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ShowCertificateInfo/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "play_domain": "value"
  }
}
```

```bash
hcloud Live ShowCertificateInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    number    查询结果的总数量
  certificates_info.[N].play_domain
    string    播放域名
  certificates_info.[N].project_id
    string    租户ID
  certificates_info.[N].tenant_name
    string    租户名
  certificates_info.[N].start_time
    string    证书开始时间，格式：YYYY-MM-DDTHH:mm:ssZ，UTC时间
  certificates_info.[N].expire_time
    string    证书过期时间，格式：YYYY-MM-DDTHH:mm:ssZ，UTC时间
  certificates_info.[N].cert_type
    integer    证书类型, 1：国密证书， 0:默认，标准国际证书
  certificates_info.[N].gm_cert_type
    integer    国密证书类型, 1：签名证书， 2:加密证书
  certificates_info.[N].source
    string    证书来源。
    - scm：云证书与管理服务CCM。
    - user：自有证书。
  certificates_info.[N].cert_name
    string    scm来源的证书名, 自有证书为空
  certificates_info.[N].cert_id
    string    scm来源的证书ID, 自有证书为空
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificates_info": [
    {
      "expire_time": "2022-04-04T01:34:01Z",
      "play_domain": "play.example.huawei.com",
      "project_id": "70b76xxxxxx34253880af501cdxxxxxx",
      "start_time": "2021-03-03T01:34:01Z",
      "tenant_name": "huaweiTest"
    },
    {
      "expire_time": "2022-05-04T01:34:01Z",
      "play_domain": "play.example.hwcloud.com",
      "project_id": "70b76xxxxxx34253880af505cdxxxxxx",
      "start_time": "2021-02-03T01:34:01Z",
      "tenant_name": "huaweiTest001"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal",
  "request_id": "xxxx-xxxx-xxxx-xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
