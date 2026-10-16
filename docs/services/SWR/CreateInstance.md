# CreateInstance

创建企业仓库实例

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_mode
    required    string    body    实例计费模式，目前只支持按需(postPaid)
  --enterprise_project_id
    required    string    body    企业项目编号
  --name
    required    string    body    企业仓库实例名称，长度范围为3-48个字符，以小写字母开头，支持小写字母、数字和中划线(-)，不能以中划线(-)结尾，中划线不能连续。
  --project_id
    required    string    body    vpc和子网所在项目编号
  --spec
    required    string    body    企业仓库实例规格，目前支持企业版(swr.ee.professional)
  --subnet_id
    required    string    body    用户子网的网络ID
  --vpc_id
    required    string    body    用户虚拟私有云ID
  --description
    optional    string    body    企业仓库实例描述
  --enable_intranet_access
    optional    boolean    body    是否创建内网访问，不传此值，默认会创建内网访问。
  --encrypt_type
    optional    string    body    obs桶加密类型，空值使用AES-256加密算法, gm为国密加密算法
  --obs_bucket_name
    optional    string    body    指定obs桶的名称，当指定自定义obs桶之后，则无需对obs_encrypt、encrypt_type进行传值。
  --obs_enc_kms_key_id
    optional    string    body    KMS的密钥ID，用于对自动创建的OBS桶进行加密。密钥的加密算法支持AES-256和SM4。指定该字段时必须开启OBS桶加密开关，且不能指定自定义OBS桶。
  --obs_encrypt
    optional    boolean    body    obs桶是否开启加密, 如果开启了加密，则可以根据encrypt_type指定加密算法
  --resource_tags.[N].key
    optional    string    body    tag键值.
  --resource_tags.[N].value
    optional    string    body    tag值.
```

## 请求示例

1. 执行 `hcloud SWR CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR CreateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "charge_mode": "value",
    "description": "value",
    "enable_intranet_access": true,
    "encrypt_type": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "obs_bucket_name": "value",
    "obs_enc_kms_key_id": "value",
    "obs_encrypt": true,
    "project_id": "value",
    "resource_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "spec": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SWR CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID
  instance_id
    string    实例ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "instance_id": "c6bc8d38-e14d-4767-a5c1-d55db63a2fb4",
  "job_id": "d8d691c4-27c4-4199-8c47-19dea40e5631"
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
