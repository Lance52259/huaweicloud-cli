# ShowCrossBorderConsent

查询租户跨境明示同意

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/domain-cross-border-consents`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
```

## 请求示例

```bash
hcloud CC ShowCrossBorderConsent/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  domain_cross_border_consent.domain_id
    string    实例所属账号ID。
  domain_cross_border_consent.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  domain_cross_border_consent.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  domain_cross_border_consent.current_status
    string    当前状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_cross_border_consent": {
    "created_at": "2023-01-29T06:27:50Z",
    "current_status": "Rejected by default",
    "domain_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "updated_at": "2023-01-29T06:27:50Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
