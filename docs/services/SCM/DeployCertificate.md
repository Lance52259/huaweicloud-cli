# DeployCertificate

部署SSL证书到弹性负载均衡（Elastic Load Balance，简称ELB）、Web应用防火墙（Web Application Firewall，WAF）、CDN（Content Delivery Network，内容分发网络）等其它华为云产品中。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/{{certificate_id}}/deploy`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --certificate_id
    required    string    path    证书id。
  --service_name
    required    string    body    证书推送的目标服务，当前仅支持：CDN、WAF、ELB。
  --project_name
    optional    string    body    部署的资源所在的项目名称，若在主项目下，则该值为region id。
  --resources.[N].domain_name
    optional    string    body    需部署的域名，当前仅部署CDN时需传入，即需加速的域名，域名与证书必须可匹配。
  --resources.[N].enterprise_project_id
    optional    string    body    需部署的资源所属的企业项目ID，当前仅部署WAF资源时，需传入。
  --resources.[N].id
    optional    string    body    资源Id，部署WAF与ELB时，必传此字段。
  --resources.[N].type
    optional    string    body    资源类型，当前仅部署WAF资源时需传入，即独享模式（premium）与云模式（cloud）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SCM DeployCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM DeployCertificate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "project_name": "string",
    "resources": [
      {
        "domain_name": "string",
        "enterprise_project_id": "string",
        "id": "string",
        "type": "string"
      }
    ],
    "service_name": "string"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SCM DeployCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failure_list.[N].resource
    string    部署失败的资源信息，部署WAF与ELB时，此字段为资源ID，部署CDN时，本字段为加速域名。
  failure_list.[N].failure_info
    string    失败原因，一般为目标服务返回的错误码信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure_list": [
    {
      "failure_info": "ELB.8904:certificate 982b8a6a6ebc43809d82a46ca99aaeb7 does not exist",
      "resource": "982b8a6a6ebc43809d82a46ca99aaeb7"
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
