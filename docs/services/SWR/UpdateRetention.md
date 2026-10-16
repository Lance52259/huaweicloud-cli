# UpdateRetention

修改镜像老化规则

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PATCH /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/retentions/{{retention_id}}`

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
  --algorithm
    required    string    body    老化规则匹配策略，固定为"or"
  --rules.[N].params
    required    object    body    template是date_rule时，设置params为{"days": "xxx"}
    template是tag_rule时，设置params为{"num": "xxx"}
  --rules.[N].tag_selectors.[N].kind
    required    string    body    匹配规则，label、regexp
  --rules.[N].tag_selectors.[N].pattern
    required    string    body    kind是label时，设置为镜像版本,kind是regexp时，设置为正则表达式
  --rules.[N].template
    required    string    body    回收类型，date_rule、tag_rule
```

## 请求示例

1. 执行 `hcloud SWR UpdateRetention --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateRetention --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "algorithm": "value",
    "rules": [
      {
        "params": "value",
        "tag_selectors": [
          {
            "kind": "value",
            "pattern": "value"
          }
        ],
        "template": "value"
      }
    ]
  },
  "path": {
    "namespace": "value",
    "repository": "value",
    "retention_id": 1
  }
}
```

```bash
hcloud SWR UpdateRetention --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
