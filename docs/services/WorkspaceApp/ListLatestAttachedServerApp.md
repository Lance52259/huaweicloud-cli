# ListLatestAttachedServerApp

查询最近一次分发软件信息列表，返回ID列表，不包含具体信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/image-servers/{{server_id}}/actions/latest-attached-app`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    镜像实例唯一标识。
```

## 请求示例

```bash
hcloud WorkspaceApp ListLatestAttachedServerApp --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    string    分发软件版本ID。
  items.[N].app_id
    string    分发软件ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "app_id": "601282182274613248",
      "id": "601282182329139200"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
