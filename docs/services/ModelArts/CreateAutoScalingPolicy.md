# CreateAutoScalingPolicy

创建自动扩缩容策略。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/services/{{service_id}}/models/{{model_id}}/auto-scaling-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --model_id
    required    string    path    模型ID。
  --service_id
    required    string    path    服务ID。
  --policy_name
    required    string    body    自动扩缩容策略名称。支持1-64位字符，只能由小写字母、数字、“-”或“.”组成，且必须由字母或数字开头和结尾。
  --policy_type
    required    string    body    自动扩缩容策略类型。可选值如下：
    - cron：定时扩缩容策略
  --rules.[N].disable
    required    boolean    body    规则是否禁用。可选值如下：
    - true：该规则设置禁用状态。
    - false：该规则设置启用状态。
  --rules.[N].rule_name
    required    string    body    自动扩缩容规则的名称。支持1-20位字符，只能由小写字母、数字、“-”或“.”组成，且必须由字母或数字开头和结尾。
  --rules.[N].schedule
    optional    string    body    在定时类型自动扩缩容策略中，任务运行时间与周期。格式为包含5个域的CRON表达式，5个域分别代表分、小时、日期、月份、星期。需要特别注意的是，对于星期，0表示星期天，1~6表示星期一到星期六。
  --rules.[N].target_replicas
    optional    integer    body    自动扩缩容的目标实例数。
```

## 请求示例

1. 执行 `hcloud ModelArts CreateAutoScalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateAutoScalingPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy_name": "value",
    "policy_type": "value",
    "rules": [
      {
        "disable": true,
        "rule_name": "value",
        "schedule": "value",
        "target_replicas": 1
      }
    ]
  },
  "path": {
    "model_id": "value",
    "project_id": "value",
    "service_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateAutoScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    自动扩缩容策略的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_id": "a9c8efe54f584caaa087725895a746b5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
