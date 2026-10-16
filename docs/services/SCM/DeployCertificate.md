# DeployCertificate

部署SSL证书到弹性负载均衡（Elastic Load Balance，简称ELB）、Web应用防火墙（Web Application Firewall，WAF）、CDN（Content Delivery Network，内容分发网络）等其它华为云产品中。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/{{certificate_id}}/deploy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SCM DeployCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM DeployCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "project_name": "value",
    "resources": [
      {
        "domain_name": "value",
        "enterprise_project_id": "value",
        "id": "value",
        "type": "value"
      }
    ],
    "service_name": "value"
  },
  "path": {
    "certificate_id": "value"
  }
}
```

```bash
hcloud SCM DeployCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
