# ListWtpProtectHost

查询网页防篡改防护列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/webtamper/hosts`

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
    字符长度1-128位
    **默认取值**:
    不涉及
  --agent_status
    optional    string    query    **参数解释**:
    Agent状态。
    **约束限制**:
    不涉及
    **取值范围**:
    - not_installed : agent未安装。
    - online : agent在线。
    - offline : agent不在线。
    
    **默认取值**:
    无
  --asset_value
    optional    string    query    **参数解释**：
    资产重要性
    **约束限制**：
    不涉及
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
    **默认取值**：
    无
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
  --group_name
    optional    string    query    **参数解释**:
    服务器组名称。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    无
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
    网页防篡改防护开启状态。
    **约束限制**:
    不涉及
    **取值范围**:
    - opened ：已开启网页防篡改防护。
    
    **默认取值**:
    无
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --rasp_status
    optional    string    query    **参数解释**:
    动态网页防篡改防护开启状态。
    **约束限制**:
    不涉及
    **取值范围**:
    - opened ：已开启动态网页防篡改防护。
    - closed ：未开启动态网页防篡改防护。
    
    **默认取值**:
    无
  --wtp_status
    optional    string    query    **参数解释**:
    网页防篡改详细防护状态。
    **约束限制**:
    不涉及
    **取值范围**:
    - opened : 防护中。
    - opening : 开启中。
    - open_failed : 防护失败。
    - partial_protection : 部分防护。
    - protection_interruption : 防护中断。
    
    **默认取值**:
    无
```

## 请求示例

1. 执行 `hcloud HSS ListWtpProtectHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWtpProtectHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "asset_value": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "private_ip": "value",
    "protect_status": "value",
    "public_ip": "value",
    "rasp_status": "value",
    "wtp_status": "value"
  }
}
```

```bash
hcloud HSS ListWtpProtectHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].group_id
    string    **参数解释**：
    策略组ID
    **取值范围**：
    字符长度36-64位
  data_list.[N].group_name
    string    **参数解释**:
    服务器组名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].os_bit
    string    **参数解释**：
    操作系统位数
    **取值范围**：
    字符长度1-64位
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].protect_status
    string    **参数解释**:
    网页防篡改防护状态
    **取值范围**:
    - opening : 开启中。
    - opened : 防护中。
    - closed : 未防护。
    - open_failed : 防护失败。
    - partial_protection : 部分防护。
    - protection_interruption : 防护中断。
    - protection_pause : 防护暂停。
  data_list.[N].charging_mode
    string    **参数解释**：
    计费模式
    **取值范围**：
    - packet_cycle ：包年/包月。
    - on_demand ：按需计费。
  data_list.[N].resource_id
    string    **参数解释**：
    资源ID
    **取值范围**：
    字符长度0-128位
  data_list.[N].rasp_protect_status
    string    **参数解释**:
    动态网页防篡改防护开启状态
    **取值范围**:
    - opened ：已开启动态网页防篡改防护。
    - closed ：未开启动态网页防篡改防护。
  data_list.[N].anti_tampering_times
    integer    **参数解释**:
    近7天静态网页防篡改攻击次数
    **取值范围**:
    最小值0，最大值2000000000
  data_list.[N].detect_tampering_times
    integer    **参数解释**:
    近7天动态网页防篡改攻击次数
    **取值范围**:
    最小值0，最大值2000000000
  data_list.[N].os_name
    string    **参数解释**：
    操作系统名称
    **取值范围**：
    字符长度0-128位
  data_list.[N].os_version
    string    **参数解释**：
    操作系统版本
    **取值范围**：
    字符长度0-256位
  data_list.[N].host_status
    string    **参数解释**:
    服务器状态
    **取值范围**:
    - ACTIVE ：运行中。
    - SHUTOFF ：关机。
    - BUILDING ：创建中。
    - ERROR ：故障。
  data_list.[N].agent_status
    string    **参数解释**:
    Agent状态
    **取值范围**:
    - not_installed：未安装。
    - online：在线。
    - offline：离线。
  data_list.[N].protect_dir_num
    integer    **参数解释**:
    防护目录数
    **取值范围**:
    最小值0，最大值50
  data_list.[N].abnormal_dir_list.[N]
    array<string>    **参数解释**:
    防护目录
    **取值范围**:
    字符长度0-512位
  data_list.[N].abnormal_reason
    integer    **参数解释**:
    防护失败原因，仅当存在防护状态是防护失败的防护目录时返回。
    **取值范围**:
    - 1 ：某一个防护目录的路径不存在。
    - 2 ：多个防护目录的路径不存在。
    - 7 ：某一个防护目录未防护。
    - 8 ：多个防护目录未防护。
    - 10 ：某一个防护目录是网络文件系统。
    - 11 ：多个防护目录是网络文件系统。
  data_list.[N].backup_host_id
    string    **参数解释**：
    远端备份服务器ID，仅当Linux服务器开启远端备份功能时返回。
    **取值范围**：
    字符长度0-64位
  data_list.[N].interrupt_reason
    string    **参数解释**：
    防护中断原因，仅当防护状态是防护中断时返回。
    **取值范围**：
    字符长度0-256位
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_status": "online",
      "anti_tampering_times": 0,
      "asset_value": "important",
      "detect_tampering_times": 0,
      "group_name": "testGroup",
      "host_id": "000411f9-42a7-4acd-80e6-f7b9d3db895f",
      "host_name": "test",
      "host_status": "ACTIVE",
      "os_bit": "64",
      "os_name": "EulerOS",
      "os_type": "Linux",
      "os_version": "2.3",
      "private_ip": "192.168.0.70,fe80::f816:3eff:fed4:c4d7",
      "protect_dir_num": 10,
      "protect_status": "opened",
      "public_ip": "192.168.0.71",
      "rasp_protect_status": "opened"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
