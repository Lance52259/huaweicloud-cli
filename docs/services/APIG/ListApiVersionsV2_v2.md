# ListApiVersionsV2

查询某个API的历史版本。每个API在一个环境上最多存在10个历史版本。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/publish/{{api_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_id
    required    string    path    API的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --env_id
    optional    string    query    环境的编号
  --env_name
    optional    string    query    环境的名称
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

1. 执行 `hcloud APIG ListApiVersionsV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApiVersionsV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "env_id": "value",
    "env_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud APIG ListApiVersionsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  api_versions.[N].version_id
    string    API历史版本的ID
  api_versions.[N].version_no
    string    API的版本号
  api_versions.[N].api_id
    string    API编号
  api_versions.[N].env_id
    string    发布的环境编号
  api_versions.[N].env_name
    string    发布的环境名称
  api_versions.[N].remark
    string    发布描述
  api_versions.[N].publish_time
    string    发布时间
  api_versions.[N].status
    integer    版本状态
    - 1：当前生效中的版本
    - 2：未生效的版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_versions": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "publish_time": "2020-08-03T01:36:00Z",
      "status": 1,
      "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b",
      "version_no": "20200803093600"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:env_name. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3002",
  "error_msg": "API 5f918d104dc84480a75166ba99efff21 does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
