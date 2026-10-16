# ListVulScanTaskHost

查询漏洞扫描任务对应的主机列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/scan-task/{{task_id}}/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    **参数解释**:
    漏洞扫描任务id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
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
  --scan_status
    optional    string    query    **参数解释**:
    漏洞扫描任务的状态
    **约束限制**:
    不涉及
    **取值范围**:
    - scanning：扫描中
    - success：扫描成功
    - failed：扫描失败
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListVulScanTaskHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulScanTaskHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "scan_status": "value"
  }
}
```

```bash
hcloud HSS ListVulScanTaskHost --cli-profile=profileName --cli-jsonInput=request.json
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
    取值0-2147483647
  data_list.[N].host_id
    string    **参数解释**:
    主机ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].public_ip
    string    **参数解释**:
    弹性公网IP地址
    **取值范围**:
    字符长度0-128位
  data_list.[N].private_ip
    string    **参数解释**:
    私有IP地址
    **取值范围**:
    字符长度0-128位
  data_list.[N].asset_value
    string    **参数解释**:
    主机的资产重要性
    **取值范围**:
    - important：重要资产
    - common：一般资产
    - test：测试资产
  data_list.[N].scan_status
    string    **参数解释**:
    主机的扫描状态
    **取值范围**:
    - scanning：扫描中
    - success：扫描成功
    - failed：扫描失败
  data_list.[N].failed_reasons.[N].vul_type
    string    **参数解释**:
    扫描失败的漏洞类型
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
  data_list.[N].failed_reasons.[N].failed_reason
    string    **参数解释**:
    扫描失败的原因
    **取值范围**:
    字符长度0-128位
  data_list.[N].vul_scan_details.[N].vul_type
    string    **参数解释**:
    扫描的漏洞类型
    **取值范围**:
    - linux_vul：linux漏洞
    - windows_vul：windows漏洞
    - web_cms：Web-CMS漏洞
    - app_vul：应用漏洞
    - urgent_vul：应急漏洞
  data_list.[N].vul_scan_details.[N].status
    string    **参数解释**:
    该类型漏洞的扫描状态
    **取值范围**:
    - scanning：扫描中
    - success：扫描成功
    - failed：扫描失败
  data_list.[N].vul_scan_details.[N].failed_reason
    string    **参数解释**:
    扫描失败的原因，只有扫描失败的漏洞类型有该字段
    **取值范围**:
    字符长度0-1024位
  data_list.[N].vul_scan_details.[N].scan_vul_list.[N].vul_id
    string    **参数解释**:
    漏洞id
    **取值范围**:
    字符长度0-256位
  data_list.[N].vul_scan_details.[N].scan_vul_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-1024位
  data_list.[N].vul_scan_details.[N].scan_vul_list.[N].status
    string    **参数解释**:
    该漏洞的扫描状态
    **取值范围**:
    - scanning：扫描中
    - success：扫描成功
    - failed：扫描失败
  data_list.[N].vul_scan_details.[N].scan_vul_list.[N].failed_reason
    string    **参数解释**:
    该漏洞扫描失败的原因，只有扫描失败的漏洞有该字段
    **取值范围**:
    字符长度0-1024位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "asset_value": "important",
      "failed_reasons": [
        {
          "failed_reason": "this_is_failed_reason",
          "vul_type": "linux_vul"
        }
      ],
      "host_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "host_name": "ecs-ubuntu-abc123",
      "private_ip": "192.168.10.1",
      "public_ip": "112.10.10.3",
      "scan_status": "failed",
      "vul_scan_details": [
        {
          "failed_reason": "this_is_failed_reason",
          "status": "failed",
          "vul_type": "linux_vul"
        },
        {
          "scan_vul_list": [
            {
              "failed_reason": "this_is_vul_failed_reason",
              "status": "failed",
              "vul_id": "URGENT-CVE-2024-6387",
              "vul_name": "OpenSSH 条件竞争漏洞( CVE-2024-6387)"
            },
            {
              "status": "scanning",
              "vul_id": "URGENT-CVE-2024-3094",
              "vul_name": "XZ-Utils 5.6.0-5.6.1版本存在后门风险(CVE-2024-3094)"
            }
          ],
          "status": "scanning",
          "vul_type": "urgent_vul"
        }
      ]
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
