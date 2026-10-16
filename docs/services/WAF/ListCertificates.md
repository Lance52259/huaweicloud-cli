# ListCertificates

查询证书列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/certificate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
  --exp_status
    optional    integer    query    **参数解释：**
    证书过期状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0:未过期
     - 1:已过期
     - 2:即将过期（证书将在一个月内过期）
    
    **默认取值：**
    不涉及
  --host
    optional    boolean    query    是否获取证书关联的域名，默认为false 
     -true:获取已关联域名的证书 
     -false:获取未关联域名的证书
  --name
    optional    string    query    证书名称
  --page
    optional    integer    query    分页查询时，返回第几页数据。默认值为1，表示返回第1页数据。
  --pagesize
    optional    integer    query    分页查询时，每页包含多少条结果。范围1-100，默认值为10，表示每页包含10条结果。
  --query_scm
    optional    boolean    query    查询结果的证书来源服务是否包括SCM服务，值为true或者false。
```

## 请求示例

1. 执行 `hcloud WAF ListCertificates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListCertificates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "exp_status": 1,
    "host": true,
    "name": "value",
    "page": 1,
    "pagesize": 1,
    "query_scm": true
  }
}
```

```bash
hcloud WAF ListCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    string    证书id
  items.[N].name
    string    证书名
  items.[N].expire_time
    integer    证书过期时间戳
  items.[N].exp_status
    integer    **参数解释：**
    证书过期状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0:未过期
     - 1:已过期
     - 2:即将过期（证书将在一个月内过期）
    
    **默认取值：**
    不涉及
  items.[N].timestamp
    integer    证书上传时间戳
  items.[N].bind_host.[N].id
    string    域名ID
  items.[N].bind_host.[N].hostname
    string    域名
  items.[N].bind_host.[N].waf_type
    string    域名对应模式：cloud（云模式）/premium（独享模式）
  items.[N].bind_host.[N].mode
    string    仅独享模式涉及特殊域名模式
  total
    integer    证书总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "bind_host": [],
      "exp_status": 2,
      "expire_time": 1650794100000,
      "id": "dc443ca4f29c4f7e8d4adaf485be317b",
      "name": "demo",
      "timestamp": 1643181401751
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
