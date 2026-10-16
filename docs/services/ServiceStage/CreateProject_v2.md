# CreateProject

创建指定组织下的软件仓库项目。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/git/repos/{{namespace}}/projects`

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
  --name
    required    string    body    项目名称。
```

## 请求示例

```bash
hcloud ServiceStage CreateProject/v2 --cli-profile=profileName --project_id=value --X-Repo-Auth=value --namespace=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clone_url
    string    项目的clone url路径。
  id
    string    项目ID。
  name
    string    项目名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clone_url": "https://demo@github.com/demo/microservices.git",
  "id": "189931",
  "name": "microservices"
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
