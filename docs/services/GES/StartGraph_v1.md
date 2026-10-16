# StartGraph

启动一个图。暂时不用的图可以先关闭，需要使用时再启动。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`POST 02 /v1.0/{{project_id}}/graphs/{{graph_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --action_id
    required    string    query    图actionId
  --graph_backup_id
    optional    string    body    启动图时关联的备份ID，设置此参数时，表示从备份进行启动；如果为空，表示从上次关闭图时的状态启动。
```

## 请求示例

```bash
hcloud GES StartGraph/v1 --cli-profile=profileName --project_id=value --graph_id=value --action_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
  jobId
    string    启动图任务ID。请求失败时字段为空。
    >可以查询jobId查看任务执行状态、获取返回结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobId": "ff8080816025a0a1016025a5a2700007"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "GES.7015",
  "errorMessage": "The graph is not running or stopped."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
