# ShowAccessPoint

获取链路追踪应用接入地址

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/tracing/access/get-access-point/{{business_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    string    path    应用id。
  --region
    required    string    body    局点名字
```

## 请求示例

```bash
hcloud APM ShowAccessPoint --cli-profile=profileName --x-business-id=1 --business_id=value --region=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    -
  gmt_create
    string    创建时间
  gmt_modify
    string    修改时间
  region
    string    当前局点
  accessPoint
    string    接入点地址
  token
    string    token
  hidden_token
    string    token隐藏字符
  sw_business_id
    integer    应用ID
  agent_download_url
    string    agent下载地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accessPoint": "100.79.29.107:11800",
  "agent_download_url": "https://skywalking.apache.org/downloads/",
  "gmt_create": "2024-04-19T02:51:21.000+00:00",
  "gmt_modify": "2024-04-19T02:51:21.000+00:00",
  "hidden_token": "******",
  "id": null,
  "region": "cn-north-7-first-server1",
  "sw_business_id": 404548,
  "token": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
