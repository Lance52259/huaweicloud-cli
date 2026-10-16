# UpdateGcSchedule

配置制品清理计划

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/system/gc/schedule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --schedule.type
    required    string    body    计划类型。有效值为'None'（无）和 'Custom'（自定义）。 
    Custom' 表示按照指定的 cron 计划触发，而 'None' 则表示取消定时计划。
  --parameters.delete_untagged
    optional    boolean    body    是否删除无tag的制品；默认为false，不删除无tag的制品。
  --parameters.dry_run
    optional    boolean    body    是否模拟执行任务；默认值为false，非模拟运行。
  --parameters.workers
    optional    integer    body    并行执行制品清理任务的工作者数量，最小值为1，最大值为5。
  --schedule.cron
    optional    string    body    cron表达式，一种基于时间的任务调度器，type设置为Custom时，需要配置此值。
```

## 请求示例

1. 执行 `hcloud SWR UpdateGcSchedule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateGcSchedule --skeleton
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
      "cron": "value",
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
hcloud SWR UpdateGcSchedule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
