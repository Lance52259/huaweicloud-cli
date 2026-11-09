# UpdateService

更新service，会生成新版本

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`PUT /v1/workspaces/{{workspace_id}}/services/{{service_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    Service ID
  --workspace_id
    required    string    path    工作空间ID
  --current_endpoint_id
    optional    string    body    Endpoint Id，32~36位的英文、数字、短横组合。
  --current_version_id
    optional    string    body    ServiceVersionId，32~36位的英文、数字、短横组合，系统自动生成无法修改，输入不生效。
  --description
    optional    string    body    描述信息
  --name
    optional    string    body    一个Service的名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  --version.cap_white_list.[N]
    optional    array<string>    body    CapId，32~36位的英文、数字、短横组合
  --version.config.pgsql_service_config.pg_packages.path
    optional    string    body    PG包的zip文件的OBS路径
  --version.description
    optional    string    body    描述信息
  --version.name
    optional    string    body    Service版本号名称,只能包含中文、字母、数字、下划线、中划线、点、空格
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric UpdateService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric UpdateService --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "current_endpoint_id": "0b5633ba2b904511ad514346f4d23d4b",
    "current_version_id": "0b5633ba2b904511ad514346f4d23d4b",
    "description": "description",
    "name": "service1",
    "version": {
      "cap_white_list": [
        {}
      ],
      "config": {
        "pgsql_service_config": {
          "pg_packages": {
            "path": "string"
          }
        }
      },
      "description": "description",
      "name": "v1"
    }
  },
  "path": {
    "service_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric UpdateService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  visibility
    string    可见性：
     - PRIVATE：私有
     - PUBLIC：公共
     默认为PRIVATE
  id
    string    ServiceId，32~36位的英文、数字、短横组合
  name
    string    一个Service的名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  type
    string    Service的类型，可选值：
    - PGSQL_SERVICE：DWS Pay-By-Query
  create_time
    string    创建时间
  update_time
    string    更新时间
  current_version.id
    string    ServiceVersionId，32~36位的英文、数字、短横组合，系统自动生成无法修改，输入不生效。
  current_version.name
    string    Service版本号名称,只能包含中文、字母、数字、下划线、中划线、点、空格
  current_version.cap_white_list.[N]
    array<string>    cap白名单
  current_version.description
    string    描述信息
  current_version.config.pgsql_service_config.pg_packages.path
    string    PG包的zip文件的OBS路径
  current_version.create_time
    string    创建时间
  current_version.create_user.domain_name
    string    账户名称
  current_version.create_user.domain_id
    string    账号ID
  current_version.create_user.user_name
    string    用户名称
  current_version.create_user.user_id
    string    用户ID
  create_user.domain_name
    string    账户名称
  create_user.domain_id
    string    账号ID
  create_user.user_name
    string    用户名称
  create_user.user_id
    string    用户ID
  update_user.domain_name
    string    账户名称
  update_user.domain_id
    string    账号ID
  update_user.user_name
    string    用户名称
  update_user.user_id
    string    用户ID
  current_endpoint_id
    string    Endpoint Id，32~36位的英文、数字、短横组合。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2023-05-30T12:24:30.401Z",
  "create_user": {
    "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
    "domain_name": "string",
    "user_id": "0b5633ba2b904511ad514346f4d23d4b",
    "user_name": "string"
  },
  "current_endpoint_id": "0b5633ba2b904511ad514346f4d23d4b",
  "current_version": {
    "cap_white_list": [
      "cap1 cap2 ca* cap*"
    ],
    "config": {
      "pgsql_service_config": {
        "pg_packages": {
          "path": "string"
        }
      }
    },
    "create_time": "2023-05-30T12:24:30.401Z",
    "create_user": {
      "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
      "domain_name": "string",
      "user_id": "0b5633ba2b904511ad514346f4d23d4b",
      "user_name": "string"
    },
    "description": "description",
    "id": "0b5633ba2b904511ad514346f4d23d4b",
    "name": "v1"
  },
  "id": "0b5633ba2b904511ad514346f4d23d4b",
  "name": "service1",
  "type": "PGSQL_SERVICE",
  "update_time": "2023-05-30T12:24:30.401Z",
  "update_user": {
    "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
    "domain_name": "string",
    "user_id": "0b5633ba2b904511ad514346f4d23d4b",
    "user_name": "string"
  },
  "visibility": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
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
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
