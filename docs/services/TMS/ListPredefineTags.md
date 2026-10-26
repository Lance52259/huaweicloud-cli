# ListPredefineTags

用于查询预定义标签列表。

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`GET /v1.0/predefine_tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud TMS ListPredefineTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS ListPredefineTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud TMS ListPredefineTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
