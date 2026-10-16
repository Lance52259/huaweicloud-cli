# ShowCustomConnector

发布连接器

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/connectors/custom-connectors/{{connector_id}}/release`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    连接器ID
```

## 请求示例

```bash
hcloud MSSI ShowCustomConnector --cli-profile=profileName --project_id=value --connector_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  res_code
    integer    状态码
  res_log
    string    成功信息
  res_msg
    string    成功信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "res_code": 200,
  "res_log": "success",
  "res_msg": "success"
}
```
### 成功响应示例（HTTP 201）

```json
{
  "res_code": 200,
  "res_log": "success",
  "res_msg": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
