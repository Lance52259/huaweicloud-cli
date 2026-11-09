# CreateHook

创建指定项目的hook。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/git/repos/{{namespace}}/{{project}}/hooks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Repo-Auth
    required    string    header    授权名称。
  --namespace
    required    string    path    命名空间ID或者URL编码名称。
  --project
    required    string    path    仓库项目ID，如果含有“/”，需要将“/”替换为“:”。
  --secret
    required    string    body    无法猜测的随机字符串，用于验证接收到的payloads。
  --url
    required    string    body    hook触发时的回调URL。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage CreateHook/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateHook/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "secret": "string",
    "url": "string"
  },
  "path": {
    "namespace": "value",
    "project": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage CreateHook/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    hook ID。
  type
    string    hook类型。
  callback_url
    string    回滚URL。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "callback_url": "https://10.1.4.74:8080/api",
  "id": "168821",
  "type": "github"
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
