# ShowScrumIssueSeverities

查询所有的严重程度

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v2/issue-severity/all`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud ProjectMan ShowScrumIssueSeverities --cli-profile=profileName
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
"success"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
