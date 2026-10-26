# DeleteAutopilotAddonInstance

删除插件实例的功能。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`DELETE /autopilot/v3/addons/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    插件实例id
  --cluster_id
    optional    string    query    集群 ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)
```

## 请求示例

```bash
hcloud CCE DeleteAutopilotAddonInstance/v3 --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"success"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
