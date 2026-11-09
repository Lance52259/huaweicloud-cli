# ListInternetBandwidthFilterTags

查询资源实例列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/internet-bandwidth/resource-instances/filter`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --limit
    optional    array    query    每页条数
  --offset
    optional    array    query    分页起始点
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

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListInternetBandwidthFilterTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListInternetBandwidthFilterTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "query": {
    "limit": [
      "value1"
    ],
    "offset": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListInternetBandwidthFilterTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID标识符。
  resources.[N].resource_detail
    object    资源详情。
  resources.[N].tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  resources.[N].tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  resources.[N].resource_name
    string    实例名字。
  total_count
    integer    当前列表中资源数量。
  request_id
    string    本次请求的编号
```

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
