# ListDomains

查询加速域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/domains`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --business_type
    optional    string    query    加速域名的业务类型。取值：
    - web（网站加速）
    - download（文件下载加速）
    - video（点播加速）
    - wholeSite（全站加速）
  --domain_name
    optional    string    query    加速域名，采用模糊匹配的方式。（长度限制为1-255字符）。
  --domain_status
    optional    string    query    加速域名状态。取值意义：
    - online表示“已开启”
    - offline表示“已停用”
    - configuring表示“配置中”
    - configure_failed表示“配置失败”
    - checking表示“审核中”
    - check_failed表示“审核未通过”
    - deleting表示“删除中”。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --exact_match
    optional    boolean    query    精准匹配 true：开启 false：关闭。
  --page_number
    optional    integer    query    查询的页码，即：从哪一页开始查询，取值范围1-65535，默认值为1。
  --page_size
    optional    integer    query    每页加速域名的数量，取值范围1-10000，默认值为30。
  --service_area
    optional    string    query    华为云CDN提供的加速服务范围，包含：
    - mainland_china 中国大陆
    - outside_mainland_china 中国大陆境外
    - global 全球。
  --show_tags
    optional    boolean    query    展示标签标识 true：展示 false：不展示。
```

## 请求示例

1. 执行 `hcloud CDN ListDomains/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListDomains/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "business_type": "value",
    "domain_name": "value",
    "domain_status": "value",
    "enterprise_project_id": "value",
    "exact_match": true,
    "page_number": 1,
    "page_size": 1,
    "service_area": "value",
    "show_tags": true
  }
}
```

```bash
hcloud CDN ListDomains/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domains
    array    域名信息。
  domains.auto_refresh_preheat
    integer    自动刷新预热（0代表关闭；1代表打开）。
  domains.banned_reason
    string    域名禁用原因。
  domains.business_type
    string    域名业务类型，若为web，则表示类型为网站加速；若为download，则表示业务类型为文件下载加速；若为video，则表示业务类型为点播加速；若为wholeSite，则表示类型为全站加速。
  domains.cname
    string    加速域名对应的CNAME。
  domains.create_time
    integer    域名创建时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domains.disabled
    integer    封禁状态（0代表未禁用；1代表禁用）。
  domains.domain_name
    string    加速域名。
  domains.domain_origin_host
    string    -
  domains.domain_origin_host.customize_domain
    string    自定义回源host域名。
  domains.domain_origin_host.domain_id
    string    域名ID。
  domains.domain_origin_host.origin_host_type
    string    回源host的类型,accelerate：选择加速域名作为回源host域名， customize：使用自定义的域名作为回源host域名。
  domains.domain_status
    string    加速域名状态。取值意义：
    - online表示“已开启”
    - offline表示“已停用”
    - configuring表示“配置中”
    - configure_failed表示“配置失败”
    - checking表示“审核中”
    - check_failed表示“审核未通过”
    - deleting表示“删除中”。
  domains.enterprise_project_id
    string    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，不传表示查询默认项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  domains.follow_status
    string    回源跟随状态。取值意义：
    - on：开启
    - off：关闭
  domains.https_status
    integer    是否开启HTTPS加速。取值意义：
    - 0：未开启
    - 1：开启
  domains.id
    string    加速域名ID。
  domains.locked
    integer    锁定状态（0代表未锁定；1代表锁定）。
  domains.locked_reason
    string    域名锁定原因。
  domains.modify_time
    integer    域名修改时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domains.origin_status
    string    是否暂停源站回源。取值意义：
    - on：开启
    - off：关闭
  domains.range_status
    string    Range回源状态。取值意义：
    - on：开启
    - off：关闭
  domains.service_area
    string    华为云CDN提供的加速服务范围，包含：mainland_china中国大陆、outside_mainland_china中国大陆境外、global全球。
  domains.sources
    array    源站配置。
  domains.sources.active_standby
    integer    主备状态，1代表主源站，0代表备源站。
  domains.sources.domain_id
    string    加速域名id。
  domains.sources.enable_obs_web_hosting
    integer    是否开启OBS静态网站托管(0表示关闭,1表示则为开启)，源站类型为obs_bucket时传递。
  domains.sources.ip_or_domain
    string    源站IP（非内网IP）或者域名。
  domains.sources.obs_bucket_type
    string    OBS桶类型。
      - private: 私有桶（除桶ACL授权外的其他用户无桶的访问权限）。
      - public: 公有桶（任何用户都可以对桶内对象进行读操作）。
  domains.sources.origin_type
    string    源站类型取值：ipaddr：源站IP、 domain：源站域名、obs_bucket：OBS桶域名。
  domains.tags
    array    标签信息。
  domains.tags.key
    string    资源标签key。
  domains.tags.value
    string    资源标签value值。
  total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domains": [
    {
      "auto_refresh_preheat": 0,
      "banned_reason": 152,
      "business_type": "web",
      "cname": "www.example.com.c.test.com",
      "create_time": 1516861994806,
      "disabled": 0,
      "domain_name": "example1.example2.example3.com",
      "domain_origin_host": {
        "customize_domain": "customize",
        "domain_id": "ab1234a*********************g56",
        "origin_host_type": "www.xxxx.com"
      },
      "domain_status": "online",
      "enterprise_project_id": "string",
      "follow_status": "off",
      "https_status": 0,
      "id": "ab1234a*********************g56",
      "locked": 0,
      "locked_reason": "该域名为特殊配置域名，已被锁定。任何域名相关的操作请提交工单进行处理。",
      "modify_time": 1532405346365,
      "origin_status": "off",
      "range_status": "off",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "ip_or_domain": "10.62.53.75",
          "obs_bucket_type": "string",
          "origin_type": "ipaddr"
        }
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  ],
  "total": 1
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
