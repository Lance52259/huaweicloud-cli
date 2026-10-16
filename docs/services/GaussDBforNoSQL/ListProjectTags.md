# ListProjectTags

查询指定项目的标签信息。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询个数上限值。
    
      - 取值范围：1~100。
      - 不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    索引位置，偏移量。
    
      - 从第一条数据偏移offset条数据后开始查询，默认为0。
      - 取值必须为数字，且不能为负数。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ListProjectTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].type
    string    标签类型:
    - user
    - system
  tags.[N].key
    string    标签键。最大长度36个unicode字符，key不能为空。
    
    字符集：0-9，A-Z，a-z，“_”，“-”，中文。
  tags.[N].values.[N]
    array<string>    标签值列表。每个标签值最大长度43个unicode字符，可以为空字符串。
    
    字符集：0-9，A-Z，a-z，“_”，“.”，“-”，中文。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "type": "user",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "type": "system",
      "values": [
        "value1",
        "value2"
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
