# ListProvinces

伙伴在伙伴销售平台上查询省份信息。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/systems/configs/provinces`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，字段预留,目前仅支持中文。默认zh_cn，枚举：zh_cn：中文 en_us：英文
  --limit
    optional    integer    query    每次查询的数量，最大1000。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

```bash
hcloud BSS ListProvinces --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询个数，成功的时候返回。
  provinces.[N].code
    string    省份的编码。
  provinces.[N].name
    string    省份的名称，根据请求的语言会传递回对应的语言的名称，目前仅支持中文。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 31,
  "provinces": [
    {
      "code": "CN-11",
      "name": "北京市"
    },
    {
      "code": "CN-12",
      "name": "天津市"
    },
    {
      "code": "CN-13",
      "name": "河北省"
    },
    {
      "code": "CN-14",
      "name": "山西省"
    },
    {
      "code": "CN-15",
      "name": "内蒙古自治区"
    },
    {
      "code": "CN-21",
      "name": "辽宁省"
    },
    {
      "code": "CN-22",
      "name": "吉林省"
    },
    {
      "code": "CN-23",
      "name": "黑龙江省"
    },
    {
      "code": "CN-31",
      "name": "上海市"
    },
    {
      "code": "CN-32",
      "name": "江苏省"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
