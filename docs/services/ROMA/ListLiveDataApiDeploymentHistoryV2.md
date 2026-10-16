# ListLiveDataApiDeploymentHistoryV2

在某个实例中查询后端API的部署记录。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}/deploy`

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
```

## 请求示例

```bash
hcloud ROMA ListLiveDataApiDeploymentHistoryV2 --cli-profile=profileName --project_id=value --instance_id=value --ld_api_id=value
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
  histories.[N].id
    string    部署的编号
  histories.[N].ld_api_id
    string    部署的后端API编号
  histories.[N].group_id
    string    部署的前端API分组编号
  histories.[N].env_id
    string    部署的环境编号
  histories.[N].api_id
    string    部署的前端API编号
  histories.[N].deploy_time
    string    部署时间
  histories.[N].api_definition.name
    string    后端API名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头。
  histories.[N].api_definition.path
    string    后端API请求路径。
    
    支持英文、数字、中划线、下划线、点等，且以斜杠（/）开头。
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API请求路径不能修改。
  histories.[N].api_definition.method
    string    后端API请求方法。
    
    支持GET、PUT、POST、DELETE
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API请求方法不能修改。
  histories.[N].api_definition.description
    string    后端API描述。
    
    不支持<，>字符
  histories.[N].api_definition.version
    string    后端API版本
    
    支持英文，数字，下划线，中划线，点。
  histories.[N].api_definition.content_type
    string    后端API返回类型
  histories.[N].api_definition.api_signature_id
    string    后端API为签名认证时绑定的签名密钥编号
  histories.[N].api_definition.roma_app_id
    string    后端API归属的集成应用编号
    
    更新后端API时，status=4为后端API的已部署状态，该状态下后端API归属的集成应用编号不能修改。
  histories.[N].api_definition.return_format
    boolean    API响应信息是否格式化
    
    true： 对响应信息进行格式化
    
    false：对响应信息格式化不进行格式化
  histories.[N].api_definition.parameters.[N].name
    string    参数名称：
    - 参数位于Headers、 Parameters时，用户自行定义，支持英文、数字、点、中划线、下划线，且需要英文开头，不区分大小写。
    - 参数位于Body时候，参数以application/json、application/xml、application/text为名，但实际是以请求body里的键值对作为参数名和参数值，比如请求消息样例，参数名为application/json，参数值为{\"table\":\"apic01\",\"id\":\"1\"}，后端取table：apic01，id：1这两个键值对作为入参。
    - 注意：定义参数不要重名，否则会覆盖掉，当Headers、Parameters重复时候，Parameters会被覆盖，当Parameters和Body里的键值对重复时候，Parameters会被覆盖。
  histories.[N].api_definition.parameters.[N].in
    string    该参数在调用API时候所放的位置：
    - Headers ：放于请求头
    - Parameters ：放于请求参数
    - Body：放于请求体
  histories.[N].api_definition.parameters.[N].default
    string    参数默认值
  histories.[N].api_definition.parameters.[N].description
    string    参数描述
    
    不支持<，>字符
  histories.[N].api_definition.parameters.[N].required
    boolean    参数是否必须。true：必须，false：不必须
  histories.[N].api_definition.id
    string    后端API编号
  histories.[N].api_definition.instance
    string    后端API所属实例编号
  histories.[N].api_definition.type
    string    后端API类型：
    - data：数据后端
    - function： 函数后端
  histories.[N].api_definition.status
    integer    后端API状态：
    - 1：待开发
    - 3：开发中
    - 4：已部署
  histories.[N].api_definition.created_time
    string    后端API创建时间
  histories.[N].api_definition.modified_time
    string    后端API修改时间
  histories.[N].api_definition.scripts.[N]
    array<string>    后端API脚本信息
  histories.[N].api_definition.roma_app_name
    string    后端API归属的集成应用名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": {
    "api_id": "1d0432f1a82a49d08b9308ae7bd96ca6",
    "deploy_time": "2020-09-28T11:01:09Z",
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "group_id": "01ce7564a2544713b80c7c08eb85f5d0",
    "id": "abbe44b56eda428d84172343674c9cd6",
    "ld_api_id": "bd42841c20184da6bbf457c6d8a06e37"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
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
  "error_code": "APIG.3084",
  "error_msg": "The livedata API does not exist, id: bd42841c20184da6bbf457c6d8a06e37"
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
