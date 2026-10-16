# ShowDliAgency

获取dli委托信息

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/agency`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DLI ShowDliAgency --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_roles": [
    "ctable_adm",
    "vpc_netadm",
    "ief_adm",
    "dis_adm",
    "smn_adm",
    "obs_adm"
  ],
  "is_success": true,
  "message": "",
  "version": "v2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_cause": "审计日志的资源类型为job、template或cluster",
  "error_id": "CS.24002",
  "error_name": "AUDIT_LOG_RESOURCE_TYPE_ERROR",
  "error_suggestion": "请使用正确的资源类型",
  "error_time": 1574837373064
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
