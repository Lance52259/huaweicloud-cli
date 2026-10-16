# ListResourcesByTag

通过标签查询资源实例列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/{{resource_type}}/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_type
    required    string    path    资源类型，取值范围：
    - ga-accelerators：加速实例
    - ga-listeners：监听器
  --limit
    optional    integer    query    每页返回的个数。
  --offset
    optional    integer    query    偏移量。
  --matches.[N].key
    optional    string    body    匹配资源实例的属性类型。
    取值范围：
    resource_name：通过资源名称匹配
  --matches.[N].value
    optional    string    body    匹配资源实例的属性值。
  --tags.[N].key
    optional    string    body    匹配的标签键。
  --tags.[N].values.[N]
    optional    array<string>    body    匹配的标签值列表。
```

## 请求示例

1. 执行 `hcloud GA ListResourcesByTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA ListResourcesByTag --skeleton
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
    ]
  },
  "path": {
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GA ListResourcesByTag --cli-profile=profileName --cli-jsonInput=request.json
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
      "resource_id": "c2b210b2-60c4-449d-91e2-9e9ea1dd7443",
      "resource_name": "resourceName",
      "tags": [
        {
          "key": "tagKey",
          "value": "tagValue"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
