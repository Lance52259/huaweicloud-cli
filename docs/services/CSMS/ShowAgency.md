# ShowAgency

查看是否有服务委托

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/csms/agencies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --secret_type
    required    string    query    凭据类型。
```

## 请求示例

```bash
hcloud CSMS ShowAgency --cli-profile=profileName --secret_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_granted
    string    委托是否存在。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_granted": "true"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
