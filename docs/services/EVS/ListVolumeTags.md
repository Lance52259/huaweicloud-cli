# ListVolumeTags

获取某个租户的所有云硬盘资源的标签信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cloudvolumes/tags`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud EVS ListVolumeTags --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.{*}.[N]
    array<string>    所有云硬盘的标签信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": {
    "key_0": [
      "value_0"
    ],
    "key_1": [
      "value_1",
      "value_2",
      "value_3",
      "value_4"
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
