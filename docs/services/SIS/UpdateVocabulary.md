# UpdateVocabulary

更新一个热词表，更新成功返回id。

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/asr/vocabularies/{{vocabulary_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vocabulary_id
    required    string    path    被更新的热词表id。
  --contents.[N]
    required    array<string>    body    支持中英混编热词，单个热词只能由英文字母和unicode编码的汉字组成，不能有其他符号，包括空格。
    
    单词库支持热词数上限1024。
    单个热词长度上限32字节。
  --language
    required    string    body    热词表语言类型。
    language取值范围：
    chinese_mandarin  汉语普通话
  --name
    required    string    body    热词表名，不可重复。内容限制为字母，数字，下中划线和井号，长度不超过32字节。
  --description
    optional    string    body    热词表描述，长度不超过255字节。
```

## 请求示例

1. 执行 `hcloud SIS UpdateVocabulary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SIS UpdateVocabulary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "contents": [
      {}
    ],
    "description": "value",
    "language": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value",
    "vocabulary_id": "value"
  }
}
```

```bash
hcloud SIS UpdateVocabulary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vocabulary_id
    string    调用成功返回热词表ID，调用失败时无此字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vocabulary_id": "CFD08A32-6176-4ad7-92F9-11ED015C8109"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SIS.0201",
  "error_msg": "***"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
