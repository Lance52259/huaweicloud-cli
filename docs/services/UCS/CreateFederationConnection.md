# CreateFederationConnection

舰队开通联邦后，创建vpcep终端节点连接到联邦apiserver

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups/{{clustergroupid}}/connection`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --clustergroupid
    required    string    path    舰队id
  --projectID
    required    string    body    项目id
  --subnetID
    required    string    body    子网的网络id，必须位于上述虚拟私有云中
  --vpcID
    required    string    body    虚拟私有云id，必须位于上述项目中
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UCS CreateFederationConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateFederationConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "projectID": "string",
    "subnetID": "string",
    "vpcID": "string"
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS CreateFederationConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    vpcep终端节点的id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "b8c9c1dc-b10f-4644-bc5f-e557efa63782s"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
