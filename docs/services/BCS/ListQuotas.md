# ListQuotas

查询当前项目下BCS服务所有资源的配额信息

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud BCS ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].type
    string    资源类型，包含instance（服务实例数）
  resources.[N].unit
    string    单位
  resources.[N].min
    integer    最小值
  resources.[N].max
    integer    最大值
  resources.[N].quota
    integer    配额
  resources.[N].used
    integer    已使用配额
  resources.[N].free
    integer    剩余配额
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "free": 0,
      "max": 100,
      "min": 0,
      "quota": 5,
      "type": "instance",
      "unit": "",
      "used": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006014",
  "error_msg": "Invalid Parameter quotasType : ecs"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
