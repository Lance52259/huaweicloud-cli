# EnableDomain

启用加速域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/enable`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
