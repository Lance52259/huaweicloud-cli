# ChangeApiVersionV2

API每次发布时，会基于当前的API定义生成一个版本。版本记录了API发布时的各种定义及状态。

多个版本之间可以进行随意切换。但一个API在一个环境上，只能有一个版本生效。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/apis/publish/{{api_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --api_id
    required    string    path    API的编号
  --instance_id
    required    string    path    实例编号
  --version_id
    required    string    body    API版本的编号
```

## 请求示例

```bash
hcloud ROMA ChangeApiVersionV2 --cli-profile=profileName --project_id=value --api_id=value --instance_id=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publish_id
    string    发布记录的ID
  api_id
    string    API编号
  api_name
    string    API名称
  env_id
    string    发布的环境编号
  remark
    string    发布描述
  publish_time
    string    发布时间
  version_id
    string    在线的版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_id": "5f918d104dc84480a75166ba99efff21",
  "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
  "publish_id": "9191cdb430724d4b8586ed7f1b962ca2",
  "publish_time": "2020-08-03T03:27:49.483295655Z",
  "remark": "",
  "version_id": "ee1a5a38d3d3493abf1dc4ed6cacfa0b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2000",
  "error_msg": "Parameter error: Serialization error: unexpected end of JSON input"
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
  "error_code": "APIG.3022",
  "error_msg": "The API version does not exist,id:ee1a5a38d3d3493abf1dc4ed6cacfa0b"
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
