# ShowAuditTaskStatus

获取租户审计信息汇总任务状态

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/audit/summary/{{busi_type}}/task-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --busi_type
    required    string    path    **参数解释**：
    业务类型。
    **约束限制**：
    不涉及
    **取值范围**：
      - audit：审计实例 
      - risk：风险
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud DBSS ShowAuditTaskStatus --cli-profile=profileName --project_id=value --busi_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  begin_time
    integer    开始时间
  busi_type
    string    业务类型 
    - audit：审计 
    - risk：风险
  completed_num
    integer    已统计实例数
  end_time
    integer    结束时间
  id
    integer    Task任务ID
  project_id
    string    项目ID
  query_begin_time
    integer    查询条件：开始时间
  query_end_time
    integer    查询条件：结束时间
  task_status
    string    任务状态 
    - 0：已就绪 
    - 1：运行中 
    - 2：成功 
    - 3：失败
  task_switch
    string    任务开关
  total_num
    integer    总实例数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": 1753427737077,
  "busi_type": "risk",
  "completed_num": 10,
  "end_time": 1753427757803,
  "id": 32,
  "project_id": "b9351f98c724428794ba7d105fa3558d",
  "query_begin_time": 1752974753000,
  "query_end_time": 1753427733000,
  "task_status": "2",
  "task_switch": "off",
  "total_num": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
