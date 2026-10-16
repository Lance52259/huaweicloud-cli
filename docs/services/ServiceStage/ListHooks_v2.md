# ListHooks

获取指定项目的所有hooks

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/git/repos/{{namespace}}/{{project}}/hooks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Repo-Auth
    required    string    header    授权名称。
  --namespace
    required    string    path    命名空间ID或者URL编码名称。
  --project
    required    string    path    仓库项目ID，如果含有“/”，需要将“/”替换为“:”。
```

## 请求示例

```bash
hcloud ServiceStage ListHooks/v2 --cli-profile=profileName --project_id=value --X-Repo-Auth=value --namespace=value --project=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hooks
    array    hook列表。
  hooks.callback_url
    string    回滚URL。
  hooks.id
    string    hook ID。
  hooks.type
    string    hook类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hooks": [
    {
      "callback_url": "http://example.com/hook",
      "id": "131133084",
      "type": "github"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
