# ShowApisBindToApp

获取用户绑定app的API列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-auth/apps/{{app_id}}/auth-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    APP编号。
  --limit
    optional    string    query    分页展示时，一页展示多少项。默认为1000。
  --offset
    optional    string    query    分页展示时，从第几页开始。默认为0。
  --order
    optional    string    query    返回的APP列表排序方式，可选值包括asc、desc。默认为asc。
  --service_name
    optional    string    query    API所属服务名称，支持模糊查找。
  --sort_by
    optional    string    query    返回的APP列表按何属性排序，可选值包括app_name、created_at、updated_at。默认为name。
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts ShowApisBindToApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowApisBindToApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "order": "value",
    "service_name": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ShowApisBindToApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apis.[N].api_id
    string    API编号。
  apis.[N].api_method
    string    请求方式包含GET、POST、PUT、DELETE、HEAD、PATCH、OPTIONS、ANY，固定返回ANY。
  apis.[N].api_name
    string    API名称。
  apis.[N].api_remark
    string    API描述。字符长度不超过255。
  apis.[N].auth_type
    string    API的认证方式。枚举值如下：
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
  apis.[N].predict_url
    string    预测地址。
  apis.[N].service_id
    string    服务编号。
  apis.[N].service_name
    string    服务名称。
  apis.[N].support_app_code
    boolean    是否支持APP CODE。
  count
    integer    查询数据个数。
  total_count
    integer    数据总量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "api_id": "7e0d272df0e94297b7d4046bada3f158",
      "api_method": "ANY",
      "api_name": "infer_ae20fc9fb37c48c28ebc3f3a638c9f48",
      "predict_url": "https://b86b2d069324491fbd66940e4533b45c.apig.xxxxxx.com/v1/infers/ae20fc9f-b37c-48c2-8ebc-3f3a638c9f48",
      "service_id": "ae20fc9f-b37c-48c2-8ebc-3f3a638c9f48",
      "service_name": "service-3c02",
      "support_app_code": true
    }
  ],
  "count": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
