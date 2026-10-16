# ListInstanceJobs

获取任务列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    返回条数，默认为100，最大值为100。**注意：offset和limit参数需要配套使用。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用。**
  --status
    optional    string    query    任务状态, 支持的状态为：Creating,Initializing,Running,Failed,Success
```

## 请求示例

```bash
hcloud SWR ListInstanceJobs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    string    任务ID
  jobs.[N].instance_id
    string    相关实例ID
  jobs.[N].resource_id
    string    资源ID
  jobs.[N].resource_name
    string    资源名称
  jobs.[N].type
    string    类型
  jobs.[N].status
    string    状态
  jobs.[N].reason
    string    失败原因
  jobs.[N].created_at
    string    实例创建时间
  jobs.[N].updated_at
    string    实例更新时间
  total
    integer    任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "created_at": "2021-05-12T03:50:38.305978Z",
      "id": "36db69c5-b2d5-11eb-b044-0255ac101219",
      "instance_id": "36ce7f50-b2d5-11eb-b044-0255ac101219",
      "reason": "failed to select cce cluster",
      "resource_id": "36ce7f50-b2d5-11eb-b044-0255ac101219",
      "resource_name": "test-public",
      "status": "Failed",
      "type": "CreateInstance",
      "updated_at": "2021-05-12T03:50:43.315473Z"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
