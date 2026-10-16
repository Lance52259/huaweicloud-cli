# UpdateDomainV2

修改绑定的域名所对应的配置信息。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/api-groups/{{group_id}}/domains/{{domain_id}}`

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
    required    string    path    实例ID
  --is_http_redirect_to_https
    optional    boolean    body    是否开启http到https的重定向，false为关闭，true为开启，默认为false
  --min_ssl_version
    optional    string    body    最小ssl协议版本号。支持TLSv1.1或TLSv1.2
  --verified_client_certificate_enabled
    optional    boolean    body    是否开启客户端证书校验。只有绑定证书时，该参数才生效。当绑定证书存在trusted_root_ca时，默认开启；当绑定证书不存在trusted_root_ca时，默认关闭。
```

## 请求示例

1. 执行 `hcloud ROMA UpdateDomainV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateDomainV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_http_redirect_to_https": true,
    "min_ssl_version": "value",
    "verified_client_certificate_enabled": true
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
hcloud ROMA UpdateDomainV2 --cli-profile=profileName --cli-jsonInput=request.json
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
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "0a515af69f4e4dcca84fbf85f68c0e27",
  "is_http_redirect_to_https": false,
  "min_ssl_version": "TLSv1.2",
  "status": 3,
  "url_domain": "www.example.com",
  "verified_client_certificate_enabled": false
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.3474",
  "error_msg": "The API group ID in the URL does not match the API group to which the URL domain has been bound"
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
