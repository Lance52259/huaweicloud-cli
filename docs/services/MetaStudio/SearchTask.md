# SearchTask

分页查询导入导出任务列表

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/ies/task`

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
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --begin_time
    optional    string    query    开始时间戳
  --business_id
    optional    string    query    业务id,比如问答时传入skill_id
  --end_time
    optional    string    query    结束时间戳
  --resource
    optional    array<string>    query    资源类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio SearchTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio SearchTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "business_id": "value",
    "end_time": "value",
    "resource": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio SearchTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    与第一条数据的偏移量
  limit
    integer    页面大小
  count
    integer    总数量
  data.[N].resource
    string    资源
  data.[N].task_name
    string    任务名称
  data.[N].begin_time
    string    任务开始时间
  data.[N].end_time
    string    任务结束时间
  data.[N].task_type
    string    任务类型
  data.[N].operator
    string    操作人
  data.[N].total_count
    integer    导入总数
  data.[N].success_count
    integer    成功数
  data.[N].failure_count
    integer    失败数
  data.[N].task_status
    string    任务状态
  data.[N].task_id
    string    任务ID
  data.[N].user_id
    string    操作用户ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 100,
  "limit": 100,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
