# UpdateDomainOrigin

修改加速域名的源站配置。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/origin`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    加速域名ID。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --origin.sources.[N].active_standby
    required    integer    body    主备状态（1代表主源站；0代表备源站）。
  --origin.sources.[N].ip_or_domain
    required    string    body    源站IP（非内网IP）或者域名。
  --origin.sources.[N].origin_type
    required    string    body    源站类型，ipaddr：源站IP、 domain：源站域名、obs_bucket：OBS桶域名。
  --origin.sources.[N].domain_id
    optional    string    body    加速域名id。
  --origin.sources.[N].enable_obs_web_hosting
    optional    integer    body    是否开启Obs静态网站托管(0表示关闭,1表示则为开启)，源站类型为obs_bucket时传递。
  --origin.sources.[N].http_port
    optional    integer    body    HTTP端口，默认80
  --origin.sources.[N].https_port
    optional    integer    body    HTTPS端口，默认443
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN UpdateDomainOrigin/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateDomainOrigin/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "origin": {
      "sources": [
        {
          "active_standby": 0,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "http_port": 0,
          "https_port": 0,
          "ip_or_domain": "string",
          "origin_type": "ipaddr"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN UpdateDomainOrigin/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  origin.sources.[N].domain_id
    string    加速域名id。
  origin.sources.[N].ip_or_domain
    string    源站IP（非内网IP）或者域名。
  origin.sources.[N].origin_type
    string    源站类型，ipaddr：源站IP、 domain：源站域名、obs_bucket：OBS桶域名。
  origin.sources.[N].active_standby
    integer    主备状态（1代表主源站；0代表备源站）。
  origin.sources.[N].enable_obs_web_hosting
    integer    是否开启Obs静态网站托管(0表示关闭,1表示则为开启)，源站类型为obs_bucket时传递。
  origin.sources.[N].http_port
    integer    HTTP端口，默认80
  origin.sources.[N].https_port
    integer    HTTPS端口，默认443
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "origin": {
    "sources": [
      {
        "active_standby": 1,
        "domain_id": "12ab***********************02b71",
        "http_port": 80,
        "https_port": 443,
        "ip_or_domain": "1.2.3.4",
        "origin_type": "ipaddr"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
