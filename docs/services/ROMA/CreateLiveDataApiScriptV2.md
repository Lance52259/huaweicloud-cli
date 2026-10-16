# CreateLiveDataApiScriptV2

在某个实例中创建后端API脚本。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}/scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --ld_api_id
    required    string    path    后端API的编号
  --api_type
    optional    string    body    API类型
    - data：数据API
    - function：函数API
  --scripts.[N].content
    optional    string    body    API脚本内容
    
    请对脚本进行base64编码
  --scripts.[N].ds_id
    optional    string    body    数据源编号，当api_type = data时，必选
  --scripts.[N].ds_name
    optional    string    body    数据源名称
  --scripts.[N].ds_type
    optional    string    body    数据源类型：
    
    - oracle：oracle数据源类型
    
    - mysql：mysql数据源类型
    
    - mongodb：mongodb数据源类型
    
    - redis：redis数据源类型
    
    - postgresql：postgresql/opengauss数据源类型
    
    - hive：hive数据源类型
    
    - mssql：sqlserver数据源类型
    
    - sqlserver：sqlserver数据源类型
    
    - dws：dws数据源类型
    
    - gauss100：gauss100数据源类型
    
    - zenith：zenith数据源类型
  --scripts.[N].enable_preparestatement
    optional    boolean    body    数据脚本是否预编译，当api_type = data时有效
  --scripts.[N].enable_result_paging
    optional    boolean    body    数据脚本是否结果分页，当api_type = data时有效
  --scripts.[N].object_name
    optional    string    body    返回对象。
  --scripts.[N].type
    optional    string    body    脚本类型
    - SQL：sql语句
    - SP：存储过程
```

## 请求示例

1. 执行 `hcloud ROMA CreateLiveDataApiScriptV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateLiveDataApiScriptV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_type": "value",
    "scripts": [
      {
        "content": "value",
        "ds_id": "value",
        "ds_name": "value",
        "ds_type": "value",
        "enable_preparestatement": true,
        "enable_result_paging": true,
        "object_name": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "ld_api_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CreateLiveDataApiScriptV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    后端API名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头。
  path
    string    后端API请求路径。
    
    支持英文、数字、中划线、下划线、点等，且以斜杠（/）开头。
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API请求路径不能修改。
  method
    string    后端API请求方法。
    
    支持GET、PUT、POST、DELETE
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API请求方法不能修改。
  description
    string    后端API描述。
    
    不支持<，>字符
  version
    string    后端API版本
    
    支持英文，数字，下划线，中划线，点。
  content_type
    string    后端API返回类型
  api_signature_id
    string    后端API为签名认证时绑定的签名密钥编号
  roma_app_id
    string    后端API归属的集成应用编号
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API归属的集成应用编号不能修改。
  return_format
    boolean    API响应信息是否格式化
    
    true： 对响应信息进行格式化
    
    false：对响应信息格式化不进行格式化
  parameters.[N].name
    string    参数名称：
    - 参数位于Headers、 Parameters时，用户自行定义，支持英文、数字、点、中划线、下划线，且需要英文开头，不区分大小写。
    - 参数位于Body时候，参数以application/json、application/xml、application/text为名，但实际是以请求body里的键值对作为参数名和参数值，比如请求消息样例，参数名为application/json，参数值为{\"table\":\"apic01\",\"id\":\"1\"}，后端取table：apic01，id：1这两个键值对作为入参。
    - 注意：定义参数不要重名，否则会覆盖掉，当Headers、Parameters重复时候，Parameters会被覆盖，当Parameters和Body里的键值对重复时候，Parameters会被覆盖。
  parameters.[N].in
    string    该参数在调用API时候所放的位置：
    - Headers ：放于请求头
    - Parameters ：放于请求参数
    - Body：放于请求体
  parameters.[N].default
    string    参数默认值
  parameters.[N].description
    string    参数描述
    
    不支持<，>字符
  parameters.[N].required
    boolean    参数是否必须。true：必须，false：不必须
  id
    string    后端API编号
  instance
    string    后端API所属实例编号
  type
    string    后端API类型：
    - data：数据后端
    - function： 函数后端
  status
    integer    后端API状态：
    - 1：待开发
    - 3：开发中
    - 4：已部署
  created_time
    string    后端API创建时间
  modified_time
    string    后端API修改时间
  scripts.[N]
    array<string>    后端API脚本信息
  roma_app_name
    string    后端API归属的集成应用名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content_type": "json",
  "created_time": "2020-09-18T09:25:59Z",
  "description": "",
  "id": "bd42841c20184da6bbf457c6d8a06e37",
  "instance": "f0fa1789-3b76-433b-a787-9892951c620e",
  "method": "GET",
  "modified_time": "2020-09-18T09:25:59Z",
  "name": "livedata_api_demo",
  "parameters": [],
  "path": "/test/function",
  "return_format": false,
  "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
  "scripts": [
    {
      "content": "ZnVuY3Rpb24gZXhlY3V0ZShkYXRhKSB7CiAgICByZXR1cm4gIkhlbGxvIHdvcmxkISIKfQ==",
      "created_time": "2020-09-19T06:29:35Z",
      "modified_time": "2020-09-19T06:29:35Z",
      "object_name": "fun",
      "type": "SQL"
    }
  ],
  "status": 1,
  "type": "function",
  "version": "1.0.1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:id. Please refer to the support documentation"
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
  "error_code": "APIG.3081",
  "error_msg": "authorizer with id: 0d982c1ac3da493dae47627b6439fc5c not found"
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
