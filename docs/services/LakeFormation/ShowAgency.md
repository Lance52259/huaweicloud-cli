# ShowAgency

委托查询

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v2/agency`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agency_type
    required    string    query    委托类型,JOB_TRUST-任务委托,ADMIN_TRUST-系统委托
```

## 请求示例

```bash
hcloud LakeFormation ShowAgency --cli-profile=profileName --project_id=value --agency_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_type
    string    委托类型,JOB_TRUST-任务委托,ADMIN_TRUST-系统委托
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_type": "JOB_TRUST"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
