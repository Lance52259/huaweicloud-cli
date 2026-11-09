# ShowEnhancedConnectionPrivilege

该API用于查询增强型跨源连接授权的信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/datasource/enhanced-connections/{{connection_id}}/privileges`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    增强型跨源连接ID。
```

## 请求示例

```bash
hcloud DLI ShowEnhancedConnectionPrivilege --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connection_id
    string    增强型跨源连接ID，用于标识跨源连接的UUID。
  is_success
    boolean    行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  privileges.[N].applicant_project_id
    string    授权的项目ID。
  privileges.[N].object
    string    授权时object的信息。
  privileges.[N].privileges.[N]
    array<string>    授权操作信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connection_id": "503fc86a-5e60-4349-92c2-7e399404fa8a",
  "is_success": true,
  "message": "",
  "privileges": [
    {
      "applicant_project_id": "330e068af1334c9782f4226acc00a2e2",
      "object": "edsconnections.503fc86a-5e60-4349-92c2-7e399404fa8a",
      "privileges": [
        "BIND_QUEUE"
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Connection 503fc86a-5e60-4349-92c2-7e399404fa8a is not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
