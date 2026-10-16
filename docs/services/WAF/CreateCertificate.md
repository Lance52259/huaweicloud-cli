# CreateCertificate

创建证书

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/certificate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    
    **默认取值：**
    0
  --verify_cert_key
    optional    boolean    query    是否验证证书和私钥，true为验证，false为不验证
  --content
    required    string    body    证书文件，仅支持PEM格式的证书和私钥文件，且文件中的换行符应以\n替换，如请求示例所示
  --key
    required    string    body    证书私钥，仅支持PEM格式的证书和私钥文件，且文件中的换行符应以\n替换，如请求示例所示
  --name
    required    string    body    证书名称，证书名称只能由数字、字母、中划线、下划线和英文句点组成，长度不能超过256位字符
```

## 请求示例

1. 执行 `hcloud WAF CreateCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreateCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": "value",
    "key": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "verify_cert_key": true
  }
}
```

```bash
hcloud WAF CreateCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    证书ID
  name
    string    证书名
  content
    string    证书文件，PEM编码
  key
    string    证书私钥，PEM编码
  expire_time
    integer    证书过期时间戳
  exp_status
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
  timestamp
    integer    证书上传时间戳
  bind_host.[N].id
    string    域名ID
  bind_host.[N].hostname
    string    域名
  bind_host.[N].waf_type
    string    域名对应模式：cloud（云模式）/premium（独享模式）
  bind_host.[N].mode
    string    仅独享模式涉及特殊域名模式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "expire_time": 1682394560000,
  "id": "64af92e2087d49cbabc233e9bdc761b7",
  "name": "testly",
  "timestamp": 1658994431596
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
