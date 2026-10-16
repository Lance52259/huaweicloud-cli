# ListResourceByFilterTag

查询资源实例。此API为历史API，请优先使用《通过标签过滤云连接实例》、《通过标签过滤带宽包实例》。

- 云服务：CC（CC）
- 接口版本：v2
- 请求方式：`POST /v3/{{domain_id}}/ccaas/{{resource_type}}/resource-instances/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID。
  --resource_type
    required    string    path    资源类型:
    - cloud-connection: 云连接
    - bandwidth-package: 带宽包
  --action
    optional    string    body    动作。|- filter：过滤。 count：查询总条数。
  --limit
    optional    integer    body    查询结果数量限制
  --matches.[N].key
    optional    string    body    键
  --matches.[N].value
    optional    string    body    值
  --offset
    optional    integer    body    查询结果偏移
  --tags.[N].key
    optional    string    body    键
  --tags.[N].values.[N]
    optional    array<string>    body    相同键的值列表
```

## 请求示例

1. 执行 `hcloud CC ListResourceByFilterTag/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListResourceByFilterTag/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": 1,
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
    "domain_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CC ListResourceByFilterTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "XXX",
  "resources": [
    {
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
