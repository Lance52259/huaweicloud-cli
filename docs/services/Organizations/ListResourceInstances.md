# ListResourceInstances

根据资源类型及标签信息查询实例列表。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`POST /v1/organizations/{{resource_type}}/resource-instances/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_type
    required    string    path    资源类型。枚举值：organizations:policies（服务策略）、organizations:ous（组织OU）、organizations:accounts（账号信息） 、organizations:roots：（根）。
  --limit
    optional    integer    query    页面中最大结果数量。
  --offset
    optional    string    query    分页标记。
  --matches.[N].key
    optional    string    body    键。取值范围为policy , organizational-unit, account。
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
  --tags.[N].key
    optional    string    body    键。最大长度127个unicode字符。 key不能为空。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源。
```

## 请求示例

1. 执行 `hcloud Organizations ListResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Organizations ListResourceInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": "value"
  }
}
```

```bash
hcloud Organizations ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "string",
      "resource_name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
