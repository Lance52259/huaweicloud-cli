# CreateTrainJobTags

创建训练作业标签，支持批量添加，当添加的标签key已存在，则覆盖该标签的value。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/modelarts-training-job/{{training_job_id}}/tags/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
  --tags.[N].key
    required    string    body    **参数解释**：TMS标签的key。
    **约束限制**：长度限制为128个字符，支持任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：TMS标签的value。
    **约束限制**：长度限制为255个字符，支持任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts CreateTrainJobTags --cli-profile=profileName --project_id=value --training_job_id=value --tags.[N].key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  tags.[N].key
    string    **参数解释**：TMS标签的key。
    **取值范围**：不涉及。
  tags.[N].value
    string    **参数解释**：TMS标签的value。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "tags": [
    {
      "key": "111",
      "value": "v2"
    },
    {
      "key": "k3",
      "value": "v2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
