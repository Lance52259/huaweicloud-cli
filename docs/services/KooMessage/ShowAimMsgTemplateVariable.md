# ShowAimMsgTemplateVariable

该接口用于用户查询短信模板变量。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/sms/templates/{{template_id}}/variable`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --template_id
    required    string    path    短信模板ID。
```

## 请求示例

```bash
hcloud KooMessage ShowAimMsgTemplateVariable --cli-profile=profileName --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    integer    ID。
  results.[N].variable_index
    integer    变量索引。
  results.[N].variable_length
    integer    变量长度。
  results.[N].variable_type
    string    变量类型。
  results.[N].variable_desc
    string    变量描述。
  total
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "id": 15005872,
      "variable_desc": "直发",
      "variable_index": 1,
      "variable_length": 99,
      "variable_type": "NEWTEXT"
    }
  ],
  "total": 1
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
