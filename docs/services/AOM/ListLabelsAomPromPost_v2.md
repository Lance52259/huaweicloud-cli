# ListLabelsAomPromPost

该接口使用POST方法获取标签名列表。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/aom/api/v1/labels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud AOM ListLabelsAomPromPost/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应状态。
  data.[N]
    array<string>    标签值信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "__name__",
    "alarm_level",
    "adfname",
    "alertstate",
    "ammApplicationID",
    "ammApplicationName",
    "appID",
    "appName",
    "clusterId",
    "clusterName",
    "cluster_id",
    "comparisonOperator",
    "containerID",
    "containerName",
    "nameSpace",
    "namespace",
    "netDevice",
    "nodeIP",
    "nodeName",
    "node_ip",
    "pailId",
    "pailName",
    "period_expr",
    "podID",
    "podName",
    "processCmd"
  ],
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "param is invalid.",
  "errorType": "bad_param",
  "status": "error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": "auth project_id not pass.",
  "errorType": "auth",
  "status": "error"
}
```
### 错误响应示例（HTTP 422）

```json
{
  "error": "expression can't be executed.",
  "errorType": "excution",
  "status": "error"
}
```
### 错误响应示例（HTTP 503）

```json
{
  "error": "query timed out in query execution.",
  "errorType": "timeout",
  "status": "error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
