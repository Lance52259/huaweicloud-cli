# CreateDatabaseWaterMark

对json体中数据动态添加水印

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/database/watermark/embed`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --columns.[N].name
    required    string    body    数据的字段名称，最大支持长度256
  --columns.[N].primary_key
    required    boolean    body    标记该字段是否为主键。true为主键，表示用来定位水印位置；false为非主键，将在该列嵌入/提取水印内容。字段类型列表中可同时包含多个为true或为false的字段
  --columns.[N].type
    required    string    body    数据的字段类型
  --data.[N].{*}
    required    object    body    待加水印的数据
  --watermark_content
    required    string    body    添加水印的内容
  --watermark_key
    required    string    body    水印密钥
```

## 请求示例

1. 执行 `hcloud DSC CreateDatabaseWaterMark --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC CreateDatabaseWaterMark --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "columns": [
      {
        "name": "value",
        "primary_key": true,
        "type": "value"
      }
    ],
    "data": [
      {
        "{*}": "value"
      }
    ],
    "watermark_content": "value",
    "watermark_key": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC CreateDatabaseWaterMark --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  marked_data.[N].{*}
    object    嵌入水印后的数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "marked_data": [
    {
      "item1": "test",
      "item2": 3
    },
    {
      "item1": "test",
      "item2": 5
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DSC.00000004",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
