# CreateCIRelation

创建CI关系数据

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/tenant-resource/v1/instances/relations/{{relation-name}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --relation-name
    required    string    path    资源关系名称
```

## 请求示例

```bash
hcloud ManageOneOCHCS CreateCIRelation --cli-profile=profileName --relation-name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    唯一标识，无特殊含义。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
