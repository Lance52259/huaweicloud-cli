# DeleteProjectMergeRequestTemplate

删除项目合并请求模板

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`DELETE /v4/projects/{{project_id}}/merge-requests/template/{{template_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    integer    path    **参数解释：**
    合并请求模板id。
```

## 请求示例

```bash
hcloud CodeArtsRepo DeleteProjectMergeRequestTemplate/v4 --cli-profile=profileName --project_id=value --template_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    合并请求模板主键id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 2279
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
