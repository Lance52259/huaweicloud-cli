# UpdatePolicyDefination

更新策略定义

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/policydefinitions/{{policydefinitionid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policydefinitionid
    required    string    path    策略定义id
  --tag
    optional    string    body    标签，多个标签使用‘;’分隔
```

## 请求示例

```bash
hcloud UCS UpdatePolicyDefination --cli-profile=profileName --policydefinitionid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
