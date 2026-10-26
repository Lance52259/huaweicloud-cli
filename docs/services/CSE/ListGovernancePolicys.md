# ListGovernancePolicys

查询治理策略列表。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/govern/governance/display`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSE ListGovernancePolicys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE ListGovernancePolicys --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSE ListGovernancePolicys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
