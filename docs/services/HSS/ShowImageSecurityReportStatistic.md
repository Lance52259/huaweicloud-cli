# ShowImageSecurityReportStatistic

镜像安全报告导出统计。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/security-report/statistic`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    Region ID
  --security_report_type
    required    string    query    安全报告类型，包含如下:
      - vulnerability: 漏洞信息
      - risk-config: 基线配置信息
      - malwares: 恶意文件信息
      - apps: 软件信息
      - files: 文件信息
      - sensitive-info: 敏感信息
      - non-compliant-app: 软件合规信息
      - build-command-risks: 镜像构建指令风险
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --build_command_risk_level
    optional    string    body    **参数解释**:
    构建指令风险程度
    **约束限制**:
    不涉及
    **取值范围**:
    - critical ：严重。
    - high ：高危。
    - medium ：中危。
    - low ：低危。
    
    **默认取值**:
    不涉及
  --build_command_risk_name
    optional    string    body    **参数解释**:
    构建指令风险名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --build_command_rule_id_list.[N]
    optional    array<string>    body    **参数解释**:
    风险检测规则id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-200位
    **默认取值**:
    不涉及
  --cicd_name
    optional    string    body    **参数解释**:
    cicd名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --end_latest_scan_time
    optional    integer    body    **参数解释**:
    最近一次扫描完成时间结束日期，时间单位 毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2147483547
    **默认取值**:
    不涉及
  --end_latest_update_time
    optional    integer    body    **参数解释**:
    创建时间结束日期，时间单位 毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2147483547
    **默认取值**:
    不涉及
  --has_container
    optional    boolean    body    **参数解释**：
    是否存在容器
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --has_malicious_file
    optional    boolean    body    **参数解释**：
    是否存在恶意文件
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --has_unsafe_setting
    optional    boolean    body    **参数解释**：
    是否存在基线检查
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --has_vul
    optional    boolean    body    **参数解释**：
    是否存在软件漏洞
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --image_id
    optional    string    body    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --image_id_list.[N]
    optional    array<string>    body    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --image_name
    optional    string    body    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --image_size
    optional    integer    body    **参数解释**:
    镜像大小
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2147483547
    **默认取值**:
    不涉及
  --image_type
    optional    string    body    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image: 私有镜像。
    - shared_image: 共享镜像。
    - local_image: 本地镜像。
    - instance_image: 企业镜像。
    - harbor: Harbor镜像。
    - jfrog: Jfrog镜像。
    - cicd: cicd镜像。
    
    **默认取值**:
    不涉及
  --image_version
    optional    string    body    **参数解释**:
    镜像版本名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --instance_id
    optional    string    body    **参数解释**:
    企业仓库实例ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --instance_name
    optional    string    body    **参数解释**:
    企业镜像实例名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --latest_version
    optional    boolean    body    **参数解释**：
    仅关注最新版本镜像
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --namespace
    optional    string    body    **参数解释**:
    组织名称（只有私有镜像和共享镜像有该字段，本地镜像没有）
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --operate_all
    optional    boolean    body    **参数解释**：
    若为true全量查询，可筛选条件全部查询
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --risky
    optional    boolean    body    **参数解释**：
    是否有安全风险
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --scan_status
    optional    string    body    **参数解释**:
    扫描状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unscan: 未扫描。
    - success: 扫描完成。
    - scanning: 扫描中。
    - failed: 扫描失败。
    - download_failed: 下载失败。
    - image_oversized: 镜像超大。
    
    **默认取值**:
    不涉及
  --severity_level
    optional    string    body    **参数解释**:
    镜像风险程度，在镜像扫描完成后展示
    **约束限制**:
    不涉及
    **取值范围**:
    - Security : 安全。
    - Low : 低危。
    - Medium : 中危。
    - High : 高危。
    
    **默认取值**:
    不涉及
  --start_latest_scan_time
    optional    integer    body    **参数解释**:
    最近一次扫描完成时间开始日期，时间单位 毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2147483547
    **默认取值**:
    不涉及
  --start_latest_update_time
    optional    integer    body    **参数解释**:
    创建时间开始日期，时间单位 毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2147483547
    **默认取值**:
    不涉及
  --vul_id_list.[N]
    optional    array<string>    body    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --vul_type
    optional    string    body    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul : linux漏洞。
    - app_vul : 应用漏洞。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ShowImageSecurityReportStatistic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowImageSecurityReportStatistic --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "build_command_risk_level": "string",
    "build_command_risk_name": "string",
    "build_command_rule_id_list": [
      {}
    ],
    "cicd_name": "string",
    "end_latest_scan_time": 0,
    "end_latest_update_time": 0,
    "has_container": true,
    "has_malicious_file": true,
    "has_unsafe_setting": true,
    "has_vul": true,
    "image_id": "string",
    "image_id_list": [
      {}
    ],
    "image_name": "string",
    "image_size": 0,
    "image_type": "string",
    "image_version": "string",
    "instance_id": "string",
    "instance_name": "string",
    "latest_version": true,
    "namespace": "string",
    "operate_all": true,
    "risky": true,
    "scan_status": "string",
    "severity_level": "string",
    "start_latest_scan_time": 0,
    "start_latest_update_time": 0,
    "vul_id_list": [
      {}
    ],
    "vul_type": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "security_report_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ShowImageSecurityReportStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    导出记录总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
