# CreateDomain

创建加速域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/domains`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain.business_type
    required    string    body    域名业务类型，若为web，则表示类型为网页加速；若为download，则表示业务类型为文件下载加速；若为video，则表示业务类型为点播加速；若为wholeSite，则表示业务类型为全站加速。
  --domain.domain_name
    required    string    body    **参数解释：**
    需要添加到CDN控制台加速的域名
    > 添加泛域名后，该泛域名所有次级域名均默认接入CDN加速。
    
    **约束限制：**
    加速域名不允许重复添加
    **取值范围：**
    - 域名长度不能超过200个字符
    - 支持大小写字母、数字、"-"、"."，首尾字符不能是"-"或"."
    - 泛域名场景下支持"*"，且"*"必须为首字符
    - 域名单节点长度不超过63个字符，即：xxx.xxx.com中，xxx的字符数不超过63个字符
    
    **默认取值：**
    不涉及
  --domain.sources.[N].active_standby
    required    integer    body    主备状态，1代表主源站，0代表备源站。
  --domain.sources.[N].ip_or_domain
    required    string    body    源站IP（非内网IP）或者域名。
  --domain.sources.[N].origin_type
    required    string    body    源站类型取值：ipaddr：源站IP、 domain：源站域名、obs_bucket：OBS桶域名。
  --domain.enterprise_project_id
    optional    string    body    当用户开启企业项目功能时，该参数生效，表示添加加速域名到该企业项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --domain.service_area
    optional    string    body    域名服务范围，若为mainland_china，则表示服务范围为中国大陆；若为outside_mainland_china，则表示服务范围为中国大陆境外；若为global，则表示服务范围为全球。
  --domain.sources.[N].domain_id
    optional    string    body    加速域名id。
  --domain.sources.[N].enable_obs_web_hosting
    optional    integer    body    是否开启OBS静态网站托管(0表示关闭,1表示则为开启)，源站类型为obs_bucket时传递。
  --domain.sources.[N].http_port
    optional    integer    body    HTTP端口，默认80,端口取值取值范围1-65535。
  --domain.sources.[N].https_port
    optional    integer    body    HTTPS端口，默认443,端口取值取值范围1-65535。
  --domain.sources.[N].obs_bucket_type
    optional    string    body    OBS桶类型，源站类型是“OBS桶域名”时需要传该参数，不传默认为“public”。
      - private: 私有桶（除桶ACL授权外的其他用户无桶的访问权限）。
      - public: 公有桶（任何用户都可以对桶内对象进行读操作）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN CreateDomain/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreateDomain/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain": {
      "business_type": "web",
      "domain_name": "www.example2.com",
      "enterprise_project_id": "string",
      "service_area": "mainland_china",
      "sources": [
        {
          "active_standby": 1,
          "domain_id": "ab1234a*********************g56",
          "enable_obs_web_hosting": 0,
          "http_port": 0,
          "https_port": 0,
          "ip_or_domain": "10.62.53.75",
          "obs_bucket_type": "string",
          "origin_type": "ipaddr"
        }
      ]
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN CreateDomain/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    域名业务类型：
    - web:网站加速；
    - download:文件下载加速；
    - video:点播加速；
    - wholeSite:全站加速。
  domain.service_area
    string    域名服务范围，若为mainland_china，则表示服务范围为中国大陆；若为outside_mainland_china，则表示服务范围为中国大陆境外；若为global，则表示服务范围为全球。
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
    string    源站类型取值：ipaddr：源站IP、 domain：源站域名、obs_bucket：OBS桶域名。
  domain.sources.[N].obs_bucket_type
    string    OBS桶类型。
      - private: 私有桶（除桶ACL授权外的其他用户无桶的访问权限）。
      - public: 公有桶（任何用户都可以对桶内对象进行读操作）。
  domain.sources.[N].active_standby
    integer    主备状态，1代表主源站，0代表备源站。
  domain.sources.[N].enable_obs_web_hosting
    integer    是否开启OBS静态网站托管(0表示关闭,1表示则为开启)，源站类型为obs_bucket时传递。
  domain.domain_origin_host.domain_id
    string    域名ID。
  domain.domain_origin_host.origin_host_type
    string    回源host的类型,accelerate：选择加速域名作为回源host域名， customize：使用自定义的域名作为回源host域名。
  domain.domain_origin_host.customize_domain
    string    自定义回源host域名。
  domain.https_status
    integer    是否开启HTTPS加速。取值意义：
    - 0：未开启
    - 1：开启
  domain.create_time
    integer    域名创建时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domain.modify_time
    integer    域名修改时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  domain.disabled
    integer    封禁状态（0代表未禁用；1代表禁用）。
  domain.locked
    integer    锁定状态（0代表未锁定；1代表锁定）。
  domain.range_status
    string    range状态。取值意义：
    - on：开启
    - off：关闭
  domain.follow_status
    string    follow302状态。取值意义：
    - on：开启
    - off：关闭
  domain.origin_status
    string    是否暂停源站回。取值意义：
    - on：开启
    - off：关闭
  domain.auto_refresh_preheat
    integer    自动刷新预热（0代表关闭；1代表打开）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": {
    "auto_refresh_preheat": 0,
    "business_type": "web",
    "cname": "example1.example2.example3.com.c.example4.com",
    "create_time": 1513152634467,
    "disabled": 0,
    "domain_name": "example11.example2.example3.com",
    "domain_origin_host": {
      "customize_domain": "example5.example6.com",
      "domain_id": "ff80*************************07b",
      "origin_host_type": "customize"
    },
    "domain_status": "configuring",
    "follow_status": "off",
    "https_status": 0,
    "id": "ff80*************************07b",
    "locked": 0,
    "modify_time": 1513152634467,
    "origin_status": "on",
    "range_status": "off",
    "service_area": "mainland_china",
    "sources": [
      {
        "active_standby": 1,
        "domain_id": "ff80*************************07b",
        "ip_or_domain": "0.0.0.0",
        "origin_type": "ipaddr"
      }
    ],
    "user_domain_id": "38***********************5024dcb"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
