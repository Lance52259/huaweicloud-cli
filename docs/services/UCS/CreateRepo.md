# CreateRepo

创建仓库源

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/configsets/repos`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --clusterInfo.clusterID
    optional    string    body    集群ID
  --clusterInfo.clusterName
    optional    string    body    集群名称
  --clusterInfo.clusterPath
    optional    string    body    集群路径
  --gitRepositorySpec.interval
    optional    string    body    周期性检查仓库更新的时间间隔，格式如 "1m" 表示1分钟
  --gitRepositorySpec.ref.branch
    optional    string    body    用于指定要检出的Git分支。如果未定义其他字段，则默认检出'master'分支。
  --gitRepositorySpec.secretRef.name
    optional    string    body    被引用资源的名称
  --gitRepositorySpec.timeout
    optional    string    body    Git 操作（如克隆）的超时时间，默认60秒
  --gitRepositorySpec.url
    optional    string    body    Git仓库地址
  --name
    optional    string    body    仓库名称
  --namespace
    optional    string    body    所在命名空间
  --secretInfo.authMode
    optional    string    body    使用的认证模式
  --secretInfo.secret
    optional    object    body    存储了实际认证凭据的Secret
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud UCS CreateRepo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateRepo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "clusterInfo": {
      "clusterID": "string",
      "clusterName": "string",
      "clusterPath": "string"
    },
    "gitRepositorySpec": {
      "interval": "string",
      "ref": {
        "branch": "string"
      },
      "secretRef": {
        "name": "string"
      },
      "timeout": "string",
      "url": "string"
    },
    "name": "string",
    "namespace": "string",
    "secretInfo": {
      "authMode": "string",
      "secret": {}
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UCS CreateRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  uid
    string    仓库id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "uid": "xxx-xxx-xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
