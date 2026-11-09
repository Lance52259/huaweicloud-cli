# UpdatePipelineTemplate

更新流水线模板

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`PUT /v5/{{tenant_id}}/api/pipeline-templates/{{template_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --template_id
    required    string    path    模板ID
  --tenant_id
    required    string    path    租户ID
  --definition
    required    string    body    **参数解释**：
    模板编排json，包含stages。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --domain_id
    required    string    body    **参数解释**：
    租户id。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --is_show_source
    required    boolean    body    **参数解释**：
    是否显示流水线源。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：显示流水线源。
    - false：不显示流水线源。
    **默认取值**：
    不涉及。
  --is_system
    required    boolean    body    **参数解释**：
    是否系统模板。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是系统模板。
    - false：不是系统模板。
    **默认取值**：
    不涉及。
  --language
    required    string    body    **参数解释**：
    模板语言。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    模板名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    模板描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --manifest_version
    optional    string    body    **参数解释**：
    模板manifest版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 3.0：CLASSIC版本。
    - 2.0.0：YAML版本。
    - 4.0：PAC版本。
    - 5.0：DATAOPS版本。
    - 6.0：GITCODE_ACTIONS_NEW版本。
    **默认取值**：
    3.0。
  --variables.[N].description
    optional    string    body    **参数解释**：
    参数描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    最长1024字符。
    **默认取值**：
    不涉及。
  --variables.[N].is_reset
    optional    boolean    body    **参数解释**：
    是否重置。自增长参数被编辑，则使用编辑后的值，否则进行末位数字递增。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：使用编辑后的参数值。
    - false：使用自增长参数。
    **默认取值**：
    false。
  --variables.[N].is_runtime
    optional    boolean    body    **参数解释**：
    是否运行时设置参数。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是运行时设置参数。
    - false：不是运行时设置参数。
    **默认取值**：
    false。
  --variables.[N].is_secret
    optional    boolean    body    **参数解释**：
    是否私密参数。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是私密参数。
    - false：不是私密参数。
    **默认取值**：
    false。
  --variables.[N].latest_value
    optional    string    body    **参数解释**：
    最近一次运行的参数值。
    **约束限制**：
    不涉及。
    **取值范围**：
    最长8192字符。
    **默认取值**：
    不涉及。
  --variables.[N].limits.[N]
    optional    array<object>    body    **参数解释**：
    枚举值列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    每个枚举值不超过1024字符。
    **默认取值**：
    不涉及。
  --variables.[N].name
    optional    string    body    **参数解释**：
    自定义参数名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    仅支持大小写英文字母、数字、“_”，不超过128个字符。
    **默认取值**：
    不涉及。
  --variables.[N].pipeline_id
    optional    string    body    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --variables.[N].runtime_value
    optional    string    body    **参数解释**：
    流水线运行时设置参数的传入值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].sequence
    optional    integer    body    **参数解释**：
    参数序号，从1开始。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].type
    optional    string    body    **参数解释**：
    自定义参数类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - autoIncrement：自增长参数。
    - enum：枚举参数。
    - string：字符串参数。
    **默认取值**：
    不涉及。
  --variables.[N].value
    optional    string    body    **参数解释**：
    自定义参数默认值。
    **约束限制**：
    不涉及。
    **取值范围**：
    最长8192字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline UpdatePipelineTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline UpdatePipelineTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "definition": {
      "stages": [
        {
          "depends_on": [],
          "identifier": "0",
          "jobs": [
            {
              "depends_on": [],
              "exec_type": "OCTOPUS_JOB",
              "identifier": "166860727889079917574-5000-49bf-bf32-6ebe3ab1a18c",
              "name": "流水线模板构建插件测试版",
              "sequence": 0,
              "stage_id": 1668607272883,
              "steps": [
                {
                  "business_type": "Build",
                  "identifier": "16686072762781248b5d3-ff81-4f94-a2de-779834047365",
                  "inputs": [
                    {
                      "encrypt": false,
                      "key": "orgName",
                      "value": "org"
                    },
                    {
                      "encrypt": false,
                      "key": "pipelineNumber",
                      "value": "v1.0.0"
                    },
                    {
                      "encrypt": false,
                      "key": "imageName",
                      "value": "demo"
                    },
                    {
                      "encrypt": false,
                      "key": "is_build_in",
                      "value": "system"
                    },
                    {
                      "encrypt": false,
                      "key": "module_or_template_id",
                      "value": "00055"
                    }
                  ],
                  "multi_step_editable": 1,
                  "name": "流水线模板构建插件测试版",
                  "runtime_attribution": "agent",
                  "sequence": 0,
                  "task": "test_build_template@0.0.2"
                }
              ],
              "timeout": "",
              "timeout_unit": ""
            }
          ],
          "name": "阶段_1",
          "post": null,
          "pre": [
            {
              "task": "official_devcloud_autoTrigger@0.0.1"
            }
          ],
          "run_always": false,
          "sequence": "0"
        }
      ]
    },
    "description": "",
    "domain_id": "string",
    "is_show_source": true,
    "is_system": false,
    "language": "",
    "manifest_version": 3,
    "name": "新建流水线模板-2022111622112",
    "variables": [
      {
        "description": "value",
        "is_reset": true,
        "is_runtime": true,
        "is_secret": true,
        "latest_value": "value",
        "limits": [
          {}
        ],
        "name": "value",
        "pipeline_id": "value",
        "runtime_value": "value",
        "sequence": 1,
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "template_id": "value",
    "tenant_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline UpdatePipelineTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templateId": "ad8a26f8b19a4b83a8d92eb733b65476"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
