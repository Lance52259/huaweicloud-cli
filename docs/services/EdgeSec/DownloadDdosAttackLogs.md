# DownloadDdosAttackLogs

Ddos攻击日志下载

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`POST /v1/edgesec/log/ddos-attack-logs/download`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --end_time
    required    integer    query    结束时间(13位时间戳)
  --start_time
    required    integer    query    起始时间(13位时间戳)
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id，默认为0
  --limit
    optional    integer    query    查询列表每一页的条数
  --offset
    optional    integer    query    查询列表的偏移量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EdgeSec DownloadDdosAttackLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec DownloadDdosAttackLogs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "end_time": 1,
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EdgeSec DownloadDdosAttackLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
