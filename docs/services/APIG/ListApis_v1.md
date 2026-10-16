# ListApis

查看API列表，返回API详细信息、发布信息等，但不能查看到后端服务信息。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --auth_type
    optional    string    query    授权类型
  --env_id
    optional    string    query    发布的环境编号
  --group_id
    optional    string    query    API分组编号
  --id
    optional    string    query    API编号
  --limit
    optional    integer    query    每页显示的条数，默认值：20
  --name
    optional    string    query    API名称
  --offset
    optional    integer    query    页码，默认值：1
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，目前仅支持name、req_uri
  --req_method
    optional    string    query    请求方法
  --req_protocol
    optional    string    query    请求协议
  --req_uri
    optional    string    query    请求路径
  --type
    optional    integer    query    API类型
```

## 请求示例

1. 执行 `hcloud APIG ListApis/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListApis/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "auth_type": "value",
    "env_id": "value",
    "group_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "req_method": "value",
    "req_protocol": "value",
    "req_uri": "value",
    "type": 1
  }
}
```

```bash
hcloud APIG ListApis/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    满足条件的分组总数
  size
    integer    本次返回的列表长度
  apis.[N].response_id
    string    分组自定义响应ID
  apis.[N].authorizer_id
    string    前端自定义认证对象的ID
  apis.[N].auth_opt
    string    API认证方式参数
  apis.[N].arrange_necessary
    integer    是否需要编排
  apis.[N].auth_type
    string    API认证方式
  apis.[N].cors
    boolean    是否支持跨域访问
  apis.[N].group_name
    string    API所属分组的名称
  apis.[N].publish_id
    string    发布记录的编号
  apis.[N].req_protocol
    string    API访问协议
  apis.[N].remark
    string    API描述
  apis.[N].run_env_id
    string    发布的环境编号
  apis.[N].req_method
    string    API请求方式
  apis.[N].type
    integer    API类型
  apis.[N].version
    string    API版本
  apis.[N].register_time
    string    API注册时间
  apis.[N].req_uri
    string    API访问地址
  apis.[N].run_env_name
    string    发布的环境名
  apis.[N].update_time
    string    API修改时间
  apis.[N].group_id
    string    API所属分组的编号
  apis.[N].match_mode
    string    API匹配方式
  apis.[N].name
    string    API名称
  apis.[N].id
    string    API编号
  apis.[N].tags
    string    API的标签
  apis.[N].bakend_type
    string    后端类型
  apis.[N].status
    integer    API的状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "arrange_necessary": 2,
      "auth_opt": {
        "app_code_auth_type": "DISABLE"
      },
      "auth_type": "AUTHORIZER",
      "authorizer_id": "7f9dab147a414f35a19d158da62e5264",
      "backend_type": "HTTP",
      "cors": false,
      "group_id": "e49c87dd8a59496e8671fb0c5bad1114",
      "group_name": "APIGroup_demo",
      "id": "85dbde70780943768a2fb113a89df2c8",
      "match_mode": "NORMAL",
      "name": "api_name",
      "register_time": "2020-06-01T06:24:22.215840334Z",
      "remark": "API描述",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/test",
      "status": 1,
      "tags": [
        "webApi"
      ],
      "type": 1,
      "update_time": "2020-06-01T06:24:22.215840563Z",
      "version": "V0.0.1"
    },
    {
      "arrange_necessary": 2,
      "auth_opt": {
        "auth_code_auth_type": "DISABLE"
      },
      "auth_type": "APP",
      "backend_type": "FUNCTION",
      "cors": false,
      "group_id": "e49c87dd8a59496e8671fb0c5bad1114",
      "group_name": "APIGroup_demo",
      "id": "9ef294ac3e8944cc9717d6e15594807a",
      "match_mode": "NORMAL",
      "name": "function_api",
      "register_time": "2020-06-01T08:44:27.314853393Z",
      "remark": "function api",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/function/test",
      "status": 1,
      "tags": [
        "functionApi"
      ],
      "type": 1,
      "update_time": "2020-06-01T08:44:27.314853618Z"
    },
    {
      "auth_opt": {
        "auth_code_auth_type": "DISABLE"
      },
      "auth_type": "IAM",
      "backend_type": "MOCK",
      "cors": false,
      "group_id": "e49c87dd8a59496e8671fb0c5bad1114",
      "group_name": "APIGroup_demo",
      "id": "070775f36cbf4ab7a88fc0601105230f",
      "match_mode": "SWA",
      "name": "mock_api",
      "register_time": "2020-06-01T09:02:08.593036161Z",
      "remark": "mock api",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/mock/test",
      "result_failure_sample": "失败返回示例",
      "result_normal_sample": "正常响应示例",
      "status": 1,
      "tags": [
        "mockApi"
      ],
      "type": 1,
      "update_time": "2020-06-01T09:02:08.59303637Z"
    }
  ],
  "size": 3,
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
