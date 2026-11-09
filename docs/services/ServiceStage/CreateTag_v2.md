# CreateTag

创建指定项目的tag标签。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/git/repos/{{namespace}}/{{project}}/tags`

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
  --ref
    required    string    query    分支名称或者tag标签名称或者commit sha。
  --description
    required    string    body    tag标签描述信息。
  --name
    required    string    body    tag标签名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage CreateTag/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateTag/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "name": "string"
  },
  "path": {
    "namespace": "value",
    "project": "value",
    "project_id": "value"
  },
  "query": {
    "ref": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage CreateTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    tag标签名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "v1.0"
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
