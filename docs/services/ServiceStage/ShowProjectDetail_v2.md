# ShowProjectDetail

通过指定的clone url 获取仓库信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/git/repos/project-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Repo-Auth
    required    string    header    授权名称。
  --clone_url
    required    string    query    仓库克隆URL。
```

## 请求示例

```bash
hcloud ServiceStage ShowProjectDetail/v2 --cli-profile=profileName --project_id=value --X-Repo-Auth=value --clone_url=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  namespace_id
    string    命名空间ID。
  namespace
    string    命名空间。
  project_id
    string    仓库项目ID。
  project
    string    仓库项目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "namespace": "test_cloud0001",
  "namespace_id": "c917125909af464692c98464d8bd155e",
  "project": "cas-javamvc1",
  "project_id": "503918"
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
