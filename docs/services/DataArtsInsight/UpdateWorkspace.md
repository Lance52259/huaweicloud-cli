# UpdateWorkspace

修改工作空间

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/{{instance_id}}/workspaces/{{workspace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --workspace_id
    required    string    path    工作空间ID，即控制台的项目ID。
  --eps_id
    required    string    body    工作空间所属企业项目ID。
    最小长度：0
    最大长度：128
  --name
    required    string    body    工作空间名称。
    最小长度：0
    最大长度：1024
  --configs.{*}
    optional    string    body    工作空间的configs
    配置的属性值
  --description
    optional    string    body    工作空间描述。
    最小长度：0
    最大长度：10240
```

## 请求示例

1. 执行 `hcloud DataArtsInsight UpdateWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight UpdateWorkspace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configs": {
      "{*}": "value"
    },
    "description": "value",
    "eps_id": "value",
    "name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsInsight UpdateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    工作空间id
    最小长度：0
    最大长度：128
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "xxxxaaa59ce841f8b4cc2c1305c1xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
