# ListJobAuthInfos

该API用于查询跨源认证信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/datasource/auth-infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_info_name
    optional    string    query    认证信息名称
  --limit
    optional    integer    query    默认为100
  --offset
    optional    integer    query    默认为0
```

## 请求示例

```bash
hcloud DLI ListJobAuthInfos --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
