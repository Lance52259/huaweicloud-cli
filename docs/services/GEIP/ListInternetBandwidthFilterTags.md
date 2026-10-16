# ListInternetBandwidthFilterTags

查询资源实例列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/internet-bandwidth/resource-instances/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --limit.[N]
    optional    array<integer>    query    -
  --offset.[N]
    optional    array<integer>    query    -
  --tags.[N].key
    required    string    body    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  --tags.[N].value
    optional    string    body    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
```

## 请求示例

1. 执行 `hcloud GEIP ListInternetBandwidthFilterTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListInternetBandwidthFilterTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "query": {
    "limit.[N]": [
      "value1"
    ],
    "offset.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ListInternetBandwidthFilterTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "43ded943dbd213979b13e5cdfb2d49f0",
  "resources": [
    {
      "resource_detail": "",
      "resource_id": "393f69a0-e007-45ee-89f0-872d11620f31",
      "resource_name": "bandwidth-f834",
      "tags": [
        {
          "key": "tag1",
          "value": "tom"
        },
        {
          "key": "tag2",
          "value": "jack"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
