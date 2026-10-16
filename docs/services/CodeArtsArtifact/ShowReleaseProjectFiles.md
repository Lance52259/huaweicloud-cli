# ShowReleaseProjectFiles

获取项目下文件版本信息列表

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /devreposerver/v2/release/{{project_id}}/files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_name
    required    string    query    文件名称，模糊搜索
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

```bash
hcloud CodeArtsArtifact ShowReleaseProjectFiles --cli-profile=profileName --project_id=value --file_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.data.[N].version
    string    发布库文件的版本
  result.data.[N].path
    string    发布库文件的路径
  result.data.[N].download_url
    string    发布库文件的下载链接
  result.total_records
    integer    符合条件的结果总数
  result.total_pages
    integer    符合条件的结果总页数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "data": [
      {
        "download_url": "string",
        "path": "string",
        "version": "string"
      }
    ],
    "total_pages": 0,
    "total_records": 0
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CR.4102",
  "error_msg": "当前用户没有该项目权限"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CR.5000",
  "error_msg": "未知服务错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
