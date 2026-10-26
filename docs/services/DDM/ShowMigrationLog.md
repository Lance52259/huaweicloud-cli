# ShowMigrationLog

查询分片变更的日志

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instance/{{instance_id}}/task/{{task_id}}/run-logs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --task_id
    required    string    path    **参数解释**：
    
    分片变更任务 ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    分页参数: 每页记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于0且小于等于128。
    
    **默认取值**：
    
    默认值是10。
  --offset
    optional    integer    query    **参数解释**：
    
    分页参数: 起始值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于等于0。
    
    **默认取值**：
    
    默认值是0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDM ShowMigrationLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ShowMigrationLog --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM ShowMigrationLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_logs.[N].task_id
    string    **参数解释**：
    
    分片变更任务ID。
    
    **参数范围**：
    
    不涉及。
  task_logs.[N].ddm_instance_id
    string    **参数解释**：
    
    DDM实例ID。
    
    **参数范围**：
    
    不涉及。
  task_logs.[N].level
    string    **参数解释**：
    
    等级。
    
    **参数范围**：
    
    不涉及。
  task_logs.[N].created_time
    number    **参数解释**：
    
    创建时间。
    
    **参数范围**：
    
    不涉及。
  task_logs.[N].message
    string    **参数解释**：
    
    消息。
    
    **参数范围**：
    
    不涉及。
  cur_page
    integer    **参数解释**：
    
    当前页。
    
    **参数范围**：
    
    不涉及。
  per_page
    integer    **参数解释**：
    
    每页条数。
    
    **参数范围**：
    
    不涉及。
  total
    integer    **参数解释**：
    
    总量。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cur_page": 0,
  "per_page": 128,
  "task_logs": [
    {
      "created_time": 1768717460655,
      "ddm_instance_id": "da1cdf532xxxxxxxxxx9730401dabe25in09",
      "level": "Info",
      "message": "Route switched.",
      "task_id": "829ed007-xxxx-xxxx-xxxx-a72df8951994"
    },
    {
      "created_time": 1768717460570,
      "ddm_instance_id": "da1cdf532xxxxxxxxxx9730401dabe25in09",
      "level": "Info",
      "message": "Physical table information modified.",
      "task_id": "829ed007-xxxx-xxxx-xxxx-a72df8951994"
    }
  ],
  "total": 12
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
