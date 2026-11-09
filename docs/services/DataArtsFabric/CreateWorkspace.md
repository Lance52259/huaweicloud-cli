# CreateWorkspace

Create workspace

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    工作空间名称。
  --description
    optional    string    body    描述。用户输入的描述，最长为255个字符。
  --enterprise_project_id
    optional    string    body    企业项目ID，只有对接了企业项目才可以填写。只能包含字母、数字和中划线，且长度为1到64个字符。默认是0，即default
  --metastore_id
    optional    string    body    Metastore信息，LakeFormation服务的实例Id，即MetaStoreId。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric CreateWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric CreateWorkspace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "fabric",
    "enterprise_project_id": "01049549-82cd-4b2b-9733-ddb94350c125",
    "metastore_id": "2180518f-42b8-4947-b20b-adfc53981a25",
    "name": "fabric"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric CreateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    工作空间ID。
  name
    string    工作空间名称。
  description
    string    描述。用户输入的描述，最长为255个字符。
  create_time
    string    创建时间
  create_domain_name
    string    创建账号名称。
  create_user_name
    string    创建用户名称。
  metastore_id
    string    Metastore信息，LakeFormation服务的实例Id，即MetaStoreId。
  access_url
    string    访问资源地址
  enterprise_project_id
    string    企业项目ID
  enterprise_project_id
    string    企业项目ID，只有对接了企业项目才可以填写。只能包含字母、数字和中划线，且长度为1到64个字符。默认是0，即default
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_url": "https://:test.fabric.com/",
  "create_domain_name": "admin",
  "create_time": "2023-05-30T12:24:30.401Z",
  "create_user_name": "user",
  "description": "fabric",
  "enterprise_project_id": {},
  "id": "e935d0ef-f4eb-4b95-aff1-9d33ae9f57a6",
  "metastore_id": "2180518f-42b8-4947-b20b-adfc53981a25",
  "name": "fabric"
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
