# ListInstanceCompliant

分页获取节点合规性报告。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/patch/instance/compliant`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cce_info_id
    optional    string    query    cce 集群信息id
  --compliant_status
    optional    string    query    合规性状态
    - non_compliant：不合规
    - compliant：合规
  --eip
    optional    string    query    弹性公网ip
  --enterprise_project_id
    optional    string    query    企业项目id
  --group
    optional    string    query    分组
  --instance_id
    optional    string    query    ECS实例id
  --ip
    optional    string    query    内网ip
  --limit
    optional    integer    query    每页数量
  --name
    optional    string    query    名称
  --offset
    optional    integer    query    偏移量
  --operating_system
    optional    string    query    操作系统
    - HuaweiCloudEulerOS
    - CentOS
    - EulerOS
  --order_id
    optional    string    query    工单id
  --region
    optional    string    query    区域
  --report_scene
    optional    string    query    报告场景
    - CCE 
    - ECS
  --sort_dir
    optional    string    query    排序
    - asc：升序
    - desc：降序
  --sort_key
    optional    string    query    排序字段
    - report_time：报告时间
```

## 请求示例

1. 执行 `hcloud COC ListInstanceCompliant --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListInstanceCompliant --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cce_info_id": "value",
    "compliant_status": "value",
    "eip": "value",
    "enterprise_project_id": "value",
    "group": "value",
    "instance_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operating_system": "value",
    "order_id": "value",
    "region": "value",
    "report_scene": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud COC ListInstanceCompliant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总条数
  instance_compliant.[N].compliant_summary.compliant_count
    integer    合规补丁数量
  instance_compliant.[N].compliant_summary.severity_summary.critical_count
    integer    重大合规性报告数量
  instance_compliant.[N].compliant_summary.severity_summary.high_count
    integer    高合规性报告数量
  instance_compliant.[N].compliant_summary.severity_summary.informational_count
    integer    信息性合规性报告数量
  instance_compliant.[N].compliant_summary.severity_summary.low_count
    integer    低合规性报告数量
  instance_compliant.[N].compliant_summary.severity_summary.medium_count
    integer    中级合规性报告数量
  instance_compliant.[N].compliant_summary.severity_summary.unspecified_count
    integer    未指定合规性报告数量
  instance_compliant.[N].non_compliant_summary.non_compliant_count
    integer    不合规补丁数量
  instance_compliant.[N].non_compliant_summary.severity_summary.critical_count
    integer    重大合规性报告数量
  instance_compliant.[N].non_compliant_summary.severity_summary.high_count
    integer    高合规性报告数量
  instance_compliant.[N].non_compliant_summary.severity_summary.informational_count
    integer    信息性合规性报告数量
  instance_compliant.[N].non_compliant_summary.severity_summary.low_count
    integer    低合规性报告数量
  instance_compliant.[N].non_compliant_summary.severity_summary.medium_count
    integer    中级合规性报告数量
  instance_compliant.[N].non_compliant_summary.severity_summary.unspecified_count
    integer    未指定合规性报告数量
  instance_compliant.[N].execution_summary.order_id
    string    工单Id
  instance_compliant.[N].execution_summary.job_id
    string    脚本执行Id
  instance_compliant.[N].execution_summary.report_time
    integer    报告时间
  instance_compliant.[N].id
    string    id
  instance_compliant.[N].enterprise_project_id
    string    企业项目id
  instance_compliant.[N].name
    string    节点名称
  instance_compliant.[N].instance_id
    string    节点ID
  instance_compliant.[N].node_id
    string    cce集群节点ID
  instance_compliant.[N].ip
    string    节点IP
  instance_compliant.[N].eip
    string    弹性公网ip
  instance_compliant.[N].region
    string    区域
  instance_compliant.[N].group
    string    分组
  instance_compliant.[N].report_scene
    string    报告场景(CCE,ECS)
  instance_compliant.[N].cce_info_id
    string    cce 集群信息id
  instance_compliant.[N].status
    string    合规性状态
  instance_compliant.[N].baseline_id
    string    基线id
  instance_compliant.[N].baseline_name
    string    基线名称
  instance_compliant.[N].rule_type
    string    基线规则类型
  instance_compliant.[N].operating_system
    string    操作系统
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "instance_compliant": [
    {
      "baseline_id": "JX-f2d85e2554f7385cbbf2c23a01f41",
      "baseline_name": "COC-EulerOSDefaultPatchBaseline",
      "compliant_summary": {
        "compliant_count": 264,
        "severity_summary": {
          "critical_count": 0,
          "high_count": 0,
          "informational_count": 0,
          "low_count": 0,
          "medium_count": 0,
          "unspecified_count": 264
        }
      },
      "enterprise_project_id": "string",
      "execution_summary": {
        "job_id": "string",
        "order_id": "string",
        "report_time": 1715308575000
      },
      "id": "string",
      "instance_id": "string",
      "ip": "string",
      "name": "string",
      "node_id": "",
      "non_compliant_summary": {
        "non_compliant_count": 204,
        "severity_summary": {
          "critical_count": 0,
          "high_count": 0,
          "informational_count": 0,
          "low_count": 0,
          "medium_count": 0,
          "unspecified_count": 0
        }
      },
      "operating_system": "EulerOS",
      "region": "string",
      "report_scene": "ECS",
      "rule_type": "standard",
      "status": "non_compliant"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
