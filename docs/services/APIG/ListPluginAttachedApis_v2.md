# ListPluginAttachedApis

查询指定插件下绑定的API信息。
- 用于查询指定插件下已经绑定的API列表信息
- 支持分页返回
- 支持API名称模糊查询
- 绑定关系列表中返回的API在对应的环境中可能已经下线

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/plugins/{{plugin_id}}/attached-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --plugin_id
    required    string    path    插件编号
  --api_id
    optional    string    query    API编号
  --api_name
    optional    string    query    API名称
  --env_id
    optional    string    query    发布的环境编号
  --group_id
    optional    string    query    分组编号
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --req_method
    optional    string    query    请求方法
  --req_uri
    optional    string    query    请求路径
  --tags
    optional    string    query    API标签，该参数可指定多个，多个不同的参数值为或关系；不指定或为空时，表示不筛选标签；指定为#no_tags#时，表示筛选无标签API。
```

## 请求示例

1. 执行 `hcloud APIG ListPluginAttachedApis/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListPluginAttachedApis/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "plugin_id": "value",
    "project_id": "value"
  },
  "query": {
    "api_id": "value",
    "api_name": "value",
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "req_method": "value",
    "req_uri": "value",
    "tags": "value"
  }
}
```

```bash
hcloud APIG ListPluginAttachedApis/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  apis.[N].api_id
    string    API编号
  apis.[N].api_name
    string    API名称。
    
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头，3-255个字符。
    
    > 中文字符必须为UTF-8或者unicode编码。
  apis.[N].type
    integer    API类型
    - 1：公有API
    - 2：私有API
  apis.[N].req_protocol
    string    API的请求协议
    - HTTP
    - HTTPS
    - BOTH：同时支持HTTP和HTTPS
  apis.[N].req_method
    string    API的请求方式
  apis.[N].req_uri
    string    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ . 等特殊字符，总长度不超过512，且满足URI规范。
    
    
    支持环境变量，使用环境变量时，每个变量名的长度为3 ~ 32位的字符串，字符串由英文字母、数字、中划线、下划线组成，且只能以英文开头。
    
    > 需要服从URI规范。
  apis.[N].auth_type
    string    API的认证方式
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证
  apis.[N].match_mode
    string    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    默认：NORMAL
  apis.[N].remark
    string    API描述。
  apis.[N].group_id
    string    API所属的分组编号
  apis.[N].group_name
    string    API所属分组的名称
  apis.[N].roma_app_id
    string    归属集成应用编码,兼容roma实例的字段，一般为空
  apis.[N].env_id
    string    绑定API的环境编码。
  apis.[N].env_name
    string    绑定API的环境名称
  apis.[N].publish_id
    string    发布编码。
  apis.[N].plugin_attach_id
    string    插件绑定编码。
  apis.[N].attached_time
    string    绑定时间。
  apis.[N].tags.[N]
    array<string>    API绑定的标签，标签配额默认10条，可以联系技术调整。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "api_id": "8aa097b00e9843efabc9c593d11b769d",
      "api_name": "测试API",
      "attached_time": "2022-11-02T12:31:23.353Z",
      "auth_type": "IAM",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_id": "b9be707660c5406394f8973e087bae20",
      "group_name": "DEFAULT",
      "match_mode": "NORMAL",
      "plugin_attach_id": "8aa097b00e9843efacb9c593d11b769e",
      "publish_id": "4739b3s5b729aa2237ef0d66dc635276",
      "remark": "API描述",
      "req_method": "GET",
      "req_protocol": "HTTP",
      "req_uri": "/test",
      "roma_app_id": "",
      "type": 1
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
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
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
  "error_code": "APIG.3068",
  "error_msg": "Plugin b294018ee0554156a875b3513e02e5b9 does not exist"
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
