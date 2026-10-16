# ShowVulScanPolicy

查询漏洞扫描策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/scan-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
```

## 请求示例

```bash
hcloud HSS ShowVulScanPolicy --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scan_period
    string    **参数解释**:
    扫描周期
    **取值范围**:
    - one_day：每天
    - three_day：每三天
    - one_week：每周
    - one_month：每月
  scan_vul_types.[N]
    array<string>    **参数解释**:
    扫描的漏洞类型
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
  scan_range_type
    string    **参数解释**:
    扫描主机的范围
    **取值范围**:
    - all_host：扫描全部主机
    - specific_host：扫描指定主机
  host_ids.[N]
    array<string>    **参数解释**:
    主机ID
    **取值范围**:
    字符长度1-128位
  total_host_num
    integer    **参数解释**:
    可进行漏洞扫描的主机总数
    **取值范围**:
    最小值0，最大值20000
  status
    string    **参数解释**:
    扫描策略状态
    **取值范围**:
    - open : 开启
    - close : 关闭
  time.day_part.[N]
    array<integer>    **参数解释**:
    扫描日期或者星期
    **取值范围**:
    扫描日期时最小值0，最大值31
    扫描星期时最小值0，最大值6
  time.hour_part
    integer    **参数解释**:
    扫描时间的小时部分
    **取值范围**:
    最小值0，最大值11
  time.minute_part
    integer    **参数解释**:
    扫描时间的分钟部分
    **取值范围**:
    最小值0，最大值59
  time.next_scan_time
    integer    **参数解释**:
    下一次扫描时间
    **取值范围**:
    最小值0，最大值2^63-1
  time.timezone_offset
    integer    **参数解释**:
    距离标准时区的差值，如东八区（GMT+8）为-480
    **取值范围**:
    最小值-840，最大值720
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host_ids": [
    "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  ],
  "scan_period": "one_day",
  "scan_range_type": "specific_host",
  "scan_vul_types": [
    "linux_vul"
  ],
  "status": "open",
  "time": {
    "day_part": [
      1,
      2
    ],
    "hour_part": 0,
    "minute_part": 1,
    "next_scan_time": 1778874953990,
    "timezone_offset": 8
  },
  "total_host_num": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
