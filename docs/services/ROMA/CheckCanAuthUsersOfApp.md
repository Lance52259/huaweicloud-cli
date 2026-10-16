# CheckCanAuthUsersOfApp

查询应用的候选用户成员列表,会过滤掉异常状态用户

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/apps/{{app_id}}/candidates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID
  --instance_id
    required    string    path    实例ID
  --filter
    optional    string    query    过滤条件
    - 过滤条件，未提供时返回包括应用成员在内的所有候选用户列表
    - 取值members时，过滤掉当前应用成员，适合增量添加应用成员时使用
```

## 请求示例

```bash
hcloud ROMA CheckCanAuthUsersOfApp --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].name
    string    用户名称
  users.[N].id
    string    用户ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "076d742f028025191fe9c0109200f5c8",
  "name": "fdi-dm",
  "users": [
    {
      "id": "06d9106f3b000f241f83c010d6b78c81",
      "name": "chenjunjie 00296820"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
