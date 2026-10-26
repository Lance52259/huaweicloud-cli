# DeletePlugin

该接口用于删除指定插件。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/{{pluginId}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --clusterId
    required    string    path    指定待更改集群名称的集群ID。
  --pluginId
    required    string    path    指定待删除的插件id。
  --projectId
    required    string    path    项目ID。获取方法请参见[获取项目ID和名称](css_03_0071.xml)。
```

## 请求示例

```bash
hcloud CSS DeletePlugin/v1 --cli-profile=profileName --clusterId=value --pluginId=value --projectId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
