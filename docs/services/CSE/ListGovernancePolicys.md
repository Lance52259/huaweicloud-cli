# ListGovernancePolicys

查询治理策略列表。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/govern/governance/display`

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
  --environment
    required    string    query    所属环境，填写all时表示查询所有环境。
  --app
    optional    string    query    所属应用
```

## 请求示例

1. 执行 `hcloud CSE ListGovernancePolicys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE ListGovernancePolicys --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "environment": "value"
  }
}
```

```bash
hcloud CSE ListGovernancePolicys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].matchGroup.name
    string    流量名称
  [N].matchGroup.status
    string    启用状态，支持enabled和disabled
  [N].matchGroup.selector.environment
    string    所属环境
  [N].matchGroup.selector.app
    string    所属应用
  [N].matchGroup.selector.service
    string    可选，治理下发到微服务级别
  [N].matchGroup.spec.alias
    string    特征名称
  [N].matchGroup.spec.matches.[N].name
    string    条件名称
  [N].matchGroup.spec.matches.[N].apiPath
    object    匹配的PATH
  [N].matchGroup.spec.matches.[N].headers
    object    匹配的Headers
  [N].matchGroup.spec.matches.[N].method.[N]
    array<string>    匹配的Method
  [N].matchGroup.spec.matches.[N].serviceName
    string    匹配的微服务名称
  [N].policies.[N].id
    string    治理策略ID。
  [N].policies.[N].name
    string    治理策略名称。
  [N].policies.[N].kind
    string    治理类型，支持填写retry、rate-limiting、loadbalance、circuit-breaker、instance-isolation、fault-injection和bulkhead。
  [N].policies.[N].status
    string    启用状态，支持enabled和disabled。
  [N].policies.[N].selector.environment
    string    所属环境
  [N].policies.[N].selector.app
    string    所属应用
  [N].policies.[N].selector.service
    string    可选，治理下发到微服务级别
  [N].policies.[N].spec
    object    治理策略定义内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "matchGroup": {
      "name": "",
      "selector": {
        "app": "string",
        "environment": "string",
        "service": "string"
      },
      "spec": {
        "alias": "string",
        "matches": [
          {
            "apiPath": {},
            "headers": {},
            "method": [
              "string"
            ],
            "name": "string",
            "serviceName": "string"
          }
        ]
      },
      "status": "enabled"
    },
    "policies": [
      {
        "id": "string",
        "kind": "string",
        "name": "string",
        "selector": {
          "app": "string",
          "environment": "string",
          "service": "string"
        },
        "spec": {},
        "status": "string"
      }
    ]
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
