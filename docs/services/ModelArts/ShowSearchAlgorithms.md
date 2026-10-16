# ShowSearchAlgorithms

获取支持的超参搜索算法。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/search-algorithms`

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
hcloud ModelArts ShowSearchAlgorithms --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  search_algo_count
    integer    超参搜索算法的个数。
  search_algo_list.[N].name
    string    超参搜索算法的名称。
  search_algo_list.[N].params.[N].key
    string    超参搜索算法的参数名称。
  search_algo_list.[N].params.[N].value
    string    超参搜索算法的参数取值。
  search_algo_list.[N].params.[N].type
    string    超参搜索算法的参数类型。
  search_algo_list.[N].description
    string    超参搜索算法的描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "search_algo_count": 3,
  "search_algo_list": [
    {
      "description": "Hyperparameter search using Gaussian process.",
      "name": "bayes_opt_search",
      "params": [
        {
          "key": "kind",
          "type": "String",
          "value": "ucb"
        },
        {
          "key": "kappa",
          "type": "Float",
          "value": "2.5"
        },
        {
          "key": "xi",
          "type": "Float",
          "value": "0.0"
        },
        {
          "key": "num_samples",
          "type": "Integer",
          "value": "20"
        },
        {
          "key": "seed",
          "type": "Integer",
          "value": "1"
        }
      ]
    },
    {
      "description": "Hyperparameter search using the tree-structured Parzen estimator algorithm.",
      "name": "tpe_search",
      "params": [
        {
          "key": "gamma",
          "type": "Float",
          "value": "0.25"
        },
        {
          "key": "n_initial_points",
          "type": "Integer",
          "value": "20"
        },
        {
          "key": "num_samples",
          "type": "Integer",
          "value": "20"
        },
        {
          "key": "seed",
          "type": "Integer",
          "value": "1"
        }
      ]
    },
    {
      "description": "Hyperparameter search using simulated annealing algorithm.",
      "name": "anneal_search",
      "params": [
        {
          "key": "avg_best_idx",
          "type": "Float",
          "value": "2.0"
        },
        {
          "key": "shrink_coef",
          "type": "Float",
          "value": "0.1"
        },
        {
          "key": "num_samples",
          "type": "Integer",
          "value": "20"
        },
        {
          "key": "seed",
          "type": "Integer",
          "value": "1"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
