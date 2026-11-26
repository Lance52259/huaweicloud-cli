# ChangeVulScanPolicy

修改漏洞扫描策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/vulnerability/scan-policy`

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
  --scan_period
    required    string    body    **参数解释**:
    扫描周期
    **约束限制**:
    不涉及
    **取值范围**:
    - one_day：每天
    - three_day：每三天
    - one_week：每周
    - one_month：每月
    
    **默认取值**:
    不涉及
  --scan_range_type
    required    string    body    **参数解释**:
    扫描主机的范围
    **约束限制**:
    不涉及
    **取值范围**:
    - all_host：扫描全部主机
    - specific_host：扫描指定主机
    
    **默认取值**:
    不涉及
  --status
    required    string    body    **参数解释**:
    扫描策略状态
    **约束限制**:
    不涉及
    **取值范围**:
    - open : 开启
    - close : 关闭
    
    **默认取值** :
    不涉及
  --host_ids.[N]
    optional    array<string>    body    **参数解释**:
    主机ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --scan_vul_types.[N]
    optional    array<string>    body    **参数解释**:
    扫描的漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
    
    **默认取值**:
    不涉及
  --time.day_part.[N]
    optional    array<integer>    body    **参数解释**:
    扫描日期或者星期
    **约束限制**:
    不涉及
    **取值范围**:
    扫描日期时最小值0，最大值31
    扫描星期时最小值0，最大值6
    **默认取值**:
    不涉及
  --time.hour_part
    optional    integer    body    **参数解释**:
    扫描时间的小时部分
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值11
    **默认取值**:
    不涉及
  --time.minute_part
    optional    integer    body    **参数解释**:
    扫描时间的分钟部分
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值59
    **默认取值**:
    不涉及
  --time.next_scan_time
    optional    integer    body    **参数解释**:
    下一次扫描时间
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2^63-1
    **默认取值**:
    不涉及
  --time.timezone_offset
    optional    integer    body    **参数解释**:
    距离标准时区的差值，如东八区（GMT+8）为-480
    **约束限制**:
    不涉及
    **取值范围**:
    最小值-840，最大值720
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ChangeVulScanPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeVulScanPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "host_ids": [
      {}
    ],
    "scan_period": "one_day",
    "scan_range_type": "specific_host",
    "scan_vul_types": [
      {}
    ],
    "status": "open",
    "time": {
      "day_part": [
        {}
      ],
      "hour_part": 0,
      "minute_part": 0,
      "next_scan_time": 0,
      "timezone_offset": 0
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ChangeVulScanPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
