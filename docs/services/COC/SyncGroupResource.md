# SyncGroupResource

分组智能同步资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/groups/{{id}}/sync`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    分组ID。
  --provider
    optional    string    body    资源提供者。
  --type
    optional    string    body    资源类型。
```

## 请求示例

```bash
hcloud COC SyncGroupResource --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    integer    同步资源。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"data\":\"1e72da19-6fa7-438e-8797-da43f4d8a48a\"}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
