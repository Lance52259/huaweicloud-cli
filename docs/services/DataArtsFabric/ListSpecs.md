# ListSpecs

查询服务规格列表，购买计算资源使用。

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/specs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --scenario
    optional    string    query    规格使用场景，不填表示不限制：
    COMPUTE: 用于购买Ray计算资源时配置的物理节点规格
    ENDPOINT: 用于创建Endpoint时配置的资源组规格大小
  --spec_code
    optional    string    query    规格编码
  --spec_types
    optional    array    query    通过资源规格类型检索
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric ListSpecs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListSpecs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "scenario": "value",
    "spec_code": "value",
    "spec_types": [
      "APU",
      "DPU"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric ListSpecs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  spec_codes.[N].spec_code
    string    资源规格，从规格列表查询获取。
  spec_codes.[N].spec_type
    string    资源规格类型： 1.APU：APU类型, 2.DPU：DPU类型, 3.MU：MU类型,  4.RESOURCE_USAGE_UNIT：资源使用量类型,  5.TOKENS_USAGE_UNIT：Tokens数使用量类型
  spec_codes.[N].resource_type
    string    资源类型
  spec_codes.[N].stride
    integer    步长
  spec_codes.[N].unit
    string    单位
  spec_codes.[N].min_stride_num
    integer    资源步数，最小为10000，步长为1。输入范围还需要满足规格列表接口的步长白名单
  spec_codes.[N].max_stride_num
    integer    资源步数，最小为10000，步长为1。输入范围还需要满足规格列表接口的步长白名单
  spec_codes.[N].usage_measure_id
    integer    使用量单位标识
  spec_codes.[N].usage_factor
    string    使用量因子
  spec_codes.[N].stride_num_whitelist.[N]
    array<integer>    步数白名单，返回时，步数必须是白名单中的值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "spec_codes": [
    {
      "max_stride_num": 0,
      "min_stride_num": 0,
      "resource_type": "hws.resource.type.fabric.ray.cpu.x86",
      "spec_code": "string",
      "spec_type": "APU",
      "stride": 0,
      "stride_num_whitelist": [
        12,
        13
      ],
      "unit": "string",
      "usage_factor": "string",
      "usage_measure_id": 6
    }
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
