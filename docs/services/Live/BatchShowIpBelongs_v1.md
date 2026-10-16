# BatchShowIpBelongs

查询IP归属信息。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cdn/ip-info`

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
  --ip
    required    array<string>    query    IP地址列表，最多20个。
```

## 请求示例

1. 执行 `hcloud Live BatchShowIpBelongs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live BatchShowIpBelongs/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ip": [
      "value1"
    ]
  }
}
```

```bash
hcloud Live BatchShowIpBelongs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cdn_ips.[N].ip
    string    需查询的IP地址。
  cdn_ips.[N].belongs
    boolean    是否是华为云CDN节点。（true:是华为云CDN节点，false:不是华为云CDN节点）
  cdn_ips.[N].region
    string    IP归属地省份。（Unknown:表示未知归属地）
  cdn_ips.[N].isp
    string    运营商名称。如果IP归属地未知，该字段返回null。
  cdn_ips.[N].platform
    string    平台。如果IP归属地未知，该字段返回null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cdn_ips": [
    {
      "belongs": true,
      "ip": "192.168.1.1",
      "isp": "Dianxin",
      "platform": null,
      "region": "Sichuan"
    },
    {
      "belongs": false,
      "ip": "192.168.1.2",
      "isp": null,
      "platform": null,
      "region": "Unknown"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LIVE.100011005",
  "error_msg": "Server internal error, please try again later or contact customer service staff to help solve"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
