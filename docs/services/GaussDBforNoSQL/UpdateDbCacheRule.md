# UpdateDbCacheRule

修改指定内存加速规则。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dbcache/rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dbcache_rule_id
    required    string    body    内存加速规则ID。
  --value_columns.[N]
    required    array<string>    body    映射的value使用的column列表。
  --ttl
    optional    string    body    key的生存时间。单位:ms。不传该值，默认取2592000000，表示30天。
  --value_separator
    optional    string    body    映射的value分隔符。只允许一个字符。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL UpdateDbCacheRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL UpdateDbCacheRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dbcache_rule_id": "value",
    "ttl": "value",
    "value_columns": [
      {}
    ],
    "value_separator": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL UpdateDbCacheRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
