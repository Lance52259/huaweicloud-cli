# ShowResponseHeader

列举header所有配置。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/domains/{{domain_id}}/response-header`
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
hcloud CDN ShowResponseHeader/v1 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  headers.Content-Disposition
    string    指示回复的内容该以何种形式展示
  headers.Content-Language
    string    说明访问者希望采用的语言或语言组合
  headers.Access-Control-Allow-Origin
    string    指定了该响应的资源是否被允许与给定的origin共享
  headers.Access-Control-Allow-Methods
    string    明确了客户端所要访问的资源允许使用的方法或方法列表
  headers.Access-Control-Max-Age
    string    Access-Control-Allow-Methods 和Access-Control-Allow-Headers 提供的信息可以被缓存多久
  headers.Access-Control-Expose-Headers
    string    列出了哪些首部可以作为响应的一部分暴露给外部
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "headers": {
    "Access-Control-Max-Age": "86400",
    "Content-Disposition": "test.xml",
    "Content-Language": "en-US"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
