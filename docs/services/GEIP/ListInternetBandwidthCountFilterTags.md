# ListInternetBandwidthCountFilterTags

查询资源实例列表数目

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/internet-bandwidth/resource-instances/count`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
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

```bash
hcloud GEIP ListInternetBandwidthCountFilterTags --cli-profile=profileName --X-Apig-AppCode=value --tags.[N].key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  total_count
    integer    当前列表中资源数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "56cceedd28d3b9f27663e164183e7bce",
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
