# UpdateCommand

修改命令

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/link/instances/{{instance_id}}/services/{{service_id}}/commands/{{command_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --command_id
    required    integer    path    命令ID
  --instance_id
    required    string    path    实例ID
  --service_id
    required    string    path    服务ID
  --name
    required    string    body    服务命令名称，支持大小写字母，数字，中划线及下划线，长度2-50
  --description
    optional    string    body    服务命令描述，长度0-200
```

## 请求示例

1. 执行 `hcloud ROMA UpdateCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateCommand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "command_id": 1,
    "instance_id": "value",
    "project_id": "value",
    "service_id": "value"
  }
}
```

```bash
hcloud ROMA UpdateCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_id
    integer    命令所属服务id
  command_id
    integer    命令id
  command_name
    string    命令名称
  description
    string    命令描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commandId": 6398,
  "commandName": "c1",
  "description": "asd",
  "serviceId": 10190
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
