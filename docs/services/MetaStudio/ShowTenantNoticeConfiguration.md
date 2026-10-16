# ShowTenantNoticeConfiguration

查询租户个性化通知配置

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tenants/notice-configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --type
    required    string    query    通知类型。
    * RESOURCE_EXPIRE：资源过期通知
    * RESOURCE_LEFT：资源剩余量通知
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

1. 执行 `hcloud MetaStudio ShowTenantNoticeConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ShowTenantNoticeConfiguration --skeleton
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
    "type": "value"
  }
}
```

```bash
hcloud MetaStudio ShowTenantNoticeConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    string    通知类型。
    * RESOURCE_EXPIRE：资源过期通知
    * RESOURCE_LEFT：资源剩余量通知
  send_msg
    boolean    是否发送短信。
  properties
    string    通知配置项
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "properties": "",
  "send_msg": false,
  "type": "RESOURCE_EXPIRE"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MSS.00000005",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
