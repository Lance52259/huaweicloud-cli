# ListDomains

查询加速域名信息

- 云服务：CDN（CDN）
- 接口版本：v1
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
    optional    boolean    query    精准匹配 on：开启 off：关闭。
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
    optional    boolean    query    展示标签标识 true：不展示 false：展示。
```

## 请求示例

1. 执行 `hcloud CDN ListDomains/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListDomains/v1 --skeleton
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
hcloud CDN ListDomains/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条数。
  domains.[N].id
    string    加速域名ID。
  domains.[N].domain_name
    string    加速域名。
  domains.[N].business_type
    string    域名业务类型，若为web，则表示类型为网站加速；若为download，则表示业务类型为文件下载加速；若为video，则表示业务类型为点播加速；若为wholeSite，则表示类型为全站加速。
  domains.[N].user_domain_id
    string    域名所属用户的domain_id。
  domains.[N].domain_status
    string    加速域名状态。取值意义：
    - online表示“已开启”
    - offline表示“已停用”
    - configuring表示“配置中”
    - configure_failed表示“配置失败”
    - checking表示“审核中”
    - check_failed表示“审核未通过”
    - deleting表示“删除中”。
  domains.[N].cname
    string    加速域名对应的CNAME。
  domains.[N].sources.[N].domain_id
    string    加速域名id。
  domains.[N].sources.[N].origin_type
    string    源站类型取值：ipaddr：源站IP、 domain：源站域名、obs_bucket：OBS桶域名。源站为ipaddr时，仅支持IPv4，如需传入多个源站IP，以多个源站对象传入，除IP其他参数请保持一致，主源站最多支持50个源站IP对象，备源站最多支持50个源站IP对象；源站为domain时，仅支持1个源站对象。不支持IP源站和域名源站混用。
  domains.[N].sources.[N].ip_or_domain
    string    源站IP（非内网IP）或者域名。
  domains.[N].sources.[N].active_standby
    integer    主备状态，1代表主源站，0代表备源站。
  domains.[N].sources.[N].enable_obs_web_hosting
    integer    是否开启Obs静态网站托管(0表示关闭,1表示则为开启)，源站类型为obs_bucket时传递。
  domains.[N].domain_origin_host.domain_id
    string    域名ID。
  domains.[N].domain_origin_host.origin_host_type
    string    回源host的类型,accelerate：选择加速域名作为回源host域名,customize：使用自定义的域名作为回源host域名。
  domains.[N].domain_origin_host.customize_domain
    string    自定义回源host域名。
  domains.[N].https_status
    integer    是否开启HTTPS加速。
  domains.[N].create_time
    integer    域名创建时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domains.[N].modify_time
    integer    域名修改时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domains.[N].disabled
    integer    封禁状态（0代表未禁用；1代表禁用）。
  domains.[N].locked
    integer    锁定状态（0代表未锁定；1代表锁定）。
  domains.[N].auto_refresh_preheat
    integer    自动刷新预热（0代表关闭；1代表打开）。
  domains.[N].service_area
    string    华为云CDN提供的加速服务范围，包含：mainland_china中国大陆、outside_mainland_china中国大陆境外、global全球。
  domains.[N].range_status
    string    Range回源状态。
  domains.[N].follow_status
    string    回源跟随状态。
  domains.[N].origin_status
    string    是否暂停源站回源（off代表关闭 on代表开启）。。
  domains.[N].banned_reason
    string    域名禁用原因。
  domains.[N].locked_reason
    string    域名锁定原因。
  domains.[N].enterprise_project_id
    string    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，不传表示查询默认项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  domains.[N].tags.[N].key
    string    资源标签key。
  domains.[N].tags.[N].value
    string    资源标签value值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domains": [
    {
      "auto_refresh_preheat": 0,
      "business_type": "web",
      "cname": "www.example.com.c.test.com",
      "create_time": 1516861994806,
      "disabled": 0,
      "domain_name": "www.example.com",
      "domain_origin_host": {
        "customize_domain": "www.xxxx.com",
        "domain_id": "ab1234a*********************g56",
        "origin_host_type": "customize"
      },
      "domain_status": "online",
      "follow_status": "off",
      "https_status": 0,
      "id": "ab1234a*********************g56",
      "locked": 0,
      "modify_time": 1532405346365,
      "origin_status": "on",
      "range_status": "off",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "ip_or_domain": "1.2.3.4",
          "origin_type": "ipaddr"
        }
      ],
      "user_domain_id": "1e234********************441"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
