# ListSqlJobDefendRules

该API用于批量获取SQL拦截规则。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sql-defend-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页个数。
  --offset
    optional    integer    query    分页偏移量。
  --queue_name
    optional    string    query    队列名称。
  --rule_name
    optional    string    query    规则名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListSqlJobDefendRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListSqlJobDefendRules --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "queue_name": "value",
    "rule_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListSqlJobDefendRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  rules.[N].category
    string    规则状态类型
  rules.[N].create_time
    integer    创建时间
  rules.[N].desc
    string    用户规则描述
  rules.[N].engine_rules
    object    规则详情
  rules.[N].project_id
    string    项目编号
  rules.[N].queue_names.[N]
    array<string>    队列名称
  rules.[N].rule_id
    string    规则类型
  rules.[N].rule_name
    string    规则名称
  rules.[N].rule_uuid
    string    规则唯一标识
  rules.[N].sys_desc
    string    系统规则描述
  rules.[N].update_time
    integer    更新时间
  total_count
    integer    总个数。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "rules": [
    {
      "category": "static",
      "create_time": 0,
      "desc": "string",
      "engine_rules": {
        "hint": 10
      },
      "project_id": "ee4003c5-86ab-45b7-a3f3-681268b45c6c",
      "queue_names": [
        "string"
      ],
      "rule_id": "static_0001",
      "rule_name": "bigdata_queue",
      "rule_uuid": "ee4003c5-86ab-45b7-a3f3-681268b45c6c",
      "sys_desc": "string",
      "update_time": 0
    }
  ],
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
