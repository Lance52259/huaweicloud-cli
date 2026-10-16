# ListCities

伙伴在伙伴销售平台上查询城市信息。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/systems/configs/cities`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，字段预留,目前仅支持中文。默认zh_cn，枚举：zh_cn：中文 en_us：英文
  --province_code
    required    string    query    省份编码。
  --limit
    optional    integer    query    每次查询的数量，最大1000。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. 执行 `hcloud BSS ListCities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCities --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "province_code": "value"
  }
}
```

```bash
hcloud BSS ListCities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询个数，成功的时候返回。
  cities.[N].code
    string    城市的编码。
  cities.[N].name
    string    城市的名称，根据请求参数X-Language的取值返回对应语言的名称，目前仅支持中文。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cities": [
    {
      "code": "CN-13-006",
      "name": "保定市"
    },
    {
      "code": "CN-13-009",
      "name": "沧州市"
    },
    {
      "code": "CN-13-008",
      "name": "承德市"
    },
    {
      "code": "CN-13-004",
      "name": "邯郸市"
    },
    {
      "code": "CN-13-011",
      "name": "衡水市"
    },
    {
      "code": "CN-13-010",
      "name": "廊坊市"
    },
    {
      "code": "CN-13-003",
      "name": "秦皇岛市"
    },
    {
      "code": "CN-13-001",
      "name": "石家庄市"
    },
    {
      "code": "CN-13-002",
      "name": "唐山市"
    },
    {
      "code": "CN-13-005",
      "name": "邢台市"
    }
  ],
  "count": 12
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
