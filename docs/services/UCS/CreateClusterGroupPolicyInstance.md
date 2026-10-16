# CreateClusterGroupPolicyInstance

创建舰队策略实例

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups/{{clustergroupid}}/policyinstance`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    容器舰队id
  --constraintTemplateID
    optional    string    body    策略模板的ID
  --enforcementAction
    optional    string    body    策略执行方式，当前支持warn和deny
  --namespaces.[N]
    optional    array<string>    body    生效的命名空间
  --parameters
    optional    object    body    策略实例的参数
```

## 请求示例

1. 执行 `hcloud UCS CreateClusterGroupPolicyInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateClusterGroupPolicyInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "constraintTemplateID": "value",
    "enforcementAction": "value",
    "namespaces": [
      {}
    ],
    "parameters": "value"
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

```bash
hcloud UCS CreateClusterGroupPolicyInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  jobID
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "jobID": "4882f643-6bb3-48c9-870e-b2a092cf155e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
