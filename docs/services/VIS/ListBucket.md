# ListBucket

此接口用于用户获取桶信息列表,桶信息中包含两个字段，分别是桶名称和桶授权信息。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/buckets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud VIS ListBucket --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS ListBucket --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud VIS ListBucket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
