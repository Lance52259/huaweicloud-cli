# UpdateBlackWhiteList

设置域名的IP黑白名单。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/ip-acl`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    需要设置IP黑白名单的域名id。获取方法请参见查询加速域名。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --type
    required    integer    body    IP黑白名单类型（0：关闭IP黑白名单功能，1：黑名单，2：白名单）。
  --ip_list.[N]
    optional    array<string>    body    IP黑白名单列表。
```

## 请求示例

1. 执行 `hcloud CDN UpdateBlackWhiteList/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateBlackWhiteList/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ip_list": [
      {}
    ],
    "type": 1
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
hcloud CDN UpdateBlackWhiteList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码，200：成功，400，失败。
  result
    string    响应结果。
  data
    object    响应体返回内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "success",
  "data": {},
  "result": "operate success!"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
