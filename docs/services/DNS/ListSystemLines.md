# ListSystemLines

查询系统预置解析线路。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/system-lines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的资源个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~1000。
    **默认取值：**
    1000
  --locale
    optional    string    query    **参数解释：**
    指定显示语言。
    **约束限制：**
    不涉及。
    **取值范围：**
    - zh-cn：中文
    - en-us：英语            
    - es-us：西班牙语
    - pt-br：葡萄牙语
    **默认取值：**
    zh-cn
  --offset
    optional    integer    query    **参数解释：**
    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    **约束限制：**
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
    **取值范围：**
    0~2147483647。
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud DNS ListSystemLines --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lines.[N].id
    string    **参数解释：**
    线路ID。
    **取值范围：**
    不涉及。
  lines.[N].father_id
    string    **参数解释：**
    父线路ID。
    **取值范围：**
    不涉及。
  lines.[N].name
    string    **参数解释：**
    线路名称。
    **取值范围：**
    不涉及。
  metadata.total_count
    integer    **参数解释：**
    满足查询条件的资源总数，不受分页（即limit、offset参数）影响。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lines": [
    {
      "father_id": "DEFAULT",
      "id": "default_view",
      "name": "全网默认"
    },
    {
      "father_id": "REGION",
      "id": "AP",
      "name": "亚太地区"
    },
    {
      "father_id": "ISP",
      "id": "Dianxin",
      "name": "电信"
    },
    {
      "father_id": "Dianxin",
      "id": "Dianxin_Huabei",
      "name": "华北地区"
    },
    {
      "father_id": "Dianxin_Huabei",
      "id": "Dianxin_Beijing",
      "name": "北京"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
