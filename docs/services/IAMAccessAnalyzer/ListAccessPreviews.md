# ListAccessPreviews

获取所有访问预览。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/analyzers/{{analyzer_id}}/access-previews`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --limit
    optional    integer    query    单页最大结果数。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ListAccessPreviews --cli-profile=profileName --analyzer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_previews.[N].access_preview_id
    string    访问预览的唯一标识符。
  access_previews.[N].analyzer_id
    string    分析器的唯一标识符。
  access_previews.[N].created_at
    string    访问预览创建时间。
  access_previews.[N].status
    string    访问预览的状态。
    - creating：创建中
    - completed：创建成功
    - failed：创建失败
  access_previews.[N].status_reason.code
    string    访问预览当前状态的原因。
  page_info.current_count
    integer    当前页中的项数。
  page_info.next_marker
    string    如果存在更多可用的输出，那么该值表示可用输出比当前响应中包含的更多。在后续调用此操作时，您可以在标记请求参数中使用此值，以获取输出的下一部分。您应该重复这个过程，直到next_marker返回为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_previews": [
    {
      "access_preview_id": "{access_preview_id}",
      "analyzer_id": "{analyzer_id}",
      "created_at": "2023-09-07T08:35:41.997Z",
      "status": "completed"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
