# CreateApiGroupV2

API分组是API的管理单元，一个API分组等同于一个服务入口，创建API分组时，返回一个子域名作为访问入口。建议一个API分组下的API具有一定的相关性。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --name
    required    string    body    API分组的名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头，3-255个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --remark
    optional    string    body    API分组描述。
    > 中文字符必须为UTF-8或者unicode编码。
  --roma_app_id
    optional    string    body    分组归属的集成应用编号。
    
    分组版本V2时必填。
    
    暂不支持
  --version
    optional    string    body    分组版本。
    - V1：全局分组。
    - V2：应用级分组。
    暂不支持。
```

## 请求示例

1. 执行 `hcloud APIG CreateApiGroupV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateApiGroupV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "remark": "value",
    "roma_app_id": "value",
    "version": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG CreateApiGroupV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    编号
  name
    string    API分组名称
  status
    integer    状态
      - 1： 有效
  sl_domain
    string    系统默认分配的子域名
  register_time
    string    创建时间
  update_time
    string    最近修改时间
  on_sell_status
    integer    是否已上架云商店：
    - 1：已上架
    - 2：未上架
    - 3：审核中
    
    [暂不支持](tag:cmcc,ctc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,hws_hk,srg,ax)
  url_domains.[N].id
    string    域名编号
  url_domains.[N].domain
    string    访问域名
  url_domains.[N].cname_status
    integer    域名cname状态：
    - 1：未解析
    - 2：解析中
    - 3：解析成功
    - 4：解析失败
  url_domains.[N].ssl_id
    string    SSL证书编号。当绑定的证书有RSA类型时，该字段有值，且展示对应RSA证书的编号。
  url_domains.[N].ssl_name
    string    SSL证书名称。当绑定的证书有RSA类型时，该字段有值，且展示对应RSA证书的名称。
  url_domains.[N].min_ssl_version
    string    最小ssl协议版本号。支持TLSv1.1或TLSv1.2
  url_domains.[N].verified_client_certificate_enabled
    boolean    是否开启客户端证书校验。只有绑定证书时，该参数才生效。当绑定证书存在trusted_root_ca时，默认开启；当绑定证书不存在trusted_root_ca时，默认关闭。
  url_domains.[N].is_has_trusted_root_ca
    boolean    是否存在信任的根证书CA。只有当域名绑定的所有证书都存在信任的根证书CA时为true。
  url_domains.[N].ingress_http_port
    integer    访问该域名绑定的http协议入方向端口，-1表示无端口且协议不支持，可使用80默认端口，其他有效端口允许的取值范围为1024~49151，需为实例已开放的HTTP协议的自定义入方向端口。
    
    当创建域名时，该参数未填表示用默认80端口；如果填写该参数，则必须同时填写https_port；如果要http_port和https_port同时使用默认端口，则两个参数都不填。
    
    当修改域名时，该参数未填表示不修改该端口。
  url_domains.[N].ingress_https_port
    integer    访问该域名绑定的https协议入方向端口，-1表示无端口且协议不支持，可使用443默认端口，其他有效端口允许的取值范围为1024~49151，需为实例已开放的HTTPS协议的自定义入方向端口。
    
    当创建域名时，该参数未填表示用默认443端口；如果填写该参数，则必须同时填写http_port；如果要http_port和https_port同时使用默认端口，则两个参数都不填。
    
    当修改域名时，该参数未填表示不修改该端口。
  url_domains.[N].ssl_infos.[N].ssl_id
    string    SSL证书编号。
  url_domains.[N].ssl_infos.[N].ssl_name
    string    SSL证书名称。
  url_domains.[N].ssl_infos.[N].algorithm_type
    string    证书算法类型：
    - RSA
    - ECC
    - SM2
  url_domains.[N].ssl_infos.[N].type
    integer    证书可见范围：
    - 1: 当前实例
    - 2: 全局
  url_domains.[N].ssl_infos.[N].is_has_trusted_root_ca
    boolean    是否存在信任的根证书CA。当绑定证书存在trusted_root_ca时为true。
  sl_domain_access_enabled
    boolean    调试域名是否可以访问，true表示可以访问，false表示禁止访问
  sl_domains.[N]
    array<string>    系统默认分配的子域名列表
  remark
    string    描述
  call_limits
    integer    流控时长内分组下的API的总访问次数限制，默认不限，请根据服务的负载能力自行设置
    
    暂不支持
  time_interval
    integer    流控时长
    
    暂不支持
  time_unit
    string    流控的时间单位
    
    暂不支持
  is_default
    integer    是否为默认分组
  version
    string    分组版本。
    - V1：全局分组。
    - V2：应用级分组。
    暂不支持。
  roma_app_id
    string    分组归属的集成应用编号。
    
    分组版本V2时必填。
    
    暂不支持
  roma_app_name
    string    分组归属的集成应用名称
    
    暂不支持
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "is_default": 2,
  "name": "api_group_001",
  "on_sell_status": 2,
  "register_time": "2020-07-31T06:55:55.383169068Z",
  "remark": "API group 1",
  "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
  "sl_domain_access_enabled": true,
  "sl_domains": [
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
  ],
  "status": 1,
  "update_time": "2020-07-31T06:55:55.383169299Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
