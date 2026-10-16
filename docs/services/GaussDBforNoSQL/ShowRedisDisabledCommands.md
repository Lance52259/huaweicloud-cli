# ShowRedisDisabledCommands

查询Redis禁用命令。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/redis/instances/{{instance_id}}/disabled-commands`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --type
    required    string    query    指令类型
  --limit
    optional    integer    query    查询专属资源个数上限值。
      - 取值范围：1~50。不传该参数时，默认查询前50条实例信息。
  --offset
    optional    integer    query    索引位置偏移量，表示从指定offset条数据后查询对应的实例信息。
    取值大于或等于0。不传该参数时，查询偏移量默认为0。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ShowRedisDisabledCommands --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ShowRedisDisabledCommands --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowRedisDisabledCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  disabled_type
    string    禁用类型。
  commands.[N]
    array<string>    disabled_type为command时展示该参数。
  keys.[N].db_id
    string    key所在的DB。
  keys.[N].key
    string    key名。
  keys.[N].commands.[N]
    array<string>    命令列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disabled_type": "key",
  "keys": [
    {
      "commands": [
        "get"
      ],
      "db_id": "0",
      "key": "name"
    },
    {
      "commands": [
        "get",
        "set"
      ],
      "db_id": "0",
      "key": "address"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
