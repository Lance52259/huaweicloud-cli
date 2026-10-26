# DeleteDashboard

删除仪表盘

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/dashboard`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    仪表盘id
  --is_delete_charts
    required    boolean    query    是否删除图表
```

## 请求示例

```bash
hcloud LTS DeleteDashboard --cli-profile=profileName --project_id=value --id=value --is_delete_charts=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.0731",
    "details": "dashboard not exist"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
