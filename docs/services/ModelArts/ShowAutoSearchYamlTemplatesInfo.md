# ShowAutoSearchYamlTemplatesInfo

获取自动化搜索作业yaml模板的信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/autosearch/yaml-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ModelArts ShowAutoSearchYamlTemplatesInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  yaml_templates.[N].algorithm_type_en
    string    AutoSearch算法类型，英文描述。
  yaml_templates.[N].algorithm_type_zh
    string    AutoSearch算法类型[，中文描述](tag:hc,hk)。
  yaml_templates.[N].algorithm_names.[N]
    array<string>    该算法类型下所有算法的名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "yaml_templates": [
    {
      "algorithm_names": [
        "Anneal",
        "Bayes",
        "DragonFly",
        "FixNorm",
        "GridSearch",
        "TPE"
      ],
      "algorithm_type_en": "hpo",
      "algorithm_type_zh": "algorithm_type_zh to translate"
    },
    {
      "algorithm_names": [
        "AutoBSS",
        "AutoEvo",
        "AutoTopo",
        "MBNAS"
      ],
      "algorithm_type_en": "nas",
      "algorithm_type_zh": "algorithm_type_zh to translate"
    },
    {
      "algorithm_names": [
        "AdvAutoAugment",
        "AutoAugment"
      ],
      "algorithm_type_en": "augment",
      "algorithm_type_zh": "algorithm_type_zh to translate"
    },
    {
      "algorithm_names": [
        "AutoCompress"
      ],
      "algorithm_type_en": "compression",
      "algorithm_type_zh": "algorithm_type_zh to translate"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
