# ShowRedisBigKeys

支持查询Redis实例的大key。value长度大于bigkeys-string-threshold参数的string类型的key或者元素数大于bigkeys-composite-threshold参数的hash/list/zset/set/stream类型key，会被判断为大key。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/big-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --key_types.[N]
    optional    array<string>    body    大key的类型,一个字符串列表,支持"string","hash","zset","set","list","stream"六种类型。
  --limit
    optional    integer    body    查询个数上限值。 取值范围：1~100。不传该参数时，默认查询前100条大key。
  --offset
    optional    integer    body    索引位置偏移量，表示从查询到的大key列表偏移offset条数据后查询对应的大key信息。 取值大于或等于0。不传该参数时，查询偏移量默认为0，表示从第一条大key开始查询。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ShowRedisBigKeys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ShowRedisBigKeys --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "key_types": [
      {}
    ],
    "limit": 1,
    "offset": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowRedisBigKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keys.[N].db_id
    integer    大Key所在的DB。
  keys.[N].key_type
    string    大Key类型。
  keys.[N].key_name
    string    大Key名。
  keys.[N].key_size
    integer    大Key的长度。
  count
    integer    大Key的总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "keys": [
    {
      "db_id": 0,
      "key_name": "a",
      "key_size": 12,
      "key_type": "String"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
