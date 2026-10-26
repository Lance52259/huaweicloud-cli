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
  --spec_types.[N]
    optional    array<string>    query    通过资源规格类型检索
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
    "spec_types.[N]": [
      "value1"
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


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
