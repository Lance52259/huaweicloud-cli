# CreateAppConfigV2

创建应用配置

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/apps/{{app_id}}/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用编号
  --instance_id
    required    string    path    实例ID
  --config_type
    required    string    body    应用配置类型：
    - variable：模板变量
    - password：密码
    - certificate：证书
  --config_name
    optional    string    body    应用配置名称。
    
    支持英文大小写字符、数字、下划线、中划线、点和@，且只能以英文字母开头。
  --config_value
    optional    string    body    应用配置值：
    - config_type = variable：config_value为模板变量的值
    - config_type = password：config_value为密码值
    - config_type = certificate：config_value需要包含证书public_key（必填），私钥private_key（必填）和密码passphrase（非必填），格式如："{\\"public_key\\": \"\,\\"private_key\\":\\"\\",\\"passphrase\\":\\"\\"}"
  --description
    optional    string    body    应用配置描述
```

## 请求示例

1. 执行 `hcloud ROMA CreateAppConfigV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateAppConfigV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config_name": "value",
    "config_type": "value",
    "config_value": "value",
    "description": "value"
  },
  "path": {
    "app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CreateAppConfigV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    应用配置编号
  app_id
    string    应用编号
  config_type
    string    应用配置类型
  config_name
    string    应用配置名称
  config_value
    string    应用配置值
  update_time
    string    应用配置更新时间
  description
    string    应用配置描述
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
  "config_name": "app-config-demo",
  "config_type": "variable",
  "config_value": "",
  "description": "",
  "id": "a8bf4963c54544be81d5af4cc4630bde",
  "update_time": "2020-09-07T07:05:41.96969041Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:config_name. Please refer to the support documentation"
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
  "error_code": "APIG.3019",
  "error_msg": "The app does not exist"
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
