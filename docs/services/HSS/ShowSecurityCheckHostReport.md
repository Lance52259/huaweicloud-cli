# ShowSecurityCheckHostReport

查询指定服务器的安全体检报告。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/security-check/host-report/{{host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --scan_time
    required    integer    query    **参数解释**:
    安全体检时间
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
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
```

## 请求示例

```bash
hcloud HSS ShowSecurityCheckHostReport --cli-profile=profileName --project_id=value --host_id=value --scan_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_result.host_info.host_name
    string    **参数解释**：
    服务器名称
    **取值范围**：
    不涉及
  host_result.host_info.host_id
    string    **参数解释**：
    服务器ID
    **取值范围**：
    不涉及
  host_result.host_info.private_ip
    string    **参数解释**：
    私有IP地址
    **取值范围**：
    不涉及
  host_result.host_info.public_ip
    string    **参数解释**：
    公网IP地址
    **取值范围**：
    不涉及
  host_result.host_info.os_type
    string    **参数解释**：
    系统类型
    **取值范围**：
    不涉及
  host_result.severity
    string    **参数解释**：
    风险级别
    **取值范围**：
    - high：高危
    - medium：中危
    - low：低危
    - safe：安全，无风险
  host_result.risk_rating
    integer    **参数解释**：
    风险评分
    **取值范围**：
    不涉及
  host_result.risk_num
    integer    **参数解释**：
    风险数量
    **取值范围**：
    不涉及
  host_result.scan_time
    integer    **参数解释**：
    最新检测时间
    **取值范围**：
    不涉及
  host_status
    string    **参数解释**：
    服务器运行状态
    **取值范围**：
    - ACTIVE：运行中
    - SHUTOFF：关机
    - BUILDING：创建中
    - ERROR：故障
  scan_period_start
    integer    **参数解释**：
    体检周期开始时间
    **取值范围**：
    不涉及
  scan_period_end
    integer    **参数解释**：
    体检周期结束时间
    **取值范围**：
    不涉及
  risk_rating
    integer    **参数解释**：
    风险评分
    **取值范围**：
    不涉及
  severity
    string    **参数解释**：
    风险级别
    **取值范围**：
    - high：高危
    - medium：中危
    - low：低危
    - safe：安全，无风险
  risk_num
    integer    **参数解释**：
    安全风险数量
    **取值范围**：
    不涉及
  scan_time
    integer    **参数解释**：
    最新检测时间
    **取值范围**：
    不涉及
  free
    boolean    **参数解释**:
    是否是免费安全体检的报告
    **取值范围**:
    - true：免费安全体检的报告
    - false：非免费安全体检的报告
  event_num_info.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**：
    不涉及
  event_num_info.compare_status
    string    **参数解释**：
    与上一周期比较的状态
    **取值范围**：
    - lower：降低
    - increase：增加
    - equals：持平
  event_num_info.compare_num
    integer    **参数解释**：
    与上一周期相差的数量的绝对值
    **取值范围**：
    不涉及
  event_num_info.high_risk_num
    integer    **参数解释**：
    高危风险数量
    **取值范围**：
    不涉及
  vul_num_info.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**：
    不涉及
  vul_num_info.compare_status
    string    **参数解释**：
    与上一周期比较的状态
    **取值范围**：
    - lower：降低
    - increase：增加
    - equals：持平
  vul_num_info.compare_num
    integer    **参数解释**：
    与上一周期相差的数量的绝对值
    **取值范围**：
    不涉及
  vul_num_info.high_risk_num
    integer    **参数解释**：
    高危风险数量
    **取值范围**：
    不涉及
  baseline_num_info.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**：
    不涉及
  baseline_num_info.compare_status
    string    **参数解释**：
    与上一周期比较的状态
    **取值范围**：
    - lower：降低
    - increase：增加
    - equals：持平
  baseline_num_info.compare_num
    integer    **参数解释**：
    与上一周期相差的数量的绝对值
    **取值范围**：
    不涉及
  baseline_num_info.high_risk_num
    integer    **参数解释**：
    高危风险数量
    **取值范围**：
    不涉及
  asset_num_info.total_risk_num
    integer    **参数解释**：
    风险总数
    **取值范围**：
    不涉及
  asset_num_info.compare_status
    string    **参数解释**：
    与上一周期比较的状态
    **取值范围**：
    - lower：降低
    - increase：增加
    - equals：持平
  asset_num_info.compare_num
    integer    **参数解释**：
    与上一周期相差的数量的绝对值
    **取值范围**：
    不涉及
  asset_num_info.high_risk_num
    integer    **参数解释**：
    高危风险数量
    **取值范围**：
    不涉及
  asset_change_num
    integer    **参数解释**：
    主机资产变动记录数量
    **取值范围**：
    不涉及
  app_num
    integer    **参数解释**：
    软件数量
    **取值范围**：
    不涉及
  port_num
    integer    **参数解释**：
    危险端口数量
    **取值范围**：
    不涉及
  event_list.[N].severity
    string    **参数解释**：
    风险级别
    **取值范围**：
    - high：高危
    - medium：中危
    - low：低危
    - safe：安全，无风险
  event_list.[N].event_name
    string    **参数解释**：
    告警事件名称
    **取值范围**：
    不涉及
  event_list.[N].event_class_id
    string    **参数解释**：
    告警事件class，用于前台生成事件名称
    **取值范围**：
    不涉及
  event_list.[N].attack_flag
    string    **参数解释**：
    攻击标识
    **取值范围**：
    不涉及
  event_list.[N].attack_time
    integer    **参数解释**：
    攻击时间
    **取值范围**：
    不涉及
  event_list.[N].status
    string    **参数解释**：
    处理状态
    **取值范围**：
    - unhandled：未处理
    - handled：已处理
  vul_list.[N].vul_name
    string    **参数解释**：
    漏洞名称
    **取值范围**：
    不涉及
  vul_list.[N].vul_id
    string    **参数解释**：
    漏洞ID
    **取值范围**：
    不涉及
  vul_list.[N].repair_necessity
    string    **参数解释**：
    修复紧急度
    **取值范围**：
    不涉及
  vul_list.[N].scan_time
    integer    **参数解释**：
    最近扫描时间
    **取值范围**：
    不涉及
  vul_list.[N].type
    string    **参数解释**：
    漏洞类型
    **取值范围**：
    不涉及
  vul_list.[N].repair_cmd
    string    **参数解释**：
    修复命令行
    **取值范围**：
    不涉及
  vul_list.[N].severity_level
    string    **参数解释**:
    漏洞风险级别
    **取值范围**:
    - Critical：漏洞cvss评分大于等于9；对应控制台页面的高危
    - High：漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
    - Medium：漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
    - Low：漏洞cvss评分小于4；对应控制台页面的低危
  security_config_list.[N].severity
    string    **参数解释**：
    风险级别
    **取值范围**：
    - high：高危
    - medium：中危
    - low：低危
    - safe：安全，无风险
  security_config_list.[N].check_name
    string    **参数解释**：
    基线名称
    **取值范围**：
    不涉及
  security_config_list.[N].check_rule_num
    integer    **参数解释**：
    检查项数量
    **取值范围**：
    不涉及
  security_config_list.[N].failed_rule_num
    integer    **参数解释**：
    风险项数量
    **取值范围**：
    不涉及
  security_config_list.[N].scan_time
    integer    **参数解释**：
    最新检测时间
    **取值范围**：
    不涉及
  security_config_list.[N].check_type_desc
    string    **参数解释**：
    基线描述信息
    **取值范围**：
    不涉及
  security_config_item_list.[N].check_name
    string    **参数解释**：
    基线名称
    **取值范围**：
    不涉及
  security_config_item_list.[N].check_item_rule
    string    **参数解释**：
    检查项规则
    **取值范围**：
    不涉及
  security_config_item_list.[N].scan_result
    string    **参数解释**：
    检测结果
    **取值范围**：
    - pass：通过
    - failed：未通过
  pwd_policy_list.[N].min_length
    boolean    **参数解释**：
    口令最小长度策略是否满足要求
    **取值范围**：
    - true：满足要求
    - false：不满足要求
  pwd_policy_list.[N].uppercase_letter
    boolean    **参数解释**：
    大写字母策略是否满足要求
    **取值范围**：
    - true：满足要求
    - false：不满足要求
  pwd_policy_list.[N].lowercase_letter
    boolean    **参数解释**：
    小写字母策略是否满足要求
    **取值范围**：
    - true：满足要求
    - false：不满足要求
  pwd_policy_list.[N].number
    boolean    **参数解释**：
    数字策略是否满足要求
    **取值范围**：
    - true：满足要求
    - false：不满足要求不涉及
  pwd_policy_list.[N].special_character
    boolean    **参数解释**：
    特殊字符策略是否满足要求
    **取值范围**：
    - true：满足要求
    - false：不满足要求
  pwd_policy_list.[N].suggestion
    string    **参数解释**：
    修改建议
    **取值范围**：
    不涉及
  weak_pwd_list.[N].user_name
    string    **参数解释**：
    弱口令账号名称
    **取值范围**：
    不涉及
  weak_pwd_list.[N].service_type
    string    **参数解释**：
    账号类型
    **取值范围**：
    不涉及
  weak_pwd_list.[N].duration
    integer    **参数解释**：
    弱口令使用时长，单位天
    **取值范围**：
    不涉及
  user_change_list.[N].change_type
    string    **参数解释**：
    主机账户历史变动类型
    **取值范围**：
    - add：添加
    - delete：删除
    - modify：修改
  user_change_list.[N].login_permission
    boolean    **参数解释**：
    是否有登录权限
    **取值范围**：
    - true：有登录权限
    - false：无登录权限
  user_change_list.[N].root_permission
    boolean    **参数解释**：
    是否有root权限
    **取值范围**：
    - true：有root权限
    - false：无root权限
  user_change_list.[N].user_group_name
    string    **参数解释**：
    用户组
    **取值范围**：
    不涉及
  user_change_list.[N].user_home_dir
    string    **参数解释**：
    用户目录
    **取值范围**：
    不涉及
  user_change_list.[N].shell
    string    **参数解释**：
    用户启动shell
    **取值范围**：
    不涉及
  user_change_list.[N].user_name
    string    **参数解释**：
    用户名
    **取值范围**：
    不涉及
  user_change_list.[N].scan_time
    integer    **参数解释**：
    最新扫描时间，采用时间戳，默认毫秒
    **取值范围**：
    不涉及
  port_list.[N].port
    integer    **参数解释**：
    端口号
    **取值范围**：
    0-65535
  port_list.[N].type
    string    **参数解释**：
    类型
    **取值范围**：
    不涉及
  port_list.[N].status
    string    **参数解释**：
    端口危险程度
    **取值范围**：
    - normal：正常端口
    - danger：危险端口
    - unknown：未知端口
  port_list.[N].port_status
    integer    **参数解释**：
    端口状态
    **取值范围**：
    - 0：未处理
    - 1：已忽略
    - 2：无需处理
  port_list.[N].port_desc
    string    **参数解释**：
    端口描述
    **取值范围**：
    不涉及
  app_list.[N].agent_id
    string    **参数解释**：
    agent ID
    **取值范围**：
    不涉及
  app_list.[N].host_id
    string    **参数解释**：
    服务器 ID
    **取值范围**：
    不涉及
  app_list.[N].host_name
    string    **参数解释**：
    服务器名称
    **取值范围**：
    不涉及
  app_list.[N].host_ip
    string    **参数解释**：
    服务器 IP
    **取值范围**：
    不涉及
  app_list.[N].app_name
    string    **参数解释**：
    软件名称
    **取值范围**：
    不涉及
  app_list.[N].version
    string    **参数解释**：
    软件版本
    **取值范围**：
    不涉及
  app_list.[N].install_dir
    string    **参数解释**：
    软件安装路径
    **取值范围**：
    不涉及
  app_list.[N].container_id
    string    **参数解释**：
    容器 ID
    **取值范围**：
    不涉及
  app_list.[N].container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    不涉及
  app_list.[N].recent_scan_time
    integer    **参数解释**
    最近扫描时间
    **取值范围**
    不涉及
  app_list.[N].update_time
    integer    **参数解释**
    更新时间
    **取值范围**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_list": [
    {
      "app_name": "test-app"
    }
  ],
  "app_num": 1,
  "asset_change_num": 10,
  "asset_num_info": {},
  "baseline_num_info": {},
  "event_list": [],
  "event_num_info": {},
  "free": true,
  "host_result": {
    "host_info": {
      "host_id": "00433ab9-bfb4-44a5-a755-0c1b",
      "host_name": "hostName",
      "os_type": "linux",
      "private_ip": "1.1.1.1",
      "public_ip": "1.1.1.1"
    },
    "risk_num": 10,
    "risk_rating": 10,
    "scan_time": 1745051197000,
    "severity": "high"
  },
  "host_status": "ACTIVE",
  "port_list": [],
  "port_num": 10,
  "pwd_policy_list": [],
  "risk_num": 10,
  "risk_rating": 10,
  "scan_period_end": 1745051197000,
  "scan_period_start": 1745051197000,
  "scan_time": 1745051197000,
  "security_config_item_list": [],
  "security_config_list": [],
  "severity": "high",
  "user_change_list": [],
  "vul_list": [],
  "vul_num_info": {
    "compare_num": 10,
    "compare_status": "equals",
    "high_risk_num": 10,
    "total_risk_num": 20
  },
  "weak_pwd_list": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
