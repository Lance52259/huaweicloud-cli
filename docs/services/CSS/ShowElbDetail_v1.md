# ShowElbDetail

该接口用于获取集群的负载均衡器信息。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/es-listeners`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待查询的集群ID。
```

## 请求示例

```bash
hcloud CSS ShowElbDetail/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  serverCertName
    string    服务器证书名称。
  serverCertId
    string    服务器证书ID。
  cacertName
    string    ca证书名称。
  cacertId
    string    ca证书ID。
  elb_enable
    boolean    是否开启elb。
    - true: 打开elb
    - false： 关闭elb
  authentication_type
    string    认证方式。
  loadBalancer.id
    string    负载均衡器ID。
  loadBalancer.name
    string    负载均衡器名称。
  loadBalancer.guaranteed
    string    是否独享型负载均衡器。
  loadBalancer.description
    string    描述信息。
  loadBalancer.vpc_id
    string    负载均衡器所属VPC ID，即虚拟私有云ID。
  loadBalancer.provisioning_status
    string    负载均衡器的配置状态。
  loadBalancer.listeners.[N].id
    string    监听器ID。
  loadBalancer.vip_address
    string    负载均衡器的IPv4虚拟IP地址。
  loadBalancer.vip_port_id
    string    负载均衡器的IPv4对应的port ID。
  loadBalancer.ipv6_vip_address
    string    负载均衡器的IPv6地址。
  loadBalancer.publicips.[N].publicip_id
    string    弹性公网IP配置ID。
  loadBalancer.publicips.[N].publicip_address
    string    弹性公网IP地址。
  loadBalancer.publicips.[N].ip_version
    integer    IP版本信息。
  listener.id
    string    监听器ID。
  listener.name
    string    监听器的名称。
  listener.protocol
    string    监听器的监听协议。
  listener.protocol_port
    integer    监听器的前端监听端口。
  listener.default_tls_container_ref
    string    **参数解释**：
    负载均衡器监听器的服务端证书。
    **取值范围**：
    不涉及
  listener.client_ca_tls_container_ref
    string    **参数解释**：
    负载均衡器监听器的ca证书。
    **取值范围**：
    不涉及
  listener.ipgroup.type
    string    **参数解释**：
    访问控制组的类型。
    **取值范围**：
    - white:白名单，只允许指定IP访问。
    - black:黑名单，不允许指定IP访问。
  listener.ipgroup.ipgroup_id
    string    监听器关联的访问控制组的ID。创建时必选，更新时非必选。
  listener.ipgroup.enable_ipgroup
    boolean    访问控制组的状态。
  healthmonitors.[N].id
    string    **参数解释**：
    健康检查ID。
    **取值范围**：
    不涉及
  healthmonitors.[N].name
    string    后端服务器名称。
  healthmonitors.[N].address
    string    后端服务器对应的IP地址。
  healthmonitors.[N].protocol_port
    integer    后端服务器业务端口号。
  healthmonitors.[N].operating_status
    string    后端云服务器的健康状态。
  healthmonitors.[N].instance_id
    string    member关联的实例ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authentication_type": "single",
  "cacertId": null,
  "cacertName": null,
  "elb_enable": true,
  "healthmonitors": [
    {
      "address": "10.0.0.87",
      "id": "bac86342-2222-43e6-817f-57f040a174a6",
      "name": "",
      "operating_status": "ONLINE",
      "protocol_port": 9200
    },
    {
      "address": "10.0.0.61",
      "id": "d935b82c-f94b-4ae0-9997-ddc90885d8c6",
      "name": "",
      "operating_status": "ONLINE",
      "protocol_port": 9200
    }
  ],
  "listener": {
    "id": "41ff041d-c7b9-4142-9167-fa93d54f97da",
    "ipgroup": null,
    "name": "css-searchServer",
    "protocol": "HTTPS",
    "protocol_port": 9265
  },
  "loadBalancer": {
    "billing_info": null,
    "description": "",
    "guaranteed": "true",
    "id": "5d45faad-6cb3-479b-96b8-3e2de0cc6268",
    "listeners": [
      {
        "id": "011d14fa-908b-4cd9-b0d6-0768ddc6cb71"
      },
      {
        "id": "04b86029-c281-4490-a3bd-5ea1266658ba"
      }
    ],
    "name": "elb-css",
    "provisioning_status": "ACTIVE",
    "publicips": [
      {
        "ip_version": 4,
        "publicip_address": "100.1.1.1",
        "publicip_id": "f678e23c-96a5-49e8-8ea2-bd8b47d41e78"
      }
    ],
    "vip_address": "10.0.0.1",
    "vpc_id": "4f3deec3-efa8-4598-bf91-560aad1377a3"
  },
  "serverCertId": "82375af01c0d40f6a44c15962c570625",
  "serverCertName": "server1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
