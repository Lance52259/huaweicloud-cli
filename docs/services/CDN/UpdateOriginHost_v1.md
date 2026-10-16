# UpdateOriginHost

修改回源HOST。回源HOST是CDN节点在回源过程中，在源站访问的站点域名，即http请求头中的host信息。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/originhost`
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
  --origin_host.origin_host_type
    required    string    body    accelerate：选择加速域名作为回源host域名； customize：使用自定义的域名作为回源host域名；
  --origin_host.customize_domain
    optional    string    body    自定义回源域名，origin_host_type为 customize时传入该参数。
```

## 请求示例

1. 执行 `hcloud CDN UpdateOriginHost/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateOriginHost/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "origin_host": {
      "customize_domain": "value",
      "origin_host_type": "value"
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CDN UpdateOriginHost/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  origin_host.domain_id
    string    域名ID。
  origin_host.origin_host_type
    string    回源host的类型,accelerate：选择加速域名作为回源host域名,customize：使用自定义的域名作为回源host域名。
  origin_host.customize_domain
    string    自定义回源host域名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "origin_host": {
    "customize_domain": "www.example1.com",
    "domain_id": "ff80*************************d71",
    "origin_host_type": "customize"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
