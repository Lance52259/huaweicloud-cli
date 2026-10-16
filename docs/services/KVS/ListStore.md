# ListStore

一个账户下可以创建最多25个仓，每个仓可以创建最多100个store，响应中一次性返回所有仓名称。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/list-store`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cursor_name
    optional    string    body    上次返回的游标位置，本次响应包含该仓名。
    - 长度：[16,52]
    - 取值字符限制：[a-z0-9-]+
  --limit
    optional    integer    body    响应返回的仓个数。
```

## 请求示例

```bash
hcloud KVS ListStore --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cursor_name
    string    本次响应后的游标位置，下次请求时携带。 - 长度：[16,52] - 取值字符限制：[a-z0-9-]+ > 如果为空，表示后面无更多仓名。
  stores.[N]
    array<string>    返回的仓名列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cursor_name": "test_store_name_3",
  "table_name_list": [
    "test_store_1",
    "test_store_2"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KVS.00000001",
  "error_msg": "系统遇到内部错误，请重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
