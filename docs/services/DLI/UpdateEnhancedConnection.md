# UpdateEnhancedConnection

该API用于在跨源中修改数据源主机信息，仅支持全量覆盖。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v2.0/{{project_id}}/datasource/enhanced-connections/{{connection_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID，用于标识跨源连接的UUID。
  --hosts.[N].ip
    optional    string    body    主机对应的IPv4地址。
  --hosts.[N].name
    optional    string    body    自定义主机名称。长度128，数字字母下划线("_")横杠("-")句点(".")组成，字母开头。
```

## 请求示例

```bash
hcloud DLI UpdateEnhancedConnection --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
