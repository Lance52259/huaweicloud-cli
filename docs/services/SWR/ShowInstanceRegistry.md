# ShowInstanceRegistry

获取镜像同步的目标仓库详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/registries/{{registry_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --registry_id
    required    integer    path    同步仓库ID
```

## 请求示例

```bash
hcloud SWR ShowInstanceRegistry --cli-profile=profileName --project_id=value --instance_id=value --registry_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    仓库ID
  name
    string    仓库名称
  description
    string    仓库描述
  region_id
    string    区域ID
  instance_id
    string    实例ID
  type
    string    仓库类型
  url
    string    仓库地址
  credential.type
    string    认证方式，目前只支持basic
  credential.access_key
    string    访问ID
  credential.access_secret
    string    访问密码
  insecure
    boolean    是否验证远程证书
  status
    string    仓库状态，healthy或unhealthy
  created_at
    string    创建时间
  updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2020-10-16T08:36:06.973474Z",
  "credential": {
    "access_key": "admin",
    "access_secret": "*****",
    "type": "basic"
  },
  "description": "",
  "id": 5,
  "insecure": true,
  "instance_id": "abc",
  "name": "test",
  "region_id": "cn-north-7",
  "status": "healthy",
  "type": "swr-pro",
  "updated_at": "2020-12-03T11:23:39.106998Z",
  "url": "http://192.168.0.123:30000"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
