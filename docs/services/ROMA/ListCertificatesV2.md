# ListCertificatesV2

获取SSL证书列表。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    query    证书所属实例ID
  --algorithm_type
    optional    string    query    证书算法类型：
    - RSA
    - ECC
    - SM2
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  --common_name
    optional    string    query    证书域名
  --limit
    optional    integer    query    每页显示的条目数量
  --name
    optional    string    query    证书名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --signature_algorithm
    optional    string    query    证书签名算法
  --type
    optional    string    query    证书可见范围
```

## 请求示例

1. 执行 `hcloud ROMA ListCertificatesV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListCertificatesV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_type": "value",
    "common_name": "value",
    "instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "signature_algorithm": "value",
    "type": "value"
  }
}
```

```bash
hcloud ROMA ListCertificatesV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  certs.[N].id
    string    证书ID
  certs.[N].name
    string    证书名称
  certs.[N].type
    string    证书类型
    
    - global：全局证书
    - instance：实例证书
  certs.[N].instance_id
    string    实例编码
    
    - `type`为`global`时，缺省为common
    - `type`为`instance`时，为实例编码
  certs.[N].project_id
    string    租户项目编号
  certs.[N].common_name
    string    域名
  certs.[N].san.[N]
    array<string>    san扩展域名
  certs.[N].not_after
    string    有效期到
  certs.[N].signature_algorithm
    string    签名算法
  certs.[N].create_time
    string    创建时间
  certs.[N].update_time
    string    更新时间
  certs.[N].algorithm_type
    string    证书算法类型：
    - RSA
    - ECC
    - SM2
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  certs.[N].is_has_trusted_root_ca
    boolean    是否存在信任的根证书CA。当绑定证书存在trusted_root_ca时为true。
    
    [暂不支持](tag:fcs;hcs;g42;Site)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certs": [
    {
      "algorithm_type": "RSA",
      "common_name": "apigtest.xxx.com",
      "create_time": "2021-08-26T07:27:06.304004Z",
      "id": "a27be832f2e9441c8127fe48e3b5ac67",
      "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
      "name": "cert_demo",
      "not_after": "2021-04-26T09:03:30Z",
      "project_id": "73d69ae0cfcf460190522d06b60f05ad",
      "san": [
        "apigtest.xxx.com",
        "*.san.com"
      ],
      "signature_algorithm": "SHA256-RSA",
      "type": "instance",
      "update_time": "2021-08-26T07:27:06.304004Z"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:dict_name. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
