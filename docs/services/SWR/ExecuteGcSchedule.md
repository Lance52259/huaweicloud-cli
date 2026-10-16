# ExecuteGcSchedule

执行制品清理计划

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/system/gc/schedule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --parameters.workers
    required    integer    body    并行执行制品清理任务的工作者数量，最小值为1，最大值为5。
  --schedule.type
    required    string    body    计划类型。有效值为 'Manual'（手动）。 
    'Manual' 表示立即触发。
  --parameters.delete_untagged
    optional    boolean    body    是否删除无tag的制品；默认为false，不删除无tag的制品。
  --parameters.dry_run
    optional    boolean    body    是否模拟执行任务；默认值为false，非模拟运行。
```

## 请求示例

1. 执行 `hcloud SWR ExecuteGcSchedule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ExecuteGcSchedule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "parameters": {
      "delete_untagged": true,
      "dry_run": true,
      "workers": 1
    },
    "schedule": {
      "type": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud SWR ExecuteGcSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    integer    制品清理的任务ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"{id: 1}"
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
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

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
