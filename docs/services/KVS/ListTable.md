# ListTable

指定仓列举创建的所有表。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/list-table`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --store_name
    optional    string    query    仓名，全域唯一，不同租户的仓名不能相同。 
    - 格式：${prefix}-${region-code}-${account-id}，其中prefix为自定义前缀，region-code为kvs集群所在的区域代码，account-id为用户的账户id
    - 取值字符限制：[a-z0-9-]+
    - 长度：[16,52]
    > "-"不能出现在名字头部或尾部
  --cursor_name
    optional    string    body    上次返回游标位置，本次响应包含该table，空表示遍历完。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
    > 如果为空，表示后面无更多。
  --limit
    optional    integer    body    响应返回的表个数。
    - 长度：最大100
```

## 请求示例

```bash
hcloud KVS ListTable --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cursor_name
    string    本次响应后的游标位置，下次请求时携带，如果为空，表示后面无更多。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
    > 如果为空，表示后面无更多。
  table_names.[N]
    array<string>    返回的表名列表。
    - 长度：最大100
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cursor_name": "test_table_name_3",
  "table_name_list": [
    "test_table_1",
    "test_table_2"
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
