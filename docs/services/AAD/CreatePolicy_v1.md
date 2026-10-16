# CreatePolicy

创建策略

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/cnad/policies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    策略名
  --package_id
    required    string    body    实例id
  --description
    optional    string    body    描述
```

## 请求示例

```bash
hcloud AAD CreatePolicy/v1 --cli-profile=profileName --name=value --package_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    策略id
  name
    string    策略名
  package_id
    string    实例id
  description
    string    描述
  clean_threshold
    integer    清洗阈值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clean_threshold": 100,
  "description": "描述",
  "id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a",
  "name": "名字",
  "package_id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
