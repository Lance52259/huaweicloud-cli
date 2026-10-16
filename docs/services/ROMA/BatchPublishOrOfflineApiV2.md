# BatchPublishOrOfflineApiV2

将多个API发布到一个指定的环境，或将多个API从指定的环境下线。

注意：当action = online时，接口返回的响应中publish_id，version_id， publish_time字段才有含义。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/apis/publish`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --action
    required    string    query    - online：发布
    - offline：下线
  --env_id
    required    string    body    环境ID
  --apis.[N]
    optional    array<string>    body    需要发布或下线的API ID列表
  --remark
    optional    string    body    对本次发布的描述信息
    
    字符长度不超过255
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

1. 执行 `hcloud ROMA BatchPublishOrOfflineApiV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA BatchPublishOrOfflineApiV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apis": [
      {}
    ],
    "env_id": "value",
    "remark": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud ROMA BatchPublishOrOfflineApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success.[N].publish_id
    string    发布记录的ID
  success.[N].api_id
    string    API编号
  success.[N].api_name
    string    API名称
  success.[N].env_id
    string    发布的环境编号
  success.[N].remark
    string    发布描述
  success.[N].publish_time
    string    发布时间
  success.[N].version_id
    string    在线的版本号
  failure.[N].api_id
    string    操作失败的API ID
  failure.[N].api_name
    string    操作失败的APi名称
  failure.[N].error_code
    string    操作失败的错误码
  failure.[N].error_msg
    string    操作失败的错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure": [
    {
      "api_id": "abd9c4b2ff974888b0ba79be7e6b2762",
      "error_code": "APIG.3002",
      "error_msg": "Api abd9c4b2ff974888b0ba79be7e6b2762 not found"
    }
  ],
  "success": [
    {
      "api_id": "3a955b791bd24b1c9cd94c745f8d1aad",
      "api_name": "Api_mock",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "publish_id": "9f27d1dc4f4242a9abf88e563dbfc33d",
      "publish_time": "2020-08-03T03:01:31.26522821Z",
      "remark": "Publish to the production environment",
      "version_id": "632b2c9e022941969af9a1d45735ae2c"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value: parameter action should be \\\"online\\\" or \\\"offline\\\""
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
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
