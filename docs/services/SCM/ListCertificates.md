# ListCertificates

根据证书名称或绑定域名查询证书列表。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`GET /v3/scm/certificates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --content
    optional    string    query    证书名称、域名搜索关键词
  --deploy_support
    optional    boolean    query    是否仅筛选支持部署的证书。
  --enterprise_project_id
    optional    string    query    企业多项目ID。用户未开通企业多项目时，不需要输入该字段。 用户开通企业多项目时，查询资源可以输入该字段。 若用户不输入该字段，默认查询租户所有有权限的企业多项目下的资源。 此时“enterprise_project_id”取值为“all”。 若用户输入该字段，取值满足以下任一条件。
    - 取值为“all”
    - 取值为“0”
    - 满足正则匹配：“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
  --expired_days_since
    optional    integer    query    证书在有效期内及最多过期xx天。
  --limit
    optional    integer    query    每页条目数量，取值如下：
    - 10：每页显示10条证书信息。
    - 20：每页显示20条证书信息。
    - 50：每页显示50条证书信息。
  --offset
    optional    integer    query    偏移量。
  --owned_by_self
    optional    boolean    query    过滤资源是否属于当前租户，取值如下：
    - true：只查属于当前租户的资源，不包括共享资源。
    - false：查询当前租户及共享给该租户的资源。
  --sort_dir
    optional    string    query    排序方式。根据排序参数sort_key进行排序，取值如下：
    - ASC：升序。
    - DESC：降序。
  --sort_key
    optional    string    query    排序依据参数，取值如下：
    - certExpiredTime：证书到期时间。
    - certStatus：证书状态。
    - certUpdateTime：证书更新时间。
  --status
    optional    string    query    证书状态，取值如下：
    - ALL：所有证书状态。
    - PAID：证书已支付，待申请证书。
    - ISSUED：证书已签发。
    - CHECKING：证书申请审核中。
    - CANCELCHECKING：取消证书申请审核中。
    - UNPASSED：证书申请未通过。
    - EXPIRED：证书已过期。
    - REVOKING：证书吊销申请审核中。
    - REVOKED：证书已吊销。
    - UPLOAD：证书托管中。
    - CHECKING_ORG：待完成企业资格认证。
    - ISSUING：证书待签发。
    - SUPPLEMENTCHECKING：多域名证书新增附加域名审核中。
```

## 请求示例

1. 执行 `hcloud SCM ListCertificates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM ListCertificates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "content": "value",
    "deploy_support": true,
    "enterprise_project_id": "value",
    "expired_days_since": 1,
    "limit": 1,
    "offset": 1,
    "owned_by_self": true,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud SCM ListCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificates.[N].id
    string    证书id。
  certificates.[N].name
    string    证书名称。
  certificates.[N].domain
    string    证书绑定的域名。
  certificates.[N].sans
    string    多域名证书绑定的附加域名。
  certificates.[N].signature_algorithm
    string    签名算法。
  certificates.[N].deploy_support
    boolean    是否支持部署。
  certificates.[N].type
    string    证书类型。取值如下：
    DV_SSL_CERT、DV_SSL_CERT_BASIC、EV_SSL_CERT、
    EV_SSL_CERT_PRO、OV_SSL_CERT、OV_SSL_CERT_PRO
  certificates.[N].brand
    string    证书品牌。取值如下：GLOBALSIGN、SYMANTEC、GEOTRUST、CFCA
  certificates.[N].expire_time
    string    证书过期时间。
  certificates.[N].domain_type
    string    域名类型。取值如下：
    - SINGLE_DOMAIN：单域名
    - WILDCARD：通配符
    - MULTI_DOMAIN：多域名
  certificates.[N].validity_period
    integer    证书有效期，按月为单位。[云证书管理服务提供了一种购买多年有效期证书的解决方案，这种多年有效期证书生效方式为多张有效期为1年的SSL证书叠加生效，例如：有效期为“3年”的证书实际包含3张有效期为1年且规格相同的SSL证书，在第一张证书到期前30天，系统自动以第一张证书的信息申请第二张证书，在第二张证书到期前30天，系统自动以第一张证书的信息申请第三张证书。](tag:hws)
  certificates.[N].status
    string    证书状态，取值如下：
    - PAID：证书已支付；待申请证书。
    - ISSUED：证书已签发。
    - CHECKING：证书申请审核中。
    - CANCELCHECKING：取消证书申请审核中。
    - UNPASSED：证书申请未通过。
    - EXPIRED：证书已过期。
    - REVOKING：证书吊销申请审核中。
    - CANCLEREVOKING：证书取消吊销申请审核中。
    - REVOKED：证书已吊销。
    - UPLOAD：证书托管中。
    - SUPPLEMENTCHECKING：多域名证书新增附加域名审核中。
    - CANCELSUPPLEMENTING：取消新增附加域名审核中。
  certificates.[N].domain_count
    integer    证书可绑定域名个数。
  certificates.[N].wildcard_count
    integer    证书可绑定泛域名个数。
  certificates.[N].description
    string    证书描述。
  certificates.[N].domain_id
    string    账号ID。
  certificates.[N].enterprise_project_id
    string    企业项目ID，默认为“0”。
    对于开通企业项目的用户，表示资源处于默认企业项目下。
    对于未开通企业项目的用户，表示资源未处于企业项目下。
  total_count
    integer    证书数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificates": [
    {
      "brand": "GEOTRUST",
      "deploy_support": true,
      "description": null,
      "domain": "www.zx.com",
      "domain_count": 2,
      "domain_type": "MULTI_DOMAIN",
      "expire_time": "2021-05-27 16:46:25.0",
      "id": "scs1554192131150",
      "name": "test",
      "sans": "a.zx.com;b.zx.com",
      "signature_algorithm": "SHA256WITHRSA",
      "status": "ISSUED",
      "type": "OV_SSL_CERT",
      "validity_period": 12,
      "wildcard_count": 0
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
