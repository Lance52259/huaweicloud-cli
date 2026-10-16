# ListGlobalVariables

查询全局变量列表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/variables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的返回信息的个数，默认值为“100”。
  --offset
    optional    integer    query    偏移量，默认值为“0”。
```

## 请求示例

```bash
hcloud DLI ListGlobalVariables --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    全局变量总数
  global_vars
    array    全局变量
  global_vars.create_time
    integer    创建时间。为UTC的时间戳。
  global_vars.id
    integer    全局变量ID
  global_vars.is_sensitive
    boolean    是否为敏感变量
  global_vars.project_id
    string    项目ID
  global_vars.update_time
    integer    更新时间。为UTC的时间戳。
  global_vars.user_id
    string    用户ID
  global_vars.user_name
    string    用户名称
  global_vars.var_name
    string    变量名称
  global_vars.var_value
    string    变量的值
  is_success
    boolean    请求执行是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "global_vars": [
    {
      "create_time": 1566888011125,
      "id": 0,
      "is_sensitive": true,
      "project_id": "string",
      "update_time": 1566888011125,
      "user_id": "string",
      "user_name": "string",
      "var_name": "string",
      "var_value": "string"
    }
  ],
  "is_success": true,
  "message": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
