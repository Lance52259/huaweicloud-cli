# UpdateHlsConfig

修改域名HLS配置。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/domain/hls`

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
  --push_domain
    required    string    body    推流域名
  --application.[N].hls_fragment
    optional    integer    body    HLS切片时长，单位：s。
  --application.[N].hls_min_frags
    optional    integer    body    每个M3U8文件内最小ts分片数
  --application.[N].hls_ts_count
    optional    integer    body    每个M3U8文件内ts切片个数
  --application.[N].name
    optional    string    body    应用名，默认为live
```

## 请求示例

1. 执行 `hcloud Live UpdateHlsConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live UpdateHlsConfig/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application": [
      {
        "hls_fragment": 1,
        "hls_min_frags": 1,
        "hls_ts_count": 1,
        "name": "value"
      }
    ],
    "push_domain": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live UpdateHlsConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  push_domain
    string    推流域名
  application.[N].name
    string    应用名，默认为live
  application.[N].hls_fragment
    integer    HLS切片时长，单位：s。
  application.[N].hls_ts_count
    integer    每个M3U8文件内ts切片个数
  application.[N].hls_min_frags
    integer    每个M3U8文件内最小ts分片数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application": [
    {
      "hls_fragment": 3,
      "hls_min_frags": 3,
      "hls_ts_count": 10,
      "name": "string"
    }
  ],
  "push_domain": "push.example.com"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
