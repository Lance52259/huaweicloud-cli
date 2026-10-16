# ListObsBucketObject

获取用户OBS桶内对象

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/customer-buckets/{{bucket_name}}/objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bucket_name
    required    string    path    桶名称
  --limit
    optional    integer    query    限制量，单次查询总量[1, 1000]，默认100
  --offset
    optional    integer    query    偏移量，查询起始偏移，默认为0
  --path
    optional    string    query    子路径
  --search_key
    optional    string    query    查询关键词
```

## 请求示例

1. 执行 `hcloud eiHealth ListObsBucketObject/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListObsBucketObject/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "bucket_name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "path": "value",
    "search_key": "value"
  }
}
```

```bash
hcloud eiHealth ListObsBucketObject/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数据（文件夹、文件）总数量
  objects.[N].path
    string    对象全路径（项目名称:/路径）
  objects.[N].name
    string    名称
  objects.[N].type
    string    -
  objects.[N].size
    integer    大小
  objects.[N].create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "objects": [
    {
      "create_time": "2021-02-01T14:25:34.000+00:00",
      "name": "test.txt",
      "path": "bucket:/test.txt",
      "size": 1024,
      "type": "FILE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
