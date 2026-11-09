# CreateDestination

添加目标数据源

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/link/instances/{{instance_id}}/rules/{{rule_id}}/destinations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --rule_id
    required    string    path    规则ID
  --destination_type
    required    integer    body    操作类型，枚举值:0-目标端为本ROMA实例内MQS，； 7-目标端为设备
  --topic
    required    string    body    目标数据源主题，从MQS服务中获取已有topic
  --app_id
    optional    string    body    应用ID，目标端为0时需明确对方的APP_ID
  --destination_name
    optional    string    body    目标数据源名称
  --mqs_sasl_ssl
    optional    boolean    body    目标端数据源MQS的SASL字段是否需要支持SSL加密
  --password
    optional    string    body    目标数据源密码
  --server
    optional    string    body    目标端数据源服务，连接地址
  --tag
    optional    string    body    目标数据源标签
  --token
    optional    string    body    目标端数据源token
  --user_name
    optional    string    body    目标数据源用户名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateDestination --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateDestination --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "string",
    "destination_name": "string",
    "destination_type": 0,
    "mqs_sasl_ssl": true,
    "password": "string",
    "server": "string",
    "tag": "string",
    "token": "string",
    "topic": "string",
    "user_name": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "rule_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA CreateDestination --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  destination_id
    integer    目标数据源ID
  destination_type
    integer    操作类型，枚举值:0-目标端为本ROMA实例内MQS； 7-目标端为设备
  app_id
    string    应用ID，目标端为0时需明确对方的APP_ID
  destination_name
    string    目标数据源名称
  topic
    string    目标数据源主题
  server
    string    目标端数据源服务
  token
    string    目标端数据源token
  tag
    string    目标数据源标签
  mqs_sasl_ssl
    boolean    目标端数据源MQS的SASL字段是否需要支持SSL加密
  user_name
    string    目标数据源用户名
  password
    string    目标数据源密码
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": null,
  "destination_id": 27678,
  "destination_name": null,
  "destination_type": 7,
  "mqs_sasl_ssl": "false",
  "password": null,
  "server": "server",
  "tag": "device",
  "token": "token",
  "topic": "8si8ST122893/in/214",
  "user_name": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
