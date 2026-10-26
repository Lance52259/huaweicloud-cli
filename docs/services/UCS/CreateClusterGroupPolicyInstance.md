# CreateClusterGroupPolicyInstance

创建舰队策略实例

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups/{{clustergroupid}}/policyinstance`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud UCS CreateClusterGroupPolicyInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateClusterGroupPolicyInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS CreateClusterGroupPolicyInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
