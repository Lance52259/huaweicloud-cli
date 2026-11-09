# PublishLiveDataApiV2

在某个实例中部署后端API。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}/deploy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --ld_api_id
    required    string    path    后端API的编号
  --auth_type
    optional    string    body    认证方式[，site暂不支持IAM认证。](tag:Site)
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
    - AUTHORIZER：自定义认证
  --authorizer_id
    optional    string    body    自定义认证编号。
    
    认证方式auth_type = AUTHORIZER时必填
  --backend_timeout
    optional    integer    body    超时时间
  --cors
    optional    boolean    body    是否支持跨域
    - true：支持
    - false：不支持
  --deploy_front_api
    optional    boolean    body    是否自动发布API
    - true：部署完成后自动创建并发布前端API。此时auth_type，group_id，env_id，protocol必填。
    - false：部署完成后不创建前端API
  --env_id
    optional    string    body    部署的环境编号
  --group_id
    optional    string    body    部署的前端API分组编号
  --ld_api_id
    optional    string    body    后端API的编号
  --method
    optional    string    body    请求方式
  --path
    optional    string    body    请求路径
  --protocol
    optional    string    body    请求协议
  --retry_count
    optional    string    body    服务集成请求后端服务的重试次数，默认为-1，范围[-1,10]
  --roma_app_id
    optional    string    body    部署到前端的api归属的应用编号，与后端归属的应用编号保持一致
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA PublishLiveDataApiV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA PublishLiveDataApiV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_type": "string",
    "authorizer_id": "string",
    "backend_timeout": 0,
    "cors": true,
    "deploy_front_api": true,
    "env_id": "string",
    "group_id": "string",
    "ld_api_id": "bd42841c20184da6bbf457c6d8a06e37",
    "method": "string",
    "path": "string",
    "protocol": "HTTPS",
    "retry_count": "1",
    "roma_app_id": "string"
  },
  "path": {
    "instance_id": "value",
    "ld_api_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA PublishLiveDataApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    部署的编号
  ld_api_id
    string    部署的后端API编号
  group_id
    string    部署的前端API分组编号
  env_id
    string    部署的环境编号
  api_id
    string    部署的前端API编号
  deploy_time
    string    部署时间
  api_definition.name
    string    后端API名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头。
  api_definition.path
    string    后端API请求路径。
    
    支持英文、数字、中划线、下划线、点等，且以斜杠（/）开头。
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API请求路径不能修改。
  api_definition.method
    string    后端API请求方法。
    
    支持GET、PUT、POST、DELETE
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API请求方法不能修改。
  api_definition.description
    string    后端API描述。
    
    不支持<，>字符
  api_definition.version
    string    后端API版本
    
    支持英文，数字，下划线，中划线，点。
  api_definition.content_type
    string    后端API返回类型
  api_definition.api_signature_id
    string    后端API为签名认证时绑定的签名密钥编号
  api_definition.roma_app_id
    string    后端API归属的集成应用编号
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API归属的集成应用编号不能修改。
  api_definition.return_format
    boolean    API响应信息是否格式化
    
    true： 对响应信息进行格式化
    
    false：对响应信息格式化不进行格式化
  api_definition.parameters.[N].name
    string    参数名称：
    - 参数位于Headers、 Parameters时，用户自行定义，支持英文、数字、点、中划线、下划线，且需要英文开头，不区分大小写。
    - 参数位于Body时候，参数以application/json、application/xml、application/text为名，但实际是以请求body里的键值对作为参数名和参数值，比如请求消息样例，参数名为application/json，参数值为{\"table\":\"apic01\",\"id\":\"1\"}，后端取table：apic01，id：1这两个键值对作为入参。
    - 注意：定义参数不要重名，否则会覆盖掉，当Headers、Parameters重复时候，Parameters会被覆盖，当Parameters和Body里的键值对重复时候，Parameters会被覆盖。
  api_definition.parameters.[N].in
    string    该参数在调用API时候所放的位置：
    - Headers ：放于请求头
    - Parameters ：放于请求参数
    - Body：放于请求体
  api_definition.parameters.[N].default
    string    参数默认值
  api_definition.parameters.[N].description
    string    参数描述
    
    不支持<，>字符
  api_definition.parameters.[N].required
    boolean    参数是否必须。true：必须，false：不必须
  api_definition.id
    string    后端API编号
  api_definition.instance
    string    后端API所属实例编号
  api_definition.type
    string    后端API类型：
    - data：数据后端
    - function： 函数后端
  api_definition.status
    integer    后端API状态：
    - 1：待开发
    - 3：开发中
    - 4：已部署
  api_definition.created_time
    string    后端API创建时间
  api_definition.modified_time
    string    后端API修改时间
  api_definition.scripts.[N]
    array<string>    后端API脚本信息
  api_definition.roma_app_name
    string    后端API归属的集成应用名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_definition": {
    "content_type": "json",
    "created_time": "2020-09-18T09:25:59Z",
    "description": "",
    "id": "bd42841c20184da6bbf457c6d8a06e37",
    "instance": "f0fa1789-3b76-433b-a787-9892951c620e",
    "method": "GET",
    "modified_time": "2020-09-19T06:29:35Z",
    "name": "livedata_api_demo",
    "parameters": [],
    "path": "/test/function",
    "return_format": false,
    "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
    "roma_app_name": "app-demo",
    "scripts": [
      {
        "content": "ZnVuY3Rpb24gZXhlY3V0ZShkYXRhKSB7CiAgICByZXR1cm4gIkhlbGxvIHdvcmxkISIKfQ==",
        "created_time": "2020-09-19T06:29:35Z",
        "modified_time": "2020-09-19T06:29:35Z",
        "object_name": "fun",
        "type": "SQL"
      }
    ],
    "status": 4,
    "type": "function",
    "version": "1.0.1"
  },
  "api_id": "1d0432f1a82a49d08b9308ae7bd96ca6",
  "deploy_time": "2020-09-19T06:58:13Z",
  "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "group_id": "01ce7564a2544713b80c7c08eb85f5d0",
  "id": "5e19590f54444d8a9b8fe698ce26e9fe",
  "ld_api_id": "bd42841c20184da6bbf457c6d8a06e37"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:auth_type. Please refer to the support documentation"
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
  "error_code": "APIG.3084",
  "error_msg": "The livedata API does not exist, id: bd42841c20184da6bbf457c6d8a06e37"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "APIG.3479",
  "error_msg": "the roma app used for deploy must be the same as the roma app of the ld api"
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
