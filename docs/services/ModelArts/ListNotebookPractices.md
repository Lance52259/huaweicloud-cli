# ListNotebookPractices

查询实践案例接口用于租户侧前端获取Notebook实践案例列表。该接口适用于以下场景：当用户需要查看或学习Notebook实践案例时，可以通过此接口获取案例列表。使用该接口的前提条件是用户已登录且具有查看权限。查询操作完成后，接口将返回实践案例列表，包括案例名称、描述和相关标签等信息。若用户无权限或查询过程中出现其他异常，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notebooks/practices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释**：指定当前接口调用时的语言环境。
    **约束限制**：该请求头作为必填参数时，只用于依赖于国际化信息的接口。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：[1,100]。
    **默认取值**：10。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：[0,1000000000]。
    **默认取值**：0。
  --practice_id
    optional    string    query    **参数解释**：该参数为实践案例的id
    **约束限制**：案例id为UUID，需满足正则“^\[0-9a-f]{8}-\[0-9a-f]{4}-\[1-5]\[0-9a-f]{3}-\[89ab]\[0-9a-f]{3}-\[0-9a-f]{12}$”
    **取值范围**：不涉及
    **默认取值**：不涉及
  --sort_dir
    optional    string    query    **参数解释**：实例排序方式。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - ASC：升序
    - DESC：降序
    
    **默认取值**：DESC。
  --sort_key
    optional    string    query    **参数解释**：排序的字段，多个字段使用(“,”)逗号分隔。
    **约束限制**：不涉及。
    **取值范围**：长度限制为128个字符，支持大小写字母、数字、中划线、下划线和逗号。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListNotebookPractices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListNotebookPractices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "practice_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud ModelArts ListNotebookPractices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：正整数。
  data.[N].description
    string    **参数解释**：实践案例的描述。
    **取值范围**：不涉及。
  data.[N].flavor_spec_code
    string    **参数解释**：案例推荐使用的notebook规格。
    **取值范围**：不涉及。
  data.[N].image_id
    string    **参数解释**：案例推荐使用的镜像id。
    **取值范围**：不涉及。
  data.[N].labels.[N]
    array<string>    **参数解释**：案例的标签。
    **取值范围**：不涉及。
  data.[N].language
    string    **参数解释**：案例使用的语言。
    **取值范围**：不涉及。
  data.[N].practice_id
    string    **参数解释**：案例id。
    **取值范围**：不涉及。
  data.[N].priority
    integer    **参数解释**：案例推荐度，值越大越推荐。
    **取值范围**：[0,256]
  data.[N].shared_url
    string    **参数解释**：案例使用的ipynb在obs桶的url(base64编码)。
    **取值范围**：不涉及。
  data.[N].status
    string    **参数解释**：案例的启用状态。
    **取值范围**：不涉及。
  data.[N].title
    string    **参数解释**：案例标题。
    **取值范围**：不涉及。
  data.[N].volume_size
    integer    **参数解释**：案例推荐使用的存储大小。
    **取值范围**：非负整数。
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：正整数。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：正整数。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：非负整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 0,
  "data": [
    {
      "description": "基于LLama-Factory框架通过LoRA微调技术对于Llama-3 8B进行训练微调，让模型扮演中国历史人物进行中文对话。",
      "flavor_spec_code": "modelarts.vm.cpu.2u.4g",
      "image_id": "12dc659c-184b-410a-a39f-25a8fc094734",
      "labels": [
        "lora微调",
        "Finetune",
        "深度学习",
        "PyTorch"
      ],
      "language": "zh_CN",
      "practice_id": "55f16d94-8555-47b7-a600-421298e2ab8c",
      "priority": 0,
      "shared_url": "aHR0cHM6Ly9jbm5vcnRoNy1tb2RlbGFydHMtc2RrLm9icy5jbi1ub3J0aC03LnVsYW5xYWIuaHVhd2VpLmNvbS9ub3RlYm9vay1wcmFjdGljZS9zaW1wbGVfbm90ZWJvb2suaXB5bmI=",
      "status": "ACTIVE",
      "title": "[in en_US] Self verify Demo B",
      "volume_size": 5
    }
  ],
  "pages": 1,
  "size": 20,
  "total": 14
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
