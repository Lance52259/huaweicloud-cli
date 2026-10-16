# ListAntivirusHandleHistory

查询病毒扫描历史处置记录列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/antivirus/handle-history`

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
  --event_type
    optional    integer    query    **参数解释**:
    事件类型
    **约束限制**:
    不涉及
    **取值范围**:
    0（病毒查杀事件）、1（恶意文件处置事件）
    **默认取值**:
    不涉及
  --file_path
    optional    string    query    **参数解释**：
    文件路径
    **约束限制**：
    不涉及
    **取值范围**：
    字符数1-512位
    **默认取值**：
    不涉及
  --handle_method
    optional    string    query    **参数解释**:
    处理方式
    **约束限制**:
    不涉及
    **取值范围**:
    处理方式，包含如下:
      - mark_as_handled：手动处理
      - ignore：忽略
      - add_to_alarm_whitelist：加入告警白名单
      - manual_isolate_and_kill：手动隔离查杀
      - auto_isolate_and_kill：自动隔离查杀
      - unhandle：取消手动处理
      - do_not_ignore：取消忽略
      - remove_from_alarm_whitelist：删除告警白名单
      - do_not_isolate_or_kill：取消隔离文件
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
  --malware_name
    optional    string    query    **参数解释**:
    病毒名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --sort_dir
    optional    string    query    **参数解释**:
    排序的顺序
    **约束限制**:
    不涉及
    **取值范围**:
      - asc：正序
      - desc：倒序
    
    **默认取值**:
    正序排序
  --sort_key
    optional    string    query    **参数解释**:
    排序字段
    **约束限制**:
    不涉及
    **取值范围**:
    handle_time（处置时间）
    **默认取值**:
    不涉及
  --user_name
    optional    string    query    **参数解释**:
    用户名
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListAntivirusHandleHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAntivirusHandleHistory --skeleton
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
    "event_type": 1,
    "file_path": "value",
    "handle_method": "value",
    "host_name": "value",
    "limit": 1,
    "malware_name": "value",
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "severities": "value",
    "severity_list": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud HSS ListAntivirusHandleHistory --cli-profile=profileName --cli-jsonInput=request.json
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
    string    威胁等级，包含如下:
      - Security：安全
      - Low: 低危
      - Medium: 中危
      - High: 高危
      - Critical: 危急
  data_list.[N].file_path
    string    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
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
  data_list.[N].notes
    string    **参数解释**
    备注信息
    **取值范围**
    字符长度0-512位
  data_list.[N].handle_time
    integer    **参数解释**:
    处置时间
    **取值范围**:
    非负长整数，时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算）；单位：ms
  data_list.[N].user_name
    string    **参数解释**:
    用户名
    **取值范围**:
    字符长度1-64位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "asset_value": "common",
      "file_path": "/root/Malware_Samples/IRC-Robot/c77ba47e",
      "handle_method": "mark_as_handled",
      "handle_status": "handled",
      "handle_time": 1736925153481,
      "host_name": "111",
      "malware_name": "Linux.Trojan.Ircbot",
      "malware_type": "Trojan",
      "notes": "本次处理了1个病毒文件，作为记录便于查看。",
      "occur_time": 1736923907117,
      "private_ip": "192.168.0.93",
      "public_ip": "100.93.10.247",
      "result_id": "d8980c20-fd83-418a-a9c1-1abe9044ee3a",
      "severity": "High",
      "user_name": "1111"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
