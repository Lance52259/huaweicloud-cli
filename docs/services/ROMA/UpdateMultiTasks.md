# UpdateMultiTasks

修改组合任务

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --task_id
    required    string    path    任务ID
  --operation_types.[N]
    required    array<string>    body    需要支持的操作类型，支持多选，至少需要选择以下一种：
    - INSERT
    - UPDATE
    - DELETE
  --repulling_snapshot
    required    boolean    body    是否同步已有数据，仅在编辑任务时生效
  --description
    optional    string    body    描述信息
  --task_tag
    optional    string    body    任务标签,只能包含字母、数字、中划线、下划线
```

## 请求示例

1. 执行 `hcloud ROMA UpdateMultiTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateMultiTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "operation_types": [
      {}
    ],
    "repulling_snapshot": true,
    "task_tag": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud ROMA UpdateMultiTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID, 可为空
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FDI.3021",
  "error_msg": "One or more tasks do not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
