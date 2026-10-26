# CollectKeyWords

用户问关键词统计。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/qabots/{{qabot_id}}/requests/keywords`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    qabot编号，UUID格式。
  --end_time
    optional    string    query    查询的结束时间，long，UTC时间，默认值为当前时间的毫秒数。
  --start_time
    optional    string    query    查询的起始时间，long，UTC时间，默认值为0。
  --top
    optional    integer    query    关键词最多显示的个数，默认值为10，取值范围0-50。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBS CollectKeyWords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS CollectKeyWords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "qabot_id": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value",
    "top": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBS CollectKeyWords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keywords.[N].keyword
    string    关键词。
  keywords.[N].freq
    integer    关键词频次。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keywords": [
    {
      "freq": 15,
      "keyword": "桌面云"
    },
    {
      "freq": 15,
      "keyword": "弹性云服务器"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0021",
  "error_msg": "request parameter error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
