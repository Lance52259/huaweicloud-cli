# PreviewDocumentSegment

该接口用于文档分段效果预览。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/wise-brain-manager/document-segment/preview`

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
  --document_id
    required    string    query    文档ID。
  --preview_lines
    optional    integer    query    预览行数。
  --split_type
    required    integer    body    分段类型
    * 1: 自动分段
    * 2: 手动分段
  --chunk_size
    optional    integer    body    分段长度。
  --chunk_type
    optional    string    body    分段策略，如果添加多个策略用逗号隔开。
    取值示例：
    - title：用标题把一段话分割为多个段落。
    - separator：用分隔符把一段话分割为多个段落。
  --separators.[N]
    optional    array<string>    body    分隔符
```

## 请求示例

1. 执行 `hcloud MetaStudio PreviewDocumentSegment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio PreviewDocumentSegment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "chunk_size": 1,
    "chunk_type": "value",
    "separators": [
      {}
    ],
    "split_type": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "document_id": "value",
    "preview_lines": 1
  }
}
```

```bash
hcloud MetaStudio PreviewDocumentSegment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].text_index
    integer    分段序号
  [N].id
    string    分段文本ID
  [N].title
    string    分段文本标题
  [N].text
    string    分段文本内容
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": "8a2de18a9559f1ce019559f26583002f",
    "text": "杭州历史文化内涵博大精深。",
    "text_index": 0,
    "title": "杭州文化"
  }
]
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
