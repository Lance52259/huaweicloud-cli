# ShowDownloadAccessoryUrl

附件下载地址

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/accessorys/{{accessory_id}}/access-url`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --accessory_id
    required    string    path    附件id
  --relation_type
    required    string    query    - DEFAULT: 
    - NO_RELATION: 
    - NOTIFICATION: 
    - INCIDENT: 
    - MESSAGE: 
    - INSPECTION: 
    - CONNECT:
  --incident_id
    optional    string    query    工单id
  --relation_id
    optional    string    query    关联id
```

## 请求示例

1. 执行 `hcloud OSM ShowDownloadAccessoryUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ShowDownloadAccessoryUrl --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "accessory_id": "value"
  },
  "query": {
    "incident_id": "value",
    "relation_id": "value",
    "relation_type": "value"
  }
}
```

```bash
hcloud OSM ShowDownloadAccessoryUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述
  accessory_url
    string    附件下载url
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accessory_url": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
