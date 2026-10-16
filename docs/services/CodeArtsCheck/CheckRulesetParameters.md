# CheckRulesetParameters

查询任务规则集的检查参数

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/tasks/{{task_id}}/ruleset/{{ruleset_id}}/check-parameters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ruleset_id
    required    string    path    规则集ID
  --task_id
    required    string    path    任务ID
  --language
    required    string    query    规则集语言
  --limit
    optional    integer    query    每页显示的数量，非必填
  --offset
    optional    integer    query    分页索引，偏移量，非必填
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck CheckRulesetParameters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck CheckRulesetParameters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "ruleset_id": "value",
    "task_id": "value"
  },
  "query": {
    "language": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsCheck CheckRulesetParameters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].check_id
    integer    检查工具ID
  data.[N].name
    string    编译参数名称
  data.[N].checker_configs.[N].name
    string    检查参数名称
  data.[N].checker_configs.[N].cfg_key
    string    检查参数对应的key值
  data.[N].checker_configs.[N].default_value
    string    检查参数默认值
  data.[N].checker_configs.[N].option_value
    string    检查参数可选项
  data.[N].checker_configs.[N].is_required
    integer    0：非必填，1：必填
  data.[N].checker_configs.[N].description
    string    检查参数说明
  data.[N].checker_configs.[N].type
    integer    参数类型，0：文本，2：有可选项
  data.[N].checker_configs.[N].status
    string    参数状态，on：启用，off：未启用
  data.[N].checker_configs.[N].value
    string    检查参数值
  total
    integer    总数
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
