# ListBucket

此接口用于用户获取桶信息列表,桶信息中包含两个字段，分别是桶名称和桶授权信息。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/buckets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --limit
    optional    integer    query    返回结果的最大条目数，取值范围为1～100，默认值为10。
  --offset
    optional    integer    query    查询的开始位置，取值范围为0～100000，默认值为0。如果offset超过数据总条数，则结果返回空列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VIS ListBucket --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS ListBucket --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VIS ListBucket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    桶列表总数
  buckets.bucket
    string    桶名称
  buckets.authorized
    boolean    桶授权信息，表示桶是否已经进行了授权
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "buckets": [
    {
      "authorized": true,
      "bucket": "bucketName1"
    },
    {
      "authorized": false,
      "bucket": "bucketName2"
    }
  ],
  "count": 30
}
```

## 常见错误码

该云服务暂无内置错误码数据。
