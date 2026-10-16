# ShowRedisHotKeys

支持查询Redis实例的热key。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/hot-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    查询数据的上限值。
      - 取值范围：1~50。不传该参数时，默认查询前50条实例信息。
  --offset
    optional    integer    query    索引位置偏移量，表示从指定offset条数据后查询对应的实例信息。
    取值大于或等于0。不传该参数时，查询偏移量默认为0。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowRedisHotKeys --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keys.[N].name
    string    热Key名。
  keys.[N].type
    string    热Key类型。
  keys.[N].command
    string    热Key命令。
  keys.[N].qps
    integer    热Key QPS。
  keys.[N].db_id
    integer    热key所在的DB。
  count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "keys": [
    {
      "command": "set",
      "db_id": 0,
      "name": "address",
      "qps": 3000,
      "type": "String"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
