# ShowDownloadAccessoryUrl

附件下载地址

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/accessorys/{{accessory_id}}/access-url`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud OSM ShowDownloadAccessoryUrl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ShowDownloadAccessoryUrl --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OSM ShowDownloadAccessoryUrl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
