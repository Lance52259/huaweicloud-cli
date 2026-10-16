# ShowBlackWhiteList

查询域名已经设置的IP黑白名单。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/domains/{{domain_id}}/ip-acl`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    需要查询IP黑白名单的域名id。获取方法请参见查询加速域名。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
```

## 请求示例

```bash
hcloud CDN ShowBlackWhiteList/v1 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  type
    integer    IP黑白名单类型（0：关闭IP黑白名单功能，1：黑名单，2：白名单）。
  ip_list.[N]
    array<string>    IP黑白名单列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ip_list": [
    "10.23.3.3",
    "10.12.3.0/24"
  ],
  "type": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
