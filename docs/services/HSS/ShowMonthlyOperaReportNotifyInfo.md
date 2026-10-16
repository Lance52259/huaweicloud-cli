# ShowMonthlyOperaReportNotifyInfo

查询用户的月度运营弹框状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/operational-report/notification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud HSS ShowMonthlyOperaReportNotifyInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    close:不显示弹框
    open：显示弹框
  title
    string    称号
    -vul-fix-master: 补洞大师
    -vul-fix-expert: 漏洞修复小能手
    -baseline-fix: 风险配置修复高手
    -malware-file: 防病毒先锋
    -ransomware-event: 防勒索达人
    -web-tamper-event: 网站守卫
  report_id
    string    当前用户唯一标识，报告时间，返回字符串：2024-04
  current_month
    integer    当前月份，6
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_month": 8,
  "report_id": "2025-08",
  "status": "close",
  "title": "malware-file"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
