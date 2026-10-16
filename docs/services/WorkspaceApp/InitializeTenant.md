# InitializeTenant

租户服务激活。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/tenant/action/active`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_status
    required    string    body    服务状态
    * `active` - 激活
    * `inactive` - 未激活
```

## 请求示例

```bash
hcloud WorkspaceApp InitializeTenant --cli-profile=profileName --project_id=value --service_status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    租户ID 同tenant_id。
  service_status
    string    企业是否激活：active(激活)，inactive(未激活)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project_id": "165454xx5845",
  "service_status": "active"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
