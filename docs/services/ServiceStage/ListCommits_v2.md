# ListCommits

获取指定项目的最近10次commit提交记录。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/git/repos/{{namespace}}/{{project}}/commits`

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
    optional    string    query    分支名称或者tag名称，如果没有提供，使用默认分支。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage ListCommits/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ListCommits/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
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
hcloud ServiceStage ListCommits/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commits.[N].sha
    string    提交记录sha值。
  commits.[N].message
    string    提交记录描述。
  commits.[N].authored_date
    string    合入时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commits": [
    {
      "authored_date": "2016-09-18T14:18:47Z",
      "message": "Updating README",
      "sha": "ab37587f9e1ab7cf1021f4f0c017230dd615669b"
    },
    {
      "authored_date": "2016-09-18T13:29:18Z",
      "message": "Fix travis script",
      "sha": "61377a1af934fa694653cfe110a7a143a4a9adc4"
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
