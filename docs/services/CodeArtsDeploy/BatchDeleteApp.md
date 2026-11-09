# BatchDeleteApp

批量删除项目下应用。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/applications/batch-delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_ids.[N]
    required    array<string>    body    应用id列表
  --project_id
    required    string    body    项目id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy BatchDeleteApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy BatchDeleteApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "project_id": "88b579a84730447f9d0a6401d71df161"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy BatchDeleteApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].application_id
    string    应用id
  result.[N].application_name
    string    应用名称
  result.[N].status
    string    删除是否成功 success | error
  result.[N].error_reason
    string    删除失败原因
  total_num
    integer    批量删除应用总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "application_id": "eac65c10c5c34df1824af96ec93a9eea",
      "application_name": "应用名称1",
      "error_reason": "",
      "status": "success"
    },
    {
      "application_id": "eac65c10c5c34df1824af96ec93a9eeb",
      "application_name": "应用名称2",
      "error_reason": "该用户没有权限",
      "status": "error"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
