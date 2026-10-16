# ListContainerNodes

查询容器节点列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    
    **默认取值**:
    不涉及
  --agent_status
    optional    string    query    **参数解释**:
    Agent状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下6种。
    - installed ：已安装。
    - not_installed ：未安装。
    - online ：在线。
    - offline ：离线。
    - install_failed ：安装失败。
    - installing ：安装中。
    **默认取值**:
    不涉及
  --container_node
    optional    boolean    query    **参数解释**:
    查询是否是容器节点
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是容器节点
    - false：非容器节点
    
    **默认取值**:
    false
  --container_tags
    optional    string    query    **参数解释**:
    用来识别cce节点或者自建节点的标签
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下3种。
      - cce：cce节点
      - self：自建节点
      - other：其他节点
    
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    
    **默认取值**:
    0，表示默认企业项目（default）。
  --host_name
    optional    string    query    **参数解释**:
    节点名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    取值0-2000000
    
    **默认取值**:
    0
  --protect_status
    optional    string    query    **参数解释**:
    防护状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下2种。
      - closed：关闭
      - opened：开启
    
    **默认取值**:
    不涉及
  --version
    optional    string    query    **参数解释**:
    查询是否是容器节点
    **约束限制**:
    不涉及
    **取值范围**:
    - hss.version.null：无。
    - hss.version.basic：基础版。
    - hss.version.advanced：专业版。
    - hss.version.enterprise：企业版。
    - hss.version.premium：旗舰版。
    - hss.version.wtp：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListContainerNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListContainerNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "container_node": true,
    "container_tags": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "protect_status": "value",
    "version": "value"
  }
}
```

```bash
hcloud HSS ListContainerNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    容器节点总数
    **取值范围**:
    取值0-65535
  data_list.[N].agent_id
    string    **参数解释**:
    Agent ID
    **取值范围**:
    字符长度0-64位
  data_list.[N].host_id
    string    **参数解释**:
    服务器ID
    **取值范围**:
    字符长度0-128位
  data_list.[N].host_name
    string    **参数解释**:
    节点名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].host_status
    string    **参数解释**:
    服务器状态
    **取值范围**:
    包含如下4种。
      - ACTIVE：正在运行。
      - SHUTOFF：关机。
      - BUILDING：创建中。
      - ERROR：故障。
  data_list.[N].agent_status
    string    **参数解释**:
    Agent状态
    **取值范围**:
    包含如下3种。
      - not_installed：未安装。
      - online：在线。
      - offline：离线。
  data_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
    包含如下2种。
      - closed ：关闭。
      - opened ：开启。
  data_list.[N].protect_interrupt
    boolean    **参数解释**:
    防护是否中断
    **取值范围**:
      - true：防护中断。
      - false：防护未中断。
  data_list.[N].protect_degradation
    boolean    **参数解释**:
    防护是否降级
    **取值范围**:
      - true：防护降级。
      - false：防护未降级。
  data_list.[N].degradation_reason
    string    **参数解释**:
    防护降级原因
    **取值范围**:
    字符长度1-32位
  data_list.[N].container_tags
    string    **参数解释**:
    用来识别cce容器节点和自建节点的标签
    **取值范围**:
    包含如下3种。
    - cce：cce节点
    - self：自建节点
    - other：其他节点
  data_list.[N].private_ip
    string    **参数解释**:
    私有IP地址
    **取值范围**:
    字符长度0-128位
  data_list.[N].public_ip
    string    **参数解释**:
    弹性公网IP地址
    **取值范围**:
    字符长度0-128位
  data_list.[N].resource_id
    string    **参数解释**:
    主机安全配额ID（UUID）
    **取值范围**:
    字符长度0-128位
  data_list.[N].group_name
    string    **参数解释**:
    服务器组名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].enterprise_project_name
    string    **参数解释**:
    所属企业项目名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].detect_result
    string    **参数解释**:
    云主机安全检测结果
    **取值范围**:
    包含如下4种。
    - undetected：未检测。
    - clean：无风险。
    - risk：有风险。
    - scanning：检测中。
  data_list.[N].asset
    integer    **参数解释**:
    资产风险
    **取值范围**:
    取值0-2097152
  data_list.[N].vulnerability
    integer    **参数解释**:
    漏洞风险
    **取值范围**:
    取值0-2097152
  data_list.[N].intrusion
    integer    **参数解释**:
    入侵风险
    **取值范围**:
    取值0-2097152
  data_list.[N].policy_group_id
    string    **参数解释**:
    策略组ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].policy_group_name
    string    **参数解释**:
    策略组名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].is_container_node
    boolean    **参数解释**
    是否是容器节点
    **取值范围**
    - true：是容器节点
    - false：非容器节点
  data_list.[N].version
    string    **参数解释**:
    节点开启的防护版本
    **取值范围**:
    - hss.version.null ：无。
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "2d0fe7824005bf001220ad9d892e86f8af44XXXXXXXXXXX",
      "agent_status": "online",
      "asset": 0,
      "detect_result": "risk",
      "enterprise_project_name": "default",
      "group_name": "as(All projects)",
      "host_id": "host_id",
      "host_name": "host_name",
      "host_status": "ACTIVE",
      "intrusion": 0,
      "policy_group_id": "ce4d5e95-0cbf-4102-9c77-ef1bcb6b35aa",
      "policy_group_name": "tenant_linux_enterprise_default_policy_group (All projects)",
      "private_ip": "192.168.0.114",
      "protect_interrupt": false,
      "protect_status": "opened",
      "public_ip": "100.85.218.122",
      "resource_id": "ef5eb4fd-7376-48ac-886f-16fd057776f3",
      "vulnerability": 14
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
