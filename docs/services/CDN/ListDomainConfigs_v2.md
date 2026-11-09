# ListDomainConfigs

查询加速域名的基础信息，包含cname状态、加速域名是否支持复制配置。
- 单租户调用频率：5次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/domains`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --item
    required    string    query    **参数解释：**
    查询数据类型
    **约束限制：**
    不涉及
    **取值范围：**
    - cname_status: 域名cname状态
    - copy: 查询账号下哪些加速域名支持复制配置
    
    **默认取值：**
    不涉及
  --domain_names
    optional    string    query    **参数解释：**
    加速域名
     - 多个域名使用英文半角逗号分隔
     - 当查询cname状态时，该参数必传
    
    **约束限制：**
    仅支持查询已经在CDN添加成功的域名
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    企业项目id。您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id
    **约束限制：**
    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CDN ListDomainConfigs/v2 --cli-profile=profileName --item=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cname_status.[N].status
    integer    域名cname状态
  cname_status.[N].domain_name
    string    加速域名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cname_status": [
    {
      "domain_name": "www.example.com",
      "status": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
