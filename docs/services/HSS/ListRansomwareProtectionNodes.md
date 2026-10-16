# ListRansomwareProtectionNodes

查询勒索防护服务器列表，与云备份服务配合使用。因此使用勒索相关接口之前确保该局点有云备份服务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ransomware/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --agent_status
    optional    string    query    **参数解释**:
    Agent的状态
    **约束限制**:
    不涉及
    **取值范围**:
    Agent的状态分为六类：
    - installed：已安装
    - online：在线。表示Agent已经成功安装并且与HSS云端防护中心保持连接。
    - offline：离线。表示虽然Agent已经安装，但当前与HSS云端防护中心的连接中断。
    - install_failed：安装失败。表示在尝试安装过程中遇到错误或问题，导致安装未能完成。
    - installing：安装中。表示当前正在进行Agent安装。
    - not_installed ：未安装。表示服务器中尚未安装Agent。
    如果您要筛选除在线以外所有状态的Agent，可设置not_online（仅作为查询条件）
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
    optional    string    query    服务器组ID
  --group_name
    optional    string    query    服务器组名称
  --host_id
    optional    string    query    服务器ID
  --host_ip
    optional    string    query    服务器IP地址，服务器公网IP地址
  --host_name
    optional    string    query    服务器名称
  --host_status
    optional    string    query    主机状态，包含如下3种。
      - 不传参默认为全部。
      - ACTIVE ：正在运行。
      - SHUTOFF ：关机。
  --last_days
    optional    integer    query    查询时间范围天数，1~30天，若不填，则默认查询一天
  --os_type
    optional    string    query    操作系统类型，包含如下2种。
      - Linux ：Linux。
      - Windows ：Windows。
  --policy_id
    optional    string    query    防护策略id
  --policy_name
    optional    string    query    防护策略名称
  --private_ip
    optional    string    query    服务器私有IP
  --protect_policy_name
    optional    string    query    勒索防护策略名称
  --ransom_protection_status
    optional    string    query    勒索防护状态，包含如下6种。
      - closed ：未开启。
      - opened ：防护中。
      - opening ：开启中。
      - closing ：关闭中。
      - protect_failed：防护失败。
      - protect_degraded：防护降级。
```

## 请求示例

1. 执行 `hcloud HSS ListRansomwareProtectionNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListRansomwareProtectionNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "host_status": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_id": "value",
    "policy_name": "value",
    "private_ip": "value",
    "protect_policy_name": "value",
    "ransom_protection_status": "value"
  }
}
```

```bash
hcloud HSS ListRansomwareProtectionNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    取值0-65535
  data_list.[N].project_id
    string    **参数解释**:
    项目ID
    **取值范围**:
    字符长度0-128
  data_list.[N].enterprise_project_id
    string    **参数解释**:
    企业项目ID
    **取值范围**:
    字符长度0-128
  data_list.[N].host_id
    string    **参数解释**:
    服务器ID
    **取值范围**:
    字符长度0-128
  data_list.[N].agent_id
    string    **参数解释**:
    Agent ID
    **取值范围**:
    字符长度0-128
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度0-128
  data_list.[N].host_ip
    string    **参数解释**:
    弹性公网IP地址
    **取值范围**:
    字符长度0-128
  data_list.[N].private_ip
    string    **参数解释**:
    私有IP地址
    **取值范围**:
    字符长度0-128
  data_list.[N].os_type
    string    **参数解释**:
    操作系统类型
    **取值范围**:
      包含如下2种。
        - Linux ：Linux。
        - Windows ：Windows。
  data_list.[N].os_name
    string    **参数解释**:
    系统名称
    **取值范围**:
    字符长度0-128
  data_list.[N].host_status
    string    **参数解释**:
    服务器状态
    **取值范围**:
    包含如下2种。
      - ACTIVE ：运行中。
      - SHUTOFF ：关机。
  data_list.[N].ransom_protection_status
    string    **参数解释**:
    勒索防护状态
    **取值范围**:
    包含如下6种。
      - closed ：未开启。
      - opened ：防护中。
      - opening ：开启中。
      - closing ：关闭中。
      - protect_failed：防护失败。
      - protect_degraded：防护降级
  data_list.[N].ransom_protection_fail_reason
    string    **参数解释**:
    勒索防护失败细分原因
    **取值范围**:
    包含如下4种。
      - driver_load_failed ：驱动加载失败。
      - protect_interrupted ：防护中断。
      - decoy_deploy_totally_failed ：全部诱饵部署失败。
      - decoy_deploy_partially_failed ：部分诱饵部署失败。
  data_list.[N].failed_decoy_dir
    string    **参数解释**:
    诱饵防护失败的目录（仅部分诱饵部署失败状态有值）
    **取值范围**:
    字符长度0-512
  data_list.[N].agent_version
    string    **参数解释**:
    agent版本
    **取值范围**:
    字符长度1-128
  data_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
    包含如下2种。
    - closed ：未防护。
    - opened ：防护中。
  data_list.[N].group_id
    string    **参数解释**:
    服务器组ID
    **取值范围**:
    字符长度1-128
  data_list.[N].group_name
    string    **参数解释**:
    服务器组名称
    **取值范围**:
    字符长度1-128
  data_list.[N].protect_policy_id
    string    **参数解释**:
    防护策略ID
    **取值范围**:
    字符长度1-128
  data_list.[N].protect_policy_name
    string    **参数解释**:
    防护策略名称
    **取值范围**:
    字符长度1-128
  data_list.[N].backup_error.error_code
    integer    **参数解释**:
    错误编码
    **取值范围**:
    包含如下4种。
      - 0 ：无错误信息。
      - 1 ：已绑定至其它存储库，无法开启备份。
      - 2 ：备份库已超过最大限额。
      - 3 ：CBR接口调用异常。
  data_list.[N].backup_error.error_description
    string    **参数解释**:
    错误描述
    **取值范围**:
    字符长度1-128
  data_list.[N].backup_protection_status
    string    **参数解释**:
    是否开启备份
    **取值范围**:
    包含如下3种。
      - failed_to_turn_on_backup: 无法开启备份
      - closed ：关闭。
      - opened ：开启。
  data_list.[N].count_protect_event
    integer    **参数解释**:
    防护事件数
    **取值范围**:
    取值0-2097152
  data_list.[N].count_backuped
    integer    **参数解释**:
    已有备份数
    **取值范围**:
    取值0-2097152
  data_list.[N].agent_status
    string    **参数解释**:
    Agent状态
    **取值范围**:
      - installed：已安装。已安装状态包含以下四种情况：
      - online：在线。表示Agent已经成功安装并且与HSS云端防护中心保持连接。
      - offline：离线。表示虽然Agent已经安装，但当前与HSS云端防护中心的连接中断。
      - install_failed：安装失败。表示在尝试安装过程中遇到错误或问题，导致安装未能完成。
      - installing：安装中。表示当前正在进行Agent安装。
      - not_installed ：未安装。表示服务器中尚未安装Agent。
  data_list.[N].version
    string    **参数解释**:
    主机开通的版本
       **取值范围**:
    包含如下7种输入：
      - hss.version.null ：无。
      - hss.version.basic ：基础版。
      - hss.version.advanced ：专业版。
      - hss.version.enterprise ：企业版。
      - hss.version.premium ：旗舰版。
      - hss.version.wtp ：网页防篡改版。
      - hss.version.container.enterprise ：容器版。
  data_list.[N].host_source
    string    **参数解释**:
    服务器类型
    **取值范围**:
    包含如下3种输入：
      - ecs ：弹性云服务器。
      - outside ：线下主机。
      - workspace ：云桌面。
  data_list.[N].vault_id
    string    **参数解释**:
    存储库ID
    **取值范围**:
    字符长度0-128
  data_list.[N].vault_name
    string    **参数解释**:
    存储库名称
    **取值范围**:
    字符长度0-128
  data_list.[N].vault_size
    integer    **参数解释**:
    总容量，单位GB
    **取值范围**:
    取值0-2097152
  data_list.[N].vault_used
    integer    **参数解释**:
    已使用容量，单位MB
    **取值范围**:
    取值0-2097152
  data_list.[N].vault_allocated
    integer    **参数解释**:
    已分配容量，单位GB，指绑定的服务器大小
    **取值范围**:
    取值0-2097152
  data_list.[N].vault_charging_mode
    string    **参数解释**:
    存储库创建模式
    **取值范围**:
    包含如下2种：
    - 按需：post_paid
    - 包周期：pre_paid
  data_list.[N].vault_status
    string    **参数解释**:
    存储库状态。
    **取值范围**:
    包含如下5种：
      - available ：可用。
      - lock ：被锁定。
      - frozen：冻结。
      - deleting：删除中。
      - error：错误。
  data_list.[N].backup_policy_id
    string    **参数解释**:
    备份策略ID，若为空，则为未绑定状态，若不为空，通过backup_policy_enabled字段判断策略是否启用。
    **取值范围**:
    字符长度1-128
  data_list.[N].backup_policy_name
    string    **参数解释**:
    备份策略名称
    **取值范围**:
    字符长度1-128
  data_list.[N].backup_policy_enabled
    boolean    **参数解释**:
    策略是否启用
    **取值范围**:
    包含如下2种：
      - true ：策略已启用。
      - false ：策略未启用。
  data_list.[N].resources_num
    integer    **参数解释**:
    已绑定服务器（个）
    **取值范围**:
    取值0-2097152
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "2758d2a61598fd9144cfa6b201049e7c0af8c3f1280cd24e3ec95a2f0811a2a2",
      "agent_status": "online",
      "backup_error": {
        "error_code": 1,
        "error_description": "已绑定至其它存储库，无法开启备份"
      },
      "backup_protection_status": "failed_to_turn_on_backup",
      "count_backuped": 0,
      "count_protect_event": 0,
      "group_id": "7c659ea3-006f-4687-9f1c-6d975d955f37",
      "group_name": "333",
      "host_id": "caa958ad-a481-4d46-b51e-6861b8864515",
      "host_ip": "100.85.119.68",
      "host_name": "Euler",
      "host_status": "ACTIVE",
      "os_name": "EulerOS",
      "os_type": "Linux",
      "private_ip": "100.85.123.9",
      "protect_policy_id": "0253edfd-30e7-439d-8f3f-17c54c99706",
      "protect_policy_name": "tst",
      "protect_status": "opened",
      "ransom_protection_status": "opened"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
