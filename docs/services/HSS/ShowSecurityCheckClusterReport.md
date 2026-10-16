# ShowSecurityCheckClusterReport

查询集群的安全体检报告信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/security-check/containers/cluster-reports/{{report_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --x-language
    optional    string    header    language
  --report_id
    required    string    path    **参数解释**：
    集群的安全体检报告ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    **默认取值**：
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
hcloud HSS ShowSecurityCheckClusterReport --cli-profile=profileName --project_id=value --report_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scan_time
    integer    **参数解释**：
    体检时间
    **取值范围**：
    不涉及
  cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    不涉及
  cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    不涉及
  cluster_category
    string    **参数解释**：
    集群类型
    **取值范围**：
    - CCE：CCE Standard集群
    - Turbo：CCE Turbo集群
  local_image_vul_num
    integer    **参数解释**：
    本地镜像漏洞风险数量
    **取值范围**：
    不涉及
  risk_config_num
    integer    **参数解释**：
    基线风险数量
    **取值范围**：
    不涉及
  privileged_container_num
    integer    **参数解释**：
    特权容器数量
    **取值范围**：
    不涉及
  pod_num
    integer    **参数解释**：
    pod数量
    **取值范围**：
    不涉及
  host_num
    integer    **参数解释**：
    节点数量
    **取值范围**：
    不涉及
  container_num
    integer    **参数解释**：
    容器数量
    **取值范围**：
    不涉及
  port_num
    integer    **参数解释**：
    端口数量
    **取值范围**：
    不涉及
  process_num
    integer    **参数解释**：
    进程数量
    **取值范围**：
    不涉及
  app_num
    integer    **参数解释**：
    软件数量
    **取值范围**：
    不涉及
  local_image_vul_list.[N].local_image_name
    string    **参数解释**：
    本地镜像名称
    **取值范围**：
    不涉及
  local_image_vul_list.[N].local_image_version
    string    **参数解释**：
    本地镜像版本
    **取值范围**：
    不涉及
  local_image_vul_list.[N].local_image_size
    integer    **参数解释**：
    本地镜像大小
    **取值范围**：
    不涉及
  local_image_vul_list.[N].vul_name
    string    **参数解释**：
    漏洞名称
    **取值范围**：
    不涉及
  local_image_vul_list.[N].app_name
    string    **参数解释**：
    软件名称
    **取值范围**：
    不涉及
  local_image_vul_list.[N].app_version
    string    **参数解释**：
    软件版本
    **取值范围**：
    不涉及
  local_image_vul_list.[N].severity_level
    string    **参数解释**：
    漏洞危险程度
    **取值范围**：
    - High：高危漏洞
    - Medium：中危漏洞
    - Low：低危漏洞
  local_image_vul_list.[N].solution
    string    **参数解释**：
    漏洞解决方案
    **取值范围**：
    不涉及
  local_image_vul_list.[N].vul_description
    string    **参数解释**：
    漏洞描述
    **取值范围**：
    不涉及
  baseline_detection_list.[N].severity
    string    **参数解释**：
    基线风险级别
    **取值范围**：
    - High：高危基线
    - Medium：中危基线
    - Low：低危基线
  baseline_detection_list.[N].check_name
    string    **参数解释**：
    基线名称
    **取值范围**：
    不涉及
  baseline_detection_list.[N].check_type
    string    **参数解释**：
    基线类型
    **取值范围**：
    不涉及
  baseline_detection_list.[N].standard
    string    **参数解释**：
    标准类型
    **取值范围**：
    - hw_standard：云安全实践
    - cn_standard：等保合规
    - cis_standard：通用安全标准
  baseline_detection_list.[N].check_rule_num
    integer    **参数解释**：
    检查项数量
    **取值范围**：
    不涉及
  baseline_detection_list.[N].failed_rule_num
    integer    **参数解释**：
    风险项数量
    **取值范围**：
    不涉及
  baseline_detection_list.[N].check_type_desc
    string    **参数解释**：
    基线描述信息
    **取值范围**：
    不涉及
  baseline_detection_list.[N].baseline_item_list.[N].severity
    string    **参数解释**：
    检查项风险等级
    **取值范围**：
    - High：高危
    - Medium：中危
    - Low：低危
  baseline_detection_list.[N].baseline_item_list.[N].check_item
    string    **参数解释**：
    检查项
    **取值范围**：
    不涉及
  baseline_detection_list.[N].baseline_item_list.[N].check_description
    string    **参数解释**：
    检查描述
    **取值范围**：
    不涉及
  baseline_detection_list.[N].baseline_item_list.[N].check_remediation
    string    **参数解释**：
    修复建议
    **取值范围**：
    不涉及
  privileged_container_list.[N].container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    不涉及
  privileged_container_list.[N].container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    不涉及
  privileged_container_list.[N].container_status
    string    **参数解释**：
    容器状态
    **取值范围**：
    - running：运行中
    - terminated：已结束
  privileged_container_list.[N].pod_name
    string    **参数解释**：
    pod名称
    **取值范围**：
    不涉及
  privileged_container_list.[N].host_name
    string    **参数解释**：
    节点名称
    **取值范围**：
    不涉及
  privileged_container_list.[N].private_ip
    string    **参数解释**：
    私有IP地址
    **取值范围**：
    不涉及
  privileged_container_list.[N].public_ip
    string    **参数解释**：
    公有IP地址
    **取值范围**：
    不涉及
  privileged_container_list.[N].event_abstract
    string    **参数解释**：
    事件摘要
    **取值范围**：
    不涉及
  port_list.[N].port
    integer    **参数解释**：
    端口号
    **取值范围**：
    不涉及
  port_list.[N].container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    不涉及
  port_list.[N].container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    不涉及
  port_list.[N].pod_name
    string    **参数解释**：
    pod名称
    **取值范围**：
    不涉及
  port_list.[N].host_name
    string    **参数解释**：
    节点名称
    **取值范围**：
    不涉及
  port_list.[N].private_ip
    string    **参数解释**：
    私有IP地址
    **取值范围**：
    不涉及
  port_list.[N].public_ip
    string    **参数解释**：
    公有IP地址
    **取值范围**：
    不涉及
  port_list.[N].path
    string    **参数解释**：
    程序文件
    **取值范围**：
    不涉及
  port_list.[N].pid
    integer    **参数解释**：
    进程PID
    **取值范围**：
    不涉及
  port_list.[N].laddr
    string    **参数解释**：
    监听IP
    **取值范围**：
    不涉及
  app_list.[N].app_name
    string    **参数解释**：
    软件名称
    **取值范围**：
    不涉及
  app_list.[N].app_version
    string    **参数解释**：
    软件版本
    **取值范围**：
    不涉及
  app_list.[N].container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    不涉及
  app_list.[N].container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    不涉及
  app_list.[N].host_name
    string    **参数解释**：
    节点名称
    **取值范围**：
    不涉及
  app_list.[N].private_ip
    string    **参数解释**：
    私有IP地址
    **取值范围**：
    不涉及
  app_list.[N].public_ip
    string    **参数解释**：
    公有IP地址
    **取值范围**：
    不涉及
  app_list.[N].update_time
    integer    **参数解释**：
    更新时间
    **取值范围**：
    不涉及
  app_list.[N].recent_scan_time
    integer    **参数解释**：
    最近扫描时间
    **取值范围**：
    不涉及
  process_list.[N].container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    不涉及
  process_list.[N].container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    不涉及
  process_list.[N].host_name
    string    **参数解释**：
    节点名称
    **取值范围**：
    不涉及
  process_list.[N].private_ip
    string    **参数解释**：
    私有IP地址
    **取值范围**：
    不涉及
  process_list.[N].public_ip
    string    **参数解释**：
    公有IP地址
    **取值范围**：
    不涉及
  process_list.[N].start_time
    integer    **参数解释**：
    启动时间
    **取值范围**：
    不涉及
  process_list.[N].pid
    integer    **参数解释**：
    进程PID
    **取值范围**：
    不涉及
  process_list.[N].permission
    string    **参数解释**：
    文件权限
    **取值范围**：
    不涉及
  process_list.[N].user_name
    string    **参数解释**：
    运行用户
    **取值范围**：
    不涉及
  process_list.[N].launch_params
    string    **参数解释**：
    启动参数
    **取值范围**：
    不涉及
  process_list.[N].hash
    string    **参数解释**：
    文件hash
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_list": [],
  "app_num": 1,
  "baseline_detection_list": [],
  "cluster_category": "CCE",
  "cluster_id": "27716-6331ef-02c62-11958-f55d39",
  "cluster_name": "test-cluster",
  "container_num": 1,
  "host_num": 1,
  "local_image_vul_list": [
    {
      "app_name": "test-app",
      "app_version": "1.0.0",
      "local_image_name": "test-image",
      "local_image_size": 10,
      "local_image_version": "1.0.0",
      "severity_level": "Low",
      "solution": "solution",
      "vul_description": "description",
      "vul_name": "test-vul"
    }
  ],
  "local_image_vul_num": 1,
  "pod_num": 1,
  "port_list": [],
  "port_num": 1,
  "privileged_container_list": [],
  "privileged_container_num": 1,
  "process_list": [],
  "process_num": 1,
  "risk_config_num": 1,
  "scan_time": 1745051197000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
