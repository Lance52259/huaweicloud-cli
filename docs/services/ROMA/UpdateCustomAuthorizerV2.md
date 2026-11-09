# UpdateCustomAuthorizerV2

修改自定义认证

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/authorizers/{{authorizer_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --authorizer_id
    required    string    path    自定义认证的编号
  --instance_id
    required    string    path    实例ID
  --authorizer_type
    required    string    body    自定义认证函数类型：
    - LD：自定义后端函数
    - FUNC：[函数服务函数](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[暂不支持](tag:Site)
  --authorizer_uri
    required    string    body    函数地址。
    
    注意：使用自定义后端的函数API，API请求方法必须为POST，且API状态必须为已部署。
  --name
    required    string    body    自定义认证的名称。
    长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、“_”组成，且只能以英文或中文开头。
  --type
    required    string    body    自定义认证类型
    
    - FRONTEND：前端
    - BACKEND：后端
  --authorizer_alias_uri
    optional    string    body    函数别名地址。
    
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  --authorizer_version
    optional    string    body    函数版本。
    
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  --identities.[N].location
    optional    string    body    参数位置
  --identities.[N].name
    optional    string    body    参数名称。
    
    支持数字，英文，下划线，中划线，点，且只能以数字或英文开头。
  --identities.[N].validation
    optional    string    body    参数校验表达式，默认为null，不做校验
  --ld_api_id
    optional    string    body    自定义后端服务ID。
    
    自定义认证函数类型为LD时必填
  --need_body
    optional    boolean    body    是否发送body
  --ttl
    optional    integer    body    缓存时间
  --user_data
    optional    string    body    用户数据
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA UpdateCustomAuthorizerV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateCustomAuthorizerV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authorizer_alias_uri": "urn:fss:xx-xxx-4:106506b9a92342df9a5025fc12351cfc:function:defau:apigDemo_1592617458814:!v1",
    "authorizer_type": "LD",
    "authorizer_uri": "'/test/ldapi'",
    "authorizer_version": "v1",
    "identities": [
      {
        "location": "HEADER",
        "name": "header",
        "validation": "string"
      }
    ],
    "ld_api_id": "2f808c7853804d1e8ad82ec72385b3fc",
    "name": "Authorizer_demo",
    "need_body": true,
    "ttl": 5,
    "type": "FRONTEND",
    "user_data": "authorizer_test"
  },
  "path": {
    "authorizer_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA UpdateCustomAuthorizerV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    自定义认证的名称。
    长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、“_”组成，且只能以英文或中文开头。
  type
    string    自定义认证类型
    
    - FRONTEND：前端
    - BACKEND：后端
  authorizer_type
    string    自定义认证函数类型：
    - LD：自定义后端函数
    - FUNC：[函数服务函数](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[暂不支持](tag:Site)
  authorizer_uri
    string    函数地址。
    
    注意：使用自定义后端的函数API，API请求方法必须为POST，且API状态必须为已部署。
  authorizer_version
    string    函数版本。
    
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  authorizer_alias_uri
    string    函数别名地址。
    
    当函数别名URN和函数版本同时传入时，函数版本将被忽略，只会使用函数别名URN
  identities.[N].name
    string    参数名称。
    
    支持数字，英文，下划线，中划线，点，且只能以数字或英文开头。
  identities.[N].location
    string    参数位置
  identities.[N].validation
    string    参数校验表达式，默认为null，不做校验
  ttl
    integer    缓存时间
  user_data
    string    用户数据
  ld_api_id
    string    自定义后端服务ID。
    
    自定义认证函数类型为LD时必填
  need_body
    boolean    是否发送body
  id
    string    自定义认证编号
  create_time
    string    创建时间
  roma_app_id
    string    自定义认证所属应用编号
  roma_app_name
    string    自定义认证所属应用名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorizer_alias_uri": "",
  "authorizer_type": "LD",
  "authorizer_uri": "/test",
  "authorizer_version": "",
  "create_time": "2020-09-23T02:32:10Z",
  "id": "0d982c1ac3da493dae47627b6439fc5c",
  "identities": [
    {
      "location": "HEADER",
      "name": "header"
    }
  ],
  "name": "Authorizer_demo",
  "need_body": true,
  "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
  "roma_app_name": "app-demo",
  "ttl": 5,
  "type": "FRONTEND"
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
