# UpdateResourceBinding

更改资源绑定信息-企业版

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/resources/{{resource_id}}/cluster`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源id
  --action
    required    string    body    操作类型, 绑定:bind、解绑:unbind。
  --cluster_id
    required    string    body    需要更改绑定的集群id。
```

## 请求示例

```bash
hcloud IoTEdge UpdateResourceBinding/v3 --cli-profile=profileName --project_id=value --resource_id=value --action=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
