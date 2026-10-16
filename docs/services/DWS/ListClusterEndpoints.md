# ListClusterEndpoints

查询连接信息。包括公网域名、内网域名等。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListClusterEndpoints --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  public_endpoints.ip
    string    **参数解释**：
    公网IP信息。
    **取值范围**：
    不涉及。
  public_endpoints.port
    integer    **参数解释**：
    端口信息，创建集群时如果未指定端口则默认8000。
    **取值范围**：
    不涉及。
  public_endpoints.enabled
    boolean    **参数解释**：
    当前局点是否支持公网域名。
    **取值范围**：
    不涉及。
  public_endpoints.ip_id
    string    **参数解释**：
    公网IP的ID。
    **取值范围**：
    不涉及。
  public_endpoints.ip_bandwidth
    string    **参数解释**：
    公网IP的带宽信息。
    **取值范围**：
    不涉及。
  public_endpoints.domain_name
    string    **参数解释**：
    公网域名子域名信息。
    **取值范围**：
    不涉及。
  public_endpoints.domain_name_suffix
    string    **参数解释**：
    公网域名后缀信息。
    **取值范围**：
    不涉及。
  public_endpoints.zone_name
    string    **参数解释**：
    公网域名后缀信息。
    **取值范围**：
    不涉及。
  public_endpoints.domain_name_ttl
    integer    **参数解释**：
    公网域名TTL。
    **取值范围**：
    不涉及。
  public_endpoints.domain_name_status
    string    **参数解释**：
    公网域名状态。
    **取值范围**：
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ILLEGAL：违规冻结
    - POLICE：公安冻结
    - PENDING_DISABLE：暂停中
    - DISABLE：暂停
    - ERROR：失败
  public_endpoints.ip_status
    string    **参数解释**：
    公网IP状态。
    **取值范围**：
    - FREEZED：冻结
    - BIND_ERROR：绑定失败
    - BINDING：绑定中
    - PENDING_DELETE：释放中
    - PENDING_CREATE：创建中
    - NOTIFYING：创建中
    - NOTIFY_DELETE：释放中
    - PENDING_UPDATE：更新中
    - DOWN：未绑定
    - ACTIVE：绑定
    - ELB：绑定ELB
    - VPN：绑定VPN
    - ERROR：失败
  private_endpoints.ip
    string    **参数解释**：
    内网IP信息，多个IP逗号分割。
    **取值范围**：
    不涉及。
  private_endpoints.port
    integer    **参数解释**：
    端口信息。
    **取值范围**：
    8000~30000
  private_endpoints.domain_name
    string    **参数解释**：
    子域名前缀。
    **取值范围**：
    不涉及。
  private_endpoints.domain_name_suffix
    string    **参数解释**：
    子域名后缀。
    **取值范围**：
    不涉及。
  private_endpoints.zone_name
    string    **参数解释**：
    子域名信息。
    **取值范围**：
    不涉及。
  private_endpoints.domain_name_ttl
    integer    **参数解释**：
    内网域名TTL。
    **取值范围**：
    不涉及。
  private_endpoints.domain_name_status
    string    **参数解释**：
    内网域名状态。
    **取值范围**：
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ILLEGAL：违规冻结
    - POLICE：公安冻结
    - PENDING_DISABLE：暂停中
    - DISABLE：暂停
    - ERROR：失败
  private_endpoints.elb_ip
    string    **参数解释**：
    ELB的内网IP信息。
    **取值范围**：
    不涉及。
  private_endpoints.bind_manage_ip_status
    integer    **参数解释**：
    IP绑定状态。
    **取值范围**：
    - 0：未绑定
    - 1：已绑定
    - 2：绑定中
  public_ip_infos.[N].id
    string    **参数解释**：
    公网IP的ID。
    **取值范围**：
    不涉及。
  public_ip_infos.[N].address
    string    **参数解释**：
    公网IP。
    **取值范围**：
    合法的公网IPV4地址。
  public_ip_infos.[N].status
    string    **参数解释**：
    公网IP状态。
    **取值范围**：
    - FREEZED：冻结
    - BIND_ERROR：绑定失败
    - BINDING：绑定中
    - PENDING_DELETE：释放中
    - PENDING_CREATE：创建中
    - NOTIFYING：创建中
    - NOTIFY_DELETE：释放中
    - PENDING_UPDATE：更新中
    - DOWN：未绑定
    - ACTIVE：绑定
    - ELB：绑定ELB
    - VPN：绑定VPN
    - ERROR：失败
  public_ip_infos.[N].instance_id
    string    **参数解释**：
    绑定的DWS集群的节点ID。
    **取值范围**：
    不涉及。
  public_ip_infos.[N].instance_name
    string    **参数解释**：
    绑定的DWS集群的节点名称。
    **取值范围**：
    不涉及。
  public_ip_infos.[N].bandwidth_size
    string    **参数解释**：
    公网IP带宽信息。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "private_endpoints": {
    "bind_manage_ip_status": 1,
    "domain_name": "dws_cluster-75",
    "domain_name_status": "ACTIVE",
    "domain_name_suffix": ".dws.dwscloud.com",
    "domain_name_ttl": 300,
    "elb_ip": "192.168.200.120",
    "ip": "192.168.200.145,192.168.200.32,192.168.200.169",
    "port": 8000,
    "zone_name": ".dws.dwscloud.com"
  },
  "public_endpoints": {
    "domain_name": "dws_cluster751",
    "domain_name_status": "ACTIVE",
    "domain_name_suffix": ".dws5.dwscloud.com",
    "domain_name_ttl": 300,
    "enabled": true,
    "ip": "8.8.8.8",
    "ip_bandwidth": "1",
    "ip_id": "76d86659-a1d8-421d-969e-da97af4fde34",
    "ip_status": "ACTIVE",
    "port": 8000,
    "zone_name": ".dws5.dwscloud.com"
  },
  "public_ip_infos": [
    {
      "address": "8.8.8.8",
      "bandwidth_size": "1",
      "id": "76d86659-a1d8-421d-969e-da97af4fde22",
      "instance_id": "064edaf0-775b-4337-86c5-900d73d0c969",
      "instance_name": "dws_cluster_751-dws-cn-cn-2-1",
      "status": "ACTIVE"
    },
    {
      "address": "8.8.8.8",
      "bandwidth_size": "1",
      "id": "76d86659-a1d8-421d-969e-da97af4fde66",
      "instance_id": "1ba6fa55-50aa-4c85-a45d-f914c9eff771",
      "instance_name": "dws_cluster_751-dws-cn-cn-3-1",
      "status": "ACTIVE"
    },
    {
      "address": "8.8.8.8",
      "bandwidth_size": "1",
      "id": "76d86659-a1d8-421d-969e-da97af4fde34",
      "instance_id": "2fb695c4-4b9f-440a-ae69-33bb26516fba",
      "instance_name": "dws_cluster_751-dws-cn-cn-1-1",
      "status": "ACTIVE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
