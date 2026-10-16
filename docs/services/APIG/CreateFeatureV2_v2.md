# CreateFeatureV2

为实例配置需要的特性。

支持配置的特性列表及特性配置示例请参考本手册中的“附录 > 实例支持的APIG特性”章节。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/features`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --enable
    required    boolean    body    是否开启特性
  --name
    required    string    body    特性名称
  --config
    optional    string    body    特性参数配置
```

## 请求示例

1. 执行 `hcloud APIG CreateFeatureV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateFeatureV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": "value",
    "enable": true,
    "name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG CreateFeatureV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    特性编号
  name
    string    特性名称
  enable
    boolean    是否开启特性
  config
    string    特性参数配置
  instance_id
    string    实例编号
  update_time
    string    实例特性更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "config": "on",
  "enable": true,
  "id": "db9a9260cd3e4a16a9b5747a65d3ffaa",
  "instance_id": "eddc4d25480b4cd6b512f270a1b8b341",
  "name": "app_api_key",
  "update_time": "2020-08-24T01:17:31.041984021Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2000",
  "error_msg": "unrecognized feature app-api-key"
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
