# ListFirewallDetail

查询防火墙实例

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/firewall/exist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**：
    每页显示个数，范围为1-1024
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    必须为数字
    **取值范围**：
    大于或等于0
    **默认取值**：
    0
  --service_type
    required    integer    query    **参数解释**：
    服务类型
    **约束限制**：
    目前仅支持0互联网防护
    **取值范围**：
    0
    **默认取值**：
    0
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    0：用户未开启企业项目
  --fw_instance_id
    optional    string    query    **参数解释**：
    防火墙实例id，创建云防火墙后用于标志防火墙由系统自动生成的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获取
    **约束限制**：
    默认情况下，fw_instance_Id为空时，返回账号下第一个墙的信息；fw_instance_Id非空时，返回与fw_instance_Id对应墙的信息
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --name
    optional    string    query    **参数解释**：
    防火墙名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListFirewallDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListFirewallDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "service_type": 1
  }
}
```

```bash
hcloud CFW ListFirewallDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    **参数解释**：
    每页显示个数
    **取值范围**：
    1-1024
  data.offset
    integer    **参数解释**：
    偏移量：指定返回记录的开始位
    **取值范围**：
    大于或等于0
  data.total
    integer    **参数解释**：
    防火墙总数
    **取值范围**：
    不涉及
  data.records.[N].fw_instance_id
    string    **参数解释**：
    防火墙实例id，创建云防火墙后用于标志防火墙由系统自动生成的标志id。可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获取
    **取值范围**：
    不涉及
  data.records.[N].name
    string    **参数解释**：
    防火墙名称
    **取值范围**：
    不涉及
  data.records.[N].ha_type
    integer    **参数解释**：
    集群类型
    **取值范围**：
    - 0：主备模式，包含四个节点，2个主节点构成集群，剩余两个节点为主节点的备节点
    - 1：集群模式，仅拉起两个节点作为集群
  data.records.[N].charge_mode
    integer    **参数解释**：
    计费模式
    **取值范围**：
    - 0：包年/包月
    - 1：按需
  data.records.[N].service_type
    integer    **参数解释**：
    防火墙防护类型
    **取值范围**：
    目前仅支持0，互联网防护
  data.records.[N].engine_type
    integer    **参数解释**：
    引擎类型
    **取值范围**：
    - 0：自研引擎
    - 1：山石引擎
    - 3：天融信引擎
  data.records.[N].flavor.version
    integer    **参数解释**：
    防火墙版本
    **取值范围**：
    - 0：标准版
    - 1：专业版
    - 3：基础版，
  data.records.[N].flavor.eip_count
    integer    **参数解释**：
    EIP数量
    **取值范围**：
    不涉及
  data.records.[N].flavor.vpc_count
    integer    **参数解释**：
    VPC数量
    **取值范围**：
    不涉及
  data.records.[N].flavor.bandwidth
    integer    **参数解释**：
    带宽，单位为mbps
    **取值范围**：
    不涉及
  data.records.[N].flavor.log_storage
    integer    **参数解释**：
    日志存储，单位为byte
    **取值范围**：
    不涉及
  data.records.[N].flavor.default_bandwidth
    integer    **参数解释**：
    默认防火墙带宽，单位为mbps
    **取值范围**：
    包周期标准版为10，专业版为50，按需专业版为200
  data.records.[N].flavor.default_eip_count
    integer    **参数解释**：
    默认eip数
    **取值范围**：
    包周期标准版为20，专业版为50，按需专业版为1000
  data.records.[N].flavor.default_log_storage
    integer    **参数解释**：
    默认日志存储，单位为byte
    **取值范围**：
    不涉及
  data.records.[N].flavor.default_vpc_count
    integer    **参数解释**：
    默认vpc数
    **约束限制**：
    包周期标准版为0，专业版为2，按需专业版为5
  data.records.[N].protect_objects.[N].object_id
    string    **参数解释**：
    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id。
    **取值范围**：
    不涉及
  data.records.[N].protect_objects.[N].object_name
    string    **参数解释**：
    防护对象名称
    **取值范围**：
    不涉及
  data.records.[N].protect_objects.[N].type
    integer    **参数解释**：
    防护对象类型
    **取值范围**：
    - 0：南北向
    - 1：东西向
  data.records.[N].status
    integer    **参数解释**：
    防火墙状态列表
    **取值范围**：
    - -1：等待支付
    - 0：创建中
    - 1，删除中
    - 2：运行中
    - 3：升级中
    - 4：删除完成
    - 5：冻结中
    - 6：创建失败
    - 7：删除失败
    - 8：冻结失败
    - 9：存储中
    - 10：存储失败
    - 11：升级失败
  data.records.[N].is_old_firewall_instance
    boolean    **参数解释**：
    是否为旧引擎
    **取值范围**：
    - true：是
    - false：不是
  data.records.[N].is_available_obs
    boolean    **参数解释**：
    是否支持obs
    **取值范围**：
    - true：是
    - false：不是
  data.records.[N].is_support_threat_tags
    boolean    **参数解释**：
    是否支持威胁情报标签
    **取值范围**：
    - true：是
    - false：不是
  data.records.[N].support_ipv6
    boolean    **参数解释**：
    是否支持ipv6
    **取值范围**：
    - true：是
    - false：不是
  data.records.[N].feature_toggle.{*}
    boolean    **参数解释**：
    特性开关
    **取值范围**：
    - true：是
    - false：不是
  data.records.[N].resources.[N].resource_id
    string    **参数解释**：
    资源id，包括防火墙资源id，带宽资源id，eip资源id，vpc资源id，cbc回调后返回id。
    **取值范围**：
    不涉及
  data.records.[N].resources.[N].cloud_service_type
    string    **参数解释**：
    服务类型，用于CBC使用，特指：hws.service.type.cfw
    **取值范围**：
    不涉及
  data.records.[N].resources.[N].resource_type
    string    **参数解释**：
    资源类型
    **取值范围**：
    - 1：云防火墙:hws.resource.type.cfw
    - 2：EIP:hws.resource.type.cfw.exp.eip
    - 3：带宽:hws.resource.type.cfw.exp.bandwidth
    - 4：VPC:hws.resource.type.cfw.exp
  data.records.[N].resources.[N].resource_spec_code
    string    **参数解释**：
    库存单位码
    **取值范围**：
    - 1：防火墙标准版cfw.standard
    - 2：防火墙专业版cfw.professional
    - 3：eip标准版cfw.expack.eip.standard
    - 4：eip专业版cfw.expack.eip.professional
    - 5：带宽基础版cfw.expack.bandwidth.standard
    - 6：带宽专业版cfw.expack.bandwidth.professional
    - 7：vpc专业版cfw.expack.vpc.professional
  data.records.[N].resources.[N].resource_size
    integer    **参数解释**：
    资源数量
    **取值范围**：
    不涉及
  data.records.[N].resources.[N].resource_size_measure_id
    integer    **参数解释**：
    资源单位
    **取值范围**：
    不涉及
  data.records.[N].fw_instance_name
    string    **参数解释**：
    防火墙名称
    **取值范围**：
    不涉及
  data.records.[N].enterprise_project_id
    string    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **取值范围**：
    不涉及
  data.records.[N].resource_id
    string    **参数解释**：
    防火墙资源id，同fw_instance_id
    **取值范围**：
    不涉及
  data.records.[N].support_url_filtering
    boolean    **参数解释**：
    是否支持url过滤
    **取值范围**：
    - true：是
    - false：不是
  data.records.[N].tags
    string    **参数解释**：
    标签列表，标签键值map转化的json字符串，如"{\"key\":\"value\"}"
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 10,
    "offset": 0,
    "records": [
      {
        "charge_mode": 0,
        "engine_type": 1,
        "enterprise_project_id": "default",
        "feature_toggle": {
          "acl_multi_object": true,
          "alarm_config": true,
          "ips_rule_list": true,
          "isSupportSession": false,
          "is_not_support_resource_reduction": false,
          "is_support_acl_region_config": true,
          "is_support_advanced_ips_rule": true,
          "is_support_anti_virus": true,
          "is_support_application": true,
          "is_support_capture": true,
          "is_support_ew_create_er_bearer_inspection_mode": true,
          "is_support_ew_create_er_tenant_inspection_mode": false,
          "is_support_ew_create_vpc_peering_inspection_mode": true,
          "is_support_flow_associated_host": false,
          "is_support_ips": true,
          "is_support_multi_account": false,
          "is_support_predefined": true,
          "is_support_tcp_proxy": false,
          "is_support_threat_tags": true,
          "is_support_url_profile": true,
          "long_connect": true
        },
        "flavor": {
          "bandwidth": 60,
          "default_bandwidth": 10,
          "default_eip_count": 20,
          "default_log_storage": 0,
          "default_vpc_count": 0,
          "eip_count": 51,
          "log_storage": 0,
          "version": 1,
          "vpc_count": 8
        },
        "fw_instance_id": "546af3f8-88e9-47f2-a205-2346d7090925",
        "fw_instance_name": "test",
        "ha_type": 1,
        "is_available_obs": false,
        "is_old_firewall_instance": false,
        "is_support_threat_tags": false,
        "name": "1680054140516",
        "protect_objects": [
          {
            "object_id": "ae42418e-f077-41a0-9d3b-5b2f5ad9102b",
            "object_name": "1680054141674",
            "type": 0
          },
          {
            "object_id": "be83d202-df0b-498d-a96e-41589dc85c86",
            "object_name": "ew-1680070626042",
            "type": 1
          }
        ],
        "resource_id": "546af3f8-88e9-47f2-a205-2346d7090925",
        "resources": [
          {
            "cloud_service_type": "hws.service.type.cfw",
            "resource_id": "546af3f8-88e9-47f2-a205-2346d7090925",
            "resource_spec_code": "cfw.professional",
            "resource_type": "hws.resource.type.cfw"
          }
        ],
        "service_type": 0,
        "status": 2,
        "support_ipv6": true,
        "support_url_filtering": true,
        "tags": "{\"key1234\":\"1234\",\"key122\":\"2222\"}"
      }
    ],
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
