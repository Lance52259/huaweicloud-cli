# DeleteDomain

删除加速域名。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`DELETE /v1.0/cdn/domains/{{domain_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    加速域名ID。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
```

## 请求示例

```bash
hcloud CDN DeleteDomain/v2 --cli-profile=profileName --domain_id=value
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
    "cname": "example1.example2.com.c.example3.com",
    "create_time": 1532405584521,
    "disabled": 0,
    "domain_name": "example1.example2.com",
    "domain_origin_host": {
      "customize_domain": "example1.example2.com",
      "domain_id": "ff80808***********************07d",
      "origin_host_type": "accelerate"
    },
    "domain_status": "deleting",
    "follow_status": "off",
    "https_status": 2,
    "id": "ff80808***********************07d",
    "locked": 0,
    "modify_time": 1532406543021,
    "origin_status": "on",
    "range_status": "off",
    "service_area": "mainland_china",
    "sources": [
      {
        "active_standby": 1,
        "domain_id": "ff80808***********************07d",
        "http_port": 80,
        "https_port": 443,
        "ip_or_domain": "0.0.0.0",
        "origin_type": "ipaddr"
      }
    ],
    "user_domain_id": "6e3********************************441"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
