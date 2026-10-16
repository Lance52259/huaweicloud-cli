# ShowScriptDetail

查询脚本详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/scripts/{{script_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --script_id
    required    string    path    脚本ID。
  --script_task_id
    optional    string    query    执行脚本的任务ID。
```

## 请求示例

```bash
hcloud Workspace ShowScriptDetail --cli-profile=profileName --project_id=value --script_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    脚本ID。
  name
    string    脚本名称。
  description
    string    描述。
  type
    string    脚本类型：POWERSHELL/BAT/SHELL。
  version
    string    脚本版本。
  create_time
    string    创建时间。
  update_time
    string    更新时间。
  content
    string    脚本内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2022-03-07T10:40:43.858Z",
  "description": "script01",
  "id": "21616aa6-061d-4b2f-bd83-b230d7a9a14c",
  "name": "script01",
  "type": "bat",
  "update_time": "2022-03-07T10:40:43.858Z",
  "version": "version"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
