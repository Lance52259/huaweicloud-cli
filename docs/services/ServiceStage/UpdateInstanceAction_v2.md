# UpdateInstanceAction

通过此API获取对组件实例的操作。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --component_id
    required    string    path    组件ID。
  --instance_id
    required    string    path    组件实例ID。
  --action
    required    string    body    操作，支持start, stop, restart, scale, rollback。
  --parameters.hosts.[N]
    optional    array<string>    body    ECS ID列表，指定虚机扩容时部署的ECS主机。
  --parameters.replica
    optional    integer    body    实例数，在scale操作时提供。
  --parameters.version
    optional    string    body    版本号，在rollback操作时提供，通过查询快照接口获取。
```

## 请求示例

1. 执行 `hcloud ServiceStage UpdateInstanceAction/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage UpdateInstanceAction/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "parameters": {
      "hosts": [
        {}
      ],
      "replica": 1,
      "version": "value"
    }
  },
  "path": {
    "application_id": "value",
    "component_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ServiceStage UpdateInstanceAction/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    Job ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
