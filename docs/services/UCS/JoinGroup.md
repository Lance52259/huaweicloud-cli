# JoinGroup

集群加入容器舰队

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clusters/{{clusterid}}/join`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --clusterid
    required    string    path    集群id
  --clusterGroupID
    required    string    body    集群加入目标容器舰队的id
```

## 请求示例

```bash
hcloud UCS JoinGroup --cli-profile=profileName --clusterid=value --clusterGroupID=value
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
