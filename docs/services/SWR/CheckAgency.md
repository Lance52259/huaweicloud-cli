# CheckAgency

检查租户是否已委托SWR服务通过触发器功能调用CCE、CCI服务，一般由前端控制台自动调用，用户无需手动调用。

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/agency`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud SWR CheckAgency --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    租户ID
  is_agency
    boolean    是否已创建委托
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "test",
  "is_agency": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
