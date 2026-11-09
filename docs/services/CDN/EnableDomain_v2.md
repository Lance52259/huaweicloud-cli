# EnableDomain

启用加速域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/enable`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    加速域名ID。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
```

## 请求示例

```bash
hcloud CDN EnableDomain/v2 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain.id
    string    加速域名ID。
  domain.domain_name
    string    加速域名。
  domain.business_type
    string    域名业务类型，若为web，则表示类型为网站加速；若为download，则表示业务类型为文件下载加速；若为video，则表示业务类型为点播加速；若为wholeSite，则表示类型为全站加速。
  domain.user_domain_id
    string    域名所属用户的domain_id。
  domain.domain_status
    string    加速域名状态。取值意义：
    - online表示“已开启”
    - offline表示“已停用”
    - configuring表示“配置中”
    - configure_failed表示“配置失败”
    - checking表示“审核中”
    - check_failed表示“审核未通过”
    - deleting表示“删除中”。
  domain.cname
    string    加速域名对应的CNAME。
  domain.sources.[N].domain_id
    string    加速域名id。
  domain.sources.[N].ip_or_domain
    string    源站IP（非内网IP）或者域名。
  domain.sources.[N].origin_type
    string    源站类型，ipaddr：源站IP、 domain：源站域名、obs_bucket：OBS桶域名。
  domain.sources.[N].obs_bucket_type
    string    OBS桶类型。
      - private: 私有桶（除桶ACL授权外的其他用户无桶的访问权限）。
      - public: 公有桶（任何用户都可以对桶内对象进行读操作）。
  domain.sources.[N].active_standby
    integer    主备状态（1代表主源站；0代表备源站）。
  domain.sources.[N].enable_obs_web_hosting
    integer    是否开OBS托管(0表示关闭,1表示则为开启)，源站类型为obs_bucket时传递。
  domain.sources.[N].http_port
    integer    HTTP端口，默认80
  domain.sources.[N].https_port
    integer    HTTPS端口，默认443
  domain.domain_origin_host.domain_id
    string    域名ID。
  domain.domain_origin_host.origin_host_type
    string    回源host的类型,accelerate：选择加速域名作为回源host域名， customize：使用自定义的域名作为回源host域名。
  domain.domain_origin_host.customize_domain
    string    自定义回源host域名。
  domain.https_status
    integer    是否开启HTTPS加速。
    0：代表未开启HTTPS加速；
    1：代表开启HTTPS加速，且回源方式为协议跟随；
    2：代表开启HTTPS加速，且回源方式为HTTP；
    3：代表开启HTTPS加速，且回源方式为HTTPS。
  domain.create_time
    integer    域名创建时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domain.modify_time
    integer    域名修改时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domain.disabled
    integer    封禁状态（0代表未禁用；1代表禁用）。
  domain.locked
    integer    锁定状态（0代表未锁定；1代表锁定）。
  domain.auto_refresh_preheat
    integer    自动刷新预热（0代表关闭；1代表打开）。
  domain.service_area
    string    华为云CDN提供的加速服务范围，包含：mainland_china中国大陆、outside_mainland_china中国大陆境外、global全球。
  domain.range_status
    string    Range回源状态（off代表关闭 on代表开启）。
  domain.follow_status
    string    回源跟随状态（off代表关闭 on代表开启）。
  domain.origin_status
    string    是否暂停源站回源（off代表关闭 on代表开启）。
  domain.banned_reason
    string    域名禁用原因。
    1：该域名涉嫌违规内容（涉黄/涉赌/涉毒/涉政）已被禁用；
    2：该域名因备案失效已被禁用；
    3：该域名遭受攻击，已被禁用；
    150：该域名涉嫌违规内容涉黄已被禁用；
    151：该域名涉嫌违规内容涉政已被禁用；
    152：该域名涉嫌违规内容涉暴已被禁用；
    153：该域名涉嫌违规内容涉赌已被禁用。
  domain.locked_reason
    string    域名锁定原因（Changing the config, please wait）。
  domain.enterprise_project_id
    string    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，不传表示查询默认项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "DomainCommonRspExample": {
    "value": {
      "domain": {
        "auto_refresh_preheat": 0,
        "business_type": "web",
        "cname": "www.example1.example2.0002.example3.com.c.example4.com",
        "create_time": 1532403213673,
        "disabled": 0,
        "domain_name": "www.example1.example2.0002.example3.com",
        "domain_origin_host": {
          "customize_domain": "www.example1.example2.0002.example3.com",
          "domain_id": "ff80***********************c82722",
          "origin_host_type": "accelerate"
        },
        "domain_status": "configuring",
        "follow_status": "off",
        "https_status": 0,
        "id": "ff80808264c7*******fc82722",
        "locked": 0,
        "modify_time": 1532403782746,
        "origin_status": "on",
        "range_status": "off",
        "service_area": "mainland_china",
        "sources": [
          {
            "active_standby": 1,
            "domain_id": "ff80***********************c82722",
            "http_port": 80,
            "https_port": 443,
            "ip_or_domain": "0.0.0.0",
            "origin_type": "ipaddr"
          }
        ],
        "user_domain_id": "6e358a************a441"
      }
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
