# ShowRetention

获取镜像老化规则记录

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/retentions/{{retention_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --retention_id
    required    integer    path    镜像老化规则id
```

## 请求示例

```bash
hcloud SWR ShowRetention --cli-profile=profileName --namespace=value --repository=value --retention_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  algorithm
    string    回收规则匹配策略，or
  id
    integer    ID
  rules.[N].template
    string    回收类型，date_rule、tag_rule
  rules.[N].params
    object    template是date_rule时，设置params为{"days": "xxx"}
    template是tag_rule时，设置params为{"num": "xxx"}
  rules.[N].tag_selectors.[N].kind
    string    匹配规则，label、regexp
  rules.[N].tag_selectors.[N].pattern
    string    kind是label时，设置为镜像版本,kind是regexp时，设置为正则表达式
  scope
    string    保留字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "algorithm": "or",
  "id": 222,
  "rules": [
    {
      "params": {
        "days": "30"
      },
      "tag_selectors": [
        {
          "kind": "label",
          "pattern": "v5"
        },
        {
          "kind": "label",
          "pattern": "1.0.1"
        },
        {
          "kind": "regexp",
          "pattern": "^123$"
        }
      ],
      "template": "date_rule"
    }
  ],
  "scope": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
