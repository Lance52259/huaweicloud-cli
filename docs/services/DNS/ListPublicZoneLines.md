# ListPublicZoneLines

公网域名支持设置线路解析，当您的公网域名创建完成并添加记录集时，可通过调用此接口查询公网域名的所有解析线路。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/zones/{{zone_id}}/lines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_id
    required    string    path    **参数解释：**
    域名ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的资源个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~500。
    **默认取值：**
    500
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
hcloud DNS ListPublicZoneLines --cli-profile=profileName --zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  lines.[N].line
    string    **参数解释：**
    线路ID。
    **取值范围：**
    不涉及。
  lines.[N].line_name
    string    **参数解释：**
    线路名称。
    **取值范围：**
    不涉及。
  lines.[N].create_time
    string    **参数解释：**
    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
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
      "create_time": "2016-11-17T12:03:17.827",
      "line": "default_view",
      "line_name": null
    },
    {
      "create_time": "2019-04-10T12:03:17.827",
      "line": "custom_2ce45ef669fc87870169fcbada7a0007",
      "line_name": "customline"
    },
    {
      "create_time": "2019-07-29T08:41:38.096",
      "line": "lgroup_ff8080826c33046a016c3ce46a3322cf",
      "line_name": "linegroup"
    }
  ],
  "links": {
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/lines?limit=10\u0026offset=0"
  },
  "metadata": {
    "total_count": 3
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
