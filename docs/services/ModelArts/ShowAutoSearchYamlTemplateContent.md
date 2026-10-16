# ShowAutoSearchYamlTemplateContent

获取自动化搜索作业yaml模板的内容。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/autosearch/yaml-templates/{{algorithm_type}}/{{algorithm_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_name
    required    string    path    搜索算法名称。
  --algorithm_type
    required    string    path    搜索算法类型。
```

## 请求示例

```bash
hcloud ModelArts ShowAutoSearchYamlTemplateContent --cli-profile=profileName --project_id=value --algorithm_name=value --algorithm_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_name
    string    yaml文件名称。
  content
    string    yaml文件内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "general:\n  instance_per_trial: 1\n  gpu_per_instance: 1\n  cpu_per_instance: 1\n\nsearch_space:\n  - params:   # only support continuous params\n    - type: continuous_param\n      name : lr\n      start: 0.001\n      stop: 0.1\n\nsearch_algorithm:\n  type: bayes_opt_search\n  max_concurrent: 4\n  reward_attr: accuracy\n  num_samples: 8\n  kind : ucb\n  save_model_count : 3\n  mode: max\n\nscheduler:\n  type: FIFOScheduler",
  "file_name": "Bayes.yaml"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
