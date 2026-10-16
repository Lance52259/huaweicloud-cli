# CreateMicroserviceRouteRule

创建灰度发布策略。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/govern/route-rule/microservices/{{service_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    required    string    header    企业项目ID
  --x-engine-id
    required    string    header    微服务引擎的实例ID
  --service_name
    required    string    path    微服务名称
  --app_id
    optional    string    query    所属应用，不填默认为default应用
  --environment
    optional    string    query    所属环境，不填表示<空>环境
  --[N].match.headers.<header>.caseInsensitive
    optional    boolean    body    是否区分大小写。
  --[N].match.headers.<header>.exact
    optional    string    body    精确匹配值。
  --[N].precedence
    optional    integer    body    优先级，数字越大，优先级越高。
  --[N].route.[N].name
    optional    string    body    规则名称。
  --[N].route.[N].tags.<tag>
    optional    string    body    实例标记。满足标记条件的实例放到这一组。
  --[N].route.[N].weight
    optional    integer    body    权重值。
```

## 请求示例

1. 执行 `hcloud CSE CreateMicroserviceRouteRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE CreateMicroserviceRouteRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "match": {
      "headers": {
        "\u003cheader\u003e": {
          "caseInsensitive": true,
          "exact": "value"
        }
      }
    },
    "precedence": 1,
    "route": [
      {
        "name": "value",
        "tags": {
          "\u003ctag\u003e": "value"
        },
        "weight": 1
      }
    ]
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  },
  "query": {
    "app_id": "value",
    "environment": "value"
  }
}
```

```bash
hcloud CSE CreateMicroserviceRouteRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    结果信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
