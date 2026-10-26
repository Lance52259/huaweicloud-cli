# CreateUserTag

创建用户标签

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/tags`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    name
  --type
    required    string    body    用户或用户组
  --description
    optional    string    body    description
```

## 请求示例

```bash
hcloud DataArtsInsight CreateUserTag --cli-profile=profileName --project_id=value --name=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "{*}": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
