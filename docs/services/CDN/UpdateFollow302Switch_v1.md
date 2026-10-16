# UpdateFollow302Switch

开启此项配置后，当CDN节点回源请求源站返回301/302状态码时，CDN节点会先跳转到301/302对应地址获取资源并缓存后再返回给用户。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/follow302-switch`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    加速域名id。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --follow302_status
    required    string    body    follow302状态，off：关闭，on：开启。
```

## 请求示例

```bash
hcloud CDN UpdateFollow302Switch/v1 --cli-profile=profileName --domain_id=value --follow302_status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  follow_status.domain_id
    string    加速域名id。
  follow_status.follow_status
    string    follow302状态，off：关闭，on：开启。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "follow_status": {
    "domain_id": "ff1a*********************00ea",
    "follow_status": "off"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
