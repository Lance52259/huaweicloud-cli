# ListCounties

伙伴在伙伴销售平台上查询区县信息。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/systems/configs/counties`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，字段预留,目前仅支持中文。默认zh_cn，枚举：zh_cn：中文 en_us：英文
  --city_code
    required    string    query    城市的编码。
  --limit
    optional    integer    query    每次查询的数量，最大1000。该参数不携带时，取默认值10。该参数不支持携带值为空、不支持携带值为空串、不支持携带值为null。
  --offset
    optional    integer    query    偏移量，从0开始。此参数不携带或携带值为空或携带值为null时，取默认值0；不支持携带值为空串。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. 执行 `hcloud BSS ListCounties --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCounties --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "city_code": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud BSS ListCounties --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询个数，成功的时候返回。
  counties.[N].code
    string    区县的编码。
  counties.[N].name
    string    区县的名称，根据请求的语言会传递回对应的语言的名称，目前仅支持中文。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 22,
  "counties": [
    {
      "code": "CN-13-001-01",
      "name": "长安区"
    },
    {
      "code": "CN-13-001-02",
      "name": "桥西区"
    },
    {
      "code": "CN-13-001-03",
      "name": "新华区"
    },
    {
      "code": "CN-13-001-04",
      "name": "裕华区"
    },
    {
      "code": "CN-13-001-05",
      "name": "藁城区"
    },
    {
      "code": "CN-13-001-06",
      "name": "鹿泉区"
    },
    {
      "code": "CN-13-001-07",
      "name": "栾城区"
    },
    {
      "code": "CN-13-001-08",
      "name": "井陉矿区"
    },
    {
      "code": "CN-13-001-09",
      "name": "辛集市"
    },
    {
      "code": "CN-13-001-10",
      "name": "晋州市"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
