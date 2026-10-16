# ListPredefineTags

用于查询预定义标签列表。

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`GET /v1.0/predefine_tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --key
    optional    string    query    键，支持模糊查询，不区分大小写，如果包含“non-URL-safe”的字符，需要进行“urlencoded”。
  --limit
    optional    integer    query    查询记录数。
    最小为1，最大为1000，未输入时默认为10，为0时不限制查询数据条数。
  --marker
    optional    string    query    分页位置标识（索引）。
    从marker指定索引的下一条数据开始查询。
    说明：
    查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据响应体中marker值配入此参数，当返回的tags为空列表时表示查询到最后一页。
  --order_field
    optional    string    query    排序字段：
    可输入的值包含（区分大小写）：update_time（更新时间）、key（键）、value（值）。
    只能选择以上排序字段中的一个，并按照排序方法字段order_method进行排序，如果不传则默认值为：update_time。
    如以下：
    若该字段为update_time，则剩余两个默认字段排序为key升序，value升序。
    若该字段如为key，则剩余两个默认字段排序为update_time降序，value升序。
    若该字段如为value，则剩余两个默认字段排序为update_time降序，key升序。
    若该字段不传，默认字段为update_time，则剩余两个默认字段排序为key升序，value升序。
  --order_method
    optional    string    query    order_field字段的排序方法。
    可输入的值包含（区分大小写）：
    asc（升序）
    desc（降序）
    只能选择以上值的其中之一。
    不传则默认值为：desc
  --value
    optional    string    query    值，支持模糊查询，不区分大小写，如果包含“non-URL-safe”的字符，需要进行“urlencoded”。
```

## 请求示例

1. 执行 `hcloud TMS ListPredefineTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS ListPredefineTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "key": "value",
    "limit": 1,
    "marker": "value",
    "order_field": "value",
    "order_method": "value",
    "value": "value"
  }
}
```

```bash
hcloud TMS ListPredefineTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  marker
    string    分页位置标识（索引）。
  total_count
    integer    查询到的标签总数
  tags.[N].key
    string    键。
    最大长度36个字符。 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  tags.[N].value
    string    值。
    每个值最大长度43个字符，可以为空字符串。 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  tags.[N].update_time
    string    更新时间，采用UTC时间表示。2016-12-09T00:00:00Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "marker": "12",
  "tags": [
    {
      "key": "ENV1",
      "update_time": "2017-04-12T14:22:34Z",
      "value": "DEV1"
    },
    {
      "key": "ENV2",
      "update_time": "2017-04-12T14:22:34Z",
      "value": "DEV2"
    }
  ],
  "total_count": 13
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
