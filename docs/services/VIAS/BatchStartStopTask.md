# BatchStartStopTask

启动/停止批量配置任务

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/batch-tasks/{{id}}/action/{{command}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --command
    required    string    path    指定该API要对批量任务配置进行的操作，停止或者启动 枚举值：start|stop
  --id
    required    string    path    批量配置ID
```

## 请求示例

```bash
hcloud VIAS BatchStartStopTask --cli-profile=profileName --project_id=value --command=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    作业总数
  failed_count
    integer    失败作业数量
  succeed_count
    integer    成功作业数量
  id
    string    批量作业id
  error_list.[N]
    array<string>    错误信息列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_list": [],
  "failed_count": 0,
  "id": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "succeed_count": 1,
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
