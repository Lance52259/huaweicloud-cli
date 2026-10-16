# ListCrossBorderRules

查询跨境规则列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cross-border-rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
```

## 请求示例

```bash
hcloud CC ListCrossBorderRules/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info
    string    -
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  cross_border_rules
    array    跨境的规则列表。
  cross_border_rules.id
    string    -
  cross_border_rules.local_area_id
    string    -
  cross_border_rules.remote_area_id
    string    -
  cross_border_rules.is_cross_border
    boolean    是否跨境。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cross_border_rules": [
    {
      "id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "is_cross_border": true,
      "local_area_id": "Chinese-Mainland",
      "remote_area_id": "Chinese-Mainland"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "8EDF12u71N...",
    "previous_marker": "8EDF12u71N..."
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
