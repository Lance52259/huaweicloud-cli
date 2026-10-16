# ListNamespaces

获取仓库的namespaces。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/git/repos/namespaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Repo-Auth
    required    string    header    授权名称。
```

## 请求示例

```bash
hcloud ServiceStage ListNamespaces/v2 --cli-profile=profileName --project_id=value --X-Repo-Auth=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "namespaces": [
    {
      "id": "8cc0f934e51d4ec8880391a4bc93dabf",
      "name": "test"
    },
    {
      "id": "b8b2cb052b744f619be87a10c7e2e760",
      "name": "test"
    },
    {
      "id": "0371ae64146a426ab9139e0f9174e1cf",
      "name": "Demo"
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
