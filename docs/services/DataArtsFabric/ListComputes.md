# ListComputes

查看计算资源列表

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/computes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --spec_types
    optional    array    query    通过资源规格类型检索
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric ListComputes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListComputes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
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
hcloud DataArtsFabric ListComputes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    资源总数量。
  compute_resources.[N].id
    string    资源ID
  compute_resources.[N].spec_code
    string    资源规格，从规格列表查询获取。
  compute_resources.[N].stride_num
    integer    资源步数，最小为10000，步长为1。输入范围还需要满足规格列表接口的步长白名单
  compute_resources.[N].charge_mode
    string    计费模式，postPaid=按需计费，prePaid=包周期计费。
  compute_resources.[N].type
    string    资源类型，包括RAY资源，取值范围RAY，默认值RAY
  compute_resources.[N].status
    string    资源状态，包括PREPARING、RELEASING、RUNNING、SCALEIN、SCALEOUT、FREEZING、DELETED、DELETING
  compute_resources.[N].order_id
    string    订单号，计费模式为包周期时有值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compute_resources": [
    {
      "charge_mode": "postPaid",
      "id": "03141229-84cd-4b1b-9733-dd124320c125",
      "order_id": "string",
      "spec_code": "string",
      "status": "PREPARING",
      "stride_num": 0,
      "type": "RAY"
    }
  ],
  "total": 1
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
