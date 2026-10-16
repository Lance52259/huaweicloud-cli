# ValidateJobName

创建任务时对任务名称进行校验。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/name-validation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --name
    required    string    body    - 迁移、同步、灾备、订阅任务名称，名称在4位到50位之间，必须以字母开头，可以包含字母、数字、中划线或下划线，不能包含其他特殊字符，任务名称不能重复。
    - 备份迁移任务名称，名称在4位到80位之间，必须以字母开头，可以包含字母、数字、中划线或下划线，不能包含其他特殊字符，任务名称不能重复。
  --type
    required    string    body    任务类型。
    - trans
    - subscription
    - offline
```

## 请求示例

```bash
hcloud DRS ValidateJobName/v5 --cli-profile=profileName --project_id=value --name=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_valid
    boolean    任务名称是否有效。
  error_code
    string    错误码。
  error_msg
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_valid": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M00277",
  "error_msg": "该任务名称已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
