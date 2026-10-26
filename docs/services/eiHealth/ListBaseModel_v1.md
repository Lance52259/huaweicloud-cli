# ListBaseModel

获取基模型列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/base-models`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]
  --sort_dir
    optional    string    query    排序规则 目前默认时间升序
  --sort_key
    optional    string    query    排序规则 目前默认时间升序，支持根据create_time排序
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth ListBaseModel/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListBaseModel/v1 --skeleton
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
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth ListBaseModel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  models.[N].name
    string    模型名称
  models.[N].id
    string    模型ID
  models.[N].create_time
    string    模型创建时间
  models.[N].description
    string    模型描述信息
  count
    integer    模型总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "models": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "creator": "demo-user",
      "description": "description",
      "id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488",
      "name": "demo_name"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
