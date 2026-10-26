# ShowResourceTags

查询资源标签

- 云服务：ASM（ASM）
- 接口版本：v1
- 请求方式：`GET /v2/{{projectid}}/{{resourcetype}}/{{resourceid}}/tags`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --projectid
    required    string    path    项目id
  --resourceid
    required    string    path    对应asm服务的网格id
  --resourcetype
    required    string    path    需指定asm-mesh，否则会无法查询
```

## 请求示例

```bash
hcloud ASM ShowResourceTags --cli-profile=profileName --projectid=value --resourceid=value --resourcetype=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
