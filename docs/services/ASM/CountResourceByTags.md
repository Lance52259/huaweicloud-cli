# CountResourceByTags

查询资源实例数

- 云服务：ASM（ASM）
- 接口版本：v1
- 请求方式：`POST /v2/{{projectid}}/{{resourcetype}}/resource-instances/count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --projectid
    required    string    path    -
  --resourcetype
    required    string    path    -
```

## 请求示例

```bash
hcloud ASM CountResourceByTags --cli-profile=profileName --projectid=value --resourcetype=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
