# UpdateGovernancePolicy

修改治理策略。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/govern/governance/{{kind}}/{{policy_id}}`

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
  --x-environment
    optional    string    header    所属环境
  --kind
    required    string    path    治理策略类型
  --policy_id
    required    string    path    治理策略id
  --name
    optional    string    body    治理策略名称
  --selector.app
    optional    string    body    所属应用
  --selector.environment
    optional    string    body    所属环境
  --selector.service
    optional    string    body    可选，治理下发到微服务级别
  --spec
    optional    object    body    治理策略定义内容
```

## 请求示例

1. 执行 `hcloud CSE UpdateGovernancePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE UpdateGovernancePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "selector": {
      "app": "value",
      "environment": "value",
      "service": "value"
    },
    "spec": "value"
  },
  "path": {
    "kind": "value",
    "policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSE UpdateGovernancePolicy --cli-profile=profileName --cli-jsonInput=request.json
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
