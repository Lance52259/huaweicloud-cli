# ListDocumentInfo

该接口用于分页查询文档列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/wise-brain-manager/document`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --knowledge_library_id
    required    string    query    知识库ID
  --file_name
    optional    string    query    文档名称
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListDocumentInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListDocumentInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "file_name": "value",
    "knowledge_library_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud MetaStudio ListDocumentInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    与第一条数据的偏移量
  limit
    integer    页面大小
  count
    integer    总数量
  data.[N].document_id
    string    文档ID。
  data.[N].knowledge_library_id
    string    知识库ID。
  data.[N].file_name
    string    文档名称。
  data.[N].file_size
    integer    文档大小，单位字节
  data.[N].file_type
    string    文档类型。
  data.[N].split_type
    integer    分段类型
    * 1: 自动分段
    * 2: 手动分段
  data.[N].chunk_size
    integer    分段长度。
  data.[N].chunk_type
    string    分段策略，如果添加多个策略用逗号隔开。
    取值示例：
    - title：用标题把一段话分割为多个段落。
    - separator：用分隔符把一段话分割为多个段落。
  data.[N].separators.[N]
    array<string>    分隔符
  data.[N].create_time
    string    文档创建时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].update_time
    string    文档更新时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].document_task_info.task_id
    string    任务ID
  data.[N].document_task_info.task_status
    string    任务状态
  data.[N].document_task_info.task_process
    string    任务进度
  data.[N].document_task_info.task_result
    string    任务结果
  data.[N].document_task_info.fail_reason
    string    失败原因
  data.[N].document_task_info.create_time
    string    任务创建时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].document_task_info.begin_time
    string    任务开始时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].document_task_info.end_time
    string    任务结束时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].document_task_info.update_time
    string    任务更新时间。格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "chunk_size": 10,
      "create_time": "2023-09-01T06:34:21Z",
      "document_id": "2c908105922c344801923126ddf7001f",
      "document_task_info": {
        "begin_time": "2023-12-01T08:13:17Z",
        "create_time": "2023-12-01T08:13:17Z",
        "end_time": "2023-12-01T08:13:17Z",
        "fail_reason": "file format not support",
        "task_id": "2c97e0818c565a34018c565b4f980025",
        "task_result": 1,
        "task_status": 1,
        "update_time": "2023-12-01T08:13:17Z"
      },
      "file_name": "商品价格表",
      "file_type": "xlsx",
      "knowledge_library_id": "af482f19fa934279831844ddeb13eaab",
      "split_type": 1,
      "update_time": "2023-09-01T06:34:21Z"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
