# ListFirewallList

查询防火墙列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/firewalls/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --limit
    required    integer    body    **参数解释**：
    每页显示个数
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --offset
    required    integer    body    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    不涉及
    **取值范围**：
    大于或等于0
    **默认取值**：
    0
  --enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --key_word
    optional    string    body    **参数解释**：
    查询关键字，可为防火墙ID或防火墙名称的一部分。可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --tags.[N].key
    optional    string    body    **参数解释**：
    标签键
    **约束限制**：
    不涉及
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释**：
    标签值列表
    **约束限制**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListFirewallList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListFirewallList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "key_word": "value",
    "limit": 1,
    "offset": 1,
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CFW ListFirewallList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_support_eps
    boolean    **参数解释**：
    是否支持企业项目
    **取值范围**：
    - true：是
    - false：否
  has_ndr
    boolean    **参数解释**：
    是否存在NDR，NDR为原旁路版防火墙，现已停止售卖。
    **取值范围**：
    - true：是
    - false：不是
  is_support_postpaid
    boolean    **参数解释**：
    是否支持按需购买
    **取值范围**：
    - true：是
    - false：不是
  is_support_basic_version
    boolean    **参数解释**：
    是否支持基础版
    **取值范围**：
    - true：是
    - false：不是
  is_support_buy_professional
    boolean    **参数解释**：
    是否支持购买专业版
    **取值范围**：
    - true：是
    - false：不是
  data.limit
    integer    **参数解释**：
    每页显示个数
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
  data.offset
    integer    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    不涉及
    **取值范围**：
    大于或等于0
  data.project_id
    string    **参数解释**：
    租户项目ID
    **约束限制**：
    不涉及
  data.total
    integer    **参数解释**：
    防火墙总数量
    **约束限制**：
    不涉及
  data.records.[N].fw_instance_id
    string    **参数解释**：
    防火墙实例id，创建云防火墙后用于标记防火墙由系统自动生成的id。
    **约束限制**：
    不涉及
  data.records.[N].resource_id
    string    **参数解释**：
    资源id，与防火墙实例id fw_instance_id相同。
    **约束限制**：
    不涉及
  data.records.[N].name
    string    **参数解释**：
    创建防火墙时的时间戳
    **约束限制**：
    不涉及
  data.records.[N].fw_instance_name
    string    **参数解释**：
    防火墙名称
    **约束限制**：
    不涉及
  data.records.[N].enterprise_project_id
    string    **参数解释**：
    企业项目id，用户支持企业项目后，由企业项目生成的id。
    **约束限制**：
    不涉及
  data.records.[N].ha_type
    integer    **参数解释**：
    集群类型
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：主备模式，包含四个节点，2个主节点构成集群，剩余两个节点为主节点的备节点
    - 1：集群模式，仅拉起两个节点作为集群
  data.records.[N].charge_mode
    integer    **参数解释**：
    计费模式
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：包年/包月
    - 1：按需
    **默认取值**：
    不涉及
  data.records.[N].service_type
    integer    **参数解释**：
    防火墙防护类型
    **约束限制**：
    不涉及
    **取值范围**：
    目前仅支持0，互联网防护
  data.records.[N].engine_type
    integer    **参数解释**：
    引擎类型
    **约束限制**：
    不涉及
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
  data.records.[N].status
    integer    **参数解释**：
    防火墙状态列表
    **约束限制**：
    不涉及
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
  data.records.[N].tags
    string    **参数解释**：
    标签列表，标签键值map转化的json字符串，如"{\"key\":\"value\"}"
    **约束限制**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 1,
    "offset": 0,
    "project_id": "14181c1245cf4fd786824efe1e2b9388",
    "records": [
      {
        "charge_mode": 0,
        "engine_type": 1,
        "enterprise_project_id": "default",
        "flavor": {
          "bandwidth": 50,
          "default_bandwidth": 50,
          "default_eip_count": 50,
          "default_log_storage": 0,
          "default_vpc_count": 2,
          "eip_count": 50,
          "log_storage": 0,
          "version": 1,
          "vpc_count": 6
        },
        "fw_instance_id": "ebf891cd-2163-48a0-9963-6309f99dd3c4",
        "fw_instance_name": "test",
        "ha_type": 0,
        "name": "1709176078374",
        "resource_id": "ebf891cd-2163-48a0-9963-6309f99dd3c4",
        "service_type": 0,
        "status": 2,
        "tags": "{\"key_test3\":\"value_test3\"}"
      }
    ],
    "total": 18
  },
  "has_ndr": false,
  "is_support_basic_version": true,
  "is_support_buy_professional": false,
  "is_support_postpaid": true,
  "user_support_eps": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
