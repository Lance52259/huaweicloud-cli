# CreatePipelineByTemplateId

基于模板创建流水线

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipeline-templates/{{template_id}}/create-pipeline`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    模板ID
  --component_id
    optional    string    query    微服务ID
  --is_publish
    required    boolean    body    **参数解释**：
    是否为变更流水线。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是变更流水线。
    - false：不是变更流水线。
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    流水线名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    仅包含中文、大小写英文字母、数字、'-'和'_'，且长度为[1,128]个字符。
    **默认取值**：
    不涉及。
  --confidentiality_code
    optional    string    body    **参数解释**：
    流水线涉密等级编码，非涉密场景不涉及。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    流水线描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不超过1024字符。
    **默认取值**：
    不涉及。
  --security_level
    optional    integer    body    **参数解释**：
    流水线涉密等级，非涉密场景不涉及，涉密场景必填。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.alias
    optional    string    body    **参数解释**：
    代码仓别名。
    **约束限制**：
    不涉及。
    **取值范围**：
    仅支持输入大小写英文字母、数字、“_”，至多128个字符。
    **默认取值**：
    不涉及。
  --sources.[N].params.codehub_id
    optional    string    body    **参数解释**：
    CodeArts Repo代码仓ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.default_branch
    optional    string    body    **参数解释**：
    默认分支。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.endpoint_id
    optional    string    body    **参数解释**：
    代码源扩展点ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.git_type
    optional    string    body    **参数解释**：
    代码仓类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - codehub。
    - gitee。
    - github。
    - gitcode。
    - gitlab。
    **默认取值**：
    不涉及。
  --sources.[N].params.git_url
    optional    string    body    **参数解释**：
    Git仓库https地址，例如https://example.com/CloudPipelinezycs00001/2000.git。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.repo_name
    optional    string    body    **参数解释**：
    流水线源名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.ssh_git_url
    optional    string    body    **参数解释**：
    ssh_git链接地址，例如https://example.com/CloudPipelinezycs00001/2000.git。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].params.web_url
    optional    string    body    **参数解释**：
    网页url。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --sources.[N].type
    optional    string    body    **参数解释**：
    流水线源类型，目前支持“code”、“artifact”等代码源类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].description
    optional    string    body    **参数解释**：
    参数描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不超过512字符。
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
    false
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
    不超过8192字符。
    **默认取值**：
    不涉及。
  --variables.[N].limits.[N]
    optional    array<string>    body    **参数解释**：
    枚举值列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    每个枚举值不超过1024字符。
    **默认取值**：
    不涉及。
  --variables.[N].name
    optional    string    body    **参数解释**：
    参数名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].sequence
    optional    integer    body    **参数解释**：
    参数序号，从1开始递增。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --variables.[N].type
    optional    string    body    **参数解释**：
    参数类型。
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
    参数值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不超过8192字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline CreatePipelineByTemplateId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline CreatePipelineByTemplateId --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "confidentiality_code": "value",
    "description": "value",
    "is_publish": true,
    "name": "value",
    "security_level": 1,
    "sources": [
      {
        "params": {
          "alias": "",
          "codehub_id": 2111694089,
          "default_branch": "master",
          "endpoint_id": "",
          "git_type": "codehub",
          "git_url": "https://example.com/UnionSdkcsxm-wd00001/demo.git",
          "repo_name": "demo",
          "ssh_git_url": "git@example.com:UnionSdkcsxm-wd00001/demo.git",
          "web_url": ""
        },
        "type": "code"
      }
    ],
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
        "sequence": 1,
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "template_id": "value"
  },
  "query": {
    "component_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline CreatePipelineByTemplateId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipeline_id": "ad6b7f66283a45be9c1f82b06c831e59"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
