# AttachImageServerApp

分发应用软件信息至镜像实例，管理员可以按需下载并安装应用软件。
* 目前只支持来自云应用仓库的软件信息。
* 只允许对状态为 `实例正常运行`、`镜像任务结束` 的实例分发软件信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image-servers/{{server_id}}/actions/attach-app`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    镜像实例唯一标识。
  --items.[N]
    required    array<string>    body    云应用仓库软件唯一标识。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp AttachImageServerApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp AttachImageServerApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "items": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp AttachImageServerApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uri
    string    分发软件信息的URI。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "uri": "输入长度 = 4154输出长度 = 3111CertUtil: -decode 命令成功完成。C:\\Windows\\system32\u003ecurl -s \"http://wks-app-26a0420e9e2845********RK4SWHHL\u0026"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
