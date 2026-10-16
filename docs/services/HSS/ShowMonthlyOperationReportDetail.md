# ShowMonthlyOperationReportDetail

查询某月月度运营报告的详细信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/operational-report/reports/{{report_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_id
    required    string    path    **参数解释**:
    reportId，生成的月度运营报告年月
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-32位
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ShowMonthlyOperationReportDetail --cli-profile=profileName --project_id=value --report_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_summary_info.hss_visit_days
    integer    **参数解释**:
    用户访问HSS天数
    **取值范围**:
    最小值0，最大值365
  operation_summary_info.workload_beat_rate
    number    **参数解释**:
    某个工作超过的用户百分比（目前只有漏洞或告警，哪个打败的用户占比高，显示哪个）
    **取值范围**:
    最小值0，最大值1
  operation_summary_info.user_name
    string    **参数解释**:
    用户名
    **取值范围**:
    字符长度0-128位
  operation_summary_info.current_month_start
    integer    **参数解释**:
    当前月初时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  operation_summary_info.current_month_end
    integer    **参数解释**:
    当前月末时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  operation_summary_info.handled_security_event_num
    integer    **参数解释**:
    处置的安全事件条数
    **取值范围**:
    最小值0，最大值2147483647
  operation_summary_info.total_workload_beat_rate
    number    **参数解释**:
    工作量打败的用户百分比
    **取值范围**:
    最小值0，最大值1
  operation_summary_info.title
    string    **参数解释**:
     称号
    **取值范围**:
    -vul-fix-master: 补洞大师。
    -vul-fix-expert: 漏洞修复小能手。
    -baseline-handle: 风险配置处置高手。
    -malware-file: 防病毒先锋。
    -ransomware-event: 防勒索达人。
    -web-tamper-event: 网站守卫。
  operation_summary_info.report_id
    string    **参数解释**:
    时间字符串
    **取值范围**:
    字符长度0-32位
  operation_summary_info.current_month
    integer    **参数解释**:
    当前月份
    **取值范围**:
    最小值1，最大值12
  operation_summary_info.work
    string    **参数解释**:
    工作（哪个打败的用户占比高，显示哪个)
    **取值范围**:
    -vul-fix: 漏洞修复
    -baseline-handle: 基线处置
    -event-handle: 处置入侵事件
  operation_summary_info.create_time
    integer    **参数解释**:
    报告生成时间戳
    **取值范围**:
    最小值0，最大值9223372036854775807
  protect_info.cover_area_info.protect_host_num
    integer    **参数解释**:
    防护主机数量
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.cover_area_info.un_protect_host_num
    integer    **参数解释**:
    未防护主机数量
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.cover_area_info.protect_rate
    number    **参数解释**:
    防护率
    **取值范围**:
    最小值0，最大值1
  protect_info.cover_area_info.beat_rate
    number    **参数解释**:
    击败用户率
    **取值范围**:
    最小值0，最大值1
  protect_info.config_info.un_upgrade_agent_host_num
    integer    **参数解释**:
    未升级agent的主机数
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.config_info.auto_upgrade_agent_enable
    boolean    **参数解释**:
    是否开启自动升级
    **取值范围**:
      - true：是。
      - false：否。
  protect_info.config_info.user_open_auto_upgrade_agent_rate
    number    **参数解释**:
    开启自动升级的用户率
    **取值范围**:
    最小值0，最大值1
  protect_info.config_info.un_open_ransomware_policy_host_num
    integer    **参数解释**:
    未开启勒索策略的主机数
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.config_info.to_be_optimized_ransomware_policy_host_num
    integer    **参数解释**:
    未待开启（待优化）勒索病毒防护的主机数
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.config_info.user_open_ransomware_backup_rate
    number    **参数解释**:
    开启勒索备份的用户率
    **取值范围**:
    最小值0，最大值1
  protect_info.config_info.un_open_two_factor_login_host_num
    integer    **参数解释**:
    未开启双因子的主机数
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.config_info.user_open_two_factor_login_rate
    number    **参数解释**:
    开启双因子的用户率
    **取值范围**:
    最小值0，最大值1
  protect_info.config_info.un_virus_kill_host_num
    integer    **参数解释**:
    未执行病毒查杀的主机数
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.config_info.virus_kill_host_num
    integer    **参数解释**:
    执行过病毒查杀的主机数
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.config_info.malware_collect_enable
    boolean    **参数解释**:
    是否开启云查
    **取值范围**:
      - true：是。
      - false：否。
  protect_info.config_info.user_open_malware_collect_rate
    number    **参数解释**:
    开启云查的用户率
    **取值范围**:
    最小值0，最大值1
  protect_info.config_info.container_image_scan_freq
    number    **参数解释**:
    容器镜像扫描频率
    **取值范围**:
    最小值0，最大值128
  protect_info.config_info.container_image_scan_freq_beat_rate
    number    **参数解释**:
    容器镜像扫描频率击败的用户率
    **取值范围**:
    最小值0，最大值1
  protect_info.config_info.need_open_config_num
    integer    **参数解释**:
    用户开启的配置数量
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.config_info.container_image_scan_total_num
    integer    **参数解释**:
    扫描的镜像数
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.quota_info.expired_quota_num
    integer    **参数解释**:
    已经到期的配额
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.quota_info.about_to_expire_quota_num
    integer    **参数解释**:
    即将到期的配额
    **取值范围**:
    最小值0，最大值2147483647
  protect_info.quota_info.user_use_enterprise_rate
    number    **参数解释**:
    使用企业版的用户率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.free_report_info.free_check_host_num
    integer    **参数解释**:
    免费体检服务器数量
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.vul_info.vul_scan_task_num
    integer    **参数解释**:
    漏洞扫描任务次数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.vul_info.vul_num
    integer    **参数解释**:
    发现的漏洞数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.vul_info.handled_vul_num
    integer    **参数解释**:
    已经处置的漏洞数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.vul_info.handled_rate
    number    **参数解释**:
    处置率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.vul_info.beat_rate
    number    **参数解释**:
    处置率击败的用户率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.vul_info.new_urgent_vul_num
    integer    **参数解释**:
    新增应急漏洞数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.base_line_info.config_risk_host_num
    integer    **参数解释**:
    存在配置风险的主机数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.base_line_info.config_risk_num
    integer    **参数解释**:
    存在的配置风险数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.base_line_info.passed_rate
    number    **参数解释**:
    通过率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.base_line_info.beat_rate
    number    **参数解释**:
    通过率击败的用户率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.base_line_info.weak_pwd_num
    integer    **参数解释**:
    弱口令数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.base_line_info.passed_num
    integer    **参数解释**:
    通过量
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.base_line_info.total_config_risk_num
    integer    **参数解释**:
    总的风险数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.base_line_info.version_recommend
    string    **参数解释**:
    推荐版本，只支持企业版 hss.version.enterprise
    **取值范围**:
    字符长度1-32位
  risk_handle_info.alarm_info.alarm_num
    integer    **参数解释**:
    攻击、异常行为数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.alarm_info.malware_file_num
    integer    **参数解释**:
    病毒文件数
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.alarm_info.auto_block_num
    integer    **参数解释**:
    阻断的数量
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.alarm_info.manual_handle_num
    integer    **参数解释**:
    手工处置数量
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.alarm_info.auto_handle_num
    integer    **参数解释**:
    自动处置数量
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.alarm_info.handle_rate
    number    **参数解释**:
    平均处置率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.alarm_info.beat_rate
    number    **参数解释**:
    平均处置率击败的用户率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.alarm_info.virus_kill_config_enable
    boolean    **参数解释**:
    是否开启隔离查杀
    **取值范围**:
     - true：是。
     - false：否。
  risk_handle_info.alarm_info.user_open_virus_kill_rate
    number    **参数解释**:
    开启隔离查杀的用户率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.alarm_info.alarm_notify_config_enable
    boolean    **参数解释**:
    是否开启告警通知
    **取值范围**:
     - true：是。
     - false：否。
  risk_handle_info.alarm_info.user_open_alarm_notify_rate
    number    **参数解释**:
    开启告警通知的用户率
    **取值范围**:
    最小值0，最大值1
  risk_handle_info.alarm_info.ransomware_event_num
    integer    **参数解释**:
    勒索病毒攻击数量
    **取值范围**:
    最小值0，最大值2147483647
  risk_handle_info.alarm_info.ransomware_event_host_list.[N]
    array<string>    **参数解释**:
    存在勒索病毒攻击的主机列表
    **取值范围**:
    最小值0，最大值10000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_summary_info": {
    "create_time": 1756659606563,
    "current_month": 8,
    "current_month_end": 1756655999999,
    "current_month_start": 1753977600000,
    "handled_security_event_num": 2025,
    "hss_visit_days": 31,
    "report_id": "2025-08",
    "title": "malware-file",
    "total_workload_beat_rate": 0.974359,
    "user_name": "scc_hss_g00840938_01",
    "work": "event-handle",
    "workload_beat_rate": 0.99
  },
  "protect_info": {
    "config_info": {
      "auto_upgrade_agent_enable": false,
      "container_image_scan_freq": 3.7,
      "container_image_scan_freq_beat_rate": 0.974359,
      "container_image_scan_total_num": 776,
      "malware_collect_enable": true,
      "need_open_config_num": 4,
      "to_be_optimized_ransomware_policy_host_num": 0,
      "un_open_ransomware_policy_host_num": 0,
      "un_open_two_factor_login_host_num": 43,
      "un_upgrade_agent_host_num": 3,
      "un_virus_kill_host_num": 147,
      "user_open_auto_upgrade_agent_rate": 0.5641026,
      "user_open_malware_collect_rate": 0.5641026,
      "user_open_ransomware_backup_rate": 0.5,
      "user_open_two_factor_login_rate": 0.51282054,
      "virus_kill_host_num": 0
    },
    "cover_area_info": {
      "beat_rate": 0.61538464,
      "protect_host_num": 32,
      "protect_rate": 0.2,
      "un_protect_host_num": 128
    },
    "quota_info": {
      "about_to_expire_quota_num": 0,
      "expired_quota_num": 0,
      "user_use_enterprise_rate": 0.5897436
    }
  },
  "risk_handle_info": {
    "alarm_info": {
      "alarm_notify_config_enable": false,
      "alarm_num": 14576,
      "auto_block_num": 110,
      "auto_handle_num": 1716,
      "beat_rate": 0.974359,
      "handle_rate": 0.13441554,
      "malware_file_num": 1687,
      "manual_handle_num": 470,
      "ransomware_event_host_list": [
        "15695431-xxxx-xxxx-xxxx-f3e69716f",
        "4f3388da-xxxx-xxxx-xxxx-9d559bc91112"
      ],
      "ransomware_event_num": 1831,
      "user_open_alarm_notify_rate": 0.53846157,
      "user_open_virus_kill_rate": 0.5641026,
      "virus_kill_config_enable": true
    },
    "base_line_info": {
      "beat_rate": 0.71794873,
      "config_risk_host_num": 22,
      "config_risk_num": 652,
      "passed_num": 1398,
      "passed_rate": 0.6819512,
      "total_config_risk_num": 2050,
      "version_recommend": "hss.version.enterprise",
      "weak_pwd_num": 11
    },
    "free_report_info": {
      "free_check_host_num": 1
    },
    "vul_info": {
      "beat_rate": 0.974359,
      "handled_rate": 0.010559425,
      "handled_vul_num": 47,
      "new_urgent_vul_num": 0,
      "vul_num": 4451,
      "vul_scan_task_num": 70
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
