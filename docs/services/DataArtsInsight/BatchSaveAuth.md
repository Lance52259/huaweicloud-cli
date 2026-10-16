# BatchSaveAuth

批量保存、修改、删除指定自研的协同授权规则。

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/authorization/cooperate-authorization/rules/batch-save`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --[N].auth_id
    optional    string    body    授权主体id
  --[N].auth_level
    optional    string    body    授权主体级别。 user, group
  --[N].authority
    optional    string    body    权限点， edit, export, use, read
  --[N].resource_id
    optional    string    body    资源id
  --[N].resource_type
    optional    string    body    资源类型，目前有datasource, dataset, dashboard, screen
```

## 请求示例

1. 执行 `hcloud DataArtsInsight BatchSaveAuth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight BatchSaveAuth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth_id": "value",
    "auth_level": "value",
    "authority": "value",
    "resource_id": "value",
    "resource_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsInsight BatchSaveAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    通用Message结构体的消息内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
