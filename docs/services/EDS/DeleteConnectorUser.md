# DeleteConnectorUser

账号回收

- 云服务：EDS（EDS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/users/{{user_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    连接器ID,指定数据交换平台下连接器的ID
  --instance_id
    required    string    path    实例ID,开通的数据交换平台实例ID
  --user_name
    required    string    path    用户名
```

## 请求示例

```bash
hcloud EDS DeleteConnectorUser --cli-profile=profileName --project_id=value --connector_id=value --instance_id=value --user_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_name
    string    用户名
  result_code
    string    用户操作结果返回码
  result_description
    string    用户操作结果描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result_code": "string",
  "result_description": "string",
  "user_name": "string"
}
```
### 错误响应示例（HTTP 400）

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
