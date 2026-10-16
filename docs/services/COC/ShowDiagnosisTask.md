# ShowDiagnosisTask

查询单个诊断任务详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/diagnosis/tasks/{{task_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    诊断工单ID
  --instance_id
    required    string    query    非必填，被诊断实例的ID，传入后查询该实例诊断报告
```

## 请求示例

```bash
hcloud COC ShowDiagnosisTask --cli-profile=profileName --task_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    error_code
  error_msg
    string    error_msg
  data.id
    string    id
  data.code
    string    code
  data.domain_id
    string    诊断记录所属租户ID
  data.project_id
    string    被诊断实例所属项目ID
  data.user_id
    string    诊断记录所属用户ID
  data.user_name
    string    诊断记录所属用户名称
  data.progress
    integer    诊断进度
  data.work_order_id
    string    诊断任务工单ID
  data.instance_id
    string    被诊断的实例ID
  data.instance_name
    string    被诊断的实例名称
  data.type
    string    被诊断实例类别，ECS、RDS等
  data.status
    string    诊断任务状态执行状态
  data.start_time
    string    创建时间，遵循RFC3339规范，精确到秒
    示例：2020-09-01T18:50:20Z
  data.end_time
    string    结束时间，遵循RFC3339规范，精确到秒
    示例：2020-09-01T18:50:20Z
  data.instance_num
    integer    被诊断实例的数量
  data.os_type
    string    被诊断实例的操作系统类型
  data.region
    string    被诊断实例所在区域
  data.region
    string    诊断资源所属局点
  data.node_list.[N]
    array<string>    单诊断步骤结果对象
  data.message
    string    诊断结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "code": "string",
    "domain_id": "string",
    "end_time": "string",
    "id": "string",
    "instance_id": "string",
    "instance_name": "string",
    "instance_num": 0,
    "message": "string",
    "node_list": [
      {
        "code": "string",
        "diagnosis_task_id": "string",
        "id": "string",
        "name": "string",
        "name_zh": "string",
        "status": "string"
      }
    ],
    "os_type": "string",
    "progress": 0,
    "project_id": "string",
    "region": "string",
    "start_time": "string",
    "status": "string",
    "type": "string",
    "user_id": "string",
    "user_name": "string",
    "work_order_id": "string"
  },
  "error_code": "string",
  "error_msg": "string"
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
