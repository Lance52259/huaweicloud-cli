# CreateAuthorizingAppsV2

APP创建成功后，还不能访问API，如果想要访问某个环境上的API，需要将该API在该环境上授权给APP。授权成功后，APP即可访问该环境上的这个API。


- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/app-auths`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --api_ids.[N]
    required    array<string>    body    API的编号列表。
  --app_ids.[N]
    required    array<string>    body    APP的编号列表
  --env_id
    required    string    body    需要授权的环境编号
  --auth_blacklist.[N]
    optional    array<string>    body    绿色通道授权黑名单。
    
    auth_tunnel = GREEN时生效
  --auth_tunnel
    optional    string    body    授权通道类型：
    - GREEN：绿色通道
    - NORMAL：非绿色通道
    
    实例开启green_tunnel特性时可以开启绿色通道，此字段不填默认为不使用绿色通道
  --auth_whitelist.[N]
    optional    array<string>    body    绿色通道授权白名单。
    
    允许白名单中的IP不使用认证信息访问，auth_tunnel = GREEN时生效
  --visit_params.[N].api_id
    optional    string    body    需要授权的API编号
  --visit_params.[N].app_id
    optional    string    body    需要授权的APP编号
  --visit_params.[N].visit_param
    optional    string    body    访问参数
    
    支持英文、数字、下划线和中划线，多个参数以英文格式下的逗号隔开，单个参数须以英文或数字结尾且不能重复，且单个参数长度不超过255个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateAuthorizingAppsV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateAuthorizingAppsV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_ids": [
      {}
    ],
    "app_ids": [
      {}
    ],
    "auth_blacklist": [
      {}
    ],
    "auth_tunnel": "GREEN",
    "auth_whitelist": [
      {}
    ],
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "visit_params": [
      {
        "api_id": "string",
        "app_id": "string",
        "visit_param": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA CreateAuthorizingAppsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  auths.[N].api_id
    string    API编号
  auths.[N].auth_result.status
    string    授权结果
    - SUCCESS：授权成功
    - SKIPPED：跳过
    - FILAED：授权失败
  auths.[N].auth_result.error_msg
    string    授权失败错误信息
  auths.[N].auth_result.error_code
    string    授权失败错误码
  auths.[N].auth_result.api_name
    string    授权失败的API名称
  auths.[N].auth_result.app_name
    string    授权失败的APP名称
  auths.[N].auth_time
    string    授权时间
  auths.[N].id
    string    授权关系编号
  auths.[N].app_id
    string    APP编号
  auths.[N].auth_role
    string    授权者
    - PROVIDER：API提供者授权
    - CONSUMER：API消费者授权
  auths.[N].auth_tunnel
    string    授权通道类型：
    - GREEN：绿色通道
    - NORMAL：非绿色通道
    
    此字段不填默认为不使用绿色通道
  auths.[N].auth_whitelist.[N]
    array<string>    绿色通道授权白名单。
    
    允许白名单中的IP不使用认证信息访问
  auths.[N].auth_blacklist.[N]
    array<string>    绿色通道授权黑名单
  auths.[N].visit_params
    string    访问参数。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "auths": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "app_id": "356de8eb7a8742168586e5daf5339965",
      "auth_blacklist": [],
      "auth_result": {
        "status": "SUCCESS"
      },
      "auth_role": "PROVIDER",
      "auth_time": "2020-08-04T04:02:22.482227344Z",
      "auth_tunnel": "NORMAL",
      "auth_whitelist": [],
      "id": "dd29b33ae4394e3b924b582c6b40880b"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:api_ids. Please refer to the support documentation"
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
  "error_code": "APIG.3004",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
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
