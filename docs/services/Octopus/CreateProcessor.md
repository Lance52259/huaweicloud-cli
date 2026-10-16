# CreateProcessor

创建算子

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/data/processors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config.command
    required    string    body    启动命令
  --image_repo_id
    required    integer    body    镜像仓库id，通过“获取镜像仓库列表”接口获取
  --image_version
    required    integer    body    镜像仓库版本号，通过“获取镜像仓库版本列表”接口获取
  --name
    required    string    body    名称
  --output_type
    required    string    body    输出类型
  --visibility
    required    string    body    可见范围
  --workspace_id
    required    string    body    工作空间id
  --description
    optional    string    body    描述
```

## 请求示例

1. 执行 `hcloud Octopus CreateProcessor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateProcessor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": {
      "command": "value"
    },
    "description": "value",
    "image_repo_id": 1,
    "image_version": 1,
    "name": "value",
    "output_type": "value",
    "visibility": "value",
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Octopus CreateProcessor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  meta_info
    string    元数据
  meta_info.current_time
    string    请求时间，UTC时间格式，时间为UTC标准时间
  payload
    string    实际返回信息
  payload.item
    integer    资源id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "meta_info": {
    "current_time": "string"
  },
  "payload": {
    "item": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
