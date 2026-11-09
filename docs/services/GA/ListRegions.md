# ListRegions

查询区域列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/regions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud GA ListRegions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  regions.[N].region_id
    string    区域ID。
  regions.[N].area
    string    区域所属地区，取值：
    - OUTOFCM： 中国大陆以外
    - CM：中国大陆
  regions.[N].supported_endpoint_types.[N]
    array<string>    终端节点类型。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "regions": [
    {
      "area": "OUTOFCM",
      "region_id": "ap-southeast-1",
      "supported_endpoint_types": [
        "EIP"
      ]
    }
  ],
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
