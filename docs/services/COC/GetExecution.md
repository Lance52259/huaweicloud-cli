# GetExecution

查询作业工单详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/executions/{{execution_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --execution_id
    required    string    path    -
```

## 请求示例

```bash
hcloud COC GetExecution --cli-profile=profileName --execution_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误信息
  data.id
    string    id
  data.execution_id
    string    工单唯一id
  data.document_name
    string    作业名称
  data.document_id
    string    作业id
  data.document_version_id
    string    作业版本id
  data.document_version
    string    作业版本号
  data.start_time
    integer    工单执行开始时间
  data.end_time
    integer    工单执行结束时间
  data.update_time
    integer    工单更新时间
  data.creator
    string    工单创建者
  data.status
    string    工单状态
  data.description
    string    工单执行描述
  data.parameters.[N].key
    string    参数名
  data.parameters.[N].value
    string    参数值
  data.tags.[N].key
    string    工单标签的key
  data.tags.[N].value
    string    工单标签的value
  data.target_parameter_name
    string    速率模式执行指定参数名
  data.targets.[N].key
    string    速率模式执行类型,InstanceValues
  data.targets.[N].values.[N]
    array<object>    速率模式执行元素，目前只支持cmdb资源
  data.type
    string    工单类型：BATCH、RATE_CONTROL、NORMAL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
