# CountResourcesByTag

通过标签查询资源实例数量。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/{{resource_type}}/resource-instances/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_type
    required    string    path    资源类型，取值范围：
    - ga-accelerators：加速实例
    - ga-listeners：监听器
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

1. 执行 `hcloud GA CountResourcesByTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CountResourcesByTag --skeleton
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
  }
}
```

```bash
hcloud GA CountResourcesByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  total_count
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
  "total_count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
