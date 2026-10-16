# ExportImageSecurityReportTask

创建镜像安全报告信息导出任务（支持全量/批量导出）,支持导出恶意文件、软件信息、文件信息、敏感信息、软件合规、镜像构建指令风险。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/security-report/export-tasks`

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
  --export_size
    required    integer    body    导出数据条数
  --operate_all
    required    boolean    body    若为true表示查询全量镜像，可传其他参数对全量镜像数据进行筛选
  --security_report_type
    required    string    body    **参数解释**:
    安全报告类型
    **约束限制**:
    不涉及
    **取值范围**:
    - malwares : 恶意文件信息
    - apps : 软件信息
    - files : 文件信息
    - sensitive-info : 敏感信息
    - non-compliant-app : 软件合规信息
    - build-command-risks : 镜像构建指令风险
  --build_command_risk_level
    optional    string    body    **参数解释**:
    构建指令风险程度
    **约束限制**:
    不涉及
    **取值范围**:
    - critical ：严重
    - high ：高危
    - medium ：中危
    - low ：低危
    
    **默认取值**:
    不涉及
  --build_command_risk_name
    optional    string    body    构建指令风险名称
  --build_command_rule_id_list.[N]
    optional    array<string>    body    风险检测规则id
  --cicd_name
    optional    string    body    cicd名称
  --end_latest_scan_time
    optional    integer    body    最近一次扫描完成时间结束日期，时间单位：毫秒（ms）
  --end_latest_update_time
    optional    integer    body    创建时间结束日期，时间单位：毫秒（ms）
  --has_malicious_file
    optional    boolean    body    是否存在恶意文件
  --has_unsafe_setting
    optional    boolean    body    是否存在基线检查
  --has_vul
    optional    boolean    body    是否存在软件漏洞
  --image_id
    optional    string    body    镜像id
  --image_id_list.[N]
    optional    array<string>    body    要导出的镜像id列表。operate_all参数为false时,需要填写此批量查询条件。本地/CICD镜像填写image_id，仓库镜像填写镜像列表返回的id
  --image_name
    optional    string    body    镜像名称
  --image_size
    optional    integer    body    镜像大小
  --image_type
    optional    string    body    **参数解释**:
    镜像类型。导出本地镜像和cicd镜像报告时，需要传参image_type。不传此参数时，默认导出其他仓库镜像数据。
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image : 私有镜像
    - shared_image : 共享镜像
    - local_image : 本地镜像
    - instance_image : 企业镜像
    - harbor : Harbor镜像
    - jfrog : Jfrog镜像
    - cicd : cicd镜像
  --image_version
    optional    string    body    镜像版本
  --instance_name
    optional    string    body    企业镜像实例名称
  --latest_version
    optional    boolean    body    仅关注最新版本镜像
  --namespace
    optional    string    body    组织名称
  --risky
    optional    boolean    body    是否有安全风险，包含如下:
      - true : 有风险
      - false : 无风险
  --scan_status
    optional    string    body    扫描状态，包含如下:
      - unscan : 未扫描
      - success : 扫描完成
      - scanning : 扫描中
      - failed : 扫描失败
      - download_failed : 下载失败
      - image_oversized : 镜像超大
  --severity_level
    optional    string    body    镜像风险程度，在镜像扫描完成后展示，包含如下：
      - Security：安全
      - Low：低危
      - Medium：中危
      - High：高危
  --start_latest_scan_time
    optional    integer    body    最近一次扫描完成时间开始日期，时间单位：毫秒（ms）
  --start_latest_update_time
    optional    integer    body    创建时间开始日期，时间单位：毫秒（ms）
```

## 请求示例

1. 执行 `hcloud HSS ExportImageSecurityReportTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportImageSecurityReportTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "build_command_risk_level": "value",
    "build_command_risk_name": "value",
    "build_command_rule_id_list": [
      {}
    ],
    "cicd_name": "value",
    "end_latest_scan_time": 1,
    "end_latest_update_time": 1,
    "export_size": 1,
    "has_malicious_file": true,
    "has_unsafe_setting": true,
    "has_vul": true,
    "image_id": "value",
    "image_id_list": [
      {}
    ],
    "image_name": "value",
    "image_size": 1,
    "image_type": "value",
    "image_version": "value",
    "instance_name": "value",
    "latest_version": true,
    "namespace": "value",
    "operate_all": true,
    "risky": true,
    "scan_status": "value",
    "security_report_type": "value",
    "severity_level": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ExportImageSecurityReportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "asdwwqdtut01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
