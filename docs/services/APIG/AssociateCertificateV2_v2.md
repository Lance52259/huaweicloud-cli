# AssociateCertificateV2

如果创建API时，“定义API请求”使用HTTPS请求协议，那么在独立域名中需要添加SSL证书。
使用实例自定义入方向端口的特性时，相同的域名会同时绑定证书，注意开启/关闭客户端校验会对相同域名的不同端口同时生效。
本章节主要介绍为特定域名绑定证书。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/domains/{{domain_id}}/certificate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    域名的编号
  --group_id
    required    string    path    分组的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --cert_content
    required    string    body    证书内容
  --name
    required    string    body    证书名称。长度为4 ~ 50位的字符串，字符串由中文、英文字母、数字、下划线组成，且只能以英文或中文开头。
  --private_key
    required    string    body    私钥内容
```

## 请求示例

1. 执行 `hcloud APIG AssociateCertificateV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG AssociateCertificateV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cert_content": "value",
    "name": "value",
    "private_key": "value"
  },
  "path": {
    "domain_id": "value",
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG AssociateCertificateV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  url_domain
    string    自定义域名
  id
    string    自定义域名的编号
  status
    integer    CNAME解析状态
    - 1: 未解析
    - 2: 解析中
    - 3: 解析成功
    - 4: 解析失败
  min_ssl_version
    string    支持的最小SSL版本
  is_http_redirect_to_https
    boolean    是否开启http到https的重定向，false为关闭，true为开启，默认为false
  verified_client_certificate_enabled
    boolean    是否开启客户端证书校验。只有绑定证书时，该参数才生效。当绑定证书存在trusted_root_ca时，默认开启；当绑定证书不存在trusted_root_ca时，默认关闭。
  ingress_http_port
    integer    访问该域名绑定的http协议入方向端口，-1表示无端口且协议不支持，可使用80默认端口，其他有效端口允许的取值范围为1024~49151，需为实例已开放的HTTP协议的自定义入方向端口。
    
    当创建域名时，该参数未填表示用默认80端口；如果填写该参数，则必须同时填写https_port；如果要http_port和https_port同时使用默认端口，则两个参数都不填。
    
    当修改域名时，该参数未填表示不修改该端口。
  ingress_https_port
    integer    访问该域名绑定的https协议入方向端口，-1表示无端口且协议不支持，可使用443默认端口，其他有效端口允许的取值范围为1024~49151，需为实例已开放的HTTPS协议的自定义入方向端口。
    
    当创建域名时，该参数未填表示用默认443端口；如果填写该参数，则必须同时填写http_port；如果要http_port和https_port同时使用默认端口，则两个参数都不填。
    
    当修改域名时，该参数未填表示不修改该端口。
  ssl_name
    string    证书的名称
  ssl_id
    string    证书的编号
  instance_id
    string    实例ID。
  api_group_id
    string    API分组的ID。
  api_group_name
    string    API分组的名称。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": " f6bb84ccf1c34035878aa51b7253b21c",
  "ssl_id": "a27be832f2e9441c8127fe48e3b5ac67",
  "ssl_name": "cert_demo",
  "status": 3,
  "url_domain": "www.example.com"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
  "error_code": "APIG.3020",
  "error_msg": "The URL domain does not exist"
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
