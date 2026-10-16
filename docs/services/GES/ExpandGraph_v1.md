# ExpandGraph

扩副本能力允许动态扩容多个从节点，扩容的从节点可以处理读请求，从而提高读请求性能。
>一万边和百亿边规格的图暂不支持扩副本。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/graphs/{{graph_id}}/expand`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --expand.replication
    required    string    body    新扩副本数量。
```

## 请求示例

```bash
hcloud GES ExpandGraph/v1 --cli-profile=profileName --project_id=value --graph_id=value --expand.replication=value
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
    string    扩副本任务ID。请求失败时字段为空。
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
