# ListRaspEvents

查询应用防护事件列表：展示防护事件相关信息，包含告警级别、服务器名称、告警名称、告警时间、攻击源ip、攻击源url数据。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    integer    query    **参数解释**:
    查询时间段的终止时间，毫秒级时间戳(ms)
    **约束限制**:
    不涉及
    **取值范围**:
    取值0-9223372036854775807
    **默认取值**:
    无
  --start_time
    required    integer    query    **参数解释**:
    应用防护事件的查询起始时间（Unix时间戳），与end_time配合筛选指定时间段内的事件
    **时间格式**
    Unix时间戳（精确到毫秒，如1736414463000表示2024-12-10 10:41:03）
    **约束限制**:
    需小于end_time，否则返回空结果；时间戳需为有效时间（1970-01-01 00:00:00至今）
    **取值范围**:
    取值0-9223372036854775807
    **默认取值**:
    无
  --app_type
    optional    string    query    **参数解释**
    应用防护的应用类型，用于筛选指定类型应用的防护事件
    **约束限制**
    当前仅支持java类型，传其他值返回空结果，区分大小写
    **取值范围**
    - java：Java语言开发的应用防护事件
    **默认取值**
    无（查询所有支持的应用类型事件）
  --attack_tag
    optional    string    query    **参数解释**
    应用防护事件的攻击类型标识，用于筛选指定攻击类型的事件
    **约束限制**
    取值区分大小写，必须与指定格式一致，否则返回空结果
    **取值范围**
    - Attack Success：攻击成功
    - Attack Attempt：攻击尝试
    - Attack Blocked：攻击被阻断
    - Abnormal Behavior：异常行为
    - Collapsible Host：主机失陷
    - System Vulnerability：系统脆弱性
    **默认取值**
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
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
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
  --protect_status
    optional    string    query    **参数解释**
    应用防护的启用状态，用于筛选指定防护状态下的事件
    **约束限制**
    取值区分大小写，必须在指定范围内，否则返回空结果
    **取值范围**
    - closed：未开启防护
    - opened：已开启防护
    **默认取值**
    无（查询所有防护状态的事件）
  --severity
    optional    string    query    **参数解释**
    应用防护事件的告警级别，用于筛选指定严重程度的事件
    **约束限制**
    取值必须在指定范围内，否则返回空结果
    **取值范围**
    - Security：信息级
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：紧急
    **默认取值**
    无
```

## 请求示例

1. 执行 `hcloud HSS ListRaspEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListRaspEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "attack_tag": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "protect_status": "value",
    "severity": "value",
    "start_time": 1
  }
}
```

```bash
hcloud HSS ListRaspEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    符合所有筛选条件的应用防护事件总数，用于分页计算总页数
    **取值范围**
    取值0-9223372036854775807
  data_list.[N].host_name
    string    **参数解释**
    应用防护事件所属云服务器的名称，用于标识事件来源主机
    **取值范围**
    字符长度1-64位，支持中文、英文、数字、短横线、下划线，符合华为云ECS命名规范
  data_list.[N].private_ip
    string    **参数解释**
    应用防护事件所属云服务器的私有IP地址，用于定位事件来源主机的网络位置
    **取值范围**
    符合IPv4格式的字符串（如192.168.0.97），支持多个私有IP用逗号分隔
  data_list.[N].alarm_time
    integer    **参数解释**
    应用防护事件的发生时间，以Unix时间戳（毫秒级）表示
    **时间格式**
    可转换为YYYY-MM-DD HH:MM:SS格式（如1736414463000对应2024-12-10 10:41:03）
    **取值范围**
    Unix时间戳（毫秒级），取值0-为当前系统时间戳
  data_list.[N].event_name
    string    **参数解释**
    应用防护事件的具体名称，标识事件对应的攻击类型（如ExpressionInject表示表达式注入攻击）
    **取值范围**
    字符长度1-128位，支持英文、数字、下划线，为系统预定义的攻击类型标识
  data_list.[N].severity
    string    **参数解释**
    应用防护事件的告警级别，用于筛选指定严重程度的事件
    **约束限制**
    取值必须在指定范围内，否则返回空结果
    **取值范围**
    - Security：信息级
    - Low：低危
    - Medium：中危
    - High：高危
    - Critical：紧急
    **默认取值**
    无
  data_list.[N].req_src_ip
    string    **参数解释**
    发起攻击的源IP地址，可能是公网IP或内网IP，用于定位攻击来源
    **取值范围**
    符合IPv4或IPv6格式的字符串，支持单个IP或IP段（如127.0.0.1、2001:db8::1）
  data_list.[N].app_stack
    string    **参数解释**
    应用防护事件发生时的应用程序调用堆栈信息，用于定位漏洞触发点
    **取值范围**
    字符长度0-4096位，支持英文、数字、符号等堆栈信息常见字符，为空表示无堆栈数据
  data_list.[N].attack_input_name
    string    **参数解释**
    攻击请求中的附属字段名称（如请求头字段、表单字段等），用于标识攻击载荷的传入字段
    **取值范围**
    字符长度0-256位，支持英文、数字、符号等HTTP请求字段常见字符，为空表示无相关字段
  data_list.[N].attack_input_value
    string    **参数解释**
    攻击请求中包含的恶意载荷数据（如注入脚本、恶意命令等），用于分析攻击手段
    **取值范围**
    字符长度0-2048位，支持各类字符（含特殊字符），为空表示无恶意载荷
  data_list.[N].query_string
    string    **参数解释**
    攻击请求的URL查询字符串部分（即?后的参数），用于分析攻击请求的参数传递方式
    **取值范围**
    字符长度0-1024位，支持URL编码后的字符，为空表示无查询字符串
  data_list.[N].req_headers
    string    **参数解释**
    攻击请求的HTTP请求头信息，以JSON格式存储，包含User-Agent、Host等字段
    **取值范围**
    字符长度0-4096位，为JSON格式字符串，字段名和值支持常见HTTP头字符，为空表示无请求头信息
  data_list.[N].req_method
    string    **参数解释**
    攻击请求使用的HTTP方法（如GET、POST），用于分析攻击的请求类型
    **取值范围**
    字符长度3-10位，支持标准HTTP方法（GET、POST、PUT、DELETE等），区分大小写
  data_list.[N].req_params
    string    **参数解释**
    攻击请求的请求体参数（如POST请求的表单数据），用于分析攻击的参数传递内容
    **取值范围**
    字符长度0-2048位，支持表单编码或JSON格式字符，为空表示无请求体参数
  data_list.[N].req_path
    string    **参数解释**
    攻击请求的URL路径部分（不含查询字符串），用于定位攻击的目标接口
    **取值范围**
    字符长度0-512位，支持URL路径字符（如/、字母、数字、短横线、下划线），为空表示根路径
  data_list.[N].req_protocol
    string    **参数解释**
    攻击请求使用的HTTP协议版本（如HTTP/1.1），用于分析攻击的协议环境
    **取值范围**
    字符长度5-10位，支持HTTP/1.0、HTTP/1.1、HTTP/2等标准协议版本
  data_list.[N].req_url
    string    **参数解释**
    攻击请求的完整URL地址（含协议、主机、路径、查询字符串），用于完整还原攻击请求
    **取值范围**
    字符长度0-1024位，符合URL格式规范，为空表示无完整URL信息
  data_list.[N].attack_tag
    string    **参数解释**
    应用防护事件的攻击类型标识，与请求参数的攻击标识对应（格式为小写下划线）
    **取值范围**
    - Attack Success：攻击成功
    - Attack Attempt：攻击尝试
    - Attack Blocked：攻击被阻断
    - Abnormal Behavior：异常行为
    - Collapsible Host：主机失陷
    - System Vulnerability：系统脆弱性
  data_list.[N].chk_probe
    string    **参数解释**:
    检测到该攻击事件的RASP探针标识，用于定位探针类型和检测模块
    **取值范围**:
    字符长度1-128位，支持英文、数字、点号、短横线、下划线，为系统预定义的探针标识
  data_list.[N].chk_rule
    string    **参数解释**
    触发该防护事件的检测规则唯一标识，用于关联具体的防护规则配置
    **取值范围**
    字符长度1-64位，支持英文、数字、下划线，为系统预定义的规则标识（如ExpressionInject）
  data_list.[N].chk_rule_desc
    string    **参数解释**
    触发该防护事件的检测规则详细描述，说明规则的检测逻辑和目的
    **取值范围**
    字符长度0-512位，支持中文、英文、数字、常用标点符号，为空表示无规则描述
  data_list.[N].exist_bug
    string    **参数解释**
    标识该防护事件是否因应用存在漏洞导致（yes表示存在漏洞，no表示不存在）
    **取值范围**
    - yes：存在漏洞
    - no：不存在漏洞
    - unknown：未知
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "alarm_time": 1736414463000,
      "app_stack": "com.huawei.hisec.secshield.vulnsblock.**********shieldAndEscapeReturn(*******:225)",
      "attack_input_name": "request_body",
      "attack_input_value": "xxx",
      "attack_tag": "Attack Success",
      "chk_probe": "EI-TemplateAwareExpressionParser.parseExpression",
      "chk_rule": "ExpressionInject",
      "chk_rule_desc": "the length of the expression over max length, length: 2908",
      "event_name": "ExpressionInject",
      "exist_bug": "yes",
      "host_name": "test-lmh-003",
      "private_ip": "192.168.0.97",
      "query_string": "",
      "req_headers": "{\"accept\":[\"*/*\"],\"host\":[\"127.0.0.1:8080\"],\"user-agent\":[\"curl/7.81.0\"]}",
      "req_method": "GET",
      "req_params": "",
      "req_path": "",
      "req_protocol": "HTTP/1.1",
      "req_src_ip": "127.0.0.1",
      "req_url": "/fileless",
      "severity": "High"
    }
  ],
  "total_num": 21
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
