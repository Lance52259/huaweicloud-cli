# DeleteProxyUnitedWorkload

删除联邦工作负载

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`DELETE /v1/clustergroups/{{clustergroupid}}/unitedworkload`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --clustergroupid
    required    string    path    容器舰队id
  --kind
    required    string    query    工作负载的类型
  --name
    optional    string    query    工作负载的名称
  --namespace
    optional    string    query    命名空间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UCS DeleteProxyUnitedWorkload --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS DeleteProxyUnitedWorkload --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "clustergroupid": "value"
  },
  "query": {
    "kind": "value",
    "name": "value",
    "namespace": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS DeleteProxyUnitedWorkload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
