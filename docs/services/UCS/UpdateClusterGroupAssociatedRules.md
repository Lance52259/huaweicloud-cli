# UpdateClusterGroupAssociatedRules

更新容器舰队关联权限策略

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/clustergroups/{{clustergroupid}}/associatedrules`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --clustergroupid
    required    string    path    容器舰队ID
  --ruleIDNamespaces.[N].namespaces.[N]
    optional    array<string>    body    权限策略涉及到的命名空间
  --ruleIDNamespaces.[N].ruleIDs.[N]
    optional    array<string>    body    权限策略id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UCS UpdateClusterGroupAssociatedRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateClusterGroupAssociatedRules --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ruleIDNamespaces": [
      {
        "namespaces": [
          {}
        ],
        "ruleIDs": [
          {}
        ]
      }
    ]
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS UpdateClusterGroupAssociatedRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
