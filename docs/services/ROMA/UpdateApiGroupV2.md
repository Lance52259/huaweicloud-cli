# UpdateApiGroupV2

修改API分组属性。其中name和remark可修改，其他属性不可修改。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/api-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    分组的编号
  --instance_id
    required    string    path    实例ID
  --name
    required    string    body    API分组的名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头，3-255个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --remark
    optional    string    body    API分组描述。
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

1. 执行 `hcloud ROMA UpdateApiGroupV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateApiGroupV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "remark": "value"
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA UpdateApiGroupV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    编号
  name
    string    API分组名称
  status
    integer    状态
      - 1： 有效
      - 2:  锁定
  sl_domain
    string    系统默认分配的子域名
  register_time
    string    创建时间
  update_time
    string    最近修改时间
  on_sell_status
    integer    是否已上架云市场：
    - 1：已上架
    - 2：未上架
    - 3：审核中
    
    [ROMA Connect](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)[ROMA Site](tag:Site)暂未对接云市场，此字段默认返回2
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
    string    SSL证书编号
  url_domains.[N].ssl_name
    string    SSL证书名称
  url_domains.[N].min_ssl_version
    string    最小ssl协议版本号。支持TLSv1.1或TLSv1.2
  url_domains.[N].verified_client_certificate_enabled
    boolean    是否开启客户端证书校验。只有绑定证书时，该参数才生效。当绑定证书存在trusted_root_ca时，默认开启；当绑定证书不存在trusted_root_ca时，默认关闭。
  url_domains.[N].is_has_trusted_root_ca
    boolean    是否存在信任的根证书CA。当绑定证书存在trusted_root_ca时为true。
    
    [暂不支持](tag:hcs;fcs;g42;Site)
  url_domains.[N].ssl_infos.[N].ssl_id
    string    SSL证书编号
  url_domains.[N].ssl_infos.[N].ssl_name
    string    SSL证书名称
  url_domains.[N].ssl_infos.[N].algorithm_type
    string    证书算法类型：
    - RSA
    - ECC
    - SM2
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  url_domains.[N].ssl_infos.[N].type
    string    证书可见范围：
    - instance：当前实例
    - global：全局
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
    string    分组版本
    
    - V1：全局分组
    - V2：应用级分组
  roma_app_id
    string    分组归属的集成应用编号。
    
    分组版本V2时必填。
  roma_app_name
    string    分组归属的集成应用名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "is_default": 2,
  "name": "api_group_001",
  "on_sell_status": 2,
  "register_time": "2020-07-31T06:55:55Z",
  "remark": "group1",
  "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
  "sl_domains": [
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
  ],
  "status": 1,
  "update_time": "2020-07-31T06:55:55Z.866474185Z",
  "version": "V1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3001",
  "error_msg": "API group c77f5e81d9cb4424bf704ef2b0ac7600 does not exist"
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
