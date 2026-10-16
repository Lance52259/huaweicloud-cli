# DownloadDdosAttackLogs

Ddos攻击日志下载

- 云服务：EdgeSec（EdgeSec）
- 接口版本：v2
- 请求方式：`POST /v1/edgesec/log/ddos-attack-logs/download`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud EdgeSec DownloadDdosAttackLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EdgeSec DownloadDdosAttackLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud EdgeSec DownloadDdosAttackLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
