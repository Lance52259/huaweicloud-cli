# BatchExportBaselineTask

镜像仓库基线检查批量导出（支持全量导出）,若导出镜像类型为cicd类型的数据，需要传参image_type为cicd。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/baseline/export`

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
  --export_size
    required    integer    query    **参数解释**:
    导出数据条数
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2147483647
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

1. 执行 `hcloud HSS BatchExportBaselineTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchExportBaselineTask --skeleton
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
    "has_container": true,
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
    "instance_id": "value",
    "instance_name": "value",
    "latest_version": true,
    "namespace": "value",
    "operate_all": true,
    "risky": true,
    "scan_status": "value",
    "severity_level": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1,
    "vul_id_list": [
      {}
    ],
    "vul_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "export_size": 1
  }
}
```

```bash
hcloud HSS BatchExportBaselineTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  record_total_num
    integer    **参数解释**:
    导出记录总数
    **取值范围**:
    最小值0，最大值2147483647
  task_id
    string    **参数解释**:
    导出任务ID
    **取值范围**:
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "record_total_num": 1,
  "task_id": "asdwwqdtut01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
