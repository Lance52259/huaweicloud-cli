# UpdateDomainNew

修改域控。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v3/{{project_id}}/domains`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_type
    required    string    body    域类型
    KERBEROS：对接AD
    OPEN_API：使用OPEN_API的方式对接统信域控
  --ad_domain_info.active_dns_ip
    optional    string    body    主DNS IP地址。域类型为LOCAL_AD时需要配置。
  --ad_domain_info.active_domain_ip
    optional    string    body    主域控制器IP地址。域类型为LOCAL_AD时需要配置。
  --ad_domain_info.active_domain_name
    optional    string    body    主域控制器名称。域类型为LOCAL_AD时需要配置。
  --ad_domain_info.cba_enabled
    optional    boolean    body    是否开启智能卡认证。
  --ad_domain_info.certificate_id
    optional    string    body    智能卡证书id。
  --ad_domain_info.delete_computer_object
    optional    integer    body    是否在删除桌面的同时删除AD上对应的计算机对象，0代表不删除，1代表删除。
  --ad_domain_info.domain_admin_account
    optional    string    body    域管理员账号。域类型为LOCAL_AD时需要配置。
    必须为AD服务器上已经存在的域管理员账号。
  --ad_domain_info.domain_controllers.[N].dc_ip
    optional    string    body    域控制器IP地址。
  --ad_domain_info.domain_controllers.[N].dc_name
    optional    string    body    域控制器名称。
  --ad_domain_info.domain_name
    optional    string    body    域名称。域类型为LOCAL_AD时需要配置。
    域名必须为AD服务器上已经存在的域名，且长度不超过55。
  --ad_domain_info.domain_password
    optional    string    body    域管理员账号密码。域类型为LOCAL_AD时需要配置。
  --ad_domain_info.domain_type
    optional    string    body    域类型。
    - LITE_AS：本地认证。
    - LOCAL_AD：本地AD。
    说明：域类型为“LOCAL_AD”时，请确保所选VPC网络与AD所属网络可连通。
  --ad_domain_info.id
    optional    string    body    域id。
  --ad_domain_info.standby_dns_ip
    optional    string    body    备DNS IP地址。域类型为LOCAL_AD时且配置备节点时需要配置。
  --ad_domain_info.standby_domain_ip
    optional    string    body    备域控制器IP地址。域类型为LOCAL_AD时且配置备节点时需要配置。
  --ad_domain_info.standby_domain_name
    optional    string    body    备域控制器名称。域类型为LOCAL_AD时且配置备节点时需要配置。
  --ad_domain_info.tls_config.cert_end_time
    optional    string    body    证书生效截止时间，时间参考样例 2022-01-25T09:24:27。
  --ad_domain_info.tls_config.cert_pem
    optional    string    body    pem内容, 有则更新，无则上传。查询不返回。
  --ad_domain_info.tls_config.cert_start_time
    optional    string    body    证书生效开始时间，时间参考样例 2022-01-25T09:24:27。
  --ad_domain_info.use_ldaps
    optional    boolean    body    是否开启LDAPS。
  --auth_config_id
    optional    string    body    认证配置id。
  --uos_domain_info.app_cert
    optional    string    body    客户端证书公钥。
  --uos_domain_info.app_cert_id
    optional    string    body    客户端证书公钥id。需更新客户端证书时，必传。
  --uos_domain_info.app_cert_key
    optional    string    body    客户端证书私钥。
  --uos_domain_info.id
    optional    string    body    域控id。
  --uos_domain_info.internal_service_address
    optional    string    body    域管内部服务地址。
  --uos_domain_info.main_dc_address
    optional    string    body    域管平台地址。
  --uos_domain_info.open_interface_address
    optional    string    body    域管开放接口地址。
  --uos_domain_info.open_interface_domain_name
    optional    string    body    域管开放接口域名。
  --uos_domain_info.openapi_ca_cert
    optional    string    body    服务端CA。
  --uos_domain_info.openapi_ca_cert_id
    optional    string    body    服务端CA id。需更新服务端CA时，必传。
  --uos_domain_info.user_password
    optional    string    body    域管理员密码。
  --uos_domain_info.username
    optional    string    body    域管理员。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateDomainNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateDomainNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ad_domain_info": {
      "active_dns_ip": "string",
      "active_domain_ip": "string",
      "active_domain_name": "string",
      "cba_enabled": true,
      "certificate_id": "string",
      "delete_computer_object": 0,
      "domain_admin_account": "string",
      "domain_controllers": [
        {
          "dc_ip": "string",
          "dc_name": "string"
        }
      ],
      "domain_name": "string",
      "domain_password": "string",
      "domain_type": "LITE_AS",
      "id": "string",
      "standby_dns_ip": "string",
      "standby_domain_ip": "string",
      "standby_domain_name": "string",
      "tls_config": {
        "cert_end_time": "string",
        "cert_pem": "string",
        "cert_start_time": "string"
      },
      "use_ldaps": true
    },
    "auth_config_id": "string",
    "auth_type": "KERBEROS",
    "uos_domain_info": {
      "app_cert": "string",
      "app_cert_id": "c711a46xxxxxxx7cf6da8800",
      "app_cert_key": "string",
      "id": "c711a46xxxxxxx7cf6da8800",
      "internal_service_address": "https://127.0.0.1:4435",
      "main_dc_address": "https://127.0.0.1:4433",
      "open_interface_address": "https://127.0.0.1:4434",
      "open_interface_domain_name": "udcp-openapi.uniontech.com",
      "openapi_ca_cert": "string",
      "openapi_ca_cert_id": "c711a46xxxxxxx7cf6da8800",
      "user_password": "password",
      "username": "admin"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateDomainNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
