# ListWorkflows

本接口用于查询工作流列表。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/workflows`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    请求返回的最大记录条数。limit取值最小1，最大1000，不设置则取默认值10。
  --offset
    optional    integer    query    查询的起始位置。start大于等于1，最大1000，不设置则取默认值1。
  --prefix
    optional    string    query    工作流的名称前缀。名称必须以字母或数字开头，只能由字母、数字、下划线和中划线组成，长度小于等于64个字符。
```

## 请求示例

```bash
hcloud DWR ListWorkflows/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    列表总条数。
  graphs.[N].name
    string    工作流的名称。
  graphs.[N].created_at
    string    系统记录的创建工作流模板的时间。
  graphs.[N].graph_urn
    string    工作流的URN。
  graphs.[N].id
    string    工作流ID
  next_offset
    integer    下一次查询的起始位置。
  is_truncated
    boolean    表明是否本次返回的ListWorkflow结果列表被截断。“true”表示本次没有返回全部结果；“false”表示本次已经返回了全部结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "graphs": [
    {
      "create_at": "2020-04-23T12:32:11.131Z",
      "graph_urn": "urn:fgs:\u003cregion_id\u003e:\u003cproject_id\u003e:graph:\u003cgraph_name\u003e",
      "name": "\u003cgraph_name\u003e"
    }
  ],
  "is_truncated": true,
  "next_offset": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
