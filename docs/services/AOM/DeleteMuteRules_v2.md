# DeleteMuteRules

删除静默规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/alert/mute-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].name
    optional    string    body    要删除的静默规则的名称
```

## 请求示例

```bash
hcloud AOM DeleteMuteRules/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.08015002",
  "error_msg": "the muteName is not exist",
  "error_type": "PARAM_INVALID",
  "trace_id": ""
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.0403",
  "error_msg": "auth failed.",
  "error_type": "AUTH_FAILED",
  "trace_id": null
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.08001500",
  "error_message": "internal server error",
  "error_type": "INTERNAL_SERVER_ERROR",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
