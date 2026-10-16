# ShowTasklog

查询任务检查失败日志，不传execute_id则查询最近一次的检查日志

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/log-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  param_info.url
    string    仓库地址
  param_info.branch
    string    仓库分支
  param_info.language
    string    仓库语言
  param_info.exclude_dir
    string    排除的目录
  param_info.encode
    string    编码格式
  param_info.compile_config
    string    编译配置信息
  param_info.rule_template
    string    g规则集名称
  log_info.[N].display_name
    string    日志标题
  log_info.[N].log
    string    日志内容
  log_info.[N].level
    string    日志级别
  log_info.[N].analysis
    string    日志分析
  log_info.[N].faq
    string    常见问题解答
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
