# ShowTasklog

查询任务检查失败日志，不传execute_id则查询最近一次的检查日志

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/log-detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --execute_id
    optional    string    query    任务单次的执行ID
```

## 请求示例

```bash
hcloud CodeArtsCheck ShowTasklog --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  log_info
    array    **参数解释：**
    失败日志详情。
  log_info.analysis
    string    **参数解释：**
    任务失败的简要原因。
    **取值范围:**
    不涉及。
  log_info.display_name
    string    **参数解释：**
    检查日志页面所显示的子任务阶段名称。
    **取值范围:**
    不涉及。
  log_info.faq
    string    **参数解释：**
    废弃字段。
    **取值范围:**
    不涉及。
  log_info.level
    string    **参数解释：**
    废弃字段。
    **取值范围:**
    不涉及。
  log_info.log
    string    **参数解释：**
    扫描日志内容。
    **取值范围:**
    不涉及。
  param_info
    string    **参数解释：**
    任务基本信息。
  param_info.branch
    string    **参数解释：**
    任务本次扫描的代码仓分支。
    **取值范围:**
    不涉及。
  param_info.compile_config
    string    **参数解释：**
    任务的部分检查参数json格式信息。
    **取值范围:**
    不涉及。
  param_info.encode
    string    **参数解释：**
    废弃字段。
    **取值范围:**
    不涉及。
  param_info.exclude_dir
    string    **参数解释：**
    任务配置的排除目录信息。
    **取值范围:**
    不涉及。
  param_info.language
    string    **参数解释：**
    任务本次扫描的规则语言。
    **取值范围:**
    不涉及。
  param_info.rule_template
    string    **参数解释：**
    废弃字段。
    **取值范围:**
    不涉及。
  param_info.url
    string    **参数解释：**
    代码仓地址。
    **取值范围:**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "log_info": [
    {
      "analysis": "{\\\"errorStep\\\":\\\"getErrorStage\\\",\\\"errorStage\\\":[\\\"execute\\\",\\\"sonarqube\\\",\\\"check\\\"],\\\"warning\\\":\\\"\\\",\\\"code\\\":\\\"CC.xxxxx.400\\\",\\\"message\\\":\\\"没有可检查文件\\\"}",
      "display_name": "sonarqube",
      "faq": "",
      "level": "error",
      "log": "[2022/01/07 16:57:16.321] + export SONAR_SCANNER_OPTS=-Xmx4096m\\n[2022/01/07 16:57:16.321] + SONAR_SCANNER_OPTS=-Xmx4096m\\n[2022/01/07 16:57:16.321] + cd ./code"
    }
  ],
  "param_info": {
    "branch": "master",
    "compile_config": "",
    "encode": "GBK",
    "exclude_dir": "",
    "language": "CSS",
    "rule_template": "",
    "url": "git@xxxxxxx/xxxxxx.git"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
