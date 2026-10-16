# ShowSecuritySensitiveDataDiagnoseResult

查询敏感数据保护模块诊断结果

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/diagnose/sensitive-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowSecuritySensitiveDataDiagnoseResult --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    诊断任务id
  scanning
    boolean    是否正在扫描
  check_time
    integer    最新检测时间。
  classification.result
    string    检测结果
    * NO_RISK 无风险
    * MEDIUM_RISK 中风险
    * HIGH_RISK 高风险
    * NOT_SCANNED 未扫描
  classification.security_level
    boolean    是否配置了密级
  classification.classification
    boolean    是否配置了分类
  rule.result
    string    检测结果
    * NO_RISK 无风险
    * MEDIUM_RISK 中风险
    * HIGH_RISK 高风险
    * NOT_SCANNED 未扫描
  rule.count
    integer    有风险的问题数量
  rule.abnormal_info.[N].name
    string    密级名称
  rule.abnormal_info.[N].level
    string    密级等级
  masking.result
    string    检测结果
    * NO_RISK 无风险
    * MEDIUM_RISK 中风险
    * HIGH_RISK 高风险
    * NOT_SCANNED 未扫描
  masking.count
    integer    没有配置脱敏任务的表数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_time": 1716435728000,
  "classification": {
    "classification": true,
    "result": "NO_RISK",
    "security_level": true
  },
  "masking": {
    "count": 0,
    "result": "NO_RISK"
  },
  "rule": {
    "abnormal_info": [
      {
        "level": "3",
        "name": "yyy"
      },
      {
        "level": "8",
        "name": "高度绝密"
      }
    ],
    "count": 2,
    "result": "HIGH_RISK"
  },
  "scanning": false,
  "task_id": "695e9ea4dd864e55b5dbdd91ad61ebd0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
