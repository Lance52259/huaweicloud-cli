# ShowDomainDetailByName

加速域名详情信息接口。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/domains/{{domain_name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    path    加速域名名称。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
```

## 请求示例

```bash
hcloud CDN ShowDomainDetailByName/v2 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    -
  domain.business_type
    string    域名业务类型，若为web，则表示类型为网站加速；若为download，则表示业务类型为文件下载加速；若为video，则表示业务类型为点播加速；若为wholeSite，则表示类型为全站加速。
  domain.cname
    string    加速域名对应的CNAME。
  domain.create_time
    integer    域名创建时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domain.disabled
    integer    封禁状态（0代表未禁用；1代表禁用）。
  domain.domain_name
    string    加速域名。
  domain.domain_status
    string    加速域名状态。取值意义：
    - online表示“已开启”
    - offline表示“已停用”
    - configuring表示“配置中”
    - configure_failed表示“配置失败”
    - checking表示“审核中”
    - check_failed表示“审核未通过”
    - deleting表示“删除中”。
  domain.https_status
    integer    是否开启HTTPS加速。
    0：代表未开启HTTPS加速；
    1：代表开启HTTPS加速，且回源方式为协议跟随；
    2：代表开启HTTPS加速，且回源方式为HTTP；
    3：代表开启HTTPS加速，且回源方式为HTTPS。
  domain.id
    string    加速域名ID。
  domain.locked
    integer    锁定状态（0代表未锁定；1代表锁定）。
  domain.service_area
    string    华为云CDN提供的加速服务范围，包含：mainland_china中国大陆、outside_mainland_china中国大陆境外、global全球。
  domain.sources
    array    源站配置。
  domain.sources.host_name
    string    回源HOST，默认加速域名。
  domain.sources.http_port
    integer    HTTP端口，默认80,端口取值取值范围1-65535。
  domain.sources.https_port
    integer    HTTPS端口，默认443,端口取值取值范围1-65535。
  domain.sources.obs_bucket_type
    string    OBS桶类型。
      - private: 私有桶（除桶ACL授权外的其他用户无桶的访问权限）。
      - public: 公有桶（任何用户都可以对桶内对象进行读操作）。
  domain.sources.obs_web_hosting_status
    string    是否开启OBS静态网站托管，源站类型为obs_bucket时传递，off：关闭，on：开启。
  domain.sources.origin_addr
    string    源站IP或者域名。
  domain.sources.origin_type
    string    源站类型。
    - ipaddr：源站IP；
    - domain：源站域名；
    - obs_bucket：OBS桶域名；
    - third_bucket：第三方桶。
  domain.sources.priority
    integer    源站优先级，70：主，30：备。
  domain.update_time
    integer    域名修改时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": {
    "business_type": "web",
    "cname": "www.example.com.c.test.com",
    "create_time": 1516861994806,
    "disabled": 0,
    "domain_name": "string",
    "domain_status": "online",
    "https_status": 0,
    "id": "ab1234a*********************g56",
    "locked": 0,
    "service_area": "mainland_china",
    "sources": [
      {
        "host_name": "string",
        "http_port": 0,
        "https_port": 0,
        "obs_bucket_type": "string",
        "obs_web_hosting_status": "string",
        "origin_addr": "192.168.1.1",
        "origin_type": "ipaddr",
        "priority": 70
      }
    ],
    "update_time": 1532405346365
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
