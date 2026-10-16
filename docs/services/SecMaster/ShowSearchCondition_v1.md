# ShowSearchCondition

获取检索条件详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/conditions/{{condition_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --condition_id
    required    string    path    条件ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowSearchCondition/v1 --cli-profile=profileName --project_id=value --condition_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  condition_id
    string    检索条件ID
  condition_name
    string    检索条件名称
  dataspace_id
    string    数据空间ID
  pipe_id
    string    数据管道ID
  query
    string    查询语句
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "condition_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "condition_name": "search-test",
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "pipe_id": "b22106ba-bede-453c-8488-b60c70bd6aed",
  "query": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
