# ShowPasswordlessConfig

获取GeminiDB Redis的免密配置。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/passwordless-config`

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
    optional    integer    query    查询个数上限值。 取值范围：1~100。不传该参数时，默认查询前100条记录。
  --offset
    optional    integer    query    索引位置偏移量，表示从查询到的免密配置列表偏移offset条数据后查询对应的免密配置。 取值大于或等于0。不传该参数时，查询偏移量默认为0，表示从第一条记录开始查询。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowPasswordlessConfig --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_ips.[N]
    array<string>    免密配置,IP与网段的列表,仅支持ipv4的IP或网段。
  total_count
    integer    免密配置的总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_ips": [
    "10.23.26.0/24"
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
