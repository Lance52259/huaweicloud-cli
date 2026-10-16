# ListTags

查询指定实例类型的所有标签集合

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/{{resource_type}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    **参数解释：**
    资源的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - DNS-public_zone：公网域名
    - DNS-private_zone：内网域名
    - DNS-public_recordset：公网记录集
    - DNS-private_recordset：内网记录集
    - DNS-ptr_record：反向解析
    
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DNS ListTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做校验)
  tags.[N].values.[N]
    array<string>    值列表。每个值最大长度255个unicode字符。&ast;为系统保留字符。如果里面的value是以&ast;开头时，表示按照&ast;后面的值全模糊匹配。如果values缺失，则表示匹配任意值。value之间为或的关系。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value1",
        "value2"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
