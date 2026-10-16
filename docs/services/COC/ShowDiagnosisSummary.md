# ShowDiagnosisSummary

查询批量诊断任务的结果概要。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/diagnosis/tasks/{{task_id}}/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    诊断任务ID
```

## 请求示例

```bash
hcloud COC ShowDiagnosisSummary --cli-profile=profileName --task_id=value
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
  status
    string    工单状态
  region
    string    region
  start_time
    integer    开始时间
  instance_summary.[N].instance_id
    string    被诊断实例的ID
  instance_summary.[N].instance_name
    string    被诊断实例的名称
  instance_summary.[N].progress
    integer    被诊断实例的诊断进度
  instance_summary.[N].status
    string    诊断任务状态，waiting,executing,failed,finish,cancel
  instance_summary.[N].normal_item_num
    integer    实例的正常诊断项数量
  instance_summary.[N].abnormal_item_num
    integer    实例的异常诊断项数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "instance_summary": [
    {
      "abnormal_item_num": 0,
      "instance_id": "string",
      "instance_name": "string",
      "normal_item_num": 0,
      "progress": 0,
      "status": "string"
    }
  ],
  "region": "string",
  "start_time": 0,
  "status": "string"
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
