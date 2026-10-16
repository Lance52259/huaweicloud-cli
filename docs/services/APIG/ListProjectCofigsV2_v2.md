# ListProjectCofigsV2

查询某个实例的租户配置列表，用户可以通过此接口查询各类型资源配置及使用情况。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/project/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

```bash
hcloud APIG ListProjectCofigsV2/v2 --cli-profile=profileName --project_id=value --instance_id=value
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
  configs.[N].config_id
    string    配额编号
  configs.[N].config_name
    string    配额名称
  configs.[N].config_value
    string    配额值
    
    当前实例所在租户该配额对应的数量
  configs.[N].config_time
    string    配额创建时间
  configs.[N].remark
    string    配额描述：
    - API_NUM_LIMIT：租户可以创建的API个数限制
    - APP_NUM_LIMIT：租户可以创建的APP个数限制
    - APIGROUP_NUM_LIMIT：租户可以创建的API分组个数限制
    - ENVIRONMENT_NUM_LIMIT：租户可以创建的环境个数限制
    - VARIABLE_NUM_LIMIT：每个API分组上可以创建的环境变量个数限制
    - SIGN_NUM_LIMIT：租户可以创建的签名密钥个数限制
    - THROTTLE_NUM_LIMIT：租户可以创建的流控策略个数限制
    - APIGROUP_DOMAIN_NUM_LIMIT：每个API分组上可以绑定的自定义域名个数限制
    - API_VERSION_NUM_LIMIT：每个API可以保留的发布版本个数限制
    - VPC_NUM_LIMIT：租户可以创建的VPC通道个数限制
    - VPC_INSTANCE_NUM_LIMIT：每个VPC通道上可以绑定的弹性云服务器个数限制
    - API_PARAM_NUM_LIMIT：每个API可以设置的参数个数限制
    - API_USER_CALL_LIMIT：每个租户的API单位时间内的请求默认限制
    - ACL_NUM_LIMIT：每个租户可以创建的ACL策略个数限制
    - APP_THROTTLE_LIMIT：特殊应用流控策略个数限制
    - USER_THROTTLE_LIMIT：特殊用户流控策略个数限制
    - API_NUM_LIMIT_PER_GROUP：租户每个API分组可以创建的API数量限制
    - API_POLICY_NUM_LIMIT：每个API可以设置的策略后端个数限制
    - API_CONDITION_NUM_LIMIT：每个API策略后端可以设置的条件个数限制
    - SL_DOMAIN_CALL_LIMIT：每个二级域名单位时间内的请求默认限制
    - ELB_SWITCH：是否启用ELB通道
    - AUTHORIZER_NUM_LIMIT：租户可创建的自定义认证个数限制
    - AUTHORIZER_IDENTITY_NUM_LIMIT：每个自定义认证可以设置的身份来源个数限制
    - APP_CODE_NUM_LIMIT：每个APP可以创建的APP code数量限制
    - REGION_MANAGER_WHITELIST_SERVICES：不校验region manager服务白名单列表，暂不支持
    - API_SWAGGER_NUM_LIMIT：单个API分组可以绑定的swagger文档数量限制
    - API_TAG_NUM_LIMIT：每个API可以设置的标签个数限制
    - LTS_SWITCH：是启用LTS上报
    - APP_KEY_SECRET_SWITCH：是否打开APP支持自定义KEY和SECRET的开关，1：开启；2：关闭
    - RESPONSE_NUM_LIMIT：分组自定义响应个数限制
    - CONFIG_NUM_LIMIT_PER_APP：每个APP可以设置的配置项个数限制
    - BACKEND_TOKEN_ALLOW_SWITCH：是否支持普通租户透传后端token，1：开启；2：关闭
    - APP_TOKEN_SWITCH：是否启用APPTOKEN
    - API_DESIGNER_SWITCH：是否启用api设计器，1：开启；2：关闭
    - APP_API_KEY_SWITCH：是否启用APP_API_KEY认证方式
    - APP_BASIC_SWITCH：是否启用APP_BASIC认证方式
    - APP_JWT_SWITCH：是否启用APP_JWT认证方式
    - APP_ROUTE_SWITCH：是否启用APP路由
    - PUBLIC_KEY_SWITCH：是否启用PUBLIK_KEY后端认证方式
    - APP_SECRET_SWITCH：是否启用APP_SECRET认证方式
    - CASCADE_SWITCH：是否启用级联网关
    - IS_INIT_API_PATH_HASH：是否执行过API PATH HASH刷新
  configs.[N].used
    integer    该实例对应配额已使用数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": [
    {
      "config_id": "9",
      "config_name": "API_VERSION_NUM_LIMIT",
      "config_time": "2019-02-12T19:42:19.914989Z",
      "config_value": "10",
      "remark": "xxx",
      "used": 0
    },
    {
      "config_id": "8",
      "config_name": "APIGROUP_DOMAIN_NUM_LIMIT",
      "config_time": "2019-02-12T19:42:19.914989Z",
      "config_value": "5",
      "remark": "xxx",
      "used": 0
    }
  ],
  "size": 2,
  "total": 43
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:eddc4d25480b4cd6b512f270a1b8b341"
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
