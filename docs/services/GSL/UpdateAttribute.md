# UpdateAttribute

修改自定义属性接口

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`PUT /v1/attributes/{{attribute_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --attribute_id
    required    integer    path    自定义属性标识
  --cust_attr_name
    required    string    body    自定义属性名称
```

## 请求示例

```bash
hcloud GSL UpdateAttribute --cli-profile=profileName --attribute_id=1 --cust_attr_name=value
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00020004",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00020003",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
