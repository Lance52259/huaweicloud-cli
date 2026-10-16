# CreateAgency

创建服务委托。用于创建凭据管理服务相关委托和函数工作流相关委托。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/csms/agencies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --secret_type
    required    string    body    凭据类型。
```

## 请求示例

```bash
hcloud CSMS CreateAgency --cli-profile=profileName --secret_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agencies.[N].agency_name
    string    委托名称。
  agencies.[N].agency_id
    string    委托ID。
  agencies.[N].error_msg
    string    异常信息。当委托创建失败时，返回的异常信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agencies": [
    {
      "agency_id": "xxxxxxx",
      "agency_name": "xxxx1"
    },
    {
      "agency_name": "xxxxx2",
      "error_msg": "xxxxxxxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
