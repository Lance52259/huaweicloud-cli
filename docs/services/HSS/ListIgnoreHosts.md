# ListIgnoreHosts

查询已忽略的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/hosts/ignore`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_status
    optional    string    query    **参数解释**：
    Agent状态
    **约束限制**:
    不涉及
    **取值范围**：
    - installed：已安装
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
    
    **默认取值**:
    不涉及
  --asset_value
    optional    string    query    **参数解释**:
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
    
    **默认取值**:
    不涉及
  --charging_mode
    optional    string    query    **参数解释**：
    收费模式
    **约束限制**:
    不涉及
    **取值范围**:
    - packet_cycle ：包年/包月。
    - on_demand ：按需。
    
    **默认取值**:
    不涉及
  --detect_result
    optional    string    query    **参数解释**:
    检测结果
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下4种：
    - undetected：未检测
    - clean：无风险
    - risk：有风险
    - scanning：检测中
    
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
  --group_id
    optional    string    query    **参数解释**:
    服务器组的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --group_name
    optional    string    query    **参数解释**:
    服务器组名称。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    无
  --has_intrusion
    optional    boolean    query    **参数解释**:
    存在告警事件
    **约束限制**:
    不涉及
    **取值范围**:
    true或者false
    **默认取值**:
    不涉及
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --host_status
    optional    string    query    **参数解释**:
    主机状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下4种：
    - ACTIVE：正在运行
    - SHUTOFF：关机
    - BUILDING：创建中
    - ERROR：故障
    
    **默认取值**:
    不涉及
  --ip_addr
    optional    string    query    **参数解释**:
    公网或私网IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --label
    optional    string    query    **参数解释**:
    服务器标签，格式为"key:value"
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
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
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --os_type
    optional    string    query    **参数解释**:
    操作系统类型。
    **约束限制**:
    不涉及
    **取值范围**:
    - Linux：Linux操作系统。
    - Windows：Windows操作系统。
    
    **默认取值**:
    无
  --policy_group_id
    optional    string    query    **参数解释**:
    策略组ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --policy_group_name
    optional    string    query    **参数解释**:
    策略组名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --protect_status
    optional    string    query    **参数解释**:
    防护状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下3种：
    - closed：关闭
    - opened：开启
    - protection_exception：防护异常
    
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --version
    optional    string    query    **参数解释**：
    主机开通的版本
    **约束限制**:
    不涉及
    **取值范围**：
    包含如下7种输入。
    - hss.version.null ：无。
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    - hss.version.container.wtp：容器网页防篡改增值项。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListIgnoreHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListIgnoreHosts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "asset_value": "value",
    "charging_mode": "value",
    "detect_result": "value",
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "has_intrusion": true,
    "host_id": "value",
    "host_name": "value",
    "host_status": "value",
    "ip_addr": "value",
    "label": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_group_id": "value",
    "policy_group_name": "value",
    "private_ip": "value",
    "protect_status": "value",
    "public_ip": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListIgnoreHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_id
    string    **参数解释**:
    服务器的唯一标识ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私有IP
    **取值范围**:
    字符长度1-128位
  data_list.[N].public_ip
    string    **参数解释**:
    服务器弹性IP地址
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
  data_list.[N].os_name
    string    **参数解释**:
    操作系统名称
    **取值范围**:
    字符长度1-64位
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].host_status
    string    **参数解释**：
    服务器状态
    **取值范围**：
    - ACTIVE：运行中
    - SHUTOFF：关机
    - BUILDING：创建中
    - ERROR：故障
  data_list.[N].agent_status
    string    **参数解释**：
    Agent状态
    **取值范围**：
    - installed：已安装
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
  data_list.[N].agent_version
    string    **参数解释**：
    agent版本
    **取值范围**：
    字符长度1-32位
  data_list.[N].group_id
    string    **参数解释**:
    服务器组ID
    **取值范围**:
    字符范围1-64位
  data_list.[N].group_name
    string    **参数解释**:
    服务器组名称
    **取值范围**:
    字符范围1-128位
  data_list.[N].asset_value
    string    **参数解释**:
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
    
    **默认取值**:
    不涉及
  data_list.[N].enterprise_project_id
    string    **参数解释**
    企业项目ID
    **取值范围**
    字符长度0-64位
  data_list.[N].enterprise_project_name
    string    **参数解释**
    企业项目名称
    **取值范围**
    字符长度0-256位
  data_list.[N].os_bit
    string    **参数解释**
    操作系统位数
    **取值范围**
    字符长度0-64位
  data_list.[N].os_version
    string    **参数解释**
    操作系统版本
    **取值范围**
    字符长度0-64位
  data_list.[N].protect_status
    string    **参数解释**
    防护状态
    **取值范围**
    - closed：关闭
    - opened：开启
    - protection_exception：防护异常
  data_list.[N].detect_result
    string    **参数解释**
    检测结果
    **取值范围**
    - undetected：未检测
    - clean：无风险
    - risk：有风险
    - scanning：检测中
  data_list.[N].charging_mode
    string    **参数解释**
    计费模式
    **取值范围**
    字符长度0-32位
  data_list.[N].resource_id
    string    **参数解释**
    主机资源ID
    **取值范围**
    字符长度0-128位
  data_list.[N].policy_group_id
    string    **参数解释**
    策略组ID
    **取值范围**
    字符长度0-128位
  data_list.[N].policy_group_name
    string    **参数解释**
    策略组名称
    **取值范围**
    字符长度0-256位
  data_list.[N].expire_time
    integer    **参数解释**
    主机防护版本到期时间，毫秒级时间戳
    **取值范围**
    0-9223372036854775807
  data_list.[N].open_time
    integer    **参数解释**
    开通防护时间，毫秒级时间戳
    **取值范围**
    0-9223372036854775807
  data_list.[N].agent_create_time
    integer    **参数解释**
    Agent安装时间，毫秒级时间戳
    **取值范围**
    0-9223372036854775807
  data_list.[N].agent_update_time
    integer    **参数解释**
    Agent更新时间，毫秒级时间戳
    **取值范围**
    0-9223372036854775807
  data_list.[N].upgradable
    boolean    **参数解释**
    Agent是否可升级
    **取值范围**
    true或者false
  data_list.[N].outside_host
    boolean    **参数解释**
    是否非本账号主机
    **取值范围**
    true或者false
  data_list.[N].container_type
    string    **参数解释**
    容器类型
    **取值范围**
    字符长度0-32位
  data_list.[N].wtp_protect_status
    string    **参数解释**
    网页防篡改防护状态
    **取值范围**
    - closed：关闭
    - opened：开启
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_create_time": 1700000000000,
      "agent_id": "2758d2a61598fd9144cfa6b201049e7c0af8c3f1280cd24e3ec95a2f0811a2a2",
      "agent_status": "online",
      "agent_update_time": 1743000000000,
      "agent_version": "5.2.10",
      "asset_value": "common",
      "container_type": 0,
      "detect_result": "undetected",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_time": -1,
      "group_id": "7c659ea3-006f-4687-9f1c-6d975d955f37",
      "group_name": "default",
      "host_id": "caa958ad-a481-4d46-b51e-6861b8864515",
      "host_name": "ecs-r00431580-ubuntu",
      "host_sources": "",
      "host_status": "ACTIVE",
      "open_time": 0,
      "os_bit": "64",
      "os_name": "Ubuntu",
      "os_type": "Linux",
      "outside_host": false,
      "policy_group_id": "",
      "policy_group_name": "",
      "private_ip": "192.168.0.182",
      "protect_status": "closed",
      "public_ip": "100.85.123.9",
      "resource_id": "60f08ea4-c74e-4a45-be1c-3c057e373af2",
      "service_provider_name": "",
      "two_factor_auth": false,
      "version": "hss.version.basic"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
