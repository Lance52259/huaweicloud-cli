# ShowAuditLog

查询数据资产的审计日志

- 云服务：EDS（EDS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/audit-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    连接器ID,指定数据交换平台下连接器的ID
  --instance_id
    required    string    path    实例ID,开通的数据交换平台实例ID
  --action
    optional    string    query    执行动作过滤
  --connector_keywords
    optional    string    query    连接器名称过滤关键字
  --end_time
    optional    string    query    结束时间
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999<br>（当前华为云规范防止单页返回过大）
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --start_time
    optional    string    query    发生时间
  --user_keywords
    optional    string    query    用户名称过滤关键字
```

## 请求示例

1. 执行 `hcloud EDS ShowAuditLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EDS ShowAuditLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connector_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "connector_keywords": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "user_keywords": "value"
  }
}
```

```bash
hcloud EDS ShowAuditLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条数
  rows.[N].audit_log_id
    string    日志 ID
  rows.[N].resource_id
    string    资源 ID
  rows.[N].resource_name
    string    资源名称
  rows.[N].customer_user_id
    string    消费连接器用户ID
  rows.[N].customer_user_name
    string    消费连接器用户名称
  rows.[N].customer_connector_id
    string    消费连接器ID
  rows.[N].customer_connector_name
    string    消费连接器名称
  rows.[N].happend_time
    string    发生时间
  rows.[N].action
    string    限制使用的操作
  rows.[N].description.{*}
    string    扩展属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rows": [
    {
      "action": "VIEW",
      "audit_log_id": "string",
      "customer_connector_id": "string",
      "customer_connector_name": "string",
      "customer_user_id": "string",
      "customer_user_name": "string",
      "description": {
        "{*}": "string"
      },
      "happend_time": "string",
      "resource_id": "string",
      "resource_name": "string"
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
