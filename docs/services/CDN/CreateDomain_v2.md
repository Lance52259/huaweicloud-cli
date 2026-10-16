# CreateDomain

创建加速域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/domains`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CDN CreateDomain/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreateDomain/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain": {
      "business_type": "value",
      "domain_name": "value",
      "enterprise_project_id": "value",
      "service_area": "value",
      "sources": [
        {
          "active_standby": 1,
          "domain_id": "value",
          "enable_obs_web_hosting": 1,
          "http_port": 1,
          "https_port": 1,
          "ip_or_domain": "value",
          "obs_bucket_type": "value",
          "origin_type": "value"
        }
      ]
    }
  }
}
```

```bash
hcloud CDN CreateDomain/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
