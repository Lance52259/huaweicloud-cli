# ListAiInstances

查询AI智能体列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/ai/instances/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --limit
    optional    integer    body    **参数解释**：
    查询数量
    **约束限制**：
    不涉及
    **取值范围**：
    1~200
    **默认取值**：
    不涉及
  --offset
    optional    integer    body    **参数解释**：
    查询起始位置
    **约束限制**：
    不涉及
    **取值范围**：
    0~2000000
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud HSS ListAiInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    AI智能体实例的总数
    **取值范围**：
    0~2000000
  data_list.[N].agent_name
    string    **参数解释**：
    智能体名字
    **取值范围**：
    字符长度为1-128位
  data_list.[N].agent_id
    string    **参数解释**：
    智能体ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].runtime_name
    string    **参数解释**：
    智能体运行时名字
    **取值范围**：
    字符长度为1-128位
  data_list.[N].runtime_id
    string    **参数解释**：
    智能体运行时ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].sdk_status
    string    **参数解释**：
    SDK检测状态
    **取值范围**：
    - open：开启
    - close：关闭
  data_list.[N].source
    string    **参数解释**：
    智能体的来源
    **取值范围**：
    - AgentArts
    - OfficeClaw
    - OpenClaw
  data_list.[N].agent_type
    string    **参数解释**：
    智能体类型
    **取值范围**：
    - agent：单智能体。
    - chat：工作流。
    - controller：多智能体。
    - teamAgent：团队智能体。
  data_list.[N].session_number
    integer    **参数解释**：
    会话数量
    **取值范围**：
    0~2147483647
  data_list.[N].project_id
    string    **参数解释**：
    项目ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].enterprise_project_id
    string    **参数解释**：
    企业项目ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].image_url
    string    **参数解释**：
    镜像url
    **取值范围**：
    字符长度为1-512位
  data_list.[N].instance_create_time
    integer    **参数解释**：
    智能体实例的创建时间，毫秒时间戳
    **取值范围**：
    0~9223372036854775807
  data_list.[N].instance_update_time
    integer    **参数解释**：
    智能体实例的更新时间，毫秒时间戳
    **取值范围**：
    0~9223372036854775807
  data_list.[N].trace_alarm_number
    integer    **参数解释**：
    行为轨迹告警数量
    **取值范围**：
    0~2147483647
  data_list.[N].runtime_alarm_number
    integer    **参数解释**：
    运行时告警数量
    **取值范围**：
    0~2147483647
  data_list.[N].policy_group_type
    integer    **参数解释**：
    策略组类型
    **取值范围**：
    - 0：Agent运行时防护-OfficeAce
    - 1：Agent行为轨迹检测-OfficeAce
    - 2：Agent角色限定
    - 3：Agent运行时防护-AgentArts
    - 4：Agent行为轨迹检测-AgentArts
    - 5：Agent运行时防护-OpenClaw
    - 6：Agent运行时防护-其他三方Claw
  data_list.[N].policy_info_list.[N].policy_group_name
    string    **参数解释**:
    策略组名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].policy_info_list.[N].policy_group_id
    string    **参数解释**：
    策略组ID
    **取值范围**：
    字符长度1-20位
  data_list.[N].policy_info_list.[N].policy_group_type
    integer    **参数解释**：
    策略组类型
    **取值范围**：
    - 0：Agent运行时防护-OfficeAce
    - 1：Agent行为轨迹检测-OfficeAce
    - 2：Agent角色限定
    - 3：Agent运行时防护-AgentArts
    - 4：Agent行为轨迹检测-AgentArts
    - 5：Agent运行时防护-OpenClaw
    - 6：Agent运行时防护-其他三方Claw
  data_list.[N].policy_info_list.[N].policy_group_enabled
    boolean    **参数解释**:
    策略组是否启用
    **取值范围**:
    - true：已启用
    - false：未启用
  data_list.[N].policy_info_list.[N].is_default
    boolean    **参数解释**:
    是否是默认策略
    **取值范围**:
    - false：否
    - true：是
  data_list.[N].agent_runtime_env
    string    **参数解释**：
    智能体运行环境
    **取值范围**：
    - ECS
    - CCE
    - Others
    - AgentArts
    - OfficeClaw
  data_list.[N].cluster_id
    string    **参数解释**：
    集群ID，仅agent_runtime_env为CCE时返回
    **取值范围**：
    字符长度为1-128位
  data_list.[N].cluster_type
    string    **参数解释**：
    集群类型
    **取值范围**：
    - CCE：云容器引擎
  data_list.[N].cluster_name
    string    **参数解释**：
    集群名称，仅agent_runtime_env为CCE时返回
    **取值范围**：
    字符长度为1-256位
  data_list.[N].host_name
    string    **参数解释**：
    服务器名称
    **取值范围**：
    字符长度为1-256位
  data_list.[N].public_ip
    string    **参数解释**：
    服务器公网IP地址
    **取值范围**：
    字符长度为1-128位
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP地址
    **取值范围**：
    字符长度为1-128位
  data_list.[N].host_status
    string    **参数解释**：
    服务器状态
    **取值范围**：
    - ACTIVE：运行中
    - SHUTOFF：已关机
    - BUILD：创建中
    - ERROR：异常
    - DELETED：已删除
    - REBOOT：重启中
  data_list.[N].host_id
    string    **参数解释**：
    服务器ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux
    - Windows
  data_list.[N].os_name
    string    **参数解释**：
    操作系统名称
    **取值范围**：
    - EulerOS 2.9
    - CentOS 7.9
    - Ubuntu 20.04
    - 其他操作系统名称
  data_list.[N].os_version
    string    **参数解释**：
    操作系统版本号
    **取值范围**：
    字符长度为1-64位
  data_list.[N].kernel_version
    string    **参数解释**：
    操作系统内核版本号
    **取值范围**：
    字符长度为1-128位
  data_list.[N].agent_status
    string    **参数解释**：
    Agent状态
    **取值范围**：
    - online：在线
    - offline：离线
    - not_installed：未安装
    - install_failed：安装失败
    - installing：安装中
  data_list.[N].defender_status
    string    **参数解释**：
    智能体卫士插件状态
    **取值范围**：
    - not_installed：未安装
    - install_failed：安装失败
    - online：在线
    - offline：离线
    - installing：安装中
  data_list.[N].container_id
    string    **参数解释**
    容器实例id
    **取值范围**:
    字符长度0-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "xxxxx266c14ae489fa6549827f03xxxxx",
      "agent_name": "name123",
      "agent_type": "agent",
      "enterprise_project_id": "xxxxx266c14ae489fa6549827f03xxxxx",
      "image_url": "swr.xxx.com/agentarts-studio/jiuwen-runtime-public",
      "instance_create_time": 1747738843456,
      "instance_update_time": 1747738843456,
      "policy_info_list": [
        {
          "policy_group_enabled": true,
          "policy_group_id": 123456,
          "policy_group_name": "policyName001",
          "policy_group_type": 1
        }
      ],
      "project_id": "xxxxx266c14ae489fa6549827f03xxxxx",
      "runtime_id": "xxxxx266c14ae489fa6549827f03xxxxx",
      "runtime_name": "name123",
      "sdk_status": "open",
      "session_number": 10,
      "source": "OfficeClaw"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
