# ListBridgeVersions

获取servicebridge可用的版本

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/servicebridge/version`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    servicebridge 类型，可选  rds, mqs 或 cache
```

## 请求示例

```bash
hcloud FunctionGraph ListBridgeVersions --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    代码包名
  [N].version
    string    代码版本
  [N].code_url
    string    代码所在obs路径
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "code_url": "xxx",
    "name": "xxx",
    "version": "xxx"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
