# ListAntiVirusResult

查询病毒扫描结果列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/antivirus/result`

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
  --file_hash
    optional    string    query    **参数解释**：
    文件hash，当前为sha256
    **约束限制**：
    需为合法的SHA256哈希值
    **取值范围**：
    字符长度64位
    **默认取值**：
    不涉及
  --file_hash_list
    optional    array<string>    query    hash列表
  --file_path
    optional    string    query    文件路径
  --handle_status
    optional    string    query    **参数解释**:
    处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下:
      - unhandled：未处理
      - handled：已处理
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
  --id_list
    optional    array<string>    query    id列表
  --malware_name
    optional    string    query    病毒名称
  --manual_isolate
    optional    boolean    query    **参数解释**:
    是否使用手动隔离按钮
    **约束限制**:
    不涉及
    **取值范围**:
    true（已使用手动隔离）、false（未使用手动隔离）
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
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --severities
    optional    string    query    威胁等级，包含如下:
      - Low : 低危
      - Medium : 中危
      - High : 高危
      - Critical : 危急
  --severity_list
    optional    array<string>    query    **参数解释**:
    威胁等级，已废弃
    **约束限制**:
    不涉及
    **取值范围**:
    威胁等级，包含如下:
      - Low：低危
      - Medium：中危
      - High：高危
      - Critical：致命
    **默认取值**:
    不涉及
  --task_name
    optional    string    query    **参数解释**:
    任务名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAntiVirusResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAntiVirusResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "enterprise_project_id": "value",
    "file_hash": "value",
    "file_hash_list": [
      "value1"
    ],
    "file_path": "value",
    "handle_status": "value",
    "host_name": "value",
    "id_list": [
      "value1"
    ],
    "limit": 1,
    "malware_name": "value",
    "manual_isolate": true,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severities": "value",
    "severity_list": [
      "value1"
    ],
    "task_name": "value"
  }
}
```

```bash
hcloud HSS ListAntiVirusResult --cli-profile=profileName --cli-jsonInput=request.json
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
    最小值0，最大值2147483647
  data_list.[N].result_id
    string    病毒查杀结果ID
  data_list.[N].malware_type
    string    **参数解释**：
    病毒类型
    **取值范围**：
    Trojan（木马）、Virus（病毒）、Worm（蠕虫）等
  data_list.[N].malware_name
    string    **参数解释**：
    病毒名称
    **取值范围**：
    字符长度1-128位
  data_list.[N].severity
    string    **参数解释**:
    威胁等级
    **取值范围**:
    包含如下:
      - Low：低危
      - Medium：中危
      - High：高危
      - Critical：致命
  data_list.[N].task_id
    string    **参数解释**：
    任务ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].task_name
    string    **参数解释**:
    任务名称
    **取值范围**:
    最大长度255个unicode字符。
  data_list.[N].file_info.file_path
    string    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info.file_hash
    string    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info.file_size
    integer    **参数解释**:
    文件大小
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  data_list.[N].file_info.file_owner
    string    **参数解释**：
    文件属性
    **取值范围**：
    字符长度0-64位
  data_list.[N].file_info.file_attr
    string    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  data_list.[N].file_info.file_ctime
    integer    文件创建时间
  data_list.[N].file_info.file_mtime
    integer    **参数解释**：
    文件更新时间
    **取值范围**：
    非负长整数，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
  data_list.[N].resource_info.host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].resource_info.host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].resource_info.agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  data_list.[N].resource_info.private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].resource_info.public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].resource_info.os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].resource_info.host_status
    string    **参数解释**:
    服务器状态
    **取值范围**:
    包含如下4种
      - ACTIVE：运行中
      - SHUTOFF：关机
      - BUILDING：创建中
      - ERROR：故障
  data_list.[N].resource_info.agent_status
    string    **参数解释**:
    Agent的运行状态
    **取值范围**:
    包含如下5种
      - installed：已安装
      - not_installed：未安装
      - online：在线
      - offline：离线
      - install_failed：安装失败
      - installing：安装中
  data_list.[N].resource_info.protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
    包含如下2种
    - closed：未防护
    - opened：防护中
  data_list.[N].resource_info.asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].resource_info.os_name
    string    **参数解释**:
    操作系统名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].resource_info.os_version
    string    **参数解释**:
    操作系统版本
    **取值范围**:
    字符长度0-64位
  data_list.[N].event_type
    integer    **参数解释**:
    病毒查杀结果对应的事件类型标识
    **取值范围**:
    0-10（具体含义：0=文件病毒事件、1=内存病毒事件...，详见产品错误码/枚举文档）
  data_list.[N].occur_time
    integer    **参数解释**：
    发生时间，毫秒
    **取值范围**：
    最小值0，最大值9223372036854775807，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算），单位：ms
  data_list.[N].handle_status
    string    **参数解释**：
    处理状态
    **取值范围**：
    - unhandled：未处理
    - handled：已处理
  data_list.[N].handle_method
    string    **参数解释**:
    处理方式
    **取值范围**:
    包含如下:
      - mark_as_handled：手动处理
      - ignore：忽略
      - add_to_alarm_whitelist：加入告警白名单
      - isolate_and_kill：隔离文件
      - unhandle：取消手动处理
      - do_not_ignore：取消忽略
      - remove_from_alarm_whitelist：删除告警白名单
      - do_not_isolate_or_kill：取消隔离文件
  data_list.[N].memo
    string    **参数解释**
    备注信息
    **取值范围**
    字符长度0-512位
  data_list.[N].operate_accept_list.[N]
    array<string>    **参数解释**：
    处理方式
    **取值范围**：
    - mark_as_handled：手动处理
    - ignore：忽略
    - add_to_alarm_whitelist：加入告警白名单
    - add_to_login_whitelist：加入登录白名单
    - isolate_and_kill：隔离查杀
    - unhandle：取消手动处理
    - do_not_ignore：取消忽略
    - remove_from_alarm_whitelist：删除告警白名单
    - remove_from_login_whitelist：删除登录白名单
    - do_not_isolate_or_kill：取消隔离查杀
  data_list.[N].operate_detail_list.[N].keyword
    string    **参数解释**：
    告警事件关键字，仅用于告警白名单
    **取值范围**：
    字符长度0-128位
  data_list.[N].operate_detail_list.[N].hash
    string    **参数解释**：
    告警事件hash，仅用于告警白名单
    **取值范围**：
    字符长度64位（SHA256哈希）
  data_list.[N].isolate_tag
    string    **参数解释**:
    自动隔离查杀标识
    **取值范围**:
    字符长度1-16位，枚举值为“auto_isolate”（自动隔离）、“manual”（手动操作）、“none”（未隔离）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "event_type": 1,
      "file_info": {
        "file_attr": "-rw-r--r--",
        "file_ctime": 1737465650731,
        "file_hash": "a87****80203c5466b66363ea4d5****5400f2d3e30448d6930ab722b5",
        "file_mtime": 1737465650731,
        "file_owner": "root",
        "file_path": "/root/Malware_Samples/IRC-Robot/a87b13391818*****5466b66363ea4d*******f2d3e30448d6930ab722b5",
        "file_size": 5028448
      },
      "handle_status": "unhandled",
      "malware_name": "Linux.Trojan.Ircbot",
      "malware_type": "Trojan",
      "occur_time": 1737465650731,
      "operate_accept_list": [
        "mark_as_handled",
        "ignore",
        "add_to_alarm_whitelist",
        "manual_isolate_and_kill"
      ],
      "operate_detail_list": [
        {
          "hash": "a87b1339181880203c5466b66363ea4d54*****d3e30448d6930ab722b5",
          "keyword": "a87b1339181880203c5******95400f2d3e30448d6930ab722b5"
        }
      ],
      "resource_info": {
        "agent_id": "50a1154572*****f934415cdd6817af90a905c5****951a2265003df8e9",
        "agent_status": "online",
        "asset_value": "common",
        "host_id": "b4****be-4c28-4bf3-8070-fde***c6689",
        "host_name": "h00657476-linux-不要动不要删",
        "host_status": "ACTIVE",
        "os_name": "HCE OS",
        "os_type": "Linux",
        "os_version": "2.0",
        "private_ip": "192.168.0.**",
        "protect_status": "opened",
        "public_ip": "100.93.10.***"
      },
      "result_id": "f989**25-b3a4-4d88-b05a-cc***cd1205",
      "severity": "High",
      "task_id": "cc****7a-bf3c-4b6a-9f77-32857****5504",
      "task_name": "自定义查杀-20250121211946"
    }
  ],
  "total_num": 3849
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
