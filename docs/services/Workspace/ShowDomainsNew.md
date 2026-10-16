# ShowDomainsNew

查询域控的配置信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/domains`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_type
    optional    string    query    认证类型。 - OPEN_API：UOS域控。
```

## 请求示例

```bash
hcloud Workspace ShowDomainsNew --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uos_domain_list.[N].auth_config_id
    string    认证配置id。
  uos_domain_list.[N].id
    string    域控id。
  uos_domain_list.[N].type
    string    域类型
    KERBEROS：对接AD
    OPEN_API：使用OPEN_API的方式对接统信域控
  uos_domain_list.[N].domain_name
    string    统信域控名称。
  uos_domain_list.[N].username
    string    域管理员。
  uos_domain_list.[N].main_dc_address
    string    域管平台地址。
  uos_domain_list.[N].open_interface_address
    string    域管开放接口地址。
  uos_domain_list.[N].open_interface_domain_name
    string    域管开放接口域名。
  uos_domain_list.[N].internal_service_address
    string    域管内部服务地址。
  uos_domain_list.[N].app_cert_id
    string    客户端证书公钥id。
  uos_domain_list.[N].app_cert_start_time
    string    客户端证书公钥有效期起始时间。
  uos_domain_list.[N].app_cert_end_time
    string    客户端证书公钥有效期结束时间。
  uos_domain_list.[N].openapi_ca_cert_id
    string    服务端CA id。
  uos_domain_list.[N].openapi_ca_cert_start_time
    string    服务端CA有效期起始时间。
  uos_domain_list.[N].openapi_ca_cert_end_time
    string    服务端CA有效期结束时间。
  domain_infos.[N].id
    string    域id。
  domain_infos.[N].domain_type
    string    域类型。
    - LITE_AS：本地认证。
    - LOCAL_AD：本地AD。
    说明：域类型为“LOCAL_AD”时，请确保所选VPC网络与AD所属网络可连通。
  domain_infos.[N].domain_name
    string    域名称。域类型为LOCAL_AD时需要配置。
    域名必须为AD服务器上已经存在的域名，且长度不超过55。
  domain_infos.[N].domain_admin_account
    string    域管理员账号。域类型为LOCAL_AD时需要配置。
    必须为AD服务器上已经存在的域管理员账号。
  domain_infos.[N].domain_password
    string    域管理员账号密码。域类型为LOCAL_AD时需要配置。
  domain_infos.[N].active_domain_ip
    string    主域控制器IP地址。域类型为LOCAL_AD时需要配置。
  domain_infos.[N].active_domain_name
    string    主域控制器名称。域类型为LOCAL_AD时需要配置。
  domain_infos.[N].standby_domain_ip
    string    备域控制器IP地址。域类型为LOCAL_AD时且配置备节点时需要配置。
  domain_infos.[N].standby_domain_name
    string    备域控制器名称。域类型为LOCAL_AD时且配置备节点时需要配置。
  domain_infos.[N].active_dns_ip
    string    主DNS IP地址。域类型为LOCAL_AD时需要配置。
  domain_infos.[N].standby_dns_ip
    string    备DNS IP地址。域类型为LOCAL_AD时且配置备节点时需要配置。
  domain_infos.[N].delete_computer_object
    integer    是否在删除桌面的同时删除AD上对应的计算机对象，0代表不删除，1代表删除。
  domain_infos.[N].use_ldaps
    boolean    是否开启LDAPS。
  domain_infos.[N].tls_config.cert_pem
    string    pem内容, 有则更新，无则上传。查询不返回。
  domain_infos.[N].tls_config.cert_start_time
    string    证书生效开始时间，时间参考样例 2022-01-25T09:24:27。
  domain_infos.[N].tls_config.cert_end_time
    string    证书生效截止时间，时间参考样例 2022-01-25T09:24:27。
  domain_infos.[N].cba_enabled
    boolean    是否开启智能卡认证。
  domain_infos.[N].certificate_id
    string    智能卡证书id。
  domain_infos.[N].domain_controllers.[N].dc_ip
    string    域控制器IP地址。
  domain_infos.[N].domain_controllers.[N].dc_name
    string    域控制器名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "uos_domain_list": [
    {
      "app_cert_end_time": "2012-12-03T10:15:30",
      "app_cert_id": "c711a46xxxxxxx7cf6da8800",
      "app_cert_start_time": "2011-12-03T10:15:30",
      "auth_config_id": "string",
      "domain_name": "UOS",
      "id": "c711a46xxxxxxx7cf6da8800",
      "internal_service_address": "https://127.0.0.1:4435",
      "main_dc_address": "https://127.0.0.1:4433",
      "open_interface_address": "https://127.0.0.1:4434",
      "open_interface_domain_name": "udcp-openapi.uniontech.com",
      "openapi_ca_cert_end_time": "2012-12-03T10:15:30",
      "openapi_ca_cert_id": "c711a46xxxxxxx7cf6da8800",
      "openapi_ca_cert_start_time": "2011-12-03T10:15:30",
      "type": "OPEN_API",
      "username": "admin"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
