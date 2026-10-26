# ListObsBucketObject

获取用户OBS桶内对象

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/customer-buckets/{{bucket_name}}/objects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth ListObsBucketObject/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListObsBucketObject/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth ListObsBucketObject/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
