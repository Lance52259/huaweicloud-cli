# CreateWorkspace

创建工作空间

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/workspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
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

1. 执行 `hcloud DataArtsInsight CreateWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight CreateWorkspace --skeleton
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
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsInsight CreateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configs.{*}
    string    configs
  create_time
    integer    工作空间的创建时间。
  create_user
    string    工作空间的创建者。
  description
    string    工作空间的描述信息。
  domain_id
    string    domainId
  eps_id
    string    工作空间所属企业项目ID。
  id
    string    工作空间ID
  instance_id
    string    实例ID。
  is_default
    integer    是否设置为默认空间。
    0/1?
  name
    string    工作空间名称。
  owner_name
    string    工作空间所有者名称。
  project_id
    string    工作空间所属的项目ID。
  update_time
    integer    工作空间的更新时间。
  update_user
    string    工作空间的更新责任人。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": "configs",
  "create_time": 1676984980510,
  "create_user": "xxxxxx",
  "description": "Description workspace information",
  "domain_id": "xxxxxxx",
  "eps_id": "xxxxxxxxxx",
  "id": "xxxxxxxxxxxxx",
  "instance_id": "xxxx7d17c41c414dabaa08f47c7dxxxx",
  "is_default": 1,
  "name": "Example workspace name",
  "owner_name": "xxxxxx",
  "project_id": "xxxxxxxb4dac4055888643b3xxxxxx",
  "update_time": 1687167926377,
  "update_user": "xxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
