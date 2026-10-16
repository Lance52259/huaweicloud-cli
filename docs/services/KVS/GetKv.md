# GetKv

下载一个kv文档的全部内容，或者部分字段的内容。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/get-kv`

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
  --primary_key
    required    string    body    用户自定义的主键名及值。
  --table_name
    required    string    body    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
```

## 请求示例

```bash
hcloud KVS GetKv --cli-profile=profileName --primary_key=value --table_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kv_doc
    string    对kv_doc有效。
    > 内容字段：主键字段+投影字段或者全部字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "kv_doc": {
    "filename": "test_file_1",
    "otherKey": "otherValue",
    "owner": "user_1"
  }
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
