# ListTopoRings

查询集群拓扑ring环节点信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/topo/rings`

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
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud DWS ListTopoRings --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_rings.[N].instance_info_lists.[N].id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  cluster_rings.[N].instance_info_lists.[N].name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  cluster_rings.[N].instance_info_lists.[N].manage_ip
    string    **参数解释**：
    实例管理IP。
    **取值范围**：
    不涉及。
  cluster_rings.[N].instance_info_lists.[N].traffic_ip
    string    **参数解释**：
    业务IP。
    **取值范围**：
    不涉及。
  cluster_rings.[N].instance_info_lists.[N].internal_ip
    string    **参数解释**：
    内部通信IP。
    **取值范围**：
    不涉及。
  cluster_rings.[N].instance_info_lists.[N].internal_mgnt_ip
    string    **参数解释**：
    内部管理IP。
    **取值范围**：
    不涉及。
  cluster_rings.[N].instance_info_lists.[N].eip
    string    **参数解释**：
    公网IP信息。
    **取值范围**：
    不涉及。
  cluster_rings.[N].instance_info_lists.[N].elb
    string    **参数解释**：
    elb地址。
    **取值范围**：
    不涉及。
  cluster_rings.[N].instance_info_lists.[N].status
    string    **参数解释**：
    节点状态。
    **取值范围**：
    - 100：创建中
    - 200：可用
    - 300：不可用
    - 400：已删除
    - 303：创建失败
  cluster_rings.[N].instance_info_lists.[N].az_code
    string    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    集群环数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_rings": [
    {
      "instance_info_lists": [
        {
          "az_code": "cn-north-4c",
          "eip": null,
          "elb": null,
          "id": "a57e49db-c04b-45c7-9863-f7b6f3eed1b8",
          "internal_ip": "172.16.66.153",
          "internal_mgnt_ip": null,
          "manage_ip": "172.16.26.233",
          "name": "ty-default--BGy6PUIN-K-dws-cn-cn-1-1",
          "status": "200",
          "traffic_ip": "192.168.0.217"
        },
        {
          "az_code": "cn-north-4c",
          "eip": null,
          "elb": null,
          "id": "3a37f794-be37-42d1-a299-a3eb94888ccb",
          "internal_ip": "172.16.65.89",
          "internal_mgnt_ip": null,
          "manage_ip": "172.16.34.21",
          "name": "ty-default--BGy6PUIN-K-dws-cn-cn-2-1",
          "status": "200",
          "traffic_ip": "192.168.0.80"
        },
        {
          "az_code": "cn-north-4c",
          "eip": null,
          "elb": null,
          "id": "8763cbf1-5851-44a5-9e71-cbae35201f27",
          "internal_ip": "172.16.67.64",
          "internal_mgnt_ip": null,
          "manage_ip": "172.16.9.16",
          "name": "ty-default--BGy6PUIN-K-dws-dn-1-1",
          "status": "200",
          "traffic_ip": "192.168.0.88"
        }
      ]
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
